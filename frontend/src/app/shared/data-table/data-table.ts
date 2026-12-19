import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  Directive,
  TemplateRef,
  computed,
  contentChildren,
  inject,
  input,
  output,
} from '@angular/core';

import { EmptyState } from '../empty-state/empty-state';

/** Describes one column of a table. */
export interface TableColumn<T> {
  key: string;
  label: string;
  /** Sortable columns send their key to the backend, which does the sorting. */
  sortable?: boolean;
  /** Text of the cell. Not needed when the column has its own template. */
  text?: (row: T) => string;
}

export interface SortState {
  key: string;
  direction: 'asc' | 'desc';
}

/**
 * Marks a template for the cells of one column, for badges, links or buttons:
 *   <ng-template appCell="status" let-row><app-status-badge [value]="row.status" /></ng-template>
 */
@Directive({ selector: 'ng-template[appCell]' })
export class TableCell {
  readonly appCell = input.required<string>();
  readonly template = inject<TemplateRef<{ $implicit: unknown }>>(TemplateRef);
}

/**
 * The table for every list in the application. It only displays: searching, sorting
 * and paging are done by the backend, because the browser has just one page of rows.
 */
@Component({
  selector: 'app-data-table',
  imports: [NgTemplateOutlet, EmptyState],
  templateUrl: './data-table.html',
  styleUrl: './data-table.scss',
})
export class DataTable<T extends { id: string }> {
  /** Says what the table contains, for screen readers. */
  readonly caption = input.required<string>();
  readonly columns = input.required<TableColumn<T>[]>();
  readonly rows = input.required<T[]>();

  readonly loading = input(false);
  readonly error = input('');
  readonly emptyHeading = input('Nothing here yet');
  readonly emptyText = input('');
  readonly sort = input<SortState | null>(null);

  readonly sortChange = output<SortState>();
  readonly retry = output<void>();

  protected readonly placeholderRows = [1, 2, 3, 4, 5];

  /** The custom templates, found by their column key. */
  private readonly cells = contentChildren(TableCell);
  protected readonly templates = computed(
    () => new Map(this.cells().map((cell) => [cell.appCell(), cell.template])),
  );

  /** Clicking the sorted column again reverses the order. */
  protected toggleSort(key: string): void {
    const current = this.sort();
    const reverse = current?.key === key && current.direction === 'asc';
    this.sortChange.emit({ key, direction: reverse ? 'desc' : 'asc' });
  }

  /** Value for aria-sort, which tells screen readers the current order. */
  protected ariaSort(column: TableColumn<T>): 'ascending' | 'descending' | 'none' | null {
    if (!column.sortable) {
      return null;
    }
    const current = this.sort();
    if (current?.key !== column.key) {
      return 'none';
    }
    return current.direction === 'asc' ? 'ascending' : 'descending';
  }
}
