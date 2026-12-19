import { Component, computed, input, output } from '@angular/core';

/** "Showing 11–20 of 42" with buttons for the previous and next page. */
@Component({
  selector: 'app-pagination',
  template: `
    @if (total() > 0) {
      <nav class="pagination" aria-label="Pages">
        <p class="pagination__text" role="status">
          Showing {{ first() }}–{{ last() }} of {{ total() }}
        </p>
        <div class="pagination__buttons">
          <button
            class="button button--secondary"
            type="button"
            [disabled]="page() <= 1"
            (click)="pageChange.emit(page() - 1)"
          >
            Previous
          </button>
          <button
            class="button button--secondary"
            type="button"
            [disabled]="page() >= pageCount()"
            (click)="pageChange.emit(page() + 1)"
          >
            Next
          </button>
        </div>
      </nav>
    }
  `,
  styles: `
    .pagination {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-3);
      padding: var(--space-3) var(--space-4);
      border-top: 1px solid var(--color-border);
    }

    .pagination__text {
      margin: 0;
      color: var(--color-muted);
      font-size: 0.8125rem;
    }

    .pagination__buttons {
      display: flex;
      gap: var(--space-2);
    }
  `,
})
export class Pagination {
  /** The first page is 1. */
  readonly page = input.required<number>();
  readonly pageSize = input.required<number>();
  readonly total = input.required<number>();
  readonly pageChange = output<number>();

  protected readonly pageCount = computed(() => Math.ceil(this.total() / this.pageSize()));
  protected readonly first = computed(() => (this.page() - 1) * this.pageSize() + 1);
  protected readonly last = computed(() => Math.min(this.page() * this.pageSize(), this.total()));
}
