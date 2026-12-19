import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';

import { apiInterceptor } from '../../core/interceptors/api.interceptor';
import { SystemStatus } from './system-status';

describe('SystemStatus', () => {
  let fixture: ComponentFixture<SystemStatus>;
  let http: HttpTestingController;

  /** Text currently shown on the page. */
  const pageText = () => (fixture.nativeElement as HTMLElement).textContent;

  beforeEach(async () => {
    // HttpTestingController lets the test play the role of the backend.
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([apiInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(SystemStatus);
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  it('shows loading, then success', async () => {
    expect(pageText()).toContain('Checking the connection');

    http.expectOne('/api/v1/health/ready').flush({ status: 'ok', database: 'connected' });
    await fixture.whenStable();

    expect(pageText()).toContain('API and database are connected');
  });

  it('reports a database problem', async () => {
    http
      .expectOne('/api/v1/health/ready')
      .flush(
        { error: { code: 'service_unavailable', message: 'down', requestId: '1' } },
        { status: 503, statusText: 'Service Unavailable' },
      );
    await fixture.whenStable();

    expect(pageText()).toContain('cannot reach PostgreSQL');
  });

  it('reports an unreachable API', async () => {
    http.expectOne('/api/v1/health/ready').error(new ProgressEvent('error'));
    await fixture.whenStable();

    expect(pageText()).toContain('API is not reachable');
  });
});
