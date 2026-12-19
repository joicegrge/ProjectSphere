import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import {
  AbstractControl,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  ValidationErrors,
  Validators,
} from '@angular/forms';
import { forkJoin } from 'rxjs';

import { ApiError } from '../../core/models/api.models';
import {
  PRIORITIES,
  PROJECT_STATUSES,
  Person,
  Priority,
  ProjectDetail,
  ProjectStatus,
} from '../../core/models/projects.models';
import { PeopleService } from '../../core/services/people.service';
import { ProjectService } from '../../core/services/project.service';
import { SessionService } from '../../core/services/session.service';
import { Dialog } from '../../shared/dialog/dialog';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { humanize } from '../../shared/status-badge/status-badge';
import { ToastService } from '../../shared/toast/toast.service';

type FieldName =
  'name' | 'description' | 'status' | 'priority' | 'startDate' | 'endDate' | 'managerId';

/** Fails when the end date is before the start date. Empty dates are fine here. */
function endNotBeforeStart(control: AbstractControl): ValidationErrors | null {
  const start = control.parent?.get('startDate')?.value as string | undefined;
  const end = control.value as string;
  return !end || !start || end >= start ? null : { range: true };
}

/** Create a project, or edit one. The same form serves both. */
@Component({
  selector: 'app-project-form-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  templateUrl: './project-form-dialog.html',
})
export class ProjectFormDialog {
  private readonly projects = inject(ProjectService);
  private readonly people = inject(PeopleService);
  private readonly session = inject(SessionService);
  private readonly toast = inject(ToastService);

  readonly open = input(false);
  /** The project to edit, or null to create a new one. */
  readonly project = input<ProjectDetail | null>(null);
  /** Only the Organization Admin may choose another manager. */
  readonly canChooseManager = input(false);
  readonly closed = output<void>();
  readonly saved = output<ProjectDetail>();

  protected readonly isEdit = computed(() => this.project() !== null);
  protected readonly statuses = PROJECT_STATUSES.map((value) => ({
    value,
    label: humanize(value),
  }));
  protected readonly priorities = PRIORITIES.map((value) => ({ value, label: humanize(value) }));

  /** People who may manage a project. They are loaded when the dialog opens. */
  protected readonly managers = signal<Person[]>([]);
  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly form = new FormGroup({
    name: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(150)],
    }),
    description: new FormControl('', { nonNullable: true, validators: Validators.maxLength(5000) }),
    status: new FormControl<ProjectStatus>('planning', { nonNullable: true }),
    priority: new FormControl<Priority>('medium', { nonNullable: true }),
    startDate: new FormControl('', { nonNullable: true, validators: Validators.required }),
    endDate: new FormControl('', { nonNullable: true, validators: endNotBeforeStart }),
    managerId: new FormControl('', { nonNullable: true }),
  });

  constructor() {
    // Every opening starts with the values of the chosen project, or with defaults.
    effect(() => {
      if (!this.open()) {
        return;
      }
      const project = this.project();
      this.form.reset({
        name: project?.name ?? '',
        description: project?.description ?? '',
        status: project?.status ?? 'planning',
        priority: project?.priority ?? 'medium',
        startDate: project?.startDate ?? new Date().toISOString().slice(0, 10),
        endDate: project?.endDate ?? '',
        managerId: project?.manager.id ?? this.session.user()?.id ?? '',
      });
      this.errorMessage.set('');

      if (this.canChooseManager()) {
        this.loadManagers(project);
      }
    });

    // The end date is checked again whenever the start date changes.
    this.form.controls.startDate.valueChanges.subscribe(() =>
      this.form.controls.endDate.updateValueAndValidity(),
    );
  }

  /** Loads the administrators and the Project Managers, who can manage a project. */
  private loadManagers(project: ProjectDetail | null): void {
    forkJoin([
      this.people.list('', 'org_admin'),
      this.people.list('', 'project_manager'),
    ]).subscribe({
      next: ([admins, managers]) => {
        const all = [...admins, ...managers];
        // The current manager stays in the list, even if they are not active any more.
        if (project && !all.some((person) => person.id === project.manager.id)) {
          all.push(project.manager);
        }
        this.managers.set(all.sort((a, b) => a.fullName.localeCompare(b.fullName)));
      },
      error: (error: ApiError) => this.errorMessage.set(error.message),
    });
  }

  protected error(name: FieldName): string {
    return controlError(this.form.controls[name], {
      range: 'The end date cannot be before the start date.',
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
      ...value,
      name: value.name.trim(),
      description: value.description.trim(),
      // Without the right to choose, the field is not sent, and the server keeps the manager.
      managerId: this.canChooseManager() ? value.managerId : '',
    };
    const project = this.project();
    const request = project ? this.projects.update(project.id, input) : this.projects.create(input);

    this.saving.set(true);
    this.errorMessage.set('');
    request.subscribe({
      next: (saved) => {
        this.saving.set(false);
        this.toast.success(`${saved.name} was ${project ? 'updated' : 'created'}.`);
        this.saved.emit(saved);
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
