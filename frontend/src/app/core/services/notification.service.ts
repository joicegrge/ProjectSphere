import { HttpClient } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';

import { toParams } from '../http/params';
import { Page } from '../models/api.models';
import {
  AppNotification,
  AuditEntry,
  AuditQuery,
  Dashboard,
  NotificationQuery,
} from '../models/notifications.models';

/** The alerts of the logged-in user, and the audit log of the organization. */
@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly http = inject(HttpClient);
  private readonly unreadCount = signal(0);

  /** The number on the menu. It is shared, so the menu and the page always agree. */
  readonly unread = this.unreadCount.asReadonly();

  list(query: NotificationQuery): Observable<Page<AppNotification> & { unread: number }> {
    return this.http
      .get<Page<AppNotification> & { unread: number }>('/api/v1/notifications', {
        params: toParams(query),
      })
      .pipe(tap((result) => this.unreadCount.set(result.unread)));
  }

  /** Asks the server for the number. A failure keeps the old number, since it is not important. */
  refreshUnread(): void {
    this.http.get<{ unread: number }>('/api/v1/notifications/unread-count').subscribe({
      next: (result) => this.unreadCount.set(result.unread),
      error: () => undefined,
    });
  }

  markRead(id: string): Observable<void> {
    return this.http.post<void>(`/api/v1/notifications/${id}/read`, {});
  }

  markAllRead(): Observable<void> {
    return this.http
      .post<void>('/api/v1/notifications/read-all', {})
      .pipe(tap(() => this.unreadCount.set(0)));
  }

  /** Needs the permission audit.view. */
  auditLog(query: AuditQuery): Observable<Page<AuditEntry>> {
    return this.http.get<Page<AuditEntry>>('/api/v1/audit-logs', { params: toParams(query) });
  }

  /** The numbers of the start page. The server limits them to what the user may see. */
  dashboard(): Observable<Dashboard> {
    return this.http.get<Dashboard>('/api/v1/dashboard');
  }
}
