import { Component, computed, input } from '@angular/core';

type Tone = 'success' | 'info' | 'warning' | 'danger' | 'neutral';

/** Colour of every status and priority that the backend uses (Go: domain/enums.go). */
const TONES: Record<string, Tone> = {
  // accounts
  active: 'success',
  inactive: 'neutral',
  // projects
  planning: 'info',
  on_hold: 'warning',
  completed: 'success',
  cancelled: 'neutral',
  // tasks
  todo: 'neutral',
  in_progress: 'info',
  in_review: 'warning',
  done: 'success',
  // priorities
  low: 'neutral',
  medium: 'info',
  high: 'warning',
  urgent: 'danger',
  // support access
  pending: 'warning',
  approved: 'success',
  rejected: 'danger',
  revoked: 'neutral',
};

/** Turns a value such as "in_progress" into "In progress". */
export function humanize(value: string): string {
  if (value === 'todo') {
    return 'To do';
  }
  const words = value.replaceAll('_', ' ');
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** Small coloured label for a status or priority. The text always says it too. */
@Component({
  selector: 'app-status-badge',
  template: `<span class="badge" [class]="'badge--' + tone()">{{ label() }}</span>`,
  styleUrl: './status-badge.scss',
})
export class StatusBadge {
  readonly value = input.required<string>();

  protected readonly tone = computed<Tone>(() => TONES[this.value()] ?? 'neutral');
  protected readonly label = computed(() => humanize(this.value()));
}
