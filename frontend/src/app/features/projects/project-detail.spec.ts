import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { User } from '../../core/models/auth.models';
import { Person, ProjectDetail } from '../../core/models/projects.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { ProjectDetailPage } from './project-detail';

const URL = '/api/v1/projects/p1';

const person = (id: string, fullName: string): Person => ({
  id,
  fullName,
  role: 'team_member',
  jobTitle: '',
});
const rahul: Person = { id: 'rahul', fullName: 'Rahul', role: 'project_manager', jobTitle: '' };
const priya = person('priya', 'Priya');
const arjun = person('arjun', 'Arjun');

const detail = (overrides: Partial<ProjectDetail> = {}): ProjectDetail => ({
  id: 'p1',
  name: 'Portal',
  description: 'A portal.',
  status: 'active',
  priority: 'high',
  startDate: '2026-12-01',
  endDate: null,
  manager: rahul,
  memberCount: 1,
  taskCount: 0,
  doneCount: 0,
  createdAt: '2026-12-19T10:00:00Z',
  members: [priya],
  access: { edit: true, delete: true, manageMembers: true },
  ...overrides,
});

describe('ProjectDetailPage', () => {
  let fixture: ComponentFixture<ProjectDetailPage>;
  let element: HTMLElement;
  let http: HttpTestingController;
  let navigate: ReturnType<typeof vi.spyOn>;

  const buttons = () =>
    [...element.querySelectorAll<HTMLButtonElement>('button')].map((b) => b.textContent?.trim());
  const press = (text: string) => {
    [...element.querySelectorAll<HTMLButtonElement>('button')]
      .find((b) => b.textContent?.trim() === text)!
      .click();
    fixture.detectChanges();
  };

  /** Opens the page, and answers the requests it sends. */
  const open = (project: ProjectDetail) => {
    fixture = TestBed.createComponent(ProjectDetailPage);
    element = fixture.nativeElement as HTMLElement;
    fixture.componentRef.setInput('id', 'p1');
    fixture.detectChanges();

    http.expectOne(URL).flush(project);
    if (project.access.manageMembers) {
      http.expectOne('/api/v1/people').flush([rahul, priya, arjun]);
    }
    fixture.detectChanges();

    // The tasks of the project are a list of their own, with a request of their own.
    http
      .expectOne((r) => r.url === '/api/v1/tasks')
      .flush({ items: [], total: 0, page: 1, pageSize: 10 });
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
      { id: 'me', role: 'org_admin', permissions: ['task.create'] } as User,
      false,
    );
    navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
  });

  afterEach(() => http.verify());

  it('shows the details and the members', () => {
    open(detail());
    const text = element.textContent!;
    expect(text).toContain('Portal');
    expect(text).toContain('Rahul');
    expect(text).toContain('Priya');
    expect(text).toContain('No tasks yet');
  });

  it('offers no actions to somebody who may not change the project', () => {
    open(detail({ access: { edit: false, delete: false, manageMembers: false } }));

    // "New task" depends on a different permission, so it is not part of this check.
    const projectActions = buttons().filter((text) =>
      ['Edit', 'Delete', 'Add member', 'Remove'].includes(text ?? ''),
    );
    expect(projectActions).toEqual([]);
    expect(element.querySelector('#member-picker')).toBeNull();
    http.expectNone('/api/v1/people'); // nothing to choose from
  });

  it('offers the actions that the server allows, and no others', () => {
    open(detail({ access: { edit: true, delete: false, manageMembers: true } }));
    expect(buttons()).toContain('Edit');
    expect(buttons()).not.toContain('Delete');
  });

  it('offers only people who are not yet part of the project', () => {
    open(detail());
    const options = [...element.querySelectorAll('#member-picker option')].map((o) =>
      o.textContent?.trim(),
    );
    // Rahul is the manager and Priya is a member. Only Arjun can still join.
    expect(options.join('|')).toContain('Arjun');
    expect(options.join('|')).not.toContain('Rahul');
    expect(options.join('|')).not.toContain('Priya');
  });

  it('adds a member, and shows the project as it is afterwards', () => {
    open(detail());
    expect(element.querySelector<HTMLButtonElement>('button[type=submit]')!.disabled).toBe(true);

    const picker = element.querySelector<HTMLSelectElement>('#member-picker')!;
    picker.value = 'arjun';
    picker.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    element.querySelector<HTMLButtonElement>('button[type=submit]')!.click();

    const add = http.expectOne(`${URL}/members`);
    expect(add.request.body).toEqual({ userId: 'arjun' });
    add.flush(null, { status: 204, statusText: 'No Content' });

    http.expectOne(URL).flush(detail({ members: [priya, arjun], memberCount: 2 }));
    http.expectOne('/api/v1/people').flush([rahul, priya, arjun]);
    fixture.detectChanges();
    expect(element.querySelectorAll('.people__item')).toHaveLength(2);
  });

  it('removes a member', () => {
    open(detail());
    element.querySelector<HTMLButtonElement>('button[aria-label="Remove Priya"]')!.click();

    const remove = http.expectOne(`${URL}/members/priya`);
    expect(remove.request.method).toBe('DELETE');
    remove.flush(null, { status: 204, statusText: 'No Content' });
    http.expectOne(URL).flush(detail({ members: [], memberCount: 0 }));
    http.expectOne('/api/v1/people').flush([rahul, priya, arjun]);
    fixture.detectChanges();
    expect(element.querySelectorAll('.people__item')).toHaveLength(0);
  });

  it('asks before deleting, then returns to the list', () => {
    open(detail());
    press('Delete');
    http.expectNone((r) => r.method === 'DELETE');
    expect(element.querySelector('dialog[open]')!.textContent).toContain('cannot be undone');

    element.querySelector<HTMLButtonElement>('dialog[open] .button--danger')!.click();
    const request = http.expectOne((r) => r.method === 'DELETE');
    expect(request.request.url).toBe(URL);
    request.flush(null, { status: 204, statusText: 'No Content' });

    expect(navigate).toHaveBeenCalledWith('/workspace/projects');
  });

  it('shows the message when the project cannot be seen', () => {
    fixture = TestBed.createComponent(ProjectDetailPage);
    element = fixture.nativeElement as HTMLElement;
    fixture.componentRef.setInput('id', 'p1');
    fixture.detectChanges();

    http
      .expectOne(URL)
      .flush(
        { error: { code: 'not_found', message: 'This project does not exist.', requestId: '1' } },
        { status: 404, statusText: 'Not Found' },
      );
    fixture.detectChanges();

    expect(element.querySelector('[role=alert]')?.textContent).toContain('does not exist');
    expect(element.textContent).not.toContain('Members');
  });
});
