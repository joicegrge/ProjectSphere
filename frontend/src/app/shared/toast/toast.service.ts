import { Injectable, signal } from '@angular/core';

export interface Toast {
  id: number;
  kind: 'success' | 'error';
  message: string;
}

/** How long a success message stays. Errors stay until the user closes them. */
const SUCCESS_DURATION_MS = 5000;

/** Short messages about the result of an action, shown in the corner. */
@Injectable({ providedIn: 'root' })
export class ToastService {
  private nextId = 0;
  private readonly list = signal<Toast[]>([]);

  readonly toasts = this.list.asReadonly();

  success(message: string): void {
    const id = this.add('success', message);
    setTimeout(() => this.dismiss(id), SUCCESS_DURATION_MS);
  }

  error(message: string): void {
    this.add('error', message);
  }

  dismiss(id: number): void {
    this.list.update((toasts) => toasts.filter((toast) => toast.id !== id));
  }

  private add(kind: Toast['kind'], message: string): number {
    const id = this.nextId++;
    this.list.update((toasts) => [...toasts, { id, kind, message }]);
    return id;
  }
}
