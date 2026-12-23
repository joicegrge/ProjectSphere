/** The four roles (Go: domain.Role). */
export type Role = 'super_admin' | 'org_admin' | 'project_manager' | 'team_member';

/** Role names as people read them. */
export const ROLE_LABELS: Record<Role, string> = {
  super_admin: 'Super Admin',
  org_admin: 'Organization Admin',
  project_manager: 'Project Manager',
  team_member: 'Team Member',
};

/** The roles that belong to an organization. */
export const TENANT_ROLES: readonly Role[] = ['org_admin', 'project_manager', 'team_member'];

/** Body of the login request (Go: dto.LoginRequest). It has no tenant field. */
export interface LoginRequest {
  email: string;
  password: string;
  rememberMe: boolean;
  /** From the authenticator app. Only needed when two-factor sign-in is on. */
  code?: string;
}

/** Result of a successful login (Go: dto.LoginResponse). */
export interface LoginResponse {
  token: string;
  expiresAt: string;
  user: User;
}

/** The logged-in user (Go: dto.UserResponse). */
export interface User {
  id: string;
  fullName: string;
  email: string;
  role: Role;
  jobTitle: string;
  phone: string;
  twoFactorEnabled?: boolean;
  permissions: string[];
  organization: OrganizationSummary | null;
}

/** Short form of an organization (Go: dto.OrganizationSummary). */
export interface OrganizationSummary {
  id: string;
  name: string;
  code: string;
}
