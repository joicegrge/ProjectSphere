import { Component, input, output } from '@angular/core';

import { Dialog } from './dialog';

/** Asks before an important action, such as deactivating a user. */
@Component({
  selector: 'app-confirm-dialog',
  imports: [Dialog],
  template: `
    <app-dialog [heading]="heading()" [open]="open()" [busy]="busy()" (closed)="cancelled.emit()">
      <p class="dialog-text">{{ message() }}</p>
      <div class="dialog-actions">
        <button
          class="button button--secondary"
          type="button"
          [disabled]="busy()"
          (click)="cancelled.emit()"
        >
          Cancel
        </button>
        <button
          class="button"
          type="button"
          [class.button--danger]="danger()"
          [class.button--primary]="!danger()"
          [disabled]="busy()"
          (click)="confirmed.emit()"
        >
          {{ busy() ? 'Please wait…' : confirmLabel() }}
        </button>
      </div>
    </app-dialog>
  `,
})
export class ConfirmDialog {
  readonly heading = input.required<string>();
  readonly message = input.required<string>();
  /** Names the action, for example "Deactivate". */
  readonly confirmLabel = input.required<string>();
  readonly danger = input(false);
  readonly open = input(false);
  readonly busy = input(false);

  readonly confirmed = output<void>();
  readonly cancelled = output<void>();
}
