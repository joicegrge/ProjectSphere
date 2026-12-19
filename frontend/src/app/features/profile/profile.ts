import { Component, inject } from '@angular/core';

import { ROLE_LABELS } from '../../core/models/auth.models';
import { SessionService } from '../../core/services/session.service';
import { PageHeader } from '../../shared/page-header/page-header';

/** The profile of the logged-in user, for both areas. */
@Component({
  selector: 'app-profile',
  imports: [PageHeader],
  template: `
    <app-page-header heading="My profile" text="Your account details on ProjectSphere." />
    @if (user(); as user) {
      <section class="card">
        <h2 class="card__heading">Account</h2>
        <dl class="details">
          <dt>Name</dt>
          <dd>{{ user.fullName }}</dd>
          <dt>Email</dt>
          <dd>{{ user.email }}</dd>
          <dt>Role</dt>
          <dd>{{ roleLabels[user.role] }}</dd>
          @if (user.organization; as organization) {
            <dt>Organization</dt>
            <dd>{{ organization.name }}</dd>
          }
          <dt>Job title</dt>
          <dd>{{ user.jobTitle || '—' }}</dd>
          <dt>Phone</dt>
          <dd>{{ user.phone || '—' }}</dd>
        </dl>
      </section>
    }
  `,
})
export class Profile {
  protected readonly user = inject(SessionService).user;
  protected readonly roleLabels = ROLE_LABELS;
}
