import { Component, inject } from '@angular/core';

import { Icon } from '../icon/icon';
import { ToastService } from './toast.service';

/** Displays the messages of the ToastService. It exists once, in the App component. */
@Component({
  selector: 'app-toast-outlet',
  imports: [Icon],
  template: `
    <!-- aria-live: screen readers announce new messages without moving the focus -->
    <div class="toasts" aria-live="polite">
      @for (toast of service.toasts(); track toast.id) {
        <div class="toast" [class.toast--error]="toast.kind === 'error'">
          <app-icon [name]="toast.kind === 'error' ? 'alert' : 'check'" />
          <p class="toast__text">{{ toast.message }}</p>
          <button
            class="icon-button"
            type="button"
            aria-label="Dismiss message"
            (click)="service.dismiss(toast.id)"
          >
            <app-icon name="close" />
          </button>
        </div>
      }
    </div>
  `,
  styleUrl: './toast-outlet.scss',
})
export class ToastOutlet {
  protected readonly service = inject(ToastService);
}
