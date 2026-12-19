import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { DataTable, SortState, TableCell, TableColumn } from './data-table';

interface Row {
  id: string;
  name: string;
  status: string;
}

/** A small page that uses the table the way real pages do. */
@Component({
  imports: [DataTable, TableCell],
  template: `
    <app-data-table
      caption="People"
      emptyHeading="No people"
      [columns]="columns"
      [rows]="rows()"
      [loading]="loading()"
      [error]="error()"
      [sort]="sort()"
      (sortChange)="sort.set($event)"
      (retry)="retries = retries + 1"
    >
      <ng-template appCell="status" let-row
        ><b>{{ row.status }}</b></ng-template
      >
    </app-data-table>
  `,
})
class TestPage {
  readonly rows = signal<Row[]>([]);
  readonly loading = signal(false);
  readonly error = signal('');
  readonly sort = signal<SortState | null>(null);
  retries = 0;
  readonly columns: TableColumn<Row>[] = [
    { key: 'name', label: 'Name', sortable: true, text: (row) => row.name },
    { key: 'status', label: 'Status' },
  ];
}

describe('DataTable', () => {
  let fixture: ComponentFixture<TestPage>;
  let page: HTMLElement;

  beforeEach(() => {
    fixture = TestBed.createComponent(TestPage);
    page = fixture.nativeElement as HTMLElement;
  });

  it('shows text cells and custom cells', () => {
    fixture.componentInstance.rows.set([{ id: '1', name: 'Priya', status: 'active' }]);
    fixture.detectChanges();
    expect(page.querySelector('tbody')!.textContent).toContain('Priya');
    expect(page.querySelector('tbody b')!.textContent).toBe('active');
  });

  it('shows placeholders while loading, and an empty state only afterwards', () => {
    fixture.componentInstance.loading.set(true);
    fixture.detectChanges();
    expect(page.querySelectorAll('.skeleton').length).toBeGreaterThan(0);
    expect(page.textContent).not.toContain('No people');

    fixture.componentInstance.loading.set(false);
    fixture.detectChanges();
    expect(page.textContent).toContain('No people');
  });

  it('shows an error with a way to try again', () => {
    fixture.componentInstance.error.set('The server cannot be reached.');
    fixture.detectChanges();
    expect(page.textContent).toContain('The server cannot be reached.');
    page.querySelector('button')!.click();
    expect(fixture.componentInstance.retries).toBe(1);
  });

  it('sorts upwards first and reverses on the second click', () => {
    fixture.componentInstance.rows.set([{ id: '1', name: 'Priya', status: 'active' }]);
    fixture.detectChanges();
    const header = page.querySelector('th')!;
    expect(header.getAttribute('aria-sort')).toBe('none');

    page.querySelector<HTMLElement>('.table__sort')!.click();
    fixture.detectChanges();
    expect(header.getAttribute('aria-sort')).toBe('ascending');

    page.querySelector<HTMLElement>('.table__sort')!.click();
    fixture.detectChanges();
    expect(fixture.componentInstance.sort()).toEqual({ key: 'name', direction: 'desc' });
  });
});
