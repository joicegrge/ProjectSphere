import { Component, inject, signal } from '@angular/core';

import { ApiError, TenantTotals } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { PageHeader } from '../../shared/page-header/page-header';
import { StatCard } from '../../shared/stat-card/stat-card';

/** Dashboard of the Super Admin. Part 5 adds the list of organizations. */
@Component({
  selector: 'app-platform-home',
  imports: [PageHeader, StatCard],
  template: `
    <app-page-header heading="Dashboard" text="Overview of all organizations on the platform." />
    @if (errorMessage()) {
      <p class="alert alert--error" role="alert">{{ errorMessage() }}</p>
    } @else {
      <div class="card-grid">
        <app-stat-card
          icon="building"
          label="Registered organizations"
          [value]="totals()?.total ?? null"
        />
        <app-stat-card icon="check" label="Active" [value]="totals()?.active ?? null" />
        <app-stat-card icon="lock" label="Inactive" [value]="totals()?.inactive ?? null" />
      </div>
    }
  `,
})
export class PlatformHome {
  /** Null while the numbers are loading. */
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
