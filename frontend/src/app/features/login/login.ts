import { Component, ElementRef, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';

import { homePath } from '../../core/guards/auth.guards';
import { ApiError } from '../../core/models/api.models';
import { AuthService } from '../../core/services/auth.service';
import { SessionService } from '../../core/services/session.service';
import { BrandLogo } from '../../shared/brand-logo/brand-logo';

/** The one login page for the Super Admin and for all organizations. */
@Component({
  selector: 'app-login',
  imports: [ReactiveFormsModule, BrandLogo],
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

  /** The form. It has no organization field: the backend finds the tenant. */
  protected readonly form = new FormGroup({
    email: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email],
    }),
    password: new FormControl('', { nonNullable: true, validators: Validators.required }),
    rememberMe: new FormControl(false, { nonNullable: true }),
  });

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
        this.showError(error);
      },
    });
  }

  /** The message to show below a field, or an empty text. */
  protected fieldError(name: 'email' | 'password'): string {
    const control = this.form.controls[name];
    if (!control.touched || !control.errors) {
      return '';
    }
    if (control.errors['server']) {
      return control.errors['server'];
    }
    if (control.errors['required']) {
      return name === 'email' ? 'Enter your work email.' : 'Enter your password.';
    }
    return 'Enter a valid email address, like name@company.com.';
  }

  /** Puts messages of the backend next to their field, or above the form. */
  private showError(error: ApiError): void {
    const { email, password } = error.fields;
    if (email) {
      this.form.controls.email.setErrors({ server: email });
    }
    if (password) {
      this.form.controls.password.setErrors({ server: password });
    }
    if (!email && !password) {
      this.errorMessage.set(error.message);
    }
  }

  /** Moves the cursor to the first problem, which also helps screen readers. */
  private focusFirstInvalidField(): void {
    const id = this.form.controls.email.invalid ? 'email' : 'password';
    this.host.nativeElement.querySelector<HTMLInputElement>(`#${id}`)?.focus();
  }
}
