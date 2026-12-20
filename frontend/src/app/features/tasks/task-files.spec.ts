import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { User } from '../../core/models/auth.models';
import { Attachment } from '../../core/models/collaboration.models';
import { SessionService } from '../../core/services/session.service';
import { stubDialogElement } from '../../shared/dialog/dialog-testing';
import { ToastService } from '../../shared/toast/toast.service';
import { TaskFiles, formatSize } from './task-files';

const FILES_URL = '/api/v1/tasks/t1/attachments';
const uploader = { id: 'priya', fullName: 'Priya', role: 'team_member' as const, jobTitle: '' };

const file = (overrides: Partial<Attachment> = {}): Attachment => ({
  id: 'f1',
  fileName: 'plan.pdf',
  contentType: 'application/pdf',
  sizeBytes: 2048,
  uploadedBy: uploader,
  createdAt: '2026-12-19T10:00:00Z',
  access: { delete: true },
  ...overrides,
});

describe('formatSize', () => {
  it('uses a readable unit', () => {
    expect(formatSize(500)).toBe('500 B');
    expect(formatSize(2048)).toBe('2.0 KB');
    expect(formatSize(3 * 1024 * 1024)).toBe('3.0 MB');
  });
});

describe('TaskFiles', () => {
  let fixture: ComponentFixture<TaskFiles>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const open = (permissions: string[], items: Attachment[] = [], maxUploadMb = 10) => {
    TestBed.inject(SessionService).start(
      'token',
      { id: 'me', role: 'team_member', permissions } as User,
      false,
    );
    fixture = TestBed.createComponent(TaskFiles);
    element = fixture.nativeElement as HTMLElement;
    fixture.componentRef.setInput('taskId', 't1');
    fixture.detectChanges();
    http.expectOne(FILES_URL).flush({ items, maxUploadMb });
    fixture.detectChanges();
  };
  const choose = (chosen: File) => {
    const input = element.querySelector<HTMLInputElement>('#task-file')!;
    Object.defineProperty(input, 'files', { value: [chosen], configurable: true });
    input.dispatchEvent(new Event('change'));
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

  it('lists the files with size and uploader, and states the limit', () => {
    open(['file.upload'], [file()], 5);
    const text = element.textContent!;
    expect(text).toContain('plan.pdf');
    expect(text).toContain('2.0 KB');
    expect(text).toContain('Priya');
    expect(text).toContain('up to 5 MB');
  });

  it('offers the upload only with the permission', () => {
    open([]);
    expect(element.querySelector('#task-file')).toBeNull();
    expect(element.textContent).toContain('There are no files yet.');
  });

  it('uploads a file as a form and shows it first', () => {
    open(['file.upload'], [file()]);
    choose(new File(['hello'], 'notes.txt', { type: 'text/plain' }));

    const request = http.expectOne(FILES_URL);
    expect(request.request.method).toBe('POST');
    expect((request.request.body as FormData).get('file')).toBeInstanceOf(File);
    request.flush(file({ id: 'f2', fileName: 'notes.txt' }));
    fixture.detectChanges();
    expect(element.querySelector('.comment__head .link-button')?.textContent?.trim()).toBe(
      'notes.txt',
    );
  });

  it('does not send a file that is over the limit', () => {
    open(['file.upload'], [], 1);
    const error = vi.spyOn(TestBed.inject(ToastService), 'error');
    choose(new File([new Uint8Array(1024 * 1024 + 1)], 'big.txt'));
    http.expectNone(FILES_URL);
    expect(error).toHaveBeenCalledWith('The file is larger than 1 MB.');
  });

  it('downloads through the app so the request carries the login', () => {
    open([], [file()]);
    const save = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined);
    URL.createObjectURL = vi.fn(() => 'blob:test');
    URL.revokeObjectURL = vi.fn();

    press('plan.pdf');
    const request = http.expectOne('/api/v1/attachments/f1/download');
    expect(request.request.responseType).toBe('blob');
    request.flush(new Blob(['x']));
    expect(save).toHaveBeenCalled();
  });

  it('asks before deleting a file', () => {
    open([], [file()]);
    press('Delete');
    fixture.detectChanges();
    http.expectNone('/api/v1/attachments/f1');
    press('Delete file');
    http.expectOne('/api/v1/attachments/f1').flush(null, { status: 204, statusText: 'No Content' });
    fixture.detectChanges();
    expect(element.textContent).toContain('There are no files yet.');
  });
});
