import { AbstractControl, FormGroup } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';

/** Standard texts for the validators we use. */
const MESSAGES: Record<string, (details: never) => string> = {
  required: () => 'This field is required.',
  email: () => 'Enter a valid email address, like name@company.com.',
  minlength: (details: { requiredLength: number }) =>
    `Use at least ${details.requiredLength} characters.`,
  maxlength: (details: { requiredLength: number }) =>
    `Use at most ${details.requiredLength} characters.`,
  pattern: () => 'This value has the wrong format.',
  server: (message: string) => message,
};

/**
 * The message for a field, or an empty text while there is nothing to report.
 * `custom` replaces the standard text of single validators.
 */
export function controlError(
  control: AbstractControl,
  custom: Record<string, string> = {},
): string {
  if (!control.touched || !control.errors) {
    return '';
  }
  const [name, details] = Object.entries(control.errors)[0];
  return custom[name] ?? MESSAGES[name]?.(details as never) ?? 'This value is not valid.';
}

/**
 * Puts the messages of the backend next to their fields. Returns the text that
 * belongs above the form: empty if every problem could be shown at a field.
 */
export function applyServerErrors(form: FormGroup, error: ApiError): string {
  const entries = Object.entries(error.fields);
  let allShown = entries.length > 0;

  for (const [name, message] of entries) {
    const control = form.get(name);
    if (control) {
      control.setErrors({ server: message });
      control.markAsTouched();
    } else {
      allShown = false;
    }
  }
  return allShown ? '' : error.message;
}
