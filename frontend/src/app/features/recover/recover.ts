import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';

import { ApiError } from '../../core/models/api.models';
import { AuthService } from '../../core/services/auth.service';
import { SessionService } from '../../core/services/session.service';
import { BrandLogo } from '../../shared/brand-logo/brand-logo';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';

type Field = 'email' | 'code' | 'newPassword';

/** An administrator who forgot the password sets a new one with the recovery code. */
@Component({
  selector: 'app-recover',
  imports: [ReactiveFormsModule, RouterLink, BrandLogo, FormField],
  templateUrl: './recover.html',
  styleUrl: '../login/login.scss',
})
export class Recover {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly session = inject(SessionService);

  protected readonly submitting = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly form = new FormGroup({
    email: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email],
    }),
    code: new FormControl('', { nonNullable: true, validators: Validators.required }),
    newPassword: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.minLength(8)],
    }),
  });

  protected fieldError(name: Field): string {
    return controlError(this.form.controls[name], { minlength: 'Use at least 8 characters.' });
  }

  protected submit(): void {
    if (this.submitting()) {
      return;
    }
    this.errorMessage.set('');
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.submitting.set(true);
    const { email, code, newPassword } = this.form.getRawValue();
    this.auth.recover(email, code, newPassword).subscribe({
      next: () => {
        this.session.notice.set('Your password was changed. Please sign in.');
        void this.router.navigateByUrl('/login');
      },
      error: (error: ApiError) => {
        this.submitting.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
