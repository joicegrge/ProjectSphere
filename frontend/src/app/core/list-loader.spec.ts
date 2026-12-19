import { TestBed } from '@angular/core/testing';
import { Observable, Subject, of, throwError } from 'rxjs';

import { listLoader } from './list-loader';
import { ApiError, Page } from './models/api.models';

interface Query {
  page: number;
  search: string;
}

const pageOf = (...names: string[]): Page<{ id: string }> => ({
  items: names.map((id) => ({ id })),
  total: names.length,
  page: 1,
  pageSize: 10,
});

describe('listLoader', () => {
  /** Creates a loader the way a component does, inside an injection context. */
  const create = (fetch: (query: Query) => Observable<Page<{ id: string }>>) =>
    TestBed.runInInjectionContext(() => listLoader(fetch, { page: 1, search: '' }));

  it('loads the first page at once', () => {
    const fetch = vi.fn(() => of(pageOf('a', 'b')));
    const list = create(fetch);

    expect(fetch).toHaveBeenCalledWith({ page: 1, search: '' });
    expect(list.rows()).toEqual([{ id: 'a' }, { id: 'b' }]);
    expect(list.loading()).toBe(false);
    expect(list.error()).toBe('');
  });

  it('starts again at page 1 after a filter, but keeps the filter when paging', () => {
    const fetch = vi.fn(() => of(pageOf('a')));
    const list = create(fetch);

    list.goTo(3);
    expect(fetch).toHaveBeenLastCalledWith({ page: 3, search: '' });
    list.filter({ search: 'abc' });
    expect(fetch).toHaveBeenLastCalledWith({ page: 1, search: 'abc' });
    list.goTo(2);
    expect(fetch).toHaveBeenLastCalledWith({ page: 2, search: 'abc' });
  });

  it('ignores the answer of an older request', () => {
    const answers: Subject<Page<{ id: string }>>[] = [];
    const list = create(() => {
      const answer = new Subject<Page<{ id: string }>>();
      answers.push(answer);
      return answer;
    });

    list.filter({ search: 'new' }); // a second request while the first is still open
    answers[1].next(pageOf('new-result'));
    answers[0].next(pageOf('old-result')); // the slow answer comes last

    expect(list.rows()).toEqual([{ id: 'new-result' }]);
  });

  it('keeps the message of an error and stops loading', () => {
    const list = create(() => throwError(() => new ApiError(0, 'unreachable', 'No connection.')));
    expect(list.error()).toBe('No connection.');
    expect(list.loading()).toBe(false);
  });

  it('recovers when a later request works', () => {
    let fail = true;
    const list = create(() =>
      fail ? throwError(() => new ApiError(500, 'x', 'Failed.')) : of(pageOf('a')),
    );
    expect(list.error()).toBe('Failed.');

    fail = false;
    list.reload();
    expect(list.error()).toBe('');
    expect(list.rows()).toHaveLength(1);
  });
});
