import { Component, effect, inject, input, output, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError, Tenant, TenantAdmin } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { Dialog } from '../../shared/dialog/dialog';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { ToastService } from '../../shared/toast/toast.service';

/** At least one letter and one number. The length is checked separately. */
const PASSWORD_PATTERN = /^(?=.*\p{L})(?=.*\d).+$/u;

/** Gives an Organization Admin who forgot the password a new temporary one. */
@Component({
  selector: 'app-reset-admin-password-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  template: `
    <app-dialog
      heading="Reset administrator password"
      [open]="organization() !== null"
      [busy]="saving()"
      (closed)="closed.emit()"
    >
      <p class="dialog-text">
        The administrator of {{ organization()?.name }} will be signed out everywhere. Give them the
        temporary password and ask them to change it after signing in.
      </p>
      <form novalidate [formGroup]="form" (ngSubmit)="save()">
        @if (errorMessage()) {
          <p class="alert alert--error" role="alert">{{ errorMessage() }}</p>
        }
        <app-form-field label="Administrator" for="reset-admin" [error]="error('adminId')">
          <select class="field__input" id="reset-admin" formControlName="adminId">
            @for (admin of admins(); track admin.id) {
              <option [value]="admin.id">{{ admin.fullName }} ({{ admin.email }})</option>
            }
          </select>
        </app-form-field>
        <app-form-field
          label="New temporary password"
          for="reset-admin-password"
          hint="At least 8 characters, with a letter and a number."
          [error]="error('password')"
        >
          <input
            class="field__input"
            id="reset-admin-password"
            type="password"
            autocomplete="new-password"
            formControlName="password"
            [attr.aria-invalid]="!!error('password')"
          />
        </app-form-field>
        <div class="form-actions">
          <button
            class="button button--secondary"
            type="button"
            [disabled]="saving()"
            (click)="closed.emit()"
          >
            Cancel
          </button>
          <button class="button button--primary" type="submit" [disabled]="saving()">
            {{ saving() ? 'Saving…' : 'Reset password' }}
          </button>
        </div>
      </form>
    </app-dialog>
  `,
})
export class ResetAdminPasswordDialog {
  private readonly platform = inject(PlatformService);
  private readonly toast = inject(ToastService);

  /** The dialog is open while an organization is chosen. */
  readonly organization = input<Tenant | null>(null);
  readonly closed = output<void>();

  protected readonly admins = signal<TenantAdmin[]>([]);
  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly form = new FormGroup({
    adminId: new FormControl('', { nonNullable: true, validators: Validators.required }),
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
    // Each time the dialog opens: an empty form and the current administrators.
    effect((onCleanup) => {
      const organization = this.organization();
      this.form.reset();
      this.errorMessage.set('');
      this.admins.set([]);
      if (!organization) {
        return;
      }
      const request = this.platform.listAdmins(organization.id).subscribe({
        next: (admins) => {
          this.admins.set(admins);
          this.form.controls.adminId.setValue(admins[0]?.id ?? '');
          if (admins.length === 0) {
            this.errorMessage.set('This organization has no active administrator.');
          }
        },
        error: (error: ApiError) => this.errorMessage.set(error.message),
      });
      onCleanup(() => request.unsubscribe());
    });
  }

  protected error(name: 'adminId' | 'password'): string {
    return controlError(this.form.controls[name], {
      required: name === 'adminId' ? 'Choose an administrator.' : 'This field is required.',
      pattern: 'Use at least one letter and one number.',
      minlength: 'Use at least 8 characters.',
    });
  }

  protected save(): void {
    const organization = this.organization();
    if (!organization || this.saving()) {
      return;
    }
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.errorMessage.set('');
    const { adminId, password } = this.form.getRawValue();
    this.platform.resetAdminPassword(organization.id, adminId, password).subscribe({
      next: () => {
        this.saving.set(false);
        this.toast.success('The administrator password was changed.');
        this.closed.emit();
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
