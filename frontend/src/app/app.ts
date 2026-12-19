import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

import { ToastOutlet } from './shared/toast/toast-outlet';

/** Root component. It hosts the current page and the messages on top of it. */
@Component({
  selector: 'app-root',
  imports: [RouterOutlet, ToastOutlet],
  template: `
    <router-outlet />
    <app-toast-outlet />
  `,
})
export class App {}
