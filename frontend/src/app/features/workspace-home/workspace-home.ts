import { Component, inject } from '@angular/core';

import { SessionService } from '../../core/services/session.service';
import { TopBar } from '../../layout/top-bar/top-bar';

/** First page of organization members. The full dashboard follows in Part 11. */
@Component({
  selector: 'app-workspace-home',
  imports: [TopBar],
  template: `
    <app-top-bar />
    <main class="page">
      @if (user(); as user) {
        <h1>{{ user.organization?.name }}</h1>
        <p>Welcome, {{ user.fullName }}. You are signed in to your organization's workspace.</p>
      }
    </main>
  `,
})
export class WorkspaceHome {
  protected readonly user = inject(SessionService).user;
}
