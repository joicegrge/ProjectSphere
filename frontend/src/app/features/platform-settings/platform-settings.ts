import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { PlatformService } from '../../core/services/platform.service';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { PageHeader } from '../../shared/page-header/page-header';
import { ToastService } from '../../shared/toast/toast.service';

type FieldName = 'supportEmail' | 'maxUploadMb' | 'sessionHours';

/** Platform-wide settings. */
@Component({
  selector: 'app-platform-settings',
  imports: [ReactiveFormsModule, PageHeader, FormField],
  templateUrl: './platform-settings.html',
  styleUrl: './platform-settings.scss',
})
export class PlatformSettings {
  private readonly platform = inject(PlatformService);
  private readonly toast = inject(ToastService);

  protected readonly loading = signal(true);
  protected readonly loadError = signal('');
  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');

  protected readonly form = new FormGroup({
    supportEmail: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email, Validators.maxLength(254)],
    }),
    maxUploadMb: new FormControl(10, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(1), Validators.max(50)],
    }),
    sessionHours: new FormControl(8, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(1), Validators.max(24)],
    }),
  });

  constructor() {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.loadError.set('');
    this.platform.getSettings().subscribe({
      next: (settings) => {
        this.form.reset(settings);
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.loadError.set(error.message);
        this.loading.set(false);
      },
    });
  }

  protected error(name: FieldName): string {
    const range = (limit: string) => `Enter a whole number ${limit}.`;
    const custom: Record<FieldName, Record<string, string>> = {
      supportEmail: {},
      maxUploadMb: {
        min: range('from 1 to 50'),
        max: range('from 1 to 50'),
        required: range('from 1 to 50'),
      },
      sessionHours: {
        min: range('from 1 to 24'),
        max: range('from 1 to 24'),
        required: range('from 1 to 24'),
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
    this.platform.updateSettings({ ...value, supportEmail: value.supportEmail.trim() }).subscribe({
      next: (settings) => {
        this.saving.set(false);
        this.form.reset(settings); // also marks the form as unchanged
        this.toast.success('Settings saved.');
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(applyServerErrors(this.form, error));
      },
    });
  }
}
