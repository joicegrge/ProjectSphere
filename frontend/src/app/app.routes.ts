import { Route, Routes } from '@angular/router';

import { allowPermission, allowRoles, guestGuard } from './core/guards/auth.guards';
import { TENANT_ROLES } from './core/models/auth.models';

// Every page uses loadComponent (lazy loading), so the browser downloads a page's
// code only when the user opens it.

const profile: Route = {
  path: 'profile',
  title: 'My profile | ProjectSphere',
  loadComponent: () => import('./features/profile/profile').then((m) => m.Profile),
};

/** A page that a later part builds. */
const comingSoon = (path: string, heading: string, extra: Partial<Route> = {}): Route => ({
  path,
  title: `${heading} | ProjectSphere`,
  data: { heading },
  loadComponent: () => import('./features/coming-soon/coming-soon').then((m) => m.ComingSoon),
  ...extra,
});

const orgAdminOnly = { canActivate: [allowRoles(['org_admin'])] };

export const routes: Routes = [
  // The login page forwards visitors who are already logged in.
  { path: '', pathMatch: 'full', redirectTo: 'login' },
  {
    path: 'login',
    title: 'Sign in | ProjectSphere',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/login/login').then((m) => m.Login),
  },

  // Platform area: only the Super Admin. The guard protects all child pages.
  {
    path: 'platform',
    canActivate: [allowRoles(['super_admin'])],
    loadComponent: () => import('./layout/shell/shell').then((m) => m.Shell),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
      {
        path: 'dashboard',
        title: 'Dashboard | ProjectSphere',
        loadComponent: () =>
          import('./features/platform-home/platform-home').then((m) => m.PlatformHome),
      },
      comingSoon('organizations', 'Organizations'),
      comingSoon('activity', 'Activity'),
      comingSoon('support-access', 'Support access'),
      comingSoon('settings', 'Settings'),
      profile,
    ],
  },

  // Tenant area: only members of an organization.
  {
    path: 'workspace',
    canActivate: [allowRoles(TENANT_ROLES)],
    loadComponent: () => import('./layout/shell/shell').then((m) => m.Shell),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
      {
        path: 'dashboard',
        title: 'Dashboard | ProjectSphere',
        loadComponent: () =>
          import('./features/workspace-home/workspace-home').then((m) => m.WorkspaceHome),
      },
      comingSoon('projects', 'Projects'),
      comingSoon('tasks', 'Tasks'),
      comingSoon('notifications', 'Notifications'),
      comingSoon('users', 'Users', orgAdminOnly),
      comingSoon('organization', 'Organization', orgAdminOnly),
      comingSoon('audit-log', 'Audit log', { canActivate: [allowPermission('audit.view')] }),
      profile,
    ],
  },

  {
    path: 'status',
    title: 'System status | ProjectSphere',
    loadComponent: () =>
      import('./features/system-status/system-status').then((m) => m.SystemStatus),
  },
  { path: '**', redirectTo: '' },
];
