import { Component, input } from '@angular/core';

/**
 * Label and error message around an input. The input itself is placed inside:
 *
 *   <app-form-field label="Name" for="name" [error]="error">
 *     <input class="field__input" id="name" formControlName="name" />
 *   </app-form-field>
 */
@Component({
  selector: 'app-form-field',
  template: `
    <div class="field">
      <label class="field__label" [for]="for()">
        {{ label() }}
        @if (optional()) {
          <span class="field__optional">(optional)</span>
        }
      </label>
      <ng-content />
      @if (error()) {
        <p class="field__error" [id]="for() + '-error'">{{ error() }}</p>
      } @else if (hint()) {
        <p class="field__hint">{{ hint() }}</p>
      }
    </div>
  `,
})
export class FormField {
  readonly label = input.required<string>();
  /** The id of the input inside. The error gets the id "<for>-error". */
  readonly for = input.required<string>();
  readonly error = input('');
  readonly optional = input(false);
  /** Help text below the input. An error message replaces it. */
  readonly hint = input('');
}
