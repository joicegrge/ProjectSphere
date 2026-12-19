import { Component, computed, inject, signal } from '@angular/core';

import { ROLE_LABELS } from '../../core/models/auth.models';
import { AuthService } from '../../core/services/auth.service';
import { SessionService } from '../../core/services/session.service';
import { BrandLogo } from '../../shared/brand-logo/brand-logo';

/** Navy bar at the top of every page after login. */
@Component({
  selector: 'app-top-bar',
  imports: [BrandLogo],
  template: `
    <header class="bar">
      <app-brand-logo />
      @if (user(); as user) {
        <div class="bar__user">
          <span class="bar__name">{{ user.fullName }}</span>
          <span class="bar__role">{{ roleLabel() }}</span>
        </div>
      }
      <button
        class="button button--on-navy"
        type="button"
        [disabled]="signingOut()"
        (click)="signOut()"
      >
        Sign out
      </button>
    </header>
  `,
  styleUrl: './top-bar.scss',
})
export class TopBar {
  private readonly auth = inject(AuthService);

  protected readonly user = inject(SessionService).user;
  protected readonly signingOut = signal(false);
  protected readonly roleLabel = computed(() => {
    const user = this.user();
    return user ? ROLE_LABELS[user.role] : '';
  });

  protected signOut(): void {
    this.signingOut.set(true);
    this.auth.logout();
  }
}
