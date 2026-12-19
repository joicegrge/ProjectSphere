import { Routes } from '@angular/router';

import { allowRoles, guestGuard } from './core/guards/auth.guards';
import { TENANT_ROLES } from './core/models/auth.models';

/**
 * Application routes. Every page uses loadComponent (lazy loading), so the
 * browser downloads a page's code only when the user opens it.
 */
export const routes: Routes = [
  // The login page forwards visitors who are already logged in.
  { path: '', pathMatch: 'full', redirectTo: 'login' },
  {
    path: 'login',
    title: 'Sign in | ProjectSphere',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/login/login').then((m) => m.Login),
  },
  // Platform area: only the Super Admin.
  {
    path: 'platform',
    title: 'Platform | ProjectSphere',
    canActivate: [allowRoles(['super_admin'])],
    loadComponent: () =>
      import('./features/platform-home/platform-home').then((m) => m.PlatformHome),
  },
  // Tenant area: only members of an organization.
  {
    path: 'workspace',
    title: 'Workspace | ProjectSphere',
    canActivate: [allowRoles(TENANT_ROLES)],
    loadComponent: () =>
      import('./features/workspace-home/workspace-home').then((m) => m.WorkspaceHome),
  },
  {
    path: 'status',
    title: 'System status | ProjectSphere',
    loadComponent: () =>
      import('./features/system-status/system-status').then((m) => m.SystemStatus),
  },
  { path: '**', redirectTo: '' },
];
