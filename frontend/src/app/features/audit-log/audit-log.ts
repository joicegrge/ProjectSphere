import { DatePipe } from '@angular/common';
import { Component, inject } from '@angular/core';

import { listLoader } from '../../core/list-loader';
import { AuditCategory, AuditEntry, AuditQuery } from '../../core/models/notifications.models';
import { NotificationService } from '../../core/services/notification.service';
import { DataTable, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { humanize } from '../../shared/status-badge/status-badge';

/** What each action code means, in words. An unknown code is shown in a readable form. */
const ACTION_LABELS: Record<string, string> = {
  'auth.login': 'Signed in',
  'auth.login_failed': 'Failed sign-in attempt',
  'auth.password_changed': 'Password changed',
  'auth.two_factor_enabled': 'Two-factor sign-in turned on',
  'auth.two_factor_disabled': 'Two-factor sign-in turned off',
  'auth.recovery_code_created': 'Recovery code created',
  'auth.password_recovered': 'Password reset with recovery code',
  'auth.logout': 'Signed out',
  'user.created': 'User created',
  'user.updated': 'User changed',
  'user.activated': 'User activated',
  'user.deactivated': 'User deactivated',
  'user.password_reset': 'Password reset',
  'organization.updated': 'Organization details changed',
  'permissions.updated': 'Role permissions changed',
  'project.created': 'Project created',
  'project.updated': 'Project changed',
  'project.deleted': 'Project deleted',
  'project.member_added': 'Member added to a project',
  'project.member_removed': 'Member removed from a project',
  'task.created': 'Task created',
  'task.updated': 'Task changed',
  'task.status_changed': 'Task status changed',
  'task.deleted': 'Task deleted',
  'comment.created': 'Comment written',
  'comment.updated': 'Comment edited',
  'comment.deleted': 'Comment deleted',
  'attachment.uploaded': 'File uploaded',
  'attachment.deleted': 'File deleted',
};

/** The history of everything that happened in the organization. */
@Component({
  selector: 'app-audit-log',
  imports: [DatePipe, PageHeader, DataTable, TableCell, Pagination],
  templateUrl: './audit-log.html',
})
export class AuditLog {
  private readonly service = inject(NotificationService);

  protected readonly list = listLoader<AuditEntry, AuditQuery>(
    (query) => this.service.auditLog(query),
    { page: 1, pageSize: 15, category: '' },
  );

  protected readonly columns: TableColumn<AuditEntry>[] = [
    { key: 'createdAt', label: 'When' },
    { key: 'action', label: 'What happened' },
    { key: 'actor', label: 'Who', text: (entry) => entry.actor },
    { key: 'ipAddress', label: 'Address', text: (entry) => entry.ipAddress },
  ];

  protected label(action: string): string {
    return ACTION_LABELS[action] ?? humanize(action.replace('.', ' '));
  }

  /** The most useful detail, such as the name of the task, in a few words. */
  protected detail(entry: AuditEntry): string {
    const details = entry.details ?? {};
    for (const key of ['task', 'project', 'name', 'fileName', 'email']) {
      const value = details[key];
      if (typeof value === 'string' && value) {
        return value;
      }
    }
    return '';
  }

  protected onCategory(event: Event): void {
    this.list.filter({ category: (event.target as HTMLSelectElement).value as AuditCategory });
  }
}
