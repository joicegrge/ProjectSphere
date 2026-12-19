import { Component, effect, inject, input, output, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { Dialog } from '../../shared/dialog/dialog';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { ToastService } from '../../shared/toast/toast.service';

type FieldName = 'name' | 'code' | 'contactPhone' | 'adminName' | 'adminEmail' | 'adminPassword';

/** Same rules as the backend: lowercase words joined by single hyphens. */
const CODE_PATTERN = /^[a-z0-9]+(-[a-z0-9]+)*$/;
/** At least one letter and one number. The length is checked separately. */
const PASSWORD_PATTERN = /^(?=.*\p{L})(?=.*\d).+$/u;

/** Turns "Acme Labs & Co." into "acme-labs-co", a suggestion for the code. */
export function suggestCode(name: string): string {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 50)
    .replace(/-+$/, '');
}

/** Form for registering an organization together with its first administrator. */
@Component({
  selector: 'app-register-organization-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  templateUrl: './register-organization-dialog.html',
})
export class RegisterOrganizationDialog {
  private readonly platform = inject(PlatformService);
  private readonly toast = inject(ToastService);

  readonly open = input(false);
  readonly closed = output<void>();
  readonly registered = output<void>();

  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly form = new FormGroup({
    name: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(150)],
    }),
    code: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(50), Validators.pattern(CODE_PATTERN)],
    }),
    contactPhone: new FormControl('', { nonNullable: true, validators: Validators.maxLength(30) }),
    adminName: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(100)],
    }),
    adminEmail: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email, Validators.maxLength(254)],
    }),
    adminPassword: new FormControl('', {
      nonNullable: true,
      validators: [
        Validators.required,
        Validators.minLength(8),
        Validators.pattern(PASSWORD_PATTERN),
      ],
    }),
  });

  constructor() {
    // Every opening starts with an empty form.
    effect(() => {
      if (this.open()) {
        this.form.reset();
        this.errorMessage.set('');
      }
    });

    // While the user has not typed a code, the name suggests one.
    this.form.controls.name.valueChanges.subscribe((name) => {
      const code = this.form.controls.code;
      if (code.pristine) {
        code.setValue(suggestCode(name));
      }
    });
  }

  /** The message below a field, or an empty text. */
  protected error(name: FieldName): string {
    const custom: Partial<Record<FieldName, Record<string, string>>> = {
      code: { pattern: 'Use only lowercase letters, numbers and single hyphens.' },
      adminPassword: {
        pattern: 'Use at least one letter and one number.',
        minlength: 'Use at least 8 characters.',
      },
    };
    return controlError(this.form.controls[name], custom[name]);
  }

  protected save(): void {
    if (this.saving()) {
      return;
    }
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.errorMessage.set('');
    const value = this.form.getRawValue();
    this.platform
      .registerTenant({
        ...value,
        name: value.name.trim(),
        adminName: value.adminName.trim(),
        adminEmail: value.adminEmail.trim(),
        contactPhone: value.contactPhone.trim(),
      })
      .subscribe({
        next: (tenant) => {
          this.saving.set(false);
          this.toast.success(`${tenant.name} was registered.`);
          this.registered.emit();
        },
        error: (error: ApiError) => {
          this.saving.set(false);
          this.errorMessage.set(applyServerErrors(this.form, error));
        },
      });
  }
}
