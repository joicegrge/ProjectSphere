import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';

import { ApiErrorResponse } from '../../core/models/api.models';
import { HealthService } from '../../core/services/health.service';

/** The situations this page can show. */
type ViewState = 'loading' | 'connected' | 'database-down' | 'api-down';

/** Shows whether the browser can reach the API, and the API can reach PostgreSQL. */
@Component({
  selector: 'app-system-status',
  templateUrl: './system-status.html',
  styleUrl: './system-status.scss',
})
export class SystemStatus {
  private readonly health = inject(HealthService);

  /** A signal: when its value changes, Angular updates the page by itself. */
  protected readonly state = signal<ViewState>('loading');

  constructor() {
    this.check();
  }

  /** Asks the backend for its status. Also used by the "Check again" button. */
  protected check(): void {
    this.state.set('loading');
    this.health.checkReady().subscribe({
      next: () => this.state.set('connected'),
      error: (error: HttpErrorResponse) => this.state.set(this.stateFromError(error)),
    });
  }

  /** If our own error JSON came back, the API is alive and the database is the problem. */
  private stateFromError(error: HttpErrorResponse): ViewState {
    const body = error.error as ApiErrorResponse | null;
    return body?.error?.code === 'service_unavailable' ? 'database-down' : 'api-down';
  }
}
