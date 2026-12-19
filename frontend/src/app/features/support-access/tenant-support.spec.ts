import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Page, SupportGrant } from '../../core/models/api.models';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { TenantSupport } from './tenant-support';

const LIST_URL = '/api/v1/support-access';

const grant = (status: SupportGrant['status']): SupportGrant => ({
  id: 'grant-1',
  organization: { id: 'org', name: 'Acme', code: 'acme' },
  requestedBy: 'Platform Admin',
  reason: 'Tasks do not load.',
  status,
  createdAt: '2026-12-19T10:00:00Z',
  expiresAt: status === 'approved' ? '2026-12-20T10:00:00Z' : null,
});

const page = (...items: SupportGrant[]): Page<SupportGrant> => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 10,
});

describe('TenantSupport', () => {
  let fixture: ComponentFixture<TenantSupport>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const buttons = (selector: string) =>
    [...element.querySelectorAll<HTMLButtonElement>(selector)].map((b) => b.textContent?.trim());
  const press = (selector: string, text: string) => {
    [...element.querySelectorAll<HTMLButtonElement>(selector)]
      .find((b) => b.textContent?.trim() === text)!
      .click();
    fixture.detectChanges();
  };

  beforeEach(() => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(TenantSupport);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  /** Answers the list request that the page sends when it opens, and after changes. */
  const showList = (...items: SupportGrant[]) => {
    http.expectOne((r) => r.url === LIST_URL).flush(page(...items));
    fixture.detectChanges();
  };

  it('offers the right buttons for each status', () => {
    showList(grant('pending'));
    expect(buttons('tbody button')).toEqual(['Approve', 'Reject']);
  });

  it('shows only "End access" for an approved request, and nothing for a closed one', () => {
    http.expectOne((r) => r.url === LIST_URL).flush(page(grant('approved'), grant('rejected')));
    fixture.detectChanges();
    expect(buttons('tbody button')).toEqual(['End access']);
  });

  it('approves for the chosen number of hours, then reloads the list', () => {
    showList(grant('pending'));
    press('tbody button', 'Approve');

    const hours = element.querySelector<HTMLSelectElement>('#support-hours')!;
    expect(hours.value).toBe('4'); // the shortest useful default, not the longest
    hours.value = '24';
    hours.dispatchEvent(new Event('change'));
    press('dialog button', 'Approve');

    const request = http.expectOne(`${LIST_URL}/grant-1/approve`);
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({ hours: 24 }); // a number, not the text "24"
    request.flush(null, { status: 204, statusText: 'No Content' });

    showList(grant('approved'));
    expect(buttons('tbody button')).toEqual(['End access']);
  });

  it('rejects only after the question has been answered', () => {
    showList(grant('pending'));
    press('tbody button', 'Reject');
    http.expectNone(`${LIST_URL}/grant-1/reject`);

    press('dialog .button--danger', 'Reject');
    const request = http.expectOne(`${LIST_URL}/grant-1/reject`);
    request.flush(null, { status: 204, statusText: 'No Content' });
    showList(grant('rejected'));
  });

  it('refreshes the list when somebody else changed the request first', () => {
    showList(grant('pending'));
    press('tbody button', 'Approve');
    press('dialog button', 'Approve');

    http.expectOne(`${LIST_URL}/grant-1/approve`).flush(
      {
        error: { code: 'conflict', message: 'This request was already changed.', requestId: '1' },
      },
      { status: 409, statusText: 'Conflict' },
    );
    showList(grant('revoked')); // the page shows what is true now
    expect(buttons('tbody button')).toEqual([]);
  });
});
