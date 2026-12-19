import { DatePipe } from '@angular/common';
import { Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';

import { listLoader } from '../../core/list-loader';
import {
  PRIORITIES,
  PROJECT_STATUSES,
  Project,
  ProjectDetail,
  ProjectQuery,
} from '../../core/models/projects.models';
import { SessionService } from '../../core/services/session.service';
import { ProjectService } from '../../core/services/project.service';
import { DataTable, SortState, TableCell, TableColumn } from '../../shared/data-table/data-table';
import { PageHeader } from '../../shared/page-header/page-header';
import { Pagination } from '../../shared/pagination/pagination';
import { StatusBadge, humanize } from '../../shared/status-badge/status-badge';
import { ProjectFormDialog } from './project-form-dialog';

/** How long to wait after the last key press before searching. */
const SEARCH_DELAY_MS = 300;

/**
 * The projects that the user may see. The backend decides which ones: the Organization
 * Admin sees all of them, everybody else the projects they manage or belong to.
 */
@Component({
  selector: 'app-projects',
  imports: [
    DatePipe,
    RouterLink,
    PageHeader,
    DataTable,
    TableCell,
    Pagination,
    StatusBadge,
    ProjectFormDialog,
  ],
  templateUrl: './projects.html',
})
export class Projects {
  private readonly service = inject(ProjectService);
  private readonly router = inject(Router);
  // inject() only works while the component is created, so it is done here.
  private readonly session = inject(SessionService);

  protected readonly statuses = PROJECT_STATUSES.map((value) => ({
    value,
    label: humanize(value),
  }));
  protected readonly priorities = PRIORITIES.map((value) => ({ value, label: humanize(value) }));

  protected readonly list = listLoader<Project, ProjectQuery>((query) => this.service.list(query), {
    page: 1,
    pageSize: 10,
    search: '',
    status: '',
    priority: '',
    sort: 'createdAt',
    direction: 'desc',
  });

  protected readonly columns: TableColumn<Project>[] = [
    { key: 'name', label: 'Project', sortable: true },
    { key: 'status', label: 'Status', sortable: true },
    { key: 'priority', label: 'Priority', sortable: true },
    { key: 'startDate', label: 'Dates', sortable: true },
    { key: 'progress', label: 'Progress' },
  ];
  protected readonly sort = computed<SortState>(() => ({
    key: this.list.query().sort,
    direction: this.list.query().direction,
  }));

  /** Creating is offered only with the permission. The backend checks it again. */
  protected readonly canCreate = computed(() => this.session.can('project.create'));
  protected readonly isAdmin = computed(() => this.session.user()?.role === 'org_admin');
  protected readonly formOpen = signal(false);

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
      status: (event.target as HTMLSelectElement).value as ProjectQuery['status'],
    });
  }

  protected onPriorityFilter(event: Event): void {
    this.list.filter({
      priority: (event.target as HTMLSelectElement).value as ProjectQuery['priority'],
    });
  }

  protected onSort(sort: SortState): void {
    this.list.filter({ sort: sort.key as ProjectQuery['sort'], direction: sort.direction });
  }

  /** After creating, the new project opens, so that members can be added at once. */
  protected onCreated(project: ProjectDetail): void {
    this.formOpen.set(false);
    void this.router.navigate(['/workspace/projects', project.id]);
  }

  /** Percent of the tasks that are done. */
  protected percent(project: Project): number {
    return project.taskCount === 0 ? 0 : Math.round((project.doneCount / project.taskCount) * 100);
  }
}
