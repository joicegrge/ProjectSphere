import { DatePipe } from '@angular/common';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';

import { ApiError } from '../../core/models/api.models';
import { ROLE_LABELS } from '../../core/models/auth.models';
import { TASK_STATUSES, Task, TaskStatus } from '../../core/models/tasks.models';
import { TaskService } from '../../core/services/task.service';
import { ConfirmDialog } from '../../shared/dialog/confirm-dialog';
import { PageHeader } from '../../shared/page-header/page-header';
import { StatusBadge, humanize } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';
import { TaskComments } from './task-comments';
import { TaskFiles } from './task-files';
import { TaskFormDialog } from './task-form-dialog';

/** One task: its details, and the actions that the user may do with it. */
@Component({
  selector: 'app-task-detail',
  imports: [
    DatePipe,
    RouterLink,
    PageHeader,
    StatusBadge,
    ConfirmDialog,
    TaskFormDialog,
    TaskComments,
    TaskFiles,
  ],
  templateUrl: './task-detail.html',
  styleUrl: './task-detail.scss',
})
export class TaskDetailPage implements OnInit {
  private readonly tasks = inject(TaskService);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);

  /** The ID of the task. The router fills it in from the address. */
  readonly id = input.required<string>();

  protected readonly roleLabels = ROLE_LABELS;
  protected readonly statuses = TASK_STATUSES.map((value) => ({ value, label: humanize(value) }));

  protected readonly task = signal<Task | null>(null);
  protected readonly loading = signal(true);
  protected readonly errorMessage = signal('');
  protected readonly formOpen = signal(false);
  protected readonly deleteOpen = signal(false);
  protected readonly deleting = signal(false);

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.errorMessage.set('');
    this.tasks.get(this.id()).subscribe({
      next: (task) => {
        this.task.set(task);
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.errorMessage.set(error.message);
        this.loading.set(false);
      },
    });
  }

  protected onEdited(task: Task): void {
    this.formOpen.set(false);
    this.task.set(task);
  }

  protected changeStatus(event: Event): void {
    const task = this.task();
    if (!task) {
      return;
    }
    const status = (event.target as HTMLSelectElement).value as TaskStatus;
    this.tasks.setStatus(task.id, status).subscribe({
      next: (updated) => {
        this.task.set(updated);
        this.toast.success(`The task is now ${humanize(status).toLowerCase()}.`);
      },
      error: (error: ApiError) => {
        this.toast.error(error.message);
        this.load(); // shows what the server really has
      },
    });
  }

  protected deleteTask(): void {
    const task = this.task();
    if (!task || this.deleting()) {
      return;
    }
    this.deleting.set(true);
    this.tasks.delete(task.id).subscribe({
      next: () => {
        this.toast.success(`${task.title} was deleted.`);
        void this.router.navigateByUrl('/workspace/tasks');
      },
      error: (error: ApiError) => {
        this.deleting.set(false);
        this.deleteOpen.set(false);
        this.toast.error(error.message);
      },
    });
  }
}
