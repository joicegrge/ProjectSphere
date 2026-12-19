import { Component, input } from '@angular/core';

import { Icon, IconName } from '../icon/icon';

/** Explains why there is nothing to see. A button can be placed inside. */
@Component({
  selector: 'app-empty-state',
  imports: [Icon],
  template: `
    <div class="empty">
      <span class="empty__icon"><app-icon [name]="icon()" /></span>
      <p class="empty__heading">{{ heading() }}</p>
      @if (text()) {
        <p class="empty__text">{{ text() }}</p>
      }
      <ng-content />
    </div>
  `,
  styleUrl: './empty-state.scss',
})
export class EmptyState {
  readonly icon = input<IconName>('inbox');
  readonly heading = input.required<string>();
  readonly text = input('');
}
