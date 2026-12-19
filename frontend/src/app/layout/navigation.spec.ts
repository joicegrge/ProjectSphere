import { Role, User } from '../core/models/auth.models';
import { menuFor } from './navigation';

describe('menuFor', () => {
  const labels = (role: Role, permissions: string[] = []) =>
    menuFor({ role, permissions } as User).map((item) => item.label);

  it('gives the Super Admin only platform pages', () => {
    expect(menuFor({ role: 'super_admin', permissions: [] as string[] } as User)).not.toHaveLength(
      0,
    );
    for (const item of menuFor({ role: 'super_admin', permissions: [] as string[] } as User)) {
      expect(item.path).toMatch(/^\/platform\//);
    }
  });

  it('shows user management only to the Organization Admin', () => {
    expect(labels('org_admin')).toContain('Users');
    expect(labels('project_manager')).not.toContain('Users');
    expect(labels('team_member')).not.toContain('Users');
  });

  it('shows roles and permissions only to the Organization Admin', () => {
    expect(labels('org_admin')).toContain('Roles & permissions');
    expect(labels('project_manager')).not.toContain('Roles & permissions');
  });

  it('shows support access requests only to the Organization Admin', () => {
    expect(labels('org_admin')).toContain('Support access');
    expect(labels('project_manager')).not.toContain('Support access');
  });

  it('shows the audit log only with the permission', () => {
    expect(labels('project_manager')).not.toContain('Audit log');
    expect(labels('project_manager', ['audit.view'])).toContain('Audit log');
  });
});
