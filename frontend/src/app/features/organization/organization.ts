import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { OrganizationService } from '../../core/services/organization.service';
import { SessionService } from '../../core/services/session.service';
import { applyServerErrors, controlError } from '../../shared/form-field/form-errors';
import { FormField } from '../../shared/form-field/form-field';
import { PageHeader } from '../../shared/page-header/page-header';
import { ToastService } from '../../shared/toast/toast.service';

type FieldName = 'name' | 'contactName' | 'contactEmail' | 'contactPhone' | 'address' | 'website';

/** Empty, or a full web address that starts with http:// or https://. */
const WEBSITE_PATTERN = /^$|^https?:\/\/\S+$/i;

/** The company profile. The Organization Admin can edit everything except the code. */
@Component({
  selector: 'app-organization',
  imports: [ReactiveFormsModule, PageHeader, FormField],
  templateUrl: './organization.html',
  styleUrl: './organization.scss',
})
export class OrganizationPage {
  private readonly organizations = inject(OrganizationService);
  private readonly session = inject(SessionService);
  private readonly toast = inject(ToastService);

  protected readonly loading = signal(true);
  protected readonly loadError = signal('');
  protected readonly saving = signal(false);
  protected readonly errorMessage = signal('');
  /** The code identifies the organization and never changes. */
  protected readonly code = signal('');

  protected readonly form = new FormGroup({
    name: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(150)],
    }),
    contactName: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(100)],
    }),
    contactEmail: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.email, Validators.maxLength(254)],
    }),
    contactPhone: new FormControl('', { nonNullable: true, validators: Validators.maxLength(30) }),
    address: new FormControl('', { nonNullable: true, validators: Validators.maxLength(300) }),
    website: new FormControl('', {
      nonNullable: true,
      validators: [Validators.maxLength(200), Validators.pattern(WEBSITE_PATTERN)],
    }),
  });

  constructor() {
    this.load();
  }

  protected load(): void {
    this.loading.set(true);
    this.loadError.set('');
    this.organizations.getCurrent().subscribe({
      next: (organization) => {
        this.code.set(organization.code);
        this.form.reset(organization); // also marks the form as unchanged
        this.loading.set(false);
      },
      error: (error: ApiError) => {
        this.loadError.set(error.message);
        this.loading.set(false);
      },
    });
  }

  protected error(name: FieldName): string {
    return controlError(this.form.controls[name], {
      pattern: 'Enter a full web address, such as https://example.com.',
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

    this.saving.set(true);
    this.errorMessage.set('');
    const value = this.form.getRawValue();
    this.organizations
      .update({
        name: value.name.trim(),
        contactName: value.contactName.trim(),
        contactEmail: value.contactEmail.trim(),
        contactPhone: value.contactPhone.trim(),
        address: value.address.trim(),
        website: value.website.trim(),
      })
      .subscribe({
        next: (saved) => {
          this.saving.set(false);
          this.form.reset(saved);
          this.toast.success('Organization details saved.');
          // The name in the header is read from the session, so it changes at once.
          const user = this.session.user();
          if (user?.organization) {
            this.session.setUser({
              ...user,
              organization: { ...user.organization, name: saved.name },
            });
          }
        },
        error: (error: ApiError) => {
          this.saving.set(false);
          this.errorMessage.set(applyServerErrors(this.form, error));
        },
      });
  }
}
