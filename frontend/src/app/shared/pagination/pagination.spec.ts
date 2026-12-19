import { ComponentFixture, TestBed } from '@angular/core/testing';

import { Pagination } from './pagination';

describe('Pagination', () => {
  let fixture: ComponentFixture<Pagination>;

  /** Shows a page of a list with 12 entries, 5 on each page. */
  const show = (page: number, total = 12) => {
    fixture = TestBed.createComponent(Pagination);
    fixture.componentRef.setInput('page', page);
    fixture.componentRef.setInput('pageSize', 5);
    fixture.componentRef.setInput('total', total);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const [previous, next] = element.querySelectorAll('button');
    return { text: element.textContent, previous, next };
  };

  it('counts correctly on the first and the last page', () => {
    const first = show(1);
    expect(first.text).toContain('Showing 1–5 of 12');
    expect(first.previous.disabled).toBe(true);
    expect(first.next.disabled).toBe(false);

    const last = show(3);
    expect(last.text).toContain('Showing 11–12 of 12');
    expect(last.previous.disabled).toBe(false);
    expect(last.next.disabled).toBe(true);
  });

  it('asks for the next page', () => {
    const { next } = show(2);
    let requested = 0;
    fixture.componentInstance.pageChange.subscribe((page) => (requested = page));
    next.click();
    expect(requested).toBe(3);
  });

  it('shows nothing for an empty list', () => {
    expect(show(1, 0).text?.trim()).toBe('');
  });
});
