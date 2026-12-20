import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { User } from '../../core/models/auth.models';
import { Person } from '../../core/models/projects.models';
import { Task } from '../../core/models/tasks.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { TaskDetailPage } from './task-detail';

const URL = '/api/v1/tasks/t1';

const rahul: Person = { id: 'rahul', fullName: 'Rahul', role: 'project_manager', jobTitle: '' };
const task = (overrides: Partial<Task> = {}): Task => ({
  id: 't1',
  title: 'Design the login screen',
  description: 'Follow the brand guide.',
  status: 'in_progress',
  priority: 'high',
  dueDate: '2026-12-01',
  overdue: true,
  project: { id: 'p1', name: 'Portal' },
  assignee: { id: 'priya', fullName: 'Priya', role: 'team_member', jobTitle: '' },
  createdBy: rahul,
  completedAt: null,
  createdAt: '2026-12-19T10:00:00Z',
  access: { edit: true, delete: true, changeStatus: true },
  ...overrides,
});

describe('TaskDetailPage', () => {
  let fixture: ComponentFixture<TaskDetailPage>;
  let element: HTMLElement;
  let http: HttpTestingController;
  let navigate: ReturnType<typeof vi.spyOn>;

  const buttons = () =>
    [...element.querySelectorAll<HTMLButtonElement>('button')].map((b) => b.textContent?.trim());

  const open = (loaded: Task) => {
    fixture = TestBed.createComponent(TaskDetailPage);
    element = fixture.nativeElement as HTMLElement;
    fixture.componentRef.setInput('id', 't1');
    fixture.detectChanges();
    http.expectOne(URL).flush(loaded);
    fixture.detectChanges();
    // The comments and the files load themselves. These tests are about the task.
    http
      .expectOne((r) => r.url === `${URL}/comments`)
      .flush({ items: [], total: 0, page: 1, pageSize: 20 });
    http.expectOne(`${URL}/attachments`).flush({ items: [], maxUploadMb: 10 });
    fixture.detectChanges();
  };

  beforeEach(() => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    TestBed.inject(SessionService).start(
      'token',
      { id: 'me', role: 'org_admin', permissions: [] } as unknown as User,
      false,
    );
    navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
  });

  afterEach(() => http.verify());

  it('shows the details, and that the task is late', () => {
    open(task());
    const text = element.textContent!;
    expect(text).toContain('Design the login screen');
    expect(text).toContain('Portal');
    expect(text).toContain('Priya');
    expect(text).toContain('Follow the brand guide.');
    expect(element.querySelector('.badges .overdue')?.textContent).toContain('Overdue');
  });

  it('offers only what the server allows', () => {
    open(task({ access: { edit: false, delete: false, changeStatus: true } }));
    expect(buttons()).toEqual([]); // no Edit, Delete or comment actions
    expect(element.querySelector('#task-status-select')).not.toBeNull();
  });

  it('shows only the status, without a choice, when it may not be changed', () => {
    open(task({ access: { edit: false, delete: false, changeStatus: false } }));
    expect(element.querySelector('#task-status-select')).toBeNull();
  });

  it('changes the status', () => {
    open(task());
    const select = element.querySelector<HTMLSelectElement>('#task-status-select')!;
    select.value = 'done';
    select.dispatchEvent(new Event('change'));

    const request = http.expectOne(`${URL}/status`);
    expect(request.request.body).toEqual({ status: 'done' });
    request.flush(task({ status: 'done', overdue: false, completedAt: '2026-12-20T10:00:00Z' }));
    fixture.detectChanges();

    expect(element.querySelector('.badges')!.textContent).not.toContain('Overdue');
    expect(element.textContent).toContain('Completed');
  });

  it('asks before deleting, then returns to the list', () => {
    open(task());
    [...element.querySelectorAll<HTMLButtonElement>('button')]
      .find((b) => b.textContent?.trim() === 'Delete')!
      .click();
    fixture.detectChanges();
    http.expectNone((r) => r.method === 'DELETE');

    element.querySelector<HTMLButtonElement>('dialog[open] .button--danger')!.click();
    const request = http.expectOne((r) => r.method === 'DELETE');
    request.flush(null, { status: 204, statusText: 'No Content' });
    expect(navigate).toHaveBeenCalledWith('/workspace/tasks');
  });

  it('shows the message when the task cannot be seen', () => {
    fixture = TestBed.createComponent(TaskDetailPage);
    element = fixture.nativeElement as HTMLElement;
    fixture.componentRef.setInput('id', 't1');
    fixture.detectChanges();
    http
      .expectOne(URL)
      .flush(
        { error: { code: 'not_found', message: 'This task does not exist.', requestId: '1' } },
        { status: 404, statusText: 'Not Found' },
      );
    fixture.detectChanges();

    expect(element.querySelector('[role=alert]')?.textContent).toContain('does not exist');
  });
});
