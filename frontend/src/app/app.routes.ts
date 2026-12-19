import { Routes } from '@angular/router';

/**
 * Application routes. Every page uses loadComponent (lazy loading), so the
 * browser downloads a page's code only when the user opens it.
 */
export const routes: Routes = [
  // Temporary home page. The login page replaces it in Part 3.
  { path: '', pathMatch: 'full', redirectTo: 'status' },
  {
    path: 'status',
    title: 'System status | ProjectSphere',
    loadComponent: () =>
      import('./features/system-status/system-status').then((m) => m.SystemStatus),
  },
  // Unknown addresses go back to the home page.
  { path: '**', redirectTo: '' },
];
