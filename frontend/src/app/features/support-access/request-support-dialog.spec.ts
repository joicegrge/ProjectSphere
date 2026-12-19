import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Tenant } from '../../core/models/api.models';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { RequestSupportDialog } from './request-support-dialog';

describe('RequestSupportDialog', () => {
  let fixture: ComponentFixture<RequestSupportDialog>;
  let page: HTMLElement;
  let http: HttpTestingController;
  let requested: number;

  beforeEach(async () => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(RequestSupportDialog);
    page = fixture.nativeElement as HTMLElement;

    requested = 0;
    fixture.componentInstance.requested.subscribe(() => requested++);
    fixture.componentRef.setInput('organization', { id: 'org-1', name: 'Acme' } as Tenant);
    fixture.detectChanges();
    await fixture.whenStable();
  });

  afterEach(() => http.verify());

  const submit = () => {
    page.querySelector<HTMLElement>('button[type=submit]')!.click();
    fixture.detectChanges();
  };
  const typeReason = (text: string) => {
    const area = page.querySelector<HTMLTextAreaElement>('textarea')!;
    area.value = text;
    area.dispatchEvent(new Event('input'));
  };

  it('asks for a reason and sends nothing without one', () => {
    submit();
    expect(page.textContent).toContain('Please explain why you need access.');
    typeReason('   ');
    submit();
    http.expectNone('/api/v1/platform/support-access');
  });

  it('sends the request when the form is submitted', () => {
    typeReason('  Customer cannot see tasks.  ');
    submit();

    const request = http.expectOne('/api/v1/platform/support-access');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({
      organizationId: 'org-1',
      reason: 'Customer cannot see tasks.',
    });
    request.flush(null, { status: 204, statusText: 'No Content' });
    expect(requested).toBe(1);
  });

  it('shows the message of the server, for example when a request already exists', () => {
    typeReason('Again');
    submit();
    http.expectOne('/api/v1/platform/support-access').flush(
      {
        error: { code: 'conflict', message: 'You already have an open request.', requestId: '1' },
      },
      { status: 409, statusText: 'Conflict' },
    );
    fixture.detectChanges();

    expect(page.querySelector('[role=alert]')?.textContent).toContain(
      'already have an open request',
    );
    expect(requested).toBe(0);
    expect(page.querySelector<HTMLButtonElement>('button[type=submit]')!.disabled).toBe(false);
  });
});
