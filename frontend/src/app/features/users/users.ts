import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';

import { listLoader } from '../../core/list-loader';
import { AccountStatus, ApiError } from '../../core/models/api.models';
import { ROLE_LABELS, Role } from '../../core/models/auth.models';
import { AdminUser, UserQuery } from '../../core/models/users.models';
import { SessionService } from '../../core/services/session.service';
import { UserService } from '../../core/services/user.service';
import { DataTable, SortState, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { StatusBadge } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';
import { ResetPasswordDialog } from './reset-password-dialog';
import { UserFormDialog } from './user-form-dialog';

/** How long to wait after the last key press before searching. */
const SEARCH_DELAY_MS = 300;

/** The people of the organization. Only the Organization Admin can open this page. */
@Component({
  selector: 'app-users',
  imports: [
    DatePipe,
    PageHeader,
    DataTable,
    TableCell,
    Pagination,
    StatusBadge,
    ConfirmDialog,
    UserFormDialog,
    ResetPasswordDialog,
  ],
  templateUrl: './users.html',
})
export class Users {
  private readonly service = inject(UserService);
  private readonly toast = inject(ToastService);
  // inject() only works while the component is being created, so the session is
  // injected here and used later inside the computed value.
  private readonly session = inject(SessionService);

  /** The administrator themself: some actions are not offered for their own row. */
  protected readonly selfId = computed(() => this.session.user()?.id);

  protected readonly list = listLoader<AdminUser, UserQuery>((query) => this.service.list(query), {
    page: 1,
    pageSize: 10,
    search: '',
    role: '',
    status: '',
    sort: 'createdAt',
    direction: 'desc',
  });

  protected readonly columns: TableColumn<AdminUser>[] = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'role', label: 'Role', sortable: true },
    { key: 'status', label: 'Status', sortable: true },
    { key: 'lastLoginAt', label: 'Last sign-in' },
    { key: 'actions', label: 'Actions' },
  ];
  protected readonly sort = computed<SortState>(() => ({
    key: this.list.query().sort,
    direction: this.list.query().direction,
  }));

  // State of the three dialogs
  protected readonly formOpen = signal(false);
  protected readonly editing = signal<AdminUser | null>(null);
  protected readonly statusChange = signal<{ user: AdminUser; status: AccountStatus } | null>(null);
  protected readonly statusBusy = signal(false);
  protected readonly resetTarget = signal<AdminUser | null>(null);

  private readonly typing = new Subject<string>();

  constructor() {
    // Searching starts shortly after the user stops typing, not on every key.
    this.typing
      .pipe(debounceTime(SEARCH_DELAY_MS), distinctUntilChanged(), takeUntilDestroyed())
      .subscribe((search) => this.list.filter({ search: search.trim() }));
  }

  /** The role in words. The table row has no type, so the role arrives as plain text. */
  protected roleLabel(role: string): string {
    return ROLE_LABELS[role as Role];
  }

  protected onSearch(event: Event): void {
    this.typing.next((event.target as HTMLInputElement).value);
  }

  protected onRoleFilter(event: Event): void {
    this.list.filter({ role: (event.target as HTMLSelectElement).value as UserQuery['role'] });
  }

  protected onStatusFilter(event: Event): void {
    this.list.filter({ status: (event.target as HTMLSelectElement).value as UserQuery['status'] });
  }

  protected onSort(sort: SortState): void {
    this.list.filter({ sort: sort.key as UserQuery['sort'], direction: sort.direction });
  }

  protected add(): void {
    this.editing.set(null);
    this.formOpen.set(true);
  }

  protected edit(user: AdminUser): void {
    this.editing.set(user);
    this.formOpen.set(true);
  }

  protected onSaved(): void {
    this.formOpen.set(false);
    this.list.reload();
  }

  /** Explains what the chosen change means for the person. */
  protected confirmText(): string {
    const change = this.statusChange();
    if (!change) {
      return '';
    }
    return change.status === 'inactive'
      ? `${change.user.fullName} will be signed out at once and cannot sign in until you activate the account again. Their work stays.`
      : `${change.user.fullName} will be able to sign in again.`;
  }

  protected applyStatusChange(): void {
    const change = this.statusChange();
    if (!change || this.statusBusy()) {
      return;
    }
    this.statusBusy.set(true);
    this.service.setStatus(change.user.id, change.status).subscribe({
      next: () => {
        this.statusBusy.set(false);
        this.statusChange.set(null);
        this.toast.success(`${change.user.fullName} is now ${change.status}.`);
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
