import { AccountStatus, PageQuery, SortDirection } from './api.models';
import { Role } from './auth.models';

/** The roles an Organization Admin can give. A Super Admin belongs to no organization. */
export type TenantRole = Exclude<Role, 'super_admin'>;

/** A user as the Organization Admin sees them (Go: dto.AdminUserResponse). */
export interface AdminUser {
  id: string;
  fullName: string;
  email: string;
  role: Role;
  status: AccountStatus;
  jobTitle: string;
  phone: string;
  lastLoginAt: string | null;
  createdAt: string;
}

export interface UserQuery extends PageQuery {
  search: string;
  role: '' | TenantRole;
  status: '' | AccountStatus;
  sort: 'name' | 'email' | 'role' | 'status' | 'createdAt';
  direction: SortDirection;
}

/** Details of a user that an administrator may change (Go: dto.UpdateUserRequest). */
export interface UserInput {
  fullName: string;
  email: string;
  role: TenantRole;
  jobTitle: string;
  phone: string;
}

/** A new user also needs a temporary password (Go: dto.CreateUserRequest). */
export interface NewUserInput extends UserInput {
  password: string;
}

/** What can be allowed, and what each configurable role may do (Go: dto.PermissionsResponse). */
export interface PermissionsView {
  available: string[];
  roles: Record<string, string[]>;
}

/** The company profile. The code cannot be changed (Go: dto.UpdateOrganizationRequest). */
export interface OrganizationUpdate {
  name: string;
  contactName: string;
  contactEmail: string;
  contactPhone: string;
  address: string;
  website: string;
}

/** The details every user may change about themselves (Go: dto.UpdateProfileRequest). */
export interface OwnProfileUpdate {
  fullName: string;
  jobTitle: string;
  phone: string;
}
