import { Component, input } from '@angular/core';

import { PageHeader } from '../../shared/page-header/page-header';
import { TaskList } from './task-list';

/**
 * Both "Tasks" and "My tasks" are this page. The route says which one: its data
 * `{ mine: true }` is passed to the input of the same name.
 */
@Component({
  selector: 'app-tasks-page',
  imports: [PageHeader, TaskList],
  template: `
    <app-page-header
      [heading]="mine() ? 'My tasks' : 'Tasks'"
      [text]="
        mine()
          ? 'The tasks that are assigned to you.'
          : 'Every task of the projects you manage or belong to.'
      "
    />
    <section class="card card--flush">
      <app-task-list [mine]="mine()" />
    </section>
  `,
})
export class TasksPage {
  readonly mine = input(false);
}
