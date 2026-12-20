import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Page } from '../../core/models/api.models';
import { Role, User } from '../../core/models/auth.models';
import { Person, ProjectDetail } from '../../core/models/projects.models';
import { Task } from '../../core/models/tasks.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { TaskList } from './task-list';

const TASKS_URL = '/api/v1/tasks';

const priya: Person = { id: 'priya', fullName: 'Priya', role: 'team_member', jobTitle: '' };
const rahul: Person = { id: 'rahul', fullName: 'Rahul', role: 'project_manager', jobTitle: '' };

const task = (overrides: Partial<Task> = {}): Task => ({
  id: 't1',
  title: 'Design the login screen',
  description: '',
  status: 'todo',
  priority: 'high',
  dueDate: null,
  overdue: false,
  project: { id: 'p1', name: 'Portal' },
  assignee: priya,
  createdBy: rahul,
  completedAt: null,
  createdAt: '2026-12-19T10:00:00Z',
  access: { edit: true, delete: true, changeStatus: true },
  ...overrides,
});
const page = (...items: Task[]): Page<Task> => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 10,
});

describe('TaskList', () => {
  let fixture: ComponentFixture<TaskList>;
  let element: HTMLElement;
  let http: HttpTestingController;
  let changed: number;

  const listRequest = () => http.expectOne((r) => r.url === TASKS_URL && r.method === 'GET');
  const press = (text: string) => {
    [...element.querySelectorAll<HTMLButtonElement>('button')]
      .find((b) => b.textContent?.trim() === text)!
      .click();
    fixture.detectChanges();
  };
  const settle = async () => {
    fixture.detectChanges();
    await fixture.whenStable();
    fixture.detectChanges();
  };

  /** Creates the list the way a page does, with its inputs, for a user with permissions. */
  const open = (
    inputs: { mine?: boolean; projectId?: string },
    role: Role,
    permissions: string[],
  ) => {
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
      { id: 'me', role, permissions } as unknown as User,
      false,
    );

    fixture = TestBed.createComponent(TaskList);
    element = fixture.nativeElement as HTMLElement;
    changed = 0;
    fixture.componentInstance.changed.subscribe(() => changed++);
    for (const [name, value] of Object.entries(inputs)) {
      fixture.componentRef.setInput(name, value);
    }
    fixture.detectChanges();
  };

  afterEach(() => http.verify());

  it('loads "My tasks" with the right question, without "Assigned to" and New task', () => {
    open({ mine: true }, 'team_member', ['comment.create']);
    const request = listRequest();
    expect(request.request.params.get('mine')).toBe('true');
    expect(request.request.params.has('projectId')).toBe(false);
    request.flush(page(task()));
    fixture.detectChanges();

    expect(element.textContent).toContain('Design the login screen');
    expect(element.textContent).not.toContain('New task');
    const headings = [...element.querySelectorAll('th')].map((th) => th.textContent?.trim());
    expect(headings).toContain('Project'); // useful in a list across projects
    expect(headings).not.toContain('Assigned to'); // every task here is yours
    http.expectNone('/api/v1/projects'); // the project filter is not offered
  });

  it('asks for one request only, with the project, when it belongs to a project page', () => {
    open({ projectId: 'p1' }, 'project_manager', ['task.create']);
    const request = listRequest(); // exactly one request, and not one before the inputs are known
    expect(request.request.params.get('projectId')).toBe('p1');
    expect(request.request.params.has('mine')).toBe(false); // a switched-off filter is not sent
    request.flush(page());
    fixture.detectChanges();

    // The project is fixed, so "try another filter" would be wrong advice here.
    expect(element.textContent).toContain('Tasks will appear here when they are created.');
    expect(element.textContent).not.toContain('Try a different search');
  });

  it('offers a status choice only for tasks whose status the user may change', () => {
    open({}, 'team_member', []);
    http.expectOne('/api/v1/projects?page=1&pageSize=100&sort=name&direction=asc').flush({
      items: [],
      total: 0,
      page: 1,
      pageSize: 100,
    });
    listRequest().flush(
      page(
        task({ id: 'a', title: 'Mine' }),
        task({
          id: 'b',
          title: 'Not mine',
          access: { edit: false, delete: false, changeStatus: false },
        }),
      ),
    );
    fixture.detectChanges();

    const rows = element.querySelectorAll('tbody tr');
    expect(rows[0].querySelector('select')).not.toBeNull();
    expect(rows[1].querySelector('select')).toBeNull();
    expect(rows[1].textContent).not.toContain('Edit');
  });

  it('changes the status from the list, then loads the list again', () => {
    open({ mine: true }, 'team_member', []);
    listRequest().flush(page(task()));
    fixture.detectChanges();

    const select = element.querySelector<HTMLSelectElement>('tbody select')!;
    select.value = 'done';
    select.dispatchEvent(new Event('change'));

    const request = http.expectOne(`${TASKS_URL}/t1/status`);
    expect(request.request.method).toBe('PATCH');
    expect(request.request.body).toEqual({ status: 'done' });
    request.flush(task({ status: 'done' }));

    listRequest().flush(page(task({ status: 'done' })));
    expect(changed).toBe(1); // the page around the list can refresh its progress
  });

  it('shows what the server has when a status change is refused', () => {
    open({ mine: true }, 'team_member', []);
    listRequest().flush(page(task()));
    fixture.detectChanges();

    const select = element.querySelector<HTMLSelectElement>('tbody select')!;
    select.value = 'done';
    select.dispatchEvent(new Event('change'));
    http.expectOne(`${TASKS_URL}/t1/status`).flush(
      {
        error: {
          code: 'forbidden',
          message: 'You do not have permission to do this.',
          requestId: '1',
        },
      },
      { status: 403, statusText: 'Forbidden' },
    );

    listRequest().flush(page(task())); // the list is loaded again, so the select shows the truth
    expect(changed).toBe(0);
  });

  it('marks late tasks', () => {
    open({ mine: true }, 'team_member', []);
    listRequest().flush(page(task({ dueDate: '2026-12-01', overdue: true })));
    fixture.detectChanges();

    expect(element.querySelector('.overdue')?.textContent).toContain('Overdue');
  });

  it('creates a task in a project page without asking for the project', async () => {
    open({ projectId: 'p1' }, 'project_manager', ['task.create']);
    listRequest().flush(page());
    fixture.detectChanges();

    press('New task');
    await settle();
    expect(element.querySelector('#task-project')).toBeNull();

    // The people who can take the task are the manager and the members of the project.
    http.expectOne('/api/v1/projects/p1').flush({
      id: 'p1',
      manager: rahul,
      members: [priya],
    } as unknown as ProjectDetail);
    fixture.detectChanges();
    const options = [...element.querySelectorAll('#task-assignee option')].map((o) =>
      o.textContent?.trim(),
    );
    expect(options).toEqual(['Nobody', 'Rahul', 'Priya']);

    const title = element.querySelector<HTMLInputElement>('#task-title')!;
    title.value = ' Write the API docs ';
    title.dispatchEvent(new Event('input'));
    const assignee = element.querySelector<HTMLSelectElement>('#task-assignee')!;
    assignee.value = 'priya';
    assignee.dispatchEvent(new Event('change'));
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();

    const create = http.expectOne((r) => r.url === TASKS_URL && r.method === 'POST');
    expect(create.request.body).toMatchObject({
      projectId: 'p1',
      title: 'Write the API docs',
      status: 'todo',
      priority: 'medium',
      dueDate: '',
      assigneeId: 'priya',
    });
    create.flush(task({ id: 'new' }), { status: 201, statusText: 'Created' });
    listRequest().flush(page(task({ id: 'new' })));
    expect(changed).toBe(1);
  });

  it('shows the message of the server next to the field, for example for a wrong assignee', async () => {
    open({ projectId: 'p1' }, 'project_manager', ['task.create']);
    listRequest().flush(page());
    fixture.detectChanges();
    press('New task');
    await settle();
    http
      .expectOne('/api/v1/projects/p1')
      .flush({ id: 'p1', manager: rahul, members: [] } as unknown as ProjectDetail);

    const title = element.querySelector<HTMLInputElement>('#task-title')!;
    title.value = 'A task';
    title.dispatchEvent(new Event('input'));
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();
    http
      .expectOne((r) => r.url === TASKS_URL && r.method === 'POST')
      .flush(
        {
          error: {
            code: 'validation_failed',
            message: 'Please check the highlighted fields.',
            requestId: '1',
            fields: { assigneeId: 'Choose the manager or a member of this project.' },
          },
        },
        { status: 422, statusText: 'Unprocessable Entity' },
      );
    fixture.detectChanges();

    expect(element.querySelector('#task-assignee-error')?.textContent).toContain(
      'manager or a member',
    );
    expect(element.querySelector('dialog[open]')).not.toBeNull();
  });

  it('asks before deleting', () => {
    open({ projectId: 'p1' }, 'project_manager', []);
    listRequest().flush(page());
    // (a second list with a task would need a new page, so use reload)
    fixture.componentInstance['list'].reload();
    listRequest().flush(page(task()));
    fixture.detectChanges();

    press('Delete');
    http.expectNone((r) => r.method === 'DELETE');
    expect(element.querySelector('dialog[open]')!.textContent).toContain('cannot be undone');

    element.querySelector<HTMLButtonElement>('dialog[open] .button--danger')!.click();
    const request = http.expectOne((r) => r.method === 'DELETE');
    expect(request.request.url).toBe(`${TASKS_URL}/t1`);
    request.flush(null, { status: 204, statusText: 'No Content' });
    listRequest().flush(page());
    expect(changed).toBe(1);
  });
});
