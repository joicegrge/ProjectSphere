import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Page } from '../../core/models/api.models';
import { Role, User } from '../../core/models/auth.models';
import { Person, Project, ProjectDetail } from '../../core/models/projects.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { Projects } from './projects';

const PROJECTS_URL = '/api/v1/projects';

const rahul: Person = { id: 'rahul', fullName: 'Rahul', role: 'project_manager', jobTitle: '' };
const portal: Project = {
  id: 'p1',
  name: 'Portal',
  description: '',
  status: 'active',
  priority: 'high',
  startDate: '2026-12-01',
  endDate: '2027-03-31',
  manager: rahul,
  memberCount: 1,
  taskCount: 4,
  doneCount: 1,
  createdAt: '2026-12-19T10:00:00Z',
};
/** What the server returns after creating a project. */
const created: ProjectDetail = {
  ...portal,
  id: 'new',
  members: [],
  access: { edit: true, delete: false, manageMembers: true },
};
const page = (...items: Project[]): Page<Project> => ({
  items,
  total: items.length,
  page: 1,
  pageSize: 10,
});

describe('Projects', () => {
  let fixture: ComponentFixture<Projects>;
  let element: HTMLElement;
  let http: HttpTestingController;
  let navigate: ReturnType<typeof vi.spyOn>;

  const listRequest = () => http.expectOne((r) => r.url === PROJECTS_URL && r.method === 'GET');
  const type = (id: string, value: string) => {
    const field = element.querySelector<HTMLInputElement | HTMLSelectElement>(`#${id}`)!;
    field.value = value;
    field.dispatchEvent(new Event('input'));
    field.dispatchEvent(new Event('change'));
    fixture.detectChanges();
  };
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

  /** Opens the page as a user with this role and these permissions. */
  const open = (role: Role, permissions: string[]) => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    TestBed.inject(SessionService).start('token', { id: 'me', role, permissions } as User, false);
    navigate = vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    fixture = TestBed.createComponent(Projects);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  };

  afterEach(() => {
    vi.useRealTimers();
    http.verify();
  });

  it('shows the projects with their manager and progress', () => {
    open('project_manager', ['project.create']);
    const request = listRequest();
    expect(request.request.params.get('sort')).toBe('createdAt');
    expect(request.request.params.get('direction')).toBe('desc');
    request.flush(page(portal));
    fixture.detectChanges();

    const row = element.querySelector('tbody tr')!;
    expect(row.textContent).toContain('Portal');
    expect(row.textContent).toContain('Manager: Rahul');
    expect(row.textContent).toContain('1 of 4 done');
    expect(row.querySelector('[role=progressbar]')!.getAttribute('aria-valuenow')).toBe('25');
    expect(row.querySelector('a')!.getAttribute('href')).toBe('/workspace/projects/p1');
  });

  it('offers "New project" only to people who have the permission', () => {
    open('team_member', ['comment.create']);
    listRequest().flush(page());
    fixture.detectChanges();

    expect(element.textContent).not.toContain('New project');
    expect(element.textContent).toContain('You are not part of any project yet.');
  });

  it('suggests creating the first project to people who may', () => {
    open('project_manager', ['project.create']);
    listRequest().flush(page());
    fixture.detectChanges();

    expect(element.textContent).toContain('Create the first project to get started.');
  });

  it('waits until typing has stopped before searching, and keeps the filters', () => {
    open('org_admin', ['project.create']);
    vi.useFakeTimers();
    listRequest().flush(page(portal));

    type('project-status-filter', 'active');
    expect(listRequest().request.params.get('status')).toBe('active');

    const input = element.querySelector<HTMLInputElement>('#project-search')!;
    for (const text of ['p', 'po', 'port']) {
      input.value = text;
      input.dispatchEvent(new Event('input'));
      vi.advanceTimersByTime(100);
    }
    http.expectNone((r) => r.url === PROJECTS_URL);

    vi.advanceTimersByTime(300);
    const request = listRequest();
    expect(request.request.params.get('search')).toBe('port');
    expect(request.request.params.get('status')).toBe('active');
    expect(request.request.params.get('page')).toBe('1');
  });

  it('creates a project as a Project Manager without choosing a manager, then opens it', async () => {
    open('project_manager', ['project.create']);
    listRequest().flush(page());
    fixture.detectChanges();

    press('New project');
    await settle();
    http.expectNone('/api/v1/people'); // only administrators choose a manager
    expect(element.querySelector('#project-manager')).toBeNull();

    type('project-name', '  Mobile App  ');
    type('project-start', '2026-12-01');
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();

    const request = http.expectOne((r) => r.url === PROJECTS_URL && r.method === 'POST');
    expect(request.request.body).toMatchObject({
      name: 'Mobile App',
      status: 'planning',
      priority: 'medium',
      startDate: '2026-12-01',
      endDate: '',
      managerId: '', // the server uses the person who sends the request
    });
    request.flush(created, { status: 201, statusText: 'Created' });
    expect(navigate).toHaveBeenCalledWith(['/workspace/projects', 'new']);
  });

  it('lets an administrator choose the manager from administrators and Project Managers', async () => {
    open('org_admin', ['project.create']);
    listRequest().flush(page());
    fixture.detectChanges();

    press('New project');
    await settle();
    http
      .expectOne((r) => r.url === '/api/v1/people' && r.params.get('role') === 'org_admin')
      .flush([{ id: 'me', fullName: 'Anita', role: 'org_admin', jobTitle: '' }]);
    http
      .expectOne((r) => r.url === '/api/v1/people' && r.params.get('role') === 'project_manager')
      .flush([rahul]);
    fixture.detectChanges();

    const options = [...element.querySelectorAll('#project-manager option')].map(
      (o) => o.textContent,
    );
    expect(options).toEqual(['Anita', 'Rahul']);
    expect(element.querySelector<HTMLSelectElement>('#project-manager')!.value).toBe('me'); // the default is the administrator

    type('project-name', 'Mobile App');
    type('project-manager', 'rahul');
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();
    const request = http.expectOne((r) => r.url === PROJECTS_URL && r.method === 'POST');
    expect(request.request.body.managerId).toBe('rahul');
    request.flush(created, { status: 201, statusText: 'Created' });
  });

  it('does not send a project whose end date is before its start date', async () => {
    open('project_manager', ['project.create']);
    listRequest().flush(page());
    fixture.detectChanges();

    press('New project');
    await settle();
    type('project-name', 'Mobile App');
    type('project-start', '2026-12-10');
    type('project-end', '2026-12-01');
    element.querySelector<HTMLButtonElement>('dialog[open] button[type=submit]')!.click();
    fixture.detectChanges();

    http.expectNone((r) => r.url === PROJECTS_URL && r.method === 'POST');
    expect(element.textContent).toContain('The end date cannot be before the start date.');
  });
});
