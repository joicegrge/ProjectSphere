import { DatePipe } from '@angular/common';
import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { ApiError } from '../../core/models/api.models';
import { Dashboard } from '../../core/models/notifications.models';
import { TASK_STATUSES } from '../../core/models/tasks.models';
import { NotificationService } from '../../core/services/notification.service';
import { SessionService } from '../../core/services/session.service';
import { PageHeader } from '../../shared/page-header/page-header';
import { StatCard } from '../../shared/stat-card/stat-card';
import { StatusBadge, humanize } from '../../shared/status-badge/status-badge';

/** Start page of organization members: numbers, late tasks, progress and recent activity. */
@Component({
  selector: 'app-workspace-home',
  imports: [DatePipe, RouterLink, PageHeader, StatCard, StatusBadge],
  templateUrl: './workspace-home.html',
  styleUrl: './workspace-home.scss',
})
export class WorkspaceHome implements OnInit {
  private readonly service = inject(NotificationService);
  private readonly user = inject(SessionService).user;

  protected readonly greeting = computed(
    () => `Welcome, ${this.user()?.fullName.split(' ')[0] ?? ''}`,
  );
  protected readonly data = signal<Dashboard | null>(null);
  protected readonly errorMessage = signal('');
  protected readonly statuses = TASK_STATUSES.map((value) => ({ value, label: humanize(value) }));

  /** Tasks that are not done yet, for the number on top. */
  protected readonly open = computed(() => {
    const counts = this.data()?.tasksByStatus;
    return counts ? this.total(counts) - (counts['done'] ?? 0) : null;
  });
  protected readonly myOpen = computed(() => {
    const counts = this.data()?.myTasksByStatus;
    return counts ? this.total(counts) - (counts['done'] ?? 0) : null;
  });
  protected readonly projectTotal = computed(() => {
    const counts = this.data()?.projectsByStatus;
    return counts ? this.total(counts) : null;
  });

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.errorMessage.set('');
    this.service.dashboard().subscribe({
      next: (data) => this.data.set(data),
      error: (error: ApiError) => this.errorMessage.set(error.message),
    });
  }

  /** The width of a bar of the task chart, as a share of all tasks. */
  protected share(status: string): number {
    const counts = this.data()?.tasksByStatus ?? {};
    const all = this.total(counts);
    return all === 0 ? 0 : Math.round(((counts[status] ?? 0) / all) * 100);
  }

  protected percent(done: number, all: number): number {
    return all === 0 ? 0 : Math.round((done / all) * 100);
  }

  protected label(action: string): string {
    return humanize(action.replace('.', ' '));
  }

  private total(counts: Record<string, number>): number {
    return Object.values(counts).reduce((sum, value) => sum + value, 0);
  }
}
