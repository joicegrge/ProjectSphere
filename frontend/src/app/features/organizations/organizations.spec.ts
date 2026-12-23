import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Page, Tenant } from '../../core/models/api.models';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { Organizations } from './organizations';

const TENANTS_URL = '/api/v1/platform/tenants';

const acme = {
  id: 'acme-id',
  name: 'Acme',
  code: 'acme',
  contactName: 'Anita',
  contactEmail: 'anita@acme.test',
  contactPhone: '',
  status: 'active',
  createdAt: '2026-12-19T10:00:00Z',
} as Tenant;

const page = (...items: Tenant[]): Page<Tenant> => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 10,
});

describe('Organizations', () => {
  let fixture: ComponentFixture<Organizations>;
  let element: HTMLElement;
  let http: HttpTestingController;

  /** The request for the list, with the parameters that the page sent. */
  const listRequest = () => http.expectOne((r) => r.url === TENANTS_URL && r.method === 'GET');

  beforeEach(() => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Organizations);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => {
    vi.useRealTimers();
    http.verify();
  });

  it('asks for the newest organizations first, and shows them', () => {
    const request = listRequest();
    expect(request.request.params.get('sort')).toBe('createdAt');
    expect(request.request.params.get('direction')).toBe('desc');
    expect(request.request.params.get('page')).toBe('1');
    request.flush(page(acme));
    fixture.detectChanges();

    expect(element.querySelector('tbody')!.textContent).toContain('Acme');
    expect(element.textContent).toContain('Showing 1–1 of 1');
  });

  it('shows an empty state and an error state', () => {
    listRequest().flush(page());
    fixture.detectChanges();
    expect(element.textContent).toContain('No organizations found');

    // A failed reload offers to try again.
    element.querySelector<HTMLSelectElement>('#org-status')!.dispatchEvent(new Event('change'));
    listRequest().error(new ProgressEvent('error'));
    fixture.detectChanges();
    expect(element.textContent).toContain('This list could not be loaded');
    expect(element.textContent).toContain('cannot be reached');
  });

  it('waits until typing has stopped before searching', () => {
    vi.useFakeTimers();
    listRequest().flush(page(acme));

    const input = element.querySelector<HTMLInputElement>('#org-search')!;
    for (const text of ['g', 'gl', 'glob']) {
      input.value = text;
      input.dispatchEvent(new Event('input'));
      vi.advanceTimersByTime(100);
    }
    http.expectNone((r) => r.url === TENANTS_URL); // still typing: nothing was sent

    vi.advanceTimersByTime(300);
    const request = listRequest(); // exactly one request, for the final text
    expect(request.request.params.get('search')).toBe('glob');
    expect(request.request.params.get('page')).toBe('1');
    request.flush(page());
  });

  it('asks before deactivating, and then changes only that organization', () => {
    listRequest().flush(page(acme));
    fixture.detectChanges();

    const rowButton = [...element.querySelectorAll<HTMLButtonElement>('tbody button')].find((b) =>
      b.textContent?.includes('Deactivate'),
    )!;
    rowButton.click();
    fixture.detectChanges();
    http.expectNone(`${TENANTS_URL}/acme-id/status`); // only the question so far
    expect(element.querySelector('dialog[open]')!.textContent).toContain('will be signed out');

    element.querySelector<HTMLButtonElement>('dialog[open] .button--danger')!.click();
    const change = http.expectOne(`${TENANTS_URL}/acme-id/status`);
    expect(change.request.method).toBe('PATCH');
    expect(change.request.body).toEqual({ status: 'inactive' });
    change.flush({ ...acme, status: 'inactive' });

    listRequest().flush(page({ ...acme, status: 'inactive' })); // the list is loaded again
    fixture.detectChanges();
    expect(element.querySelector('tbody')!.textContent).toContain('Inactive');
    expect(element.querySelector('tbody')!.textContent).toContain('Activate');
  });

  it('offers a support request only for active organizations', () => {
    listRequest().flush(page(acme, { ...acme, id: 'off', name: 'Off', status: 'inactive' }));
    fixture.detectChanges();

    const rows = element.querySelectorAll('tbody tr');
    expect(rows[0].textContent).toContain('Request access');
    expect(rows[1].textContent).not.toContain('Request access');
  });

  it('resets an administrator password', () => {
    listRequest().flush(page(acme));
    fixture.detectChanges();
    element
      .querySelector<HTMLButtonElement>('[aria-label="Reset the administrator password of Acme"]')!
      .click();
    fixture.detectChanges();
    http
      .expectOne(`${TENANTS_URL}/acme-id/admins`)
      .flush([{ id: 'admin-1', fullName: 'Anita', email: 'anita@acme.test' }]);
    fixture.detectChanges();

    const password = element.querySelector<HTMLInputElement>('#reset-admin-password')!;
    password.value = 'Temporary-pass-9';
    password.dispatchEvent(new Event('input'));
    password.form!.dispatchEvent(new Event('submit'));

    const request = http.expectOne(`${TENANTS_URL}/acme-id/admins/admin-1/password`);
    expect(request.request.body).toEqual({ password: 'Temporary-pass-9' });
    request.flush(null, { status: 204, statusText: 'No Content' });
  });
});
