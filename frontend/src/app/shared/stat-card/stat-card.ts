import { Component, input } from '@angular/core';

import { Icon, IconName } from '../icon/icon';

/** One number on a dashboard. While the value is null, it shows a placeholder. */
@Component({
  selector: 'app-stat-card',
  imports: [Icon],
  template: `
    <div class="card stat" [attr.aria-busy]="value() === null">
      <span class="stat__icon"><app-icon [name]="icon()" /></span>
      <div>
        <p class="stat__label">{{ label() }}</p>
        @if (value() === null) {
          <span class="skeleton stat__loading"></span>
        } @else {
          <p class="stat__value">{{ value() }}</p>
        }
      </div>
    </div>
  `,
  styles: `
    .stat {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }

    .stat__icon {
      display: grid;
      flex: none;
      place-items: center;
      width: 2.75rem;
      height: 2.75rem;
      border-radius: var(--radius-card);
      color: var(--color-navy);
      background: var(--color-info-soft);
    }

    .stat__label {
      margin: 0;
      color: var(--color-muted);
      font-size: 0.8125rem;
    }

    .stat__value {
      margin: 0;
      font-size: 1.625rem;
      font-weight: 600;
      line-height: 1.3;
    }

    .stat__loading {
      width: 3rem;
      height: 1.5rem;
      margin-top: var(--space-2);
    }
  `,
})
export class StatCard {
  readonly icon = input.required<IconName>();
  readonly label = input.required<string>();
  readonly value = input.required<number | null>();
}
