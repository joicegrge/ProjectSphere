import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';

import { listLoader } from '../../core/list-loader';
import { AccountStatus, ApiError, Tenant, TenantQuery } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { DataTable, SortState, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { StatusBadge } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';
import { RequestSupportDialog } from '../support-access/request-support-dialog';
import { RegisterOrganizationDialog } from './register-organization-dialog';
import { ResetAdminPasswordDialog } from './reset-admin-password-dialog';

/** How long to wait after the last key press before searching. */
const SEARCH_DELAY_MS = 300;

/** List of all organizations, with search, filter, sorting and paging. */
@Component({
  selector: 'app-organizations',
  imports: [
    DatePipe,
    PageHeader,
    DataTable,
    TableCell,
    Pagination,
    StatusBadge,
    ConfirmDialog,
    RegisterOrganizationDialog,
    RequestSupportDialog,
    ResetAdminPasswordDialog,
  ],
  templateUrl: './organizations.html',
})
export class Organizations {
  private readonly platform = inject(PlatformService);
  private readonly toast = inject(ToastService);

  protected readonly list = listLoader<Tenant, TenantQuery>(
    (query) => this.platform.listTenants(query),
    { page: 1, pageSize: 10, search: '', status: '', sort: 'createdAt', direction: 'desc' },
  );

  protected readonly columns: TableColumn<Tenant>[] = [
    { key: 'name', label: 'Organization', sortable: true },
    { key: 'contact', label: 'Contact' },
    { key: 'status', label: 'Status', sortable: true },
    { key: 'createdAt', label: 'Registered', sortable: true },
    { key: 'actions', label: 'Actions' },
  ];
  protected readonly sort = computed<SortState>(() => ({
    key: this.list.query().sort,
    direction: this.list.query().direction,
  }));

  // State of the three dialogs
  protected readonly registerOpen = signal(false);
  protected readonly statusChange = signal<{ tenant: Tenant; status: AccountStatus } | null>(null);
  protected readonly statusBusy = signal(false);
  protected readonly supportTarget = signal<Tenant | null>(null);
  protected readonly resetTarget = signal<Tenant | null>(null);

  private readonly typing = new Subject<string>();

  constructor() {
    // Searching starts shortly after the user stops typing, not on every key.
    this.typing
      .pipe(debounceTime(SEARCH_DELAY_MS), distinctUntilChanged(), takeUntilDestroyed())
      .subscribe((search) => this.list.filter({ search: search.trim() }));
  }

  protected onSearch(event: Event): void {
    this.typing.next((event.target as HTMLInputElement).value);
  }

  protected onStatusFilter(event: Event): void {
    this.list.filter({
      status: (event.target as HTMLSelectElement).value as TenantQuery['status'],
    });
  }

  protected onSort(sort: SortState): void {
    this.list.filter({ sort: sort.key as TenantQuery['sort'], direction: sort.direction });
  }

  protected onRegistered(): void {
    this.registerOpen.set(false);
    this.list.reload();
  }

  /** Explains what the chosen change means for the people of the organization. */
  protected confirmText(): string {
    const change = this.statusChange();
    if (!change) {
      return '';
    }
    return change.status === 'inactive'
      ? `Everybody in ${change.tenant.name} will be signed out and cannot sign in until you activate the organization again. No data is deleted.`
      : `The people of ${change.tenant.name} will be able to sign in again.`;
  }

  protected applyStatusChange(): void {
    const change = this.statusChange();
    if (!change || this.statusBusy()) {
      return;
    }
    this.statusBusy.set(true);
    this.platform.setTenantStatus(change.tenant.id, change.status).subscribe({
      next: () => {
        this.statusBusy.set(false);
        this.statusChange.set(null);
        this.toast.success(`${change.tenant.name} is now ${change.status}.`);
        this.list.reload();
      },
      error: (error: ApiError) => {
        this.statusBusy.set(false);
        this.statusChange.set(null);
        this.toast.error(error.message);
      },
    });
  }
}
