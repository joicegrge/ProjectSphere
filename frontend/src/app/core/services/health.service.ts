import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { HealthResponse } from '../models/api.models';

/** Calls the backend health-check endpoints. */
@Injectable({ providedIn: 'root' })
export class HealthService {
  private readonly http = inject(HttpClient);

  /** Succeeds only when both the API and PostgreSQL are working. */
  checkReady(): Observable<HealthResponse> {
    return this.http.get<HealthResponse>('/api/v1/health/ready');
  }
}
