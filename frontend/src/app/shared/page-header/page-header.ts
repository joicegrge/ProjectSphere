import { Component, input } from '@angular/core';

/** Title of a page. Buttons placed inside appear on the right. */
@Component({
  selector: 'app-page-header',
  template: `
    <header class="header">
      <div>
        <h1 class="header__title">{{ heading() }}</h1>
        @if (text()) {
          <p class="header__text">{{ text() }}</p>
        }
      </div>
      <div class="header__actions"><ng-content /></div>
    </header>
  `,
  styles: `
    .header {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-4);
      margin-bottom: var(--space-5);
    }

    .header__title {
      margin: 0;
      font-size: 1.5rem;
    }

    .header__text {
      margin: var(--space-1) 0 0;
      color: var(--color-muted);
      font-size: 0.875rem;
    }

    .header__actions {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
    }
  `,
})
export class PageHeader {
  readonly heading = input.required<string>();
  readonly text = input('');
}
