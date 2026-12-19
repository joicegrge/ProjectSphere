import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { User } from '../../core/models/auth.models';
import { SessionService } from '../../core/services/session.service';
import { Profile } from './profile';

const nina = {
  id: 'u1',
  fullName: 'Nina New',
  email: 'nina@acme.test',
  role: 'team_member',
  jobTitle: '',
  phone: '',
  permissions: [],
  organization: { id: 'o', name: 'Acme', code: 'acme' },
} as User;

describe('Profile', () => {
  let fixture: ComponentFixture<Profile>;
  let element: HTMLElement;
  let http: HttpTestingController;
  let session: SessionService;
  let navigate: ReturnType<typeof vi.spyOn>;

  const type = (id: string, value: string) => {
    const input = element.querySelector<HTMLInputElement>(`#${id}`)!;
    input.value = value;
    input.dispatchEvent(new Event('input'));
    fixture.detectChanges(); // buttons that depend on the form are updated now
  };
  const submit = (form: number) => {
    element
      .querySelectorAll('form')
      [form].querySelector<HTMLButtonElement>('button[type=submit]')!
      .click();
    fixture.detectChanges();
  };

  beforeEach(() => {
    sessionStorage.clear();
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    session = TestBed.inject(SessionService);
    session.start('token', nina, false);
    navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);

    fixture = TestBed.createComponent(Profile);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  it('shows the details of the user, and keeps email and role for the administrator', () => {
    expect(element.querySelector<HTMLInputElement>('#me-name')!.value).toBe('Nina New');
    expect(element.querySelector('.profile__facts')!.textContent).toContain('nina@acme.test');
    expect(element.querySelector('#me-email')).toBeNull(); // nothing to edit
  });

  it('saves the details and shows them everywhere at once', () => {
    type('me-name', ' Nina Newman ');
    type('me-title', 'QA Analyst');
    submit(0);

    const request = http.expectOne('/api/v1/auth/me');
    expect(request.request.method).toBe('PUT');
    expect(request.request.body).toEqual({
      fullName: 'Nina Newman',
      jobTitle: 'QA Analyst',
      phone: '',
    });
    request.flush({ ...nina, fullName: 'Nina Newman', jobTitle: 'QA Analyst' });

    expect(session.user()?.fullName).toBe('Nina Newman');
  });

  it('refuses a new password that is not repeated correctly, without asking the server', () => {
    type('me-current', 'Old-Pass-1');
    type('me-new', 'Brand-New-Pass-5');
    type('me-confirm', 'Different-Pass-5');
    submit(1);

    expect(element.textContent).toContain('The passwords do not match.');
    http.expectNone('/api/v1/auth/change-password');
  });

  it('shows a wrong current password on its field, and stays signed in', () => {
    type('me-current', 'wrong');
    type('me-new', 'Brand-New-Pass-5');
    type('me-confirm', 'Brand-New-Pass-5');
    submit(1);

    http.expectOne('/api/v1/auth/change-password').flush(
      {
        error: {
          code: 'validation_failed',
          message: 'Please check the highlighted fields.',
          requestId: '1',
          fields: { currentPassword: 'This is not your current password.' },
        },
      },
      { status: 422, statusText: 'Unprocessable Entity' },
    );
    fixture.detectChanges();

    expect(element.querySelector('#me-current-error')?.textContent).toContain(
      'not your current password',
    );
    expect(session.token).toBe('token');
    expect(navigate).not.toHaveBeenCalled();
  });

  it('signs out after the password was changed, because the server ended every session', () => {
    type('me-current', 'Old-Pass-1');
    type('me-new', 'Brand-New-Pass-5');
    type('me-confirm', 'Brand-New-Pass-5');
    submit(1);

    const request = http.expectOne('/api/v1/auth/change-password');
    expect(request.request.body).toEqual({
      currentPassword: 'Old-Pass-1',
      newPassword: 'Brand-New-Pass-5',
    });
    request.flush(null, { status: 204, statusText: 'No Content' });

    expect(session.token).toBeNull();
    expect(session.notice()).toContain('password was changed');
    expect(navigate).toHaveBeenCalledWith('/login');
  });
});
