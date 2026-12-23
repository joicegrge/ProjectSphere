import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { Recover } from './recover';

describe('Recover', () => {
  let fixture: ComponentFixture<Recover>;
  let element: HTMLElement;
  let http: HttpTestingController;

  const type = (id: string, value: string) => {
    const input = element.querySelector<HTMLInputElement>(`#${id}`)!;
    input.value = value;
    input.dispatchEvent(new Event('input'));
  };
  const submit = () => {
    element.querySelector('form')!.dispatchEvent(new Event('submit'));
    fixture.detectChanges();
  };

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(Recover);
    element = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  it('does not ask the server while fields are empty', () => {
    submit();
    http.expectNone('/api/v1/auth/recover');
  });

  it('sends the code and goes back to sign in', () => {
    const navigate = vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    type('email', 'admin@acme.test');
    type('code', 'AAAAA-BBBBB-CCCCC-DDDDD');
    type('newPassword', 'Brand-new-pass-7');
    submit();

    const request = http.expectOne('/api/v1/auth/recover');
    expect(request.request.body.code).toBe('AAAAA-BBBBB-CCCCC-DDDDD');
    request.flush(null, { status: 204, statusText: 'No Content' });
    expect(navigate).toHaveBeenCalledWith('/login');
  });
});
