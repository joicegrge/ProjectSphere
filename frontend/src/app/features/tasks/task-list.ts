import { DatePipe } from '@angular/common';
import { Component, OnInit, computed, inject, input, output, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';

import { listLoader } from '../../core/list-loader';
import { ApiError } from '../../core/models/api.models';
import { PRIORITIES, Project } from '../../core/models/projects.models';
import { TASK_STATUSES, Task, TaskQuery, TaskStatus } from '../../core/models/tasks.models';
import { ProjectService } from '../../core/services/project.service';
import { SessionService } from '../../core/services/session.service';
import { TaskService } from '../../core/services/task.service';
import { DataTable, SortState, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { Pagination } from '../../shared/pagination/pagination';
import { StatusBadge, humanize } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';
import { TaskFormDialog } from './task-form-dialog';

/** How long to wait after the last key press before searching. */
const SEARCH_DELAY_MS = 300;

/**
 * A list of tasks with search, filters, sorting and paging. Three pages use it:
 *  - Tasks: every task the user may see
 *  - My tasks (mine): only the tasks assigned to the user
 *  - a project page (projectId): only the tasks of that project
 * The backend decides which tasks the user may see, and which buttons they get.
 */
@Component({
  selector: 'app-task-list',
  imports: [
    DatePipe,
    RouterLink,
    DataTable,
    TableCell,
    Pagination,
    StatusBadge,
    ConfirmDialog,
    TaskFormDialog,
  ],
  templateUrl: './task-list.html',
})
export class TaskList implements OnInit {
  private readonly service = inject(TaskService);
  private readonly projects = inject(ProjectService);
  private readonly toast = inject(ToastService);
  // inject() only works while the component is created, so it is done here.
  private readonly session = inject(SessionService);

  /** Show only the tasks assigned to the user. */
  readonly mine = input(false);
  /** Show only the tasks of this project. */
  readonly projectId = input<string | undefined>(undefined);
  /** Something changed, so that the page around the list can refresh its numbers. */
  readonly changed = output<void>();

  protected readonly statuses = TASK_STATUSES.map((value) => ({ value, label: humanize(value) }));
  protected readonly priorities = PRIORITIES.map((value) => ({ value, label: humanize(value) }));

  // The inputs are not known while the component is created, so the list starts in ngOnInit.
  protected readonly list = listLoader<Task, TaskQuery>(
    (query) => this.service.list(query),
    {
      page: 1,
      pageSize: 10,
      search: '',
      status: '',
      priority: '',
      projectId: '',
      mine: false,
      overdue: false,
      sort: 'createdAt',
      direction: 'desc',
    },
    { autoLoad: false },
  );

  /** Only the columns that make sense here: a project page needs no project column. */
  protected readonly columns = computed<TableColumn<Task>[]>(() => {
    const columns: TableColumn<Task>[] = [{ key: 'title', label: 'Task', sortable: true }];
    if (!this.projectId()) {
      columns.push({ key: 'project', label: 'Project', text: (task) => task.project.name });
    }
    columns.push(
      { key: 'status', label: 'Status', sortable: true },
      { key: 'priority', label: 'Priority', sortable: true },
    );
    if (!this.mine()) {
      columns.push({
        key: 'assignee',
        label: 'Assigned to',
        text: (task) => task.assignee?.fullName ?? '',
      });
    }
    columns.push(
      { key: 'dueDate', label: 'Due', sortable: true },
      { key: 'actions', label: 'Actions' },
    );
    return columns;
  });
  protected readonly sort = computed<SortState>(() => ({
    key: this.list.query().sort,
    direction: this.list.query().direction,
  }));

  /** New tasks are created in a project, so "My tasks" has no such button. */
  protected readonly canCreate = computed(() => !this.mine() && this.session.can('task.create'));
  /** Projects for the filter. Not needed when the list belongs to one project. */
  protected readonly projectOptions = signal<Project[]>([]);

  protected readonly formOpen = signal(false);
  protected readonly editing = signal<Task | null>(null);
  protected readonly deleting = signal<Task | null>(null);
  protected readonly deleteBusy = signal(false);

  private readonly typing = new Subject<string>();

  constructor() {
    // Searching starts shortly after the user stops typing, not on every key.
    this.typing
      .pipe(debounceTime(SEARCH_DELAY_MS), distinctUntilChanged(), takeUntilDestroyed())
      .subscribe((search) => this.list.filter({ search: search.trim() }));
  }

  ngOnInit(): void {
    this.list.filter({ mine: this.mine(), projectId: this.projectId() ?? '' });
    if (!this.projectId() && !this.mine()) {
      this.projects
        .list({
          page: 1,
          pageSize: 100,
          search: '',
          status: '',
          priority: '',
          sort: 'name',
          direction: 'asc',
        })
        .subscribe({ next: (page) => this.projectOptions.set(page.items), error: () => undefined });
    }
  }

  protected onSearch(event: Event): void {
    this.typing.next((event.target as HTMLInputElement).value);
  }

  protected onFilter(key: 'status' | 'priority' | 'projectId', event: Event): void {
    this.list.filter({ [key]: (event.target as HTMLSelectElement).value } as Partial<TaskQuery>);
  }

  protected onOverdue(event: Event): void {
    this.list.filter({ overdue: (event.target as HTMLInputElement).checked });
  }

  protected onSort(sort: SortState): void {
    this.list.filter({ sort: sort.key as TaskQuery['sort'], direction: sort.direction });
  }

  protected add(): void {
    this.editing.set(null);
    this.formOpen.set(true);
  }

  protected edit(task: Task): void {
    this.editing.set(task);
    this.formOpen.set(true);
  }

  protected onSaved(): void {
    this.formOpen.set(false);
    this.refresh();
  }

  /** Changes the status from the list. The server decides whether it is allowed. */
  protected changeStatus(task: Task, event: Event): void {
    const status = (event.target as HTMLSelectElement).value as TaskStatus;
    this.service.setStatus(task.id, status).subscribe({
      next: () => {
        this.toast.success(`${task.title} is now ${humanize(status).toLowerCase()}.`);
        this.refresh();
      },
      error: (error: ApiError) => {
        this.toast.error(error.message);
        this.list.reload(); // puts the selection back to what the server has
      },
    });
  }

  protected deleteTask(): void {
    const task = this.deleting();
    if (!task || this.deleteBusy()) {
      return;
    }
    this.deleteBusy.set(true);
    this.service.delete(task.id).subscribe({
      next: () => {
        this.deleteBusy.set(false);
        this.deleting.set(null);
        this.toast.success(`${task.title} was deleted.`);
        this.refresh();
      },
      error: (error: ApiError) => {
        this.deleteBusy.set(false);
        this.deleting.set(null);
        this.toast.error(error.message);
        this.list.reload();
      },
    });
  }

  private refresh(): void {
    this.list.reload();
    this.changed.emit();
  }
}
