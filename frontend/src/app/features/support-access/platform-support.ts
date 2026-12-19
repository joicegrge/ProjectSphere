import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { listLoader } from '../../core/list-loader';
import { ApiError, PageQuery, SupportGrant } from '../../core/models/api.models';
import { SupportService } from '../../core/services/support.service';
import { DataTable, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { StatusBadge } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';

/** The Super Admin's own requests for access to organizations. */
@Component({
  selector: 'app-platform-support',
  imports: [
    DatePipe,
    RouterLink,
    PageHeader,
    DataTable,
    TableCell,
    Pagination,
    StatusBadge,
    ConfirmDialog,
  ],
  templateUrl: './platform-support.html',
})
export class PlatformSupport {
  private readonly support = inject(SupportService);
  private readonly toast = inject(ToastService);

  protected readonly list = listLoader<SupportGrant, PageQuery>(
    (query) => this.support.listOwn(query),
    { page: 1, pageSize: 10 },
  );

  protected readonly columns: TableColumn<SupportGrant>[] = [
    { key: 'organization', label: 'Organization', text: (grant) => grant.organization.name },
    { key: 'reason', label: 'Reason', text: (grant) => grant.reason },
    { key: 'status', label: 'Status' },
    { key: 'createdAt', label: 'Requested' },
    { key: 'expiresAt', label: 'Access until' },
    { key: 'actions', label: 'Actions' },
  ];

  protected readonly ending = signal<SupportGrant | null>(null);
  protected readonly busy = signal(false);

  protected end(): void {
    const grant = this.ending();
    if (!grant || this.busy()) {
      return;
    }
    this.busy.set(true);
    this.support.end(grant.id).subscribe({
      next: () => {
        this.busy.set(false);
        this.ending.set(null);
        this.toast.success('The request was ended.');
        this.list.reload();
      },
      error: (error: ApiError) => {
        this.busy.set(false);
        this.ending.set(null);
        this.toast.error(error.message);
        this.list.reload(); // somebody may have changed it in the meantime
      },
    });
  }
}
