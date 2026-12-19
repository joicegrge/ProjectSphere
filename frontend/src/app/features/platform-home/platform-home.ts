import { Component, inject, signal } from '@angular/core';

import { ApiError, TenantTotals } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { TopBar } from '../../layout/top-bar/top-bar';

/** First page of the Super Admin. The full dashboard follows in Part 5. */
@Component({
  selector: 'app-platform-home',
  imports: [TopBar],
  template: `
    <app-top-bar />
    <main class="page">
      <h1>Platform administration</h1>
      @if (totals(); as totals) {
        <p>
          {{ totals.total }} registered organizations: {{ totals.active }} active,
          {{ totals.inactive }} inactive.
        </p>
      } @else if (errorMessage()) {
        <p class="alert alert--error" role="alert">{{ errorMessage() }}</p>
      } @else {
        <p role="status">Loading…</p>
      }
    </main>
  `,
})
export class PlatformHome {
  protected readonly totals = signal<TenantTotals | null>(null);
  protected readonly errorMessage = signal('');

  constructor() {
    inject(PlatformService)
      .getTenantTotals()
      .subscribe({
        next: (totals) => this.totals.set(totals),
        error: (error: ApiError) => this.errorMessage.set(error.message),
      });
  }
}
