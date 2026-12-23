import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { AppNotification } from '../../core/models/notifications.models';
import { NotificationService } from '../../core/services/notification.service';
import { Notifications } from './notifications';

const URL = '/api/v1/notifications';
const alert = (overrides: Partial<AppNotification> = {}): AppNotification => ({
  id: 'n1',
  type: 'task.assigned',
  title: 'A task was assigned to you',
  message: 'Design the login screen',
  entityType: 'task',
  entityId: 't1',
  read: false,
  createdAt: '2026-12-19T10:00:00Z',
  ...overrides,
});
const answer = (items: AppNotification[], unread = items.filter((i) => !i.read).length) => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 15,
  unread,
});

describe('Notifications', () => {
  let fixture: ComponentFixture<Notifications>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const open = (items: AppNotification[]) => {
    fixture = TestBed.createComponent(Notifications);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    http.expectOne((r) => r.url === URL).flush(answer(items));
    fixture.detectChanges();
  };

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('says so when there is nothing', () => {
    open([]);
    expect(element.textContent).toContain('Nothing here');
  });

  it('shows unread alerts apart from read ones, and keeps the menu number up to date', () => {
    open([alert(), alert({ id: 'n2', read: true })]);
    expect(element.querySelectorAll('.alert-item--unread').length).toBe(1);
    expect(TestBed.inject(NotificationService).unread()).toBe(1);
  });

  it('opens the task of an unread alert and marks it as read first', () => {
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    open([alert()]);
    element.querySelector<HTMLButtonElement>('.alert-item')!.click();

    http.expectOne(`${URL}/n1/read`).flush(null, { status: 204, statusText: 'No Content' });
    http.expectOne(`${URL}/unread-count`).flush({ unread: 0 });
    expect(navigate).toHaveBeenCalledWith('/workspace/tasks/t1');
    expect(TestBed.inject(NotificationService).unread()).toBe(0);
  });

  it('opens an alert that was read already without asking the server', () => {
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    open([alert({ read: true, entityType: 'project', entityId: 'p1' })]);
    element.querySelector<HTMLButtonElement>('.alert-item')!.click();
    expect(navigate).toHaveBeenCalledWith('/workspace/projects/p1');
  });

  it('opens the support access list for a support request', () => {
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    open([alert({ read: true, entityType: 'support_access', entityId: 'g1' })]);
    element.querySelector<HTMLButtonElement>('.alert-item')!.click();
    expect(navigate).toHaveBeenCalledWith('/workspace/support-access');
  });

  it('marks everything as read and loads the list again', () => {
    open([alert()]);
    [...element.querySelectorAll<HTMLButtonElement>('button')]
      .find((b) => b.textContent?.trim() === 'Mark all as read')!
      .click();
    http.expectOne(`${URL}/read-all`).flush(null, { status: 204, statusText: 'No Content' });
    http.expectOne((r) => r.url === URL).flush(answer([alert({ read: true })]));
    fixture.detectChanges();
    expect(element.querySelectorAll('.alert-item--unread').length).toBe(0);
  });

  it('asks only for unread alerts when the box is ticked', () => {
    open([alert()]);
    const box = element.querySelector<HTMLInputElement>('input[type=checkbox]')!;
    box.checked = true;
    box.dispatchEvent(new Event('change'));
    const request = http.expectOne((r) => r.url === URL);
    expect(request.request.params.get('unread')).toBe('true');
    request.flush(answer([]));
  });
});
