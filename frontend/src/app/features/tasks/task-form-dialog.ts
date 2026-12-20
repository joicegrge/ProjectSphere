import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { catchError, distinctUntilChanged, of, switchMap } from 'rxjs';

import { ApiError } from '../../core/models/api.models';
import { PRIORITIES, Person, Priority, Project } from '../../core/models/projects.models';
import { TASK_STATUSES, Task, TaskStatus } from '../../core/models/tasks.models';
import { ProjectService } from '../../core/services/project.service';
import { TaskService } from '../../core/services/task.service';
import { Dialog } from '../../shared/dialog/dialog';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { humanize } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';

type FieldName = 'projectId' | 'title' | 'description' | 'dueDate' | 'assigneeId';

/** Create a task, or edit one. The same form serves both. */
@Component({
  selector: 'app-task-form-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  templateUrl: './task-form-dialog.html',
})
export class TaskFormDialog {
  private readonly tasks = inject(TaskService);
  private readonly projects = inject(ProjectService);
  private readonly toast = inject(ToastService);

  readonly open = input(false);
  /** The task to edit, or null to create a new one. */
  readonly task = input<Task | null>(null);
  /** When a task is created inside a project page, the project is already known. */
  readonly projectId = input<string | undefined>(undefined);
  readonly closed = output<void>();
  readonly saved = output<Task>();

  protected readonly isEdit = computed(() => this.task() !== null);
  /** The project is chosen in the form only when a task is created from a general page. */
  protected readonly chooseProject = computed(() => !this.isEdit() && !this.projectId());

  protected readonly statuses = TASK_STATUSES.map((value) => ({ value, label: humanize(value) }));
  protected readonly priorities = PRIORITIES.map((value) => ({ value, label: humanize(value) }));

  /** Projects to choose from, and the people who can take a task of the chosen project. */
  protected readonly projectOptions = signal<Project[]>([]);
  protected readonly assignees = signal<Person[]>([]);
  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly form = new FormGroup({
    projectId: new FormControl('', { nonNullable: true, validators: Validators.required }),
    title: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(200)],
    }),
    description: new FormControl('', { nonNullable: true, validators: Validators.maxLength(5000) }),
    status: new FormControl<TaskStatus>('todo', { nonNullable: true }),
    priority: new FormControl<Priority>('medium', { nonNullable: true }),
    dueDate: new FormControl('', { nonNullable: true }),
    assigneeId: new FormControl('', { nonNullable: true }),
  });

  constructor() {
    // Every opening starts with the values of the chosen task, or with defaults.
    effect(() => {
      if (!this.open()) {
        return;
      }
      const task = this.task();
      this.form.reset({
        projectId: task?.project.id ?? this.projectId() ?? '',
        title: task?.title ?? '',
        description: task?.description ?? '',
        status: task?.status ?? 'todo',
        priority: task?.priority ?? 'medium',
        dueDate: task?.dueDate ?? '',
        assigneeId: task?.assignee?.id ?? '',
      });
      this.errorMessage.set('');
      if (this.chooseProject()) {
        this.loadProjects();
      }
    });

    // The people who can take the task depend on the project, so they are loaded
    // whenever the project changes. switchMap drops the answer of an older request.
    this.form.controls.projectId.valueChanges
      .pipe(
        distinctUntilChanged(),
        switchMap((id) => (id ? this.projects.get(id).pipe(catchError(() => of(null))) : of(null))),
        takeUntilDestroyed(),
      )
      .subscribe((project) => {
        const people = project ? [project.manager, ...project.members] : [];
        this.assignees.set(people);
        // Somebody who is not part of the new project cannot keep the task.
        const chosen = this.form.controls.assigneeId;
        if (chosen.value && !people.some((person) => person.id === chosen.value)) {
          chosen.setValue('');
        }
      });
  }

  private loadProjects(): void {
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
      .subscribe({
        next: (page) => this.projectOptions.set(page.items),
        error: (error: ApiError) => this.errorMessage.set(error.message),
      });
  }

  protected error(name: FieldName): string {
    return controlError(this.form.controls[name], {
      required: name === 'projectId' ? 'Choose a project.' : 'This field is required.',
    });
  }

  protected save(): void {
    if (this.saving()) {
      return;
    }
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    const value = this.form.getRawValue();
    const input = {
      title: value.title.trim(),
      description: value.description.trim(),
      status: value.status,
      priority: value.priority,
      dueDate: value.dueDate,
      assigneeId: value.assigneeId,
    };
    const task = this.task();
    const request = task
      ? this.tasks.update(task.id, input)
      : this.tasks.create(value.projectId, input);

    this.saving.set(true);
    this.errorMessage.set('');
    request.subscribe({
      next: (saved) => {
        this.saving.set(false);
        this.toast.success(`${saved.title} was ${task ? 'updated' : 'created'}.`);
        this.saved.emit(saved);
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
