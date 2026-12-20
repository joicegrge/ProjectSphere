import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { User } from '../../core/models/auth.models';
import { Comment } from '../../core/models/collaboration.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { TaskComments } from './task-comments';

const URL = '/api/v1/tasks/t1/comments';
const author = { id: 'priya', fullName: 'Priya', role: 'team_member' as const, jobTitle: '' };

const comment = (overrides: Partial<Comment> = {}): Comment => ({
  id: 'c1',
  body: 'Started today',
  author,
  createdAt: '2026-12-19T10:00:00Z',
  edited: false,
  access: { edit: true, delete: true },
  ...overrides,
});
const page = (items: Comment[], total = items.length) => ({
  items,
  total,
  page: 1,
  pageSize: 20,
});

describe('TaskComments', () => {
  let fixture: ComponentFixture<TaskComments>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const open = (permissions: string[], first: Comment[] = []) => {
    TestBed.inject(SessionService).start(
      'token',
      { id: 'me', role: 'team_member', permissions } as User,
      false,
    );
    fixture = TestBed.createComponent(TaskComments);
    element = fixture.nativeElement as HTMLElement;
    fixture.componentRef.setInput('taskId', 't1');
    fixture.detectChanges();
    http.expectOne((r) => r.url === URL).flush(page(first));
    fixture.detectChanges();
  };
  const type = (selector: string, text: string) => {
    const field = element.querySelector<HTMLTextAreaElement>(selector)!;
    field.value = text;
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
  };
  const press = (label: string) =>
    [...element.querySelectorAll<HTMLButtonElement>('button')]
      .find((b) => b.textContent?.trim() === label)!
      .click();

  beforeEach(() => {
    stubDialogElement();
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('says so when there are no comments', () => {
    open(['comment.create']);
    expect(element.textContent).toContain('There are no comments yet.');
  });

  it('shows the comments with their author and what the user may do', () => {
    open(
      [],
      [comment({ edited: true }), comment({ id: 'c2', access: { edit: false, delete: false } })],
    );
    const text = element.textContent!;
    expect(text).toContain('Priya');
    expect(text).toContain('edited');
    expect(element.querySelectorAll('.comment').length).toBe(2);
    expect(element.querySelectorAll('.comment')[1].querySelector('.link-button')).toBeNull();
  });

  it('offers the box to write only with the permission', () => {
    open([]);
    expect(element.querySelector('#new-comment')).toBeNull();
  });

  it('adds a comment at the end and clears the box', () => {
    open(['comment.create'], [comment()]);
    expect(element.querySelector<HTMLButtonElement>('.comment-form button')!.disabled).toBe(true);
    type('#new-comment', 'Looks good');
    press('Comment');

    const request = http.expectOne(URL);
    expect(request.request.body).toEqual({ body: 'Looks good' });
    request.flush(comment({ id: 'c2', body: 'Looks good' }));
    fixture.detectChanges();

    const bodies = [...element.querySelectorAll('.comment__body')].map((p) => p.textContent);
    expect(bodies).toEqual(['Started today', 'Looks good']);
    expect(element.querySelector<HTMLTextAreaElement>('#new-comment')!.value).toBe('');
  });

  it('edits a comment', () => {
    open([], [comment()]);
    press('Edit');
    fixture.detectChanges();
    type('#edit-c1', 'Done today');
    press('Save');

    const request = http.expectOne('/api/v1/comments/c1');
    expect(request.request.method).toBe('PUT');
    request.flush(comment({ body: 'Done today', edited: true }));
    fixture.detectChanges();
    expect(element.querySelector('.comment__body')?.textContent).toBe('Done today');
  });

  it('asks before deleting, then removes the comment', () => {
    open([], [comment()]);
    press('Delete');
    fixture.detectChanges();
    http.expectNone('/api/v1/comments/c1'); // nothing is deleted before the question is answered

    press('Delete comment');
    http.expectOne('/api/v1/comments/c1').flush(null, { status: 204, statusText: 'No Content' });
    fixture.detectChanges();
    expect(element.textContent).toContain('There are no comments yet.');
  });

  it('shows more comments on request', () => {
    open([], [comment()]);
    // 1 of 3 is shown, so the button is there.
    TestBed.inject(HttpTestingController);
    fixture.componentInstance['total'].set(3);
    fixture.detectChanges();
    press('Show more comments');
    const request = http.expectOne((r) => r.url === URL);
    expect(request.request.params.get('page')).toBe('2');
    request.flush(page([comment({ id: 'c2' }), comment({ id: 'c3' })], 3));
    fixture.detectChanges();
    expect(element.querySelectorAll('.comment').length).toBe(3);
  });
});
