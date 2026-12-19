import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Role, User } from '../../core/models/auth.models';
import { Login } from './login';

describe('Login', () => {
  let fixture: ComponentFixture<Login>;
  let page: HTMLElement;
  let http: HttpTestingController;
  let openedUrl: string;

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

    // Record where the page wants to go, without really going there.
    openedUrl = '';
    vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockImplementation((url) => {
      openedUrl = url.toString();
      return Promise.resolve(true);
    });

    fixture = TestBed.createComponent(Login);
    page = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    // The page asks for the support address when it opens.
    http.expectOne('/api/v1/public/info').flush({ supportEmail: 'help@example.test' });
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  const type = (id: string, value: string) => {
    const input = page.querySelector<HTMLInputElement>(`#${id}`)!;
    input.value = value;
    input.dispatchEvent(new Event('input'));
  };
  const click = (selector: string) => {
    page.querySelector<HTMLElement>(selector)!.click();
    fixture.detectChanges();
  };
  const submit = (email: string, password: string) => {
    type('email', email);
    type('password', password);
    click('button[type=submit]');
  };
  const answerAs = (role: Role) =>
    http
      .expectOne('/api/v1/auth/login')
      .flush({ token: 'the-token', expiresAt: '', user: { role } as User });

  it('shows the support address of the platform', () => {
    expect(page.querySelector('.card__footer a')?.textContent).toBe('help@example.test');
  });

  it('shows what is missing and sends nothing', () => {
    submit('', '');
    expect(page.textContent).toContain('Enter your work email.');
    expect(page.textContent).toContain('Enter your password.');

    submit('not-an-email', 'secret');
    expect(page.textContent).toContain('Enter a valid email address');
    http.expectNone('/api/v1/auth/login');
  });

  it('opens the platform for a Super Admin', () => {
    submit('root@platform.test', 'secret');
    answerAs('super_admin');
    expect(openedUrl).toBe('/platform');
  });

  it('opens the workspace for organization members', () => {
    submit('priya@acme.test', 'secret');
    answerAs('team_member');
    expect(openedUrl).toBe('/workspace');
  });

  it('keeps the token after closing the browser only with "Remember me"', () => {
    submit('priya@acme.test', 'secret');
    answerAs('team_member');
    expect(localStorage.length).toBe(0);
    expect(sessionStorage.length).toBe(1);

    click('input[type=checkbox]');
    fixture.componentInstance['submitting'].set(false);
    fixture.detectChanges();
    submit('priya@acme.test', 'secret');
    answerAs('team_member');
    expect(localStorage.length).toBe(1);
    expect(sessionStorage.length).toBe(0);
  });

  it('blocks a second click, then shows why the login failed', () => {
    submit('priya@acme.test', 'wrong');
    const button = page.querySelector<HTMLButtonElement>('button[type=submit]')!;
    expect(button.disabled).toBe(true);

    http.expectOne('/api/v1/auth/login').flush(
      {
        error: {
          code: 'invalid_credentials',
          message: 'The email or password is incorrect.',
          requestId: '1',
        },
      },
      { status: 401, statusText: 'Unauthorized' },
    );
    fixture.detectChanges();

    expect(page.querySelector('[role=alert]')?.textContent).toContain('incorrect');
    expect(button.disabled).toBe(false);
    expect(openedUrl).toBe('');
  });

  it('shows and hides the password', () => {
    const input = page.querySelector<HTMLInputElement>('#password')!;
    expect(input.type).toBe('password');
    click('.password__toggle');
    expect(input.type).toBe('text');
    click('.password__toggle');
    expect(input.type).toBe('password');
  });
});
