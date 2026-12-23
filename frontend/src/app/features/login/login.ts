import { Component, ElementRef, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';

import { homePath } from '../../core/guards/auth.guards';
import { ApiError } from '../../core/models/api.models';
import { AuthService } from '../../core/services/auth.service';
import { PublicService } from '../../core/services/public.service';
import { SessionService } from '../../core/services/session.service';
import { BrandLogo } from '../../shared/brand-logo/brand-logo';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';

/** The one login page for the Super Admin and for all organizations. */
@Component({
  selector: 'app-login',
  imports: [ReactiveFormsModule, RouterLink, BrandLogo, FormField],
  templateUrl: './login.html',
  styleUrl: './login.scss',
})
export class Login {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);

  /** Set when the previous session has ended. */
  protected readonly notice = inject(SessionService).notice;

  protected readonly year = new Date().getFullYear();

  // State of the page
  protected readonly submitting = signal(false);
  protected readonly errorMessage = signal('');
  protected readonly passwordVisible = signal(false);
  protected readonly helpVisible = signal(false);
  /** Set when the account uses two-factor sign-in. */
  protected readonly needsCode = signal(false);
  /** Where to get help. Empty until the platform answers, or if it does not. */
  protected readonly supportEmail = signal('');

  /** The form. It has no organization field: the backend finds the tenant. */
  protected readonly form = new FormGroup({
    email: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email],
    }),
    password: new FormControl('', { nonNullable: true, validators: Validators.required }),
    rememberMe: new FormControl(false, { nonNullable: true }),
    code: new FormControl('', { nonNullable: true }),
  });

  constructor() {
    inject(PublicService)
      .getInfo()
      .subscribe({
        next: (info) => this.supportEmail.set(info.supportEmail),
        error: () => undefined, // the page works without it
      });
  }

  protected submit(): void {
    if (this.submitting()) {
      return;
    }
    this.errorMessage.set('');
    this.notice.set('');

    if (this.form.invalid) {
      this.form.markAllAsTouched(); // makes the field messages visible
      this.focusFirstInvalidField();
      return;
    }

    this.submitting.set(true);
    this.auth.login(this.form.getRawValue()).subscribe({
      // The role decides which area opens.
      next: (user) => void this.router.navigateByUrl(homePath(user)),
      error: (error: ApiError) => {
        this.submitting.set(false);
        if (error.code === 'two_factor_required') {
          // Not a failure: the password was right and the code comes next.
          this.needsCode.set(true);
          this.notice.set(error.message);
          return;
        }
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }

  /** The message to show below a field, or an empty text. */
  protected fieldError(name: 'email' | 'password'): string {
    return controlError(this.form.controls[name], {
      required: name === 'email' ? 'Enter your work email.' : 'Enter your password.',
    });
  }

  /** Moves the cursor to the first problem, which also helps screen readers. */
  private focusFirstInvalidField(): void {
    const id = this.form.controls.email.invalid ? 'email' : 'password';
    this.host.nativeElement.querySelector<HTMLInputElement>(`#${id}`)?.focus();
  }
}
