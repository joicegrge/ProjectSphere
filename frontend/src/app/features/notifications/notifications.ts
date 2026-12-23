import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { Router } from '@angular/router';

import { listLoader } from '../../core/list-loader';
import { ApiError } from '../../core/models/api.models';
import { AppNotification, NotificationQuery } from '../../core/models/notifications.models';
import { NotificationService } from '../../core/services/notification.service';
import { SessionService } from '../../core/services/session.service';
import { EmptyState } from '../../shared/empty-state/empty-state';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { ToastService } from '../../shared/toast/toast.service';

/** The alerts of the logged-in user. Opening one marks it as read and goes to its page. */
@Component({
  selector: 'app-notifications',
  imports: [DatePipe, PageHeader, Pagination, EmptyState],
  templateUrl: './notifications.html',
  styleUrl: './notifications.scss',
})
export class Notifications {
  private readonly service = inject(NotificationService);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  private readonly user = inject(SessionService).user;

  protected readonly unread = this.service.unread;
  protected readonly busy = signal(false);

  protected readonly list = listLoader<AppNotification, NotificationQuery>(
    (query) => this.service.list(query),
    { page: 1, pageSize: 15, unread: false },
  );

  protected onUnreadOnly(event: Event): void {
    this.list.filter({ unread: (event.target as HTMLInputElement).checked });
  }

  protected markAll(): void {
    this.busy.set(true);
    this.service.markAllRead().subscribe({
      next: () => {
        this.busy.set(false);
        this.list.reload();
      },
      error: (error: ApiError) => {
        this.busy.set(false);
        this.toast.error(error.message);
      },
    });
  }

  protected open(item: AppNotification): void {
    const target = this.pathOf(item);
    const go = () => {
      if (target) {
        void this.router.navigateByUrl(target);
      } else {
        this.list.reload();
      }
    };
    if (item.read) {
      go();
      return;
    }
    // The page opens even if marking fails, because the alert is only a shortcut.
    this.service.markRead(item.id).subscribe({
      next: () => {
        this.service.refreshUnread();
        go();
      },
      error: go,
    });
  }

  /** The page an alert is about. Alerts about other things have no page. */
  private pathOf(item: AppNotification): string | null {
    // Support requests are decided on one list, so they have no page of their own.
    if (item.entityType === 'support_access') {
      const area = this.user()?.role === 'super_admin' ? 'platform' : 'workspace';
      return `/${area}/support-access`;
    }
    if (!item.entityId) {
      return null;
    }
    switch (item.entityType) {
      case 'task':
        return `/workspace/tasks/${item.entityId}`;
      case 'project':
        return `/workspace/projects/${item.entityId}`;
      default:
        return null;
    }
  }
}
