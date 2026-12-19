import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

/** Root component. It only hosts the router, which displays the current page. */
@Component({
  selector: 'app-root',
  imports: [RouterOutlet],
  template: '<router-outlet />',
})
export class App {}
