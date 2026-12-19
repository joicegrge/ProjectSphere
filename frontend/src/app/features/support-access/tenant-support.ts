import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { FormControl, ReactiveFormsModule } from '@angular/forms';

import { listLoader } from '../../core/list-loader';
import { ApiError, PageQuery, SupportGrant } from '../../core/models/api.models';
import { SupportService } from '../../core/services/support.service';
import { DataTable, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { Dialog } from '../../shared/dialog/dialog';
import { FormField } from '../../shared/form-field/form-field';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { StatusBadge } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';

type Decision = 'approve' | 'reject' | 'revoke';

/** The ways the Organization Admin can answer, with the words each one needs. */
const DECISIONS: Record<Decision, { heading: string; button: string; done: string }> = {
  approve: { heading: 'Approve support access', button: 'Approve', done: 'Access approved.' },
  reject: { heading: 'Reject this request?', button: 'Reject', done: 'Request rejected.' },
  revoke: { heading: 'End this access?', button: 'End access', done: 'Access ended.' },
};

/** Requests of platform support to look into this organization. */
@Component({
  selector: 'app-tenant-support',
  imports: [
    DatePipe,
    ReactiveFormsModule,
    PageHeader,
    DataTable,
    TableCell,
    Pagination,
    StatusBadge,
    Dialog,
    FormField,
  ],
  templateUrl: './tenant-support.html',
})
export class TenantSupport {
  private readonly support = inject(SupportService);
  private readonly toast = inject(ToastService);

  protected readonly list = listLoader<SupportGrant, PageQuery>(
    (query) => this.support.listReceived(query),
    { page: 1, pageSize: 10 },
  );

  protected readonly columns: TableColumn<SupportGrant>[] = [
    { key: 'requestedBy', label: 'Requested by', text: (grant) => grant.requestedBy },
    { key: 'reason', label: 'Reason', text: (grant) => grant.reason },
    { key: 'status', label: 'Status' },
    { key: 'createdAt', label: 'Requested' },
    { key: 'expiresAt', label: 'Access until' },
    { key: 'actions', label: 'Actions' },
  ];

  protected readonly decision = signal<{ kind: Decision; grant: SupportGrant } | null>(null);
  protected readonly busy = signal(false);
  protected readonly hours = new FormControl(4, { nonNullable: true });
  protected readonly text = computed(() => {
    const current = this.decision();
    return current ? DECISIONS[current.kind] : null;
  });

  protected ask(kind: Decision, grant: SupportGrant): void {
    this.hours.setValue(4);
    this.decision.set({ kind, grant });
  }

  protected confirm(): void {
    const current = this.decision();
    if (!current || this.busy()) {
      return;
    }
    const { kind, grant } = current;
    const request =
      kind === 'approve'
        ? this.support.approve(grant.id, Number(this.hours.value))
        : kind === 'reject'
          ? this.support.reject(grant.id)
          : this.support.revoke(grant.id);

    this.busy.set(true);
    request.subscribe({
      next: () => {
        this.busy.set(false);
        this.decision.set(null);
        this.toast.success(DECISIONS[kind].done);
        this.list.reload();
      },
      error: (error: ApiError) => {
        this.busy.set(false);
        this.decision.set(null);
        this.toast.error(error.message);
        this.list.reload(); // somebody may have changed it in the meantime
      },
    });
  }
}
