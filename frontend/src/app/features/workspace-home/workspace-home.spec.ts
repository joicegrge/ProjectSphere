import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { User } from '../../core/models/auth.models';
import { Dashboard } from '../../core/models/notifications.models';
import { Project } from '../../core/models/projects.models';
import { Task } from '../../core/models/tasks.models';
import { SessionService } from '../../core/services/session.service';
import { WorkspaceHome } from './workspace-home';

const person = { id: 'p', fullName: 'Rahul', role: 'project_manager' as const, jobTitle: '' };
const dashboard = (overrides: Partial<Dashboard> = {}): Dashboard => ({
  projectsByStatus: { planning: 1, active: 2, on_hold: 0, completed: 0, cancelled: 0 },
  tasksByStatus: { todo: 4, in_progress: 2, in_review: 0, done: 2 },
  myTasksByStatus: { todo: 1, in_progress: 1, in_review: 0, done: 5 },
  overdueTotal: 1,
  overdueTasks: [
    {
      id: 't1',
      title: 'Fix the login',
      status: 'todo',
      project: { id: 'p1', name: 'Portal' },
      dueDate: '2026-12-01',
    } as Task,
  ],
  activeProjects: [
    { id: 'p1', name: 'Portal', taskCount: 4, doneCount: 1, manager: person } as Project,
    { id: 'p2', name: 'Empty one', taskCount: 0, doneCount: 0, manager: person } as Project,
  ],
  recentActivity: [
    {
      id: 'a1',
      action: 'task.created',
      actor: 'Rahul',
      entityType: 'task',
      entityId: 't1',
      details: null,
      ipAddress: '',
      createdAt: '2026-12-19T10:00:00Z',
    },
  ],
  ...overrides,
});

describe('WorkspaceHome', () => {
  const open = (data: Dashboard) => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    TestBed.inject(SessionService).start(
      'token',
      { fullName: 'Priya Nair', role: 'team_member', permissions: [] } as unknown as User,
      false,
    );
    const http = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(WorkspaceHome);
    fixture.detectChanges();
    http.expectOne('/api/v1/dashboard').flush(data);
    fixture.detectChanges();
    http.verify();
    return fixture.nativeElement as HTMLElement;
  };

  it('shows the numbers, the late tasks and the progress of projects', () => {
    const page = open(dashboard());
    const text = page.textContent!;
    expect(text).toContain('Welcome, Priya');
    const values = [...page.querySelectorAll('.stat__value')].map((v) => v.textContent?.trim());
    expect(values).toEqual(['3', '6', '2', '1']); // projects, open tasks, my open tasks, overdue
    expect(text).toContain('Fix the login');
    expect(text).toContain('1 of 4 tasks done');
    expect(text).toContain('No tasks yet');
    expect(text).toContain('Task created');
  });

  it('leaves out the activity when the server sends none', () => {
    const page = open(dashboard({ recentActivity: null }));
    expect(page.textContent).not.toContain('Recent activity');
  });

  it('says so when nothing is late and nothing is active', () => {
    const page = open(dashboard({ overdueTotal: 0, overdueTasks: [], activeProjects: [] }));
    expect(page.textContent).toContain('Nothing is late');
    expect(page.textContent).toContain('There are no active projects.');
  });

  it('shows the error and can try again', () => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
        provideRouter([]),
      ],
    });
    TestBed.inject(SessionService).start(
      't',
      { fullName: 'A B', role: 'team_member', permissions: [] } as unknown as User,
      false,
    );
    const http = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(WorkspaceHome);
    fixture.detectChanges();
    http
      .expectOne('/api/v1/dashboard')
      .flush({ error: { code: 'x', message: 'Broken.' } }, { status: 500, statusText: 'x' });
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Try again');
    http.verify();
  });
});
