import { computed, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { EMPTY, Observable, Subject, catchError, switchMap, tap } from 'rxjs';

import { ApiError, Page } from './models/api.models';

/**
 * Loads a filtered, sorted and paged list, and keeps its state in signals.
 * Every list page uses it, so loading, error and paging work the same everywhere.
 *
 * Call it in the field initializer of a component, because it needs the component's
 * lifetime to stop listening when the page is closed.
 *
 * It loads the first page at once. A component whose query depends on its inputs, which
 * are not known yet in the constructor, passes `autoLoad: false` and starts the list with
 * `filter(...)` in ngOnInit.
 */
export function listLoader<T, Q extends { page: number }>(
  fetch: (query: Q) => Observable<Page<T>>,
  initial: Q,
  options: { autoLoad?: boolean } = {},
) {
  const autoLoad = options.autoLoad ?? true;
  const query = signal(initial);
  const page = signal<Page<T> | null>(null);
  const loading = signal(true);
  const error = signal('');
  const requests = new Subject<Q>();

  requests
    .pipe(
      tap(() => {
        loading.set(true);
        error.set('');
      }),
      // switchMap forgets the answer of an older request. A slow answer can never
      // replace a newer one, for example while the user is typing a search.
      switchMap((current) =>
        fetch(current).pipe(
          catchError((failure: ApiError) => {
            error.set(failure.message);
            loading.set(false);
            return EMPTY;
          }),
        ),
      ),
      takeUntilDestroyed(),
    )
    .subscribe((result) => {
      page.set(result);
      loading.set(false);
    });
  if (autoLoad) {
    requests.next(initial);
  }

  const run = (next: Q) => {
    query.set(next);
    requests.next(next);
  };

  return {
    query: query.asReadonly(),
    page: page.asReadonly(),
    rows: computed(() => page()?.items ?? []),
    loading: loading.asReadonly(),
    error: error.asReadonly(),

    /** A new search, filter or sort. It starts again at the first page. */
    filter: (patch: Partial<Q>) => run({ ...query(), ...patch, page: 1 }),
    /** Another page of the same list. */
    goTo: (pageNumber: number) => run({ ...query(), page: pageNumber }),
    /** Loads the current page again, for example after a change. */
    reload: () => run(query()),
  };
}
