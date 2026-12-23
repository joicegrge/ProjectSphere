import { Role, User } from '../core/models/auth.models';
import { IconName } from '../shared/icon/icon';

/** One entry of the sidebar. */
export interface NavItem {
  label: string;
  path: string;
  icon: IconName;
  /** Only these roles see the entry. Without it, everybody in the area does. */
  roles?: readonly Role[];
  /** Only users with this permission see the entry. */
  permission?: string;
}

/** Menu of the Super Admin. */
const PLATFORM_MENU: NavItem[] = [
  { label: 'Dashboard', path: '/platform/dashboard', icon: 'dashboard' },
  { label: 'Organizations', path: '/platform/organizations', icon: 'building' },
  { label: 'Activity', path: '/platform/activity', icon: 'history' },
  { label: 'Support access', path: '/platform/support-access', icon: 'lock' },
  { label: 'Notifications', path: '/platform/notifications', icon: 'bell' },
  { label: 'Settings', path: '/platform/settings', icon: 'settings' },
];

/** Menu of organization members. */
const WORKSPACE_MENU: NavItem[] = [
  { label: 'Dashboard', path: '/workspace/dashboard', icon: 'dashboard' },
  { label: 'Projects', path: '/workspace/projects', icon: 'folder' },
  { label: 'My tasks', path: '/workspace/my-tasks', icon: 'check' },
  { label: 'Tasks', path: '/workspace/tasks', icon: 'tasks' },
  { label: 'Notifications', path: '/workspace/notifications', icon: 'bell' },
  { label: 'Users', path: '/workspace/users', icon: 'users', roles: ['org_admin'] },
  {
    label: 'Roles & permissions',
    path: '/workspace/permissions',
    icon: 'shield',
    roles: ['org_admin'],
  },
  {
    label: 'Organization',
    path: '/workspace/organization',
    icon: 'building',
    roles: ['org_admin'],
  },
  {
    label: 'Support access',
    path: '/workspace/support-access',
    icon: 'lock',
    roles: ['org_admin'],
  },
  {
    label: 'Audit log',
    path: '/workspace/audit-log',
    icon: 'history',
    permission: 'audit.view',
  },
];

/**
 * The menu entries a user may see. This only keeps the menu tidy. The backend
 * decides what the user may really do.
 */
export function menuFor(user: User): NavItem[] {
  const menu = user.role === 'super_admin' ? PLATFORM_MENU : WORKSPACE_MENU;
  return menu.filter(
    (item) =>
      (!item.roles || item.roles.includes(user.role)) &&
      (!item.permission || user.permissions.includes(item.permission)),
  );
}
