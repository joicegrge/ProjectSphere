import { Component, effect, inject, input, output, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { AdminUser } from '../../core/models/users.models';
import { UserService } from '../../core/services/user.service';
import { Dialog } from '../../shared/dialog/dialog';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { ToastService } from '../../shared/toast/toast.service';

/** At least one letter and one number. The length is checked separately. */
const PASSWORD_PATTERN = /^(?=.*\p{L})(?=.*\d).+$/u;

/** Sets a new temporary password for a user who forgot theirs. */
@Component({
  selector: 'app-reset-password-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  template: `
    <app-dialog
      heading="Reset password"
      [open]="user() !== null"
      [busy]="saving()"
      (closed)="closed.emit()"
    >
      <p class="dialog-text">
        {{ user()?.fullName }} will be signed out everywhere and must use the new password. Tell
        them the password in person.
      </p>
      <form novalidate [formGroup]="form" (ngSubmit)="save()">
        @if (errorMessage()) {
          <p class="alert alert--error" role="alert">{{ errorMessage() }}</p>
        }
        <app-form-field
          label="New temporary password"
          for="reset-password"
          hint="At least 8 characters, with a letter and a number."
          [error]="error()"
        >
          <input
            class="field__input"
            id="reset-password"
            type="password"
            autocomplete="new-password"
            formControlName="password"
            [attr.aria-invalid]="!!error()"
            [attr.aria-describedby]="error() ? 'reset-password-error' : null"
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
export class ResetPasswordDialog {
  private readonly users = inject(UserService);
  private readonly toast = inject(ToastService);

  /** The dialog is open while a user is chosen. */
  readonly user = input<AdminUser | null>(null);
  readonly closed = output<void>();
  readonly done = output<void>();

  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly form = new FormGroup({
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
    effect(() => {
      if (this.user()) {
        this.form.reset();
        this.errorMessage.set('');
      }
    });
  }

  protected error(): string {
    return controlError(this.form.controls.password, {
      pattern: 'Use at least one letter and one number.',
      minlength: 'Use at least 8 characters.',
    });
  }

  protected save(): void {
    const user = this.user();
    if (!user || this.saving()) {
      return;
    }
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.errorMessage.set('');
    this.users.resetPassword(user.id, this.form.controls.password.value).subscribe({
      next: () => {
        this.saving.set(false);
        this.toast.success(`The password of ${user.fullName} was changed.`);
        this.done.emit();
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
