import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { AuditEntry } from '../../core/models/notifications.models';
import { AuditLog } from './audit-log';

const URL = '/api/v1/audit-logs';
const entry = (overrides: Partial<AuditEntry> = {}): AuditEntry => ({
  id: 'a1',
  action: 'task.created',
  actor: 'Rahul',
  entityType: 'task',
  entityId: 't1',
  details: { project: 'Portal' },
  ipAddress: '10.0.0.1',
  createdAt: '2026-12-19T10:00:00Z',
  ...overrides,
});

describe('AuditLog', () => {
  it('shows what happened in words, who did it, and filters by kind', () => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    const http = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(AuditLog);
    const element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();

    http
      .expectOne((r) => r.url === URL)
      .flush({
        items: [
          entry(),
          entry({ id: 'a2', action: 'something.new', actor: 'Not signed in', details: null }),
        ],
        total: 2,
        page: 1,
        pageSize: 15,
      });
    fixture.detectChanges();

    const text = element.textContent!;
    expect(text).toContain('Task created');
    expect(text).toContain('Portal'); // the detail under the sentence
    expect(text).toContain('Rahul');
    expect(text).toContain('Something new'); // an unknown code is still readable

    const select = element.querySelector<HTMLSelectElement>('#audit-category')!;
    select.value = 'tasks';
    select.dispatchEvent(new Event('change'));
    const request = http.expectOne((r) => r.url === URL);
    expect(request.request.params.get('category')).toBe('tasks');
    request.flush({ items: [], total: 0, page: 1, pageSize: 15 });
    http.verify();
  });
});
