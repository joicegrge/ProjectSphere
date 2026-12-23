import { DatePipe } from '@angular/common';
import { Component, inject } from '@angular/core';

import { listLoader } from '../../core/list-loader';
import { ActivityCategory, ActivityEntry, ActivityQuery } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { DataTable, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { humanize } from '../../shared/status-badge/status-badge';

/** What each action code means, in words. */
const ACTION_LABELS: Record<string, string> = {
  'tenant.created': 'Organization registered',
  'tenant.activated': 'Organization activated',
  'tenant.deactivated': 'Organization deactivated',
  'auth.login': 'Signed in',
  'auth.login_failed': 'Failed sign-in attempt',
  'auth.password_changed': 'Password changed',
  'auth.two_factor_enabled': 'Two-factor sign-in turned on',
  'auth.two_factor_disabled': 'Two-factor sign-in turned off',
  'auth.recovery_code_created': 'Recovery code created',
  'auth.password_recovered': 'Password reset with recovery code',
  'auth.logout': 'Signed out',
  'support.requested': 'Support access requested',
  'support.approved': 'Support access approved',
  'support.rejected': 'Support access rejected',
  'support.revoked': 'Support access ended by the organization',
  'support.ended': 'Support access ended by support',
  'support.viewed': 'Organization viewed by support',
  'settings.updated': 'Platform settings changed',
};

/** The platform's activity history. Business work of organizations is not part of it. */
@Component({
  selector: 'app-activity',
  imports: [DatePipe, PageHeader, DataTable, TableCell, Pagination],
  templateUrl: './activity.html',
})
export class Activity {
  private readonly platform = inject(PlatformService);

  protected readonly list = listLoader<ActivityEntry, ActivityQuery>(
    (query) => this.platform.listActivity(query),
    { page: 1, pageSize: 15, category: '' },
  );

  protected readonly columns: TableColumn<ActivityEntry>[] = [
    { key: 'createdAt', label: 'When' },
    { key: 'action', label: 'What happened' },
    { key: 'actor', label: 'Who', text: (entry) => entry.actor },
    { key: 'organization', label: 'Organization', text: (entry) => entry.organization },
  ];

  protected label(action: string): string {
    return ACTION_LABELS[action] ?? humanize(action.replace('.', ' '));
  }

  protected onCategory(event: Event): void {
    this.list.filter({
      category: (event.target as HTMLSelectElement).value as ActivityCategory | '',
    });
  }
}
