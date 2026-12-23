import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Login } from './login';

describe('Login with two-factor sign-in', () => {
  it('asks for the code only after the server says it is needed, then sends it', () => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    const http = TestBed.inject(HttpTestingController);
    const fixture = TestBed.createComponent(Login);
    const element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
    http.expectOne('/api/v1/public/info').flush({ supportEmail: '' });

    const type = (id: string, value: string) => {
      const input = element.querySelector<HTMLInputElement>(`#${id}`)!;
      input.value = value;
      input.dispatchEvent(new Event('input'));
    };
    const submit = () => {
      element.querySelector('form')!.dispatchEvent(new Event('submit'));
      fixture.detectChanges();
    };

    type('email', 'admin@acme.test');
    type('password', 'Test-pass-1');
    expect(element.querySelector('#code')).toBeNull();
    submit();
    http
      .expectOne('/api/v1/auth/login')
      .flush(
        { error: { code: 'two_factor_required', message: 'Enter the 6-digit code.' } },
        { status: 401, statusText: 'Unauthorized' },
      );
    fixture.detectChanges();

    type('code', '123456');
    submit();
    const second = http.expectOne('/api/v1/auth/login');
    expect(second.request.body.code).toBe('123456');
  });
});
