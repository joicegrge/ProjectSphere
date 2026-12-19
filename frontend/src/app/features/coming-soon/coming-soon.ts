import { Component, input } from '@angular/core';

import { EmptyState } from '../../shared/empty-state/empty-state';
import { PageHeader } from '../../shared/page-header/page-header';

/**
 * Stands in for pages that are not built yet. Every later part replaces one of its
 * routes, and the last one deletes this component.
 */
@Component({
  selector: 'app-coming-soon',
  imports: [PageHeader, EmptyState],
  template: `
    <app-page-header [heading]="heading()" />
    <div class="card">
      <app-empty-state heading="This page is being built" text="It will be available soon." />
    </div>
  `,
})
export class ComingSoon {
  /** Comes from the "data" of the route. */
  readonly heading = input.required<string>();
}
