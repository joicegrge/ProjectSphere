import { Component, computed, effect, inject, signal } from '@angular/core';
import {
  AbstractControl,
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  ValidationErrors,
  Validators,
} from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { ROLE_LABELS } from '../../core/models/auth.models';
import { AccountService } from '../../core/services/account.service';
import { SessionService } from '../../core/services/session.service';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { PageHeader } from '../../shared/page-header/page-header';
import { ToastService } from '../../shared/toast/toast.service';

type DetailsField = 'fullName' | 'jobTitle' | 'phone';
type PasswordField = 'currentPassword' | 'newPassword' | 'confirmPassword';

/** At least one letter and one number. The length is checked separately. */
const PASSWORD_PATTERN = /^(?=.*\p{L})(?=.*\d).+$/u;

/** Fails when the field differs from the new password next to it. */
function sameAsNewPassword(control: AbstractControl): ValidationErrors | null {
  return control.value === control.parent?.get('newPassword')?.value ? null : { mismatch: true };
}

/** The logged-in user's own details and password, for both areas. */
@Component({
  selector: 'app-profile',
  imports: [ReactiveFormsModule, PageHeader, FormField],
  templateUrl: './profile.html',
  styleUrl: './profile.scss',
})
export class Profile {
  private readonly account = inject(AccountService);
  private readonly toast = inject(ToastService);

  protected readonly user = inject(SessionService).user;
  protected readonly roleLabels = ROLE_LABELS;

  // --- Details ---
  protected readonly savingDetails = signal(false);
  protected readonly detailsError = signal('');
  protected readonly detailsForm = new FormGroup({
    fullName: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(100)],
    }),
    jobTitle: new FormControl('', { nonNullable: true, validators: Validators.maxLength(100) }),
    phone: new FormControl('', { nonNullable: true, validators: Validators.maxLength(30) }),
  });

  // --- Password ---
  protected readonly savingPassword = signal(false);
  protected readonly passwordError = signal('');
  protected readonly passwordForm = new FormGroup({
    currentPassword: new FormControl('', { nonNullable: true, validators: Validators.required }),
    newPassword: new FormControl('', {
      nonNullable: true,
      validators: [
        Validators.required,
        Validators.minLength(8),
        Validators.pattern(PASSWORD_PATTERN),
      ],
    }),
    confirmPassword: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, sameAsNewPassword],
    }),
  });

  // --- Recovery code, for administrators only ---
  protected readonly canRecover = computed(() => {
    const role = this.user()?.role;
    return role === 'org_admin' || role === 'super_admin';
  });
  protected readonly creatingCode = signal(false);
  protected readonly codeError = signal('');
  /** The new code. It is only kept while this page is open. */
  protected readonly recoveryCode = signal('');
  protected readonly codeForm = new FormGroup({
    currentPassword: new FormControl('', { nonNullable: true, validators: Validators.required }),
  });

  protected codeMessage(): string {
    return controlError(this.codeForm.controls.currentPassword);
  }

  protected createCode(): void {
    if (this.creatingCode()) {
      return;
    }
    if (this.codeForm.invalid) {
      this.codeForm.markAllAsTouched();
      return;
    }

    this.creatingCode.set(true);
    this.codeError.set('');
    this.account.createRecoveryCode(this.codeForm.getRawValue().currentPassword).subscribe({
      next: ({ code }) => {
        this.creatingCode.set(false);
        this.codeForm.reset();
        this.recoveryCode.set(code);
      },
      error: (error: ApiError) => {
        this.creatingCode.set(false);
        this.codeError.set(applyServerErrors(this.codeForm, error));
      },
    });
  }

  // --- Two-factor sign-in ---
  protected readonly twoFactorOn = computed(() => !!this.user()?.twoFactorEnabled);
  /** The key for the authenticator app, while the setup is open. */
  protected readonly setup = signal<{ secret: string; uri: string } | null>(null);
  protected readonly savingTwoFactor = signal(false);
  protected readonly twoFactorError = signal('');
  protected readonly twoFactorForm = new FormGroup({
    currentPassword: new FormControl('', { nonNullable: true }),
    code: new FormControl('', { nonNullable: true }),
  });

  protected twoFactorMessage(name: 'currentPassword' | 'code'): string {
    return controlError(this.twoFactorForm.controls[name]);
  }

  /** One button: it turns it off, confirms the setup, or starts the setup. */
  protected submitTwoFactor(): void {
    if (this.savingTwoFactor()) {
      return;
    }
    this.savingTwoFactor.set(true);
    this.twoFactorError.set('');
    const { currentPassword, code } = this.twoFactorForm.getRawValue();
    const failed = (error: ApiError) => {
      this.savingTwoFactor.set(false);
      this.twoFactorError.set(applyServerErrors(this.twoFactorForm, error));
    };

    if (this.twoFactorOn()) {
      this.account.disableTwoFactor(currentPassword, code).subscribe({ error: failed });
    } else if (this.setup()) {
      this.account.enableTwoFactor(code).subscribe({ error: failed });
    } else {
      this.account.setupTwoFactor(currentPassword).subscribe({
        next: (setup) => {
          this.savingTwoFactor.set(false);
          this.twoFactorForm.reset();
          this.setup.set(setup);
        },
        error: failed,
      });
    }
  }

  constructor() {
    // Fill the form once the user is known. Saving updates the user, which is a
    // different object, so the form is only reset when it has not been touched.
    effect(() => {
      const user = this.user();
      if (user && this.detailsForm.pristine) {
        this.detailsForm.reset({
          fullName: user.fullName,
          jobTitle: user.jobTitle,
          phone: user.phone,
        });
      }
    });

    // The confirmation is checked again whenever the new password changes.
    this.passwordForm.controls.newPassword.valueChanges.subscribe(() =>
      this.passwordForm.controls.confirmPassword.updateValueAndValidity(),
    );
  }

  protected detailsMessage(name: DetailsField): string {
    return controlError(this.detailsForm.controls[name]);
  }

  protected passwordMessage(name: PasswordField): string {
    return controlError(this.passwordForm.controls[name], {
      required:
        name === 'confirmPassword' ? 'Enter the new password again.' : 'This field is required.',
      pattern: 'Use at least one letter and one number.',
      minlength: 'Use at least 8 characters.',
      mismatch: 'The passwords do not match.',
    });
  }

  protected saveDetails(): void {
    if (this.savingDetails()) {
      return;
    }
    if (this.detailsForm.invalid) {
      this.detailsForm.markAllAsTouched();
      return;
    }

    this.savingDetails.set(true);
    this.detailsError.set('');
    const value = this.detailsForm.getRawValue();
    this.account
      .updateProfile({
        fullName: value.fullName.trim(),
        jobTitle: value.jobTitle.trim(),
        phone: value.phone.trim(),
      })
      .subscribe({
        next: (user) => {
          this.savingDetails.set(false);
          this.detailsForm.reset({
            fullName: user.fullName,
            jobTitle: user.jobTitle,
            phone: user.phone,
          });
          this.toast.success('Your details were saved.');
        },
        error: (error: ApiError) => {
          this.savingDetails.set(false);
          this.detailsError.set(applyServerErrors(this.detailsForm, error));
        },
      });
  }

  protected changePassword(): void {
    if (this.savingPassword()) {
      return;
    }
    if (this.passwordForm.invalid) {
      this.passwordForm.markAllAsTouched();
      return;
    }

    this.savingPassword.set(true);
    this.passwordError.set('');
    const { currentPassword, newPassword } = this.passwordForm.getRawValue();
    // On success the service signs the user out and opens the login page.
    this.account.changePassword(currentPassword, newPassword).subscribe({
      error: (error: ApiError) => {
        this.savingPassword.set(false);
        this.passwordError.set(applyServerErrors(this.passwordForm, error));
      },
    });
  }
}
