import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Router, provideRouter } from '@angular/router';

import { ApiError } from '../models/api.models';
import { User } from '../models/auth.models';
import { SessionService } from '../services/session.service';
import { apiInterceptor } from './api.interceptor';

describe('apiInterceptor', () => {
  let client: HttpClient;
  let http: HttpTestingController;
  let session: SessionService;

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
    client = TestBed.inject(HttpClient);
    http = TestBed.inject(HttpTestingController);
    session = TestBed.inject(SessionService);
    vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    session.start('the-token', { role: 'org_admin' } as User, false);
  });

  afterEach(() => http.verify());

  it('sends the token to our API', () => {
    client.get('/api/v1/auth/me').subscribe();
    const { request } = http.expectOne('/api/v1/auth/me');
    expect(request.headers.get('Authorization')).toBe('Bearer the-token');
  });

  it('never sends the token to another website', () => {
    client.get('https://example.com/data').subscribe();
    const { request } = http.expectOne('https://example.com/data');
    expect(request.headers.has('Authorization')).toBe(false);
  });

  it('ends the session after a 401', () => {
    client.get('/api/v1/auth/me').subscribe({ error: () => undefined });
    http
      .expectOne('/api/v1/auth/me')
      .flush(
        { error: { code: 'unauthorized', message: 'Please sign in again.', requestId: '1' } },
        { status: 401, statusText: 'Unauthorized' },
      );

    expect(session.token).toBeNull();
    expect(session.user()).toBeNull();
    expect(session.notice()).toBe('Please sign in again.');
    expect(TestBed.inject(Router).navigateByUrl).toHaveBeenCalledWith('/login');
  });

  it('keeps the session after a 403', () => {
    client.get('/api/v1/platform').subscribe({ error: () => undefined });
    http
      .expectOne('/api/v1/platform')
      .flush(
        { error: { code: 'forbidden', message: 'No.', requestId: '1' } },
        { status: 403, statusText: 'Forbidden' },
      );
    expect(session.token).toBe('the-token');
  });

  it('gives a readable message when the server cannot be reached', () => {
    let received: ApiError | undefined;
    client.get('/api/v1/auth/me').subscribe({ error: (error: ApiError) => (received = error) });
    http.expectOne('/api/v1/auth/me').error(new ProgressEvent('error'));

    expect(received?.code).toBe('unreachable');
    expect(received?.message).toContain('cannot be reached');
    expect(session.token).toBe('the-token');
  });
});
