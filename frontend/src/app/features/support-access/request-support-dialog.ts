import { Component, effect, inject, input, output, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError, Tenant } from '../../core/models/api.models';
import { SupportService } from '../../core/services/support.service';
import { Dialog } from '../../shared/dialog/dialog';
import { controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { ToastService } from '../../shared/toast/toast.service';

/** The Super Admin asks an organization for permission to look into its data. */
@Component({
  selector: 'app-request-support-dialog',
  imports: [ReactiveFormsModule, Dialog, FormField],
  template: `
    <app-dialog
      heading="Request support access"
      [open]="organization() !== null"
      [busy]="saving()"
      (closed)="closed.emit()"
    >
      <p class="dialog-text">
        {{ organization()?.name }} will be asked to approve. Until then, you cannot see any of its
        projects or tasks.
      </p>
      <form novalidate [formGroup]="form" (ngSubmit)="send()">
        @if (errorMessage()) {
          <p class="alert alert--error" role="alert">{{ errorMessage() }}</p>
        }
        <app-form-field label="Reason" for="support-reason" [error]="error()">
          <textarea
            class="field__input field__input--area"
            id="support-reason"
            rows="3"
            maxlength="500"
            formControlName="reason"
            [attr.aria-invalid]="!!error()"
            [attr.aria-describedby]="error() ? 'support-reason-error' : null"
          ></textarea>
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
            {{ saving() ? 'Sending…' : 'Send request' }}
          </button>
        </div>
      </form>
    </app-dialog>
  `,
})
export class RequestSupportDialog {
  private readonly support = inject(SupportService);
  private readonly toast = inject(ToastService);

  /** The dialog is open while an organization is chosen. */
  readonly organization = input<Tenant | null>(null);
  readonly closed = output<void>();
  readonly requested = output<void>();

  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');
  // The form directive is what makes the submit button call send(). Without it, the
  // browser would submit the page the old way and reload it.
  protected readonly form = new FormGroup({
    reason: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.pattern(/\S/), Validators.maxLength(500)],
    }),
  });

  constructor() {
    effect(() => {
      if (this.organization()) {
        this.form.reset();
        this.errorMessage.set('');
      }
    });
  }

  protected error(): string {
    const message = 'Please explain why you need access.';
    return controlError(this.form.controls.reason, { required: message, pattern: message });
  }

  protected send(): void {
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
    this.support.request(organization.id, this.form.controls.reason.value.trim()).subscribe({
      next: () => {
        this.saving.set(false);
        this.toast.success(`Request sent to ${organization.name}.`);
        this.requested.emit();
      },
      error: (error: ApiError) => {
        this.saving.set(false);
        this.errorMessage.set(error.message);
      },
    });
  }
}
