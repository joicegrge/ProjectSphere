import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { ROLE_LABELS, TENANT_ROLES } from '../../core/models/auth.models';
import { AdminUser, TenantRole } from '../../core/models/users.models';
import { UserService } from '../../core/services/user.service';
import { Dialog } from '../../shared/dialog/dialog';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { ToastService } from '../../shared/toast/toast.service';

type FieldName = 'fullName' | 'email' | 'role' | 'jobTitle' | 'phone' | 'password';

/** At least one letter and one number. The length is checked separately. */
const PASSWORD_PATTERN = /^(?=.*\p{L})(?=.*\d).+$/u;

/** Add a user, or edit one. The same form serves both. */
@Component({
  selector: 'app-user-form-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  templateUrl: './user-form-dialog.html',
})
export class UserFormDialog {
  private readonly users = inject(UserService);
  private readonly toast = inject(ToastService);

  readonly open = input(false);
  /** The user to edit, or null to add a new one. */
  readonly user = input<AdminUser | null>(null);
  /** The logged-in administrator, who may not change their own role. */
  readonly selfId = input<string | undefined>(undefined);
  readonly closed = output<void>();
  readonly saved = output<void>();

  protected readonly isEdit = computed(() => this.user() !== null);
  protected readonly isSelf = computed(() => this.user()?.id === this.selfId());
  protected readonly roleOptions = (TENANT_ROLES as readonly TenantRole[]).map((value) => ({
    value,
    label: ROLE_LABELS[value],
  }));

  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly form = new FormGroup({
    fullName: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(100)],
    }),
    email: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email, Validators.maxLength(254)],
    }),
    role: new FormControl<TenantRole>('team_member', { nonNullable: true }),
    jobTitle: new FormControl('', { nonNullable: true, validators: Validators.maxLength(100) }),
    phone: new FormControl('', { nonNullable: true, validators: Validators.maxLength(30) }),
    password: new FormControl('', {
      nonNullable: true,
      validators: [
        Validators.required,
        Validators.minLength(8),
        Validators.pattern(PASSWORD_PATTERN),
      ],
    }),
  });

  constructor() {
    // Every opening starts with the values of the chosen user, or an empty form.
    effect(() => {
      if (!this.open()) {
        return;
      }
      const user = this.user();
      this.form.controls.role.enable();
      this.form.controls.password.enable();
      this.form.reset({
        fullName: user?.fullName ?? '',
        email: user?.email ?? '',
        role: (user?.role as TenantRole | undefined) ?? 'team_member',
        jobTitle: user?.jobTitle ?? '',
        phone: user?.phone ?? '',
        password: '',
      });
      this.errorMessage.set('');

      // A password is only set when adding. Editing leaves it alone.
      if (user) {
        this.form.controls.password.disable();
      }
      // Lowering your own role could leave the organization without an administrator.
      if (this.isSelf()) {
        this.form.controls.role.disable();
      }
    });
  }

  protected error(name: FieldName): string {
    return controlError(this.form.controls[name], {
      pattern: 'Use at least one letter and one number.',
      minlength: 'Use at least 8 characters.',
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

    // Disabled controls are not in form.value, so the raw value is used.
    const value = this.form.getRawValue();
    const details = {
      fullName: value.fullName.trim(),
      email: value.email.trim(),
      role: value.role,
      jobTitle: value.jobTitle.trim(),
      phone: value.phone.trim(),
    };
    const user = this.user();
    const request = user
      ? this.users.update(user.id, details)
      : this.users.create({ ...details, password: value.password });

    this.saving.set(true);
    this.errorMessage.set('');
    request.subscribe({
      next: (saved) => {
        this.saving.set(false);
        this.toast.success(`${saved.fullName} was ${user ? 'updated' : 'added'}.`);
        this.saved.emit();
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
