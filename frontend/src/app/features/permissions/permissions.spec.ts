import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Permissions } from './permissions';

const URL = '/api/v1/permissions';

describe('Permissions', () => {
  let fixture: ComponentFixture<Permissions>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const saveButton = () =>
    [...element.querySelectorAll<HTMLButtonElement>('button')].find(
      (b) => b.textContent?.trim() === 'Save changes',
    )!;
  /** The checkbox of one permission (0 = project manager, 1 = team member). */
  const box = (label: string, roleIndex: number) => {
    const row = [...element.querySelectorAll('tbody tr')].find((r) =>
      r.textContent?.includes(label),
    )!;
    return row.querySelectorAll<HTMLInputElement>('input')[roleIndex + 1]; // 0 is the admin
  };
  const click = (input: HTMLInputElement) => {
    input.click(); // a real click flips the box and sends the change event
    fixture.detectChanges();
  };

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Permissions);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();

    http.expectOne(URL).flush({
      available: ['project.create', 'task.create'],
      roles: { project_manager: ['project.create'], team_member: [] },
    });
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  it('shows what each role may do, and that administrators always may', () => {
    expect(box('Create projects', 0).checked).toBe(true);
    expect(box('Create projects', 1).checked).toBe(false);
    const admin = element.querySelector<HTMLInputElement>('tbody tr:nth-child(2) input')!;
    expect(admin.checked && admin.disabled).toBe(true);
  });

  it('can only be saved after something was changed', () => {
    expect(saveButton().disabled).toBe(true);
    click(box('Create tasks', 1));
    expect(saveButton().disabled).toBe(false);
    click(box('Create tasks', 1)); // back to how it was
    expect(saveButton().disabled).toBe(true);
  });

  it('saves only the role that was changed', () => {
    click(box('Create tasks', 1));
    saveButton().click();

    const request = http.expectOne(`${URL}/team_member`);
    expect(request.request.method).toBe('PUT');
    expect(request.request.body).toEqual({ permissions: ['task.create'] });
    http.expectNone(`${URL}/project_manager`);
    request.flush(['task.create']);
    fixture.detectChanges();

    expect(saveButton().disabled).toBe(true); // nothing left to save
  });

  it('returns to the saved state when changes are discarded', () => {
    click(box('Create projects', 0));
    expect(box('Create projects', 0).checked).toBe(false);

    [...element.querySelectorAll<HTMLButtonElement>('button')]
      .find((b) => b.textContent?.trim() === 'Discard changes')!
      .click();
    fixture.detectChanges();
    expect(box('Create projects', 0).checked).toBe(true);
  });

  it('shows what the server really has after a failed save', () => {
    click(box('Create tasks', 1));
    saveButton().click();
    http
      .expectOne(`${URL}/team_member`)
      .flush(
        { error: { code: 'x', message: 'Not allowed.', requestId: '1' } },
        { status: 403, statusText: 'Forbidden' },
      );

    http.expectOne(URL).flush({
      available: ['project.create', 'task.create'],
      roles: { project_manager: ['project.create'], team_member: [] },
    });
    fixture.detectChanges();
    expect(box('Create tasks', 1).checked).toBe(false);
  });
});
