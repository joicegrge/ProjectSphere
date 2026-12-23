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

  {
    path: 'recover',
    title: 'Reset password | ProjectSphere',
    canActivate: [guestGuard],
    loadComponent: () => import('./features/recover/recover').then((m) => m.Recover),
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
      {
        path: 'organizations',
        title: 'Organizations | ProjectSphere',
        loadComponent: () =>
          import('./features/organizations/organizations').then((m) => m.Organizations),
      },
      {
        path: 'activity',
        title: 'Activity | ProjectSphere',
        loadComponent: () => import('./features/activity/activity').then((m) => m.Activity),
      },
      {
        path: 'support-access',
        title: 'Support access | ProjectSphere',
        loadComponent: () =>
          import('./features/support-access/platform-support').then((m) => m.PlatformSupport),
      },
      {
        path: 'support-access/:id',
        title: 'Support view | ProjectSphere',
        loadComponent: () =>
          import('./features/support-access/support-workspace').then((m) => m.SupportWorkspace),
      },
      {
        path: 'notifications',
        title: 'Notifications | ProjectSphere',
        loadComponent: () =>
          import('./features/notifications/notifications').then((m) => m.Notifications),
      },
      {
        path: 'settings',
        title: 'Settings | ProjectSphere',
        loadComponent: () =>
          import('./features/platform-settings/platform-settings').then((m) => m.PlatformSettings),
      },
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
      {
        path: 'projects',
        title: 'Projects | ProjectSphere',
        loadComponent: () => import('./features/projects/projects').then((m) => m.Projects),
      },
      {
        path: 'projects/:id',
        title: 'Project | ProjectSphere',
        loadComponent: () =>
          import('./features/projects/project-detail').then((m) => m.ProjectDetailPage),
      },
      {
        path: 'tasks',
        title: 'Tasks | ProjectSphere',
        data: { mine: false },
        loadComponent: () => import('./features/tasks/tasks-page').then((m) => m.TasksPage),
      },
      {
        path: 'my-tasks',
        title: 'My tasks | ProjectSphere',
        data: { mine: true },
        loadComponent: () => import('./features/tasks/tasks-page').then((m) => m.TasksPage),
      },
      {
        path: 'tasks/:id',
        title: 'Task | ProjectSphere',
        loadComponent: () => import('./features/tasks/task-detail').then((m) => m.TaskDetailPage),
      },
      {
        path: 'notifications',
        title: 'Notifications | ProjectSphere',
        loadComponent: () =>
          import('./features/notifications/notifications').then((m) => m.Notifications),
      },
      {
        path: 'users',
        title: 'Users | ProjectSphere',
        ...orgAdminOnly,
        loadComponent: () => import('./features/users/users').then((m) => m.Users),
      },
      {
        path: 'permissions',
        title: 'Roles & permissions | ProjectSphere',
        ...orgAdminOnly,
        loadComponent: () =>
          import('./features/permissions/permissions').then((m) => m.Permissions),
      },
      {
        path: 'organization',
        title: 'Organization | ProjectSphere',
        ...orgAdminOnly,
        loadComponent: () =>
          import('./features/organization/organization').then((m) => m.OrganizationPage),
      },
      {
        path: 'support-access',
        title: 'Support access | ProjectSphere',
        ...orgAdminOnly,
        loadComponent: () =>
          import('./features/support-access/tenant-support').then((m) => m.TenantSupport),
      },
      {
        path: 'audit-log',
        title: 'Audit log | ProjectSphere',
        canActivate: [allowPermission('audit.view')],
        loadComponent: () => import('./features/audit-log/audit-log').then((m) => m.AuditLog),
      },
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
