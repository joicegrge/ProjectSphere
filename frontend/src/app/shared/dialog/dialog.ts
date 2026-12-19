import { Component, ElementRef, effect, input, output, viewChild } from '@angular/core';

import { Icon } from '../icon/icon';

let nextId = 0;

/**
 * A window on top of the page. It uses the browser's own <dialog>, which keeps the
 * keyboard focus inside and returns it to the button that opened it.
 *
 * The parent decides when it is open:
 *   <app-dialog heading="New user" [open]="open()" (closed)="open.set(false)">…</app-dialog>
 */
@Component({
  selector: 'app-dialog',
  imports: [Icon],
  templateUrl: './dialog.html',
  styleUrl: './dialog.scss',
})
export class Dialog {
  readonly heading = input.required<string>();
  readonly open = input(false);
  /** While true, the dialog cannot be closed, for example while saving. */
  readonly busy = input(false);
  readonly closed = output<void>();

  protected readonly headingId = `dialog-heading-${nextId++}`;
  private readonly element = viewChild.required<ElementRef<HTMLDialogElement>>('dialog');

  constructor() {
    // Runs again every time the "open" input changes.
    effect(() => {
      const dialog = this.element().nativeElement;
      if (this.open() && !dialog.open) {
        dialog.showModal();
      } else if (!this.open() && dialog.open) {
        dialog.close();
      }
    });
  }

  /** The Escape key. The parent closes the dialog, so both always agree. */
  protected onCancel(event: Event): void {
    event.preventDefault();
    this.requestClose();
  }

  protected requestClose(): void {
    if (!this.busy()) {
      this.closed.emit();
    }
  }
}
