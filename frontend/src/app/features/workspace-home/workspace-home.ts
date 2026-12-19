import { Component, computed, inject, signal } from '@angular/core';

import { ApiError, Organization } from '../../core/models/api.models';
import { OrganizationService } from '../../core/services/organization.service';
import { SessionService } from '../../core/services/session.service';
import { PageHeader } from '../../shared/page-header/page-header';

/** Dashboard of organization members. Part 11 adds the project and task numbers. */
@Component({
  selector: 'app-workspace-home',
  imports: [PageHeader],
  template: `
    <app-page-header [heading]="greeting()" text="Here is your organization's workspace." />
    <section class="card">
      <h2 class="card__heading">Organization</h2>
      @if (organization(); as organization) {
        <dl class="details">
          <dt>Name</dt>
          <dd>{{ organization.name }}</dd>
          <dt>Code</dt>
          <dd>{{ organization.code }}</dd>
          <dt>Contact</dt>
          <dd>{{ organization.contactName }}, {{ organization.contactEmail }}</dd>
        </dl>
      } @else if (errorMessage()) {
        <p class="alert alert--error" role="alert">{{ errorMessage() }}</p>
      } @else {
        <span class="skeleton" role="status" aria-label="Loading"></span>
      }
    </section>
  `,
})
export class WorkspaceHome {
  private readonly user = inject(SessionService).user;

  protected readonly greeting = computed(
    () => `Welcome, ${this.user()?.fullName.split(' ')[0] ?? ''}`,
  );
  protected readonly organization = signal<Organization | null>(null);
  protected readonly errorMessage = signal('');

  constructor() {
    inject(OrganizationService)
      .getCurrent()
      .subscribe({
        next: (organization) => this.organization.set(organization),
        error: (error: ApiError) => this.errorMessage.set(error.message),
      });
  }
}
