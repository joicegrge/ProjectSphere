import { Component, DestroyRef, ElementRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs';

import { homePath } from '../../core/guards/auth.guards';
import { ROLE_LABELS } from '../../core/models/auth.models';
import { AuthService } from '../../core/services/auth.service';
import { NotificationService } from '../../core/services/notification.service';
import { SessionService } from '../../core/services/session.service';
import { BrandLogo } from '../../shared/brand-logo/brand-logo';
import { Icon } from '../../shared/icon/icon';
import { menuFor } from '../navigation';

/** How often the number of unread alerts is asked again, in milliseconds. */
const UNREAD_REFRESH_MS = 60_000;

/**
 * The frame around every page after login: sidebar, header and the page itself.
 * Both areas use it. Only the menu is different.
 */
@Component({
  selector: 'app-shell',
  imports: [RouterOutlet, RouterLink, RouterLinkActive, BrandLogo, Icon],
  templateUrl: './shell.html',
  styleUrl: './shell.scss',
  host: { '(document:keydown.escape)': 'closeMenu()' },
})
export class Shell {
  private readonly auth = inject(AuthService);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  private readonly notifications = inject(NotificationService);
  protected readonly user = inject(SessionService).user;
  /** The number on the Notifications menu entry. */
  protected readonly unread = this.notifications.unread;
  protected readonly signingOut = signal(false);
  /** Only for small screens, where the sidebar slides in over the page. */
  protected readonly menuOpen = signal(false);

  // Values that follow from the user. They update by themselves.
  protected readonly menu = computed(() => {
    const user = this.user();
    return user ? menuFor(user) : [];
  });
  protected readonly areaName = computed(
    () => this.user()?.organization?.name ?? 'Platform administration',
  );
  protected readonly home = computed(() => {
    const user = this.user();
    return user ? homePath(user) : '/';
  });
  protected readonly roleLabel = computed(() => {
    const user = this.user();
    return user ? ROLE_LABELS[user.role] : '';
  });
  protected readonly initials = computed(() => {
    const names = (this.user()?.fullName ?? '').split(' ').filter(Boolean);
    return [names[0], names.length > 1 ? names[names.length - 1] : '']
      .map((name) => (name ?? '').charAt(0).toUpperCase())
      .join('');
  });

  constructor() {
    // Opening another page closes the menu on small screens.
    inject(Router)
      .events.pipe(
        filter((event) => event instanceof NavigationEnd),
        takeUntilDestroyed(),
      )
      .subscribe(() => {
        this.menuOpen.set(false);
        this.refreshUnread(); // a page change is a good moment to look again
      });

    // New alerts also arrive while somebody stays on one page.
    this.refreshUnread();
    const timer = setInterval(() => this.refreshUnread(), UNREAD_REFRESH_MS);
    inject(DestroyRef).onDestroy(() => clearInterval(timer));
  }

  /** Only members of an organization have alerts. The Super Admin has none. */
  private refreshUnread(): void {
    if (this.user()?.role !== 'super_admin') {
      this.notifications.refreshUnread();
    }
  }

  protected openMenu(): void {
    this.menuOpen.set(true);
    this.focusLater('.sidebar a');
  }

  protected closeMenu(): void {
    if (this.menuOpen()) {
      this.menuOpen.set(false);
      this.focusLater('.topbar__menu');
    }
  }

  /** Jumps over the menu, for people who use the keyboard. */
  protected skipToContent(event: Event): void {
    event.preventDefault();
    this.find('#content')?.focus();
  }

  protected signOut(): void {
    this.signingOut.set(true);
    this.auth.logout();
  }

  /** Waits until the page is updated, because hidden elements cannot get the focus. */
  private focusLater(selector: string): void {
    setTimeout(() => this.find(selector)?.focus());
  }

  private find(selector: string): HTMLElement | null {
    return this.host.nativeElement.querySelector<HTMLElement>(selector);
  }
}
