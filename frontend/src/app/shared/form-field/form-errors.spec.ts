import { FormControl, FormGroup, Validators } from '@angular/forms';

import { ApiError } from '../../core/models/api.models';
import { applyServerErrors, controlError } from './form-errors';

describe('form errors', () => {
  it('stays silent until the user has visited the field', () => {
    const control = new FormControl('', Validators.required);
    expect(controlError(control)).toBe('');
    control.markAsTouched();
    expect(controlError(control)).toBe('This field is required.');
    expect(controlError(control, { required: 'Enter a name.' })).toBe('Enter a name.');
  });

  it('includes the limit in length messages', () => {
    const control = new FormControl('abc', Validators.minLength(8));
    control.markAsTouched();
    expect(controlError(control)).toBe('Use at least 8 characters.');
  });

  it('puts messages of the backend next to their field', () => {
    const form = new FormGroup({ email: new FormControl('a@b.test') });
    const error = new ApiError(422, 'validation_failed', 'Check the fields.', {
      email: 'Already used.',
    });
    expect(applyServerErrors(form, error)).toBe('');
    expect(controlError(form.controls.email)).toBe('Already used.');
  });

  it('never hides a problem that has no field in the form', () => {
    const form = new FormGroup({ email: new FormControl('a@b.test') });
    expect(applyServerErrors(form, new ApiError(409, 'conflict', 'Not possible.'))).toBe(
      'Not possible.',
    );
    const unknownField = new ApiError(422, 'x', 'Check the fields.', { other: 'Wrong.' });
    expect(applyServerErrors(form, unknownField)).toBe('Check the fields.');
  });
});
