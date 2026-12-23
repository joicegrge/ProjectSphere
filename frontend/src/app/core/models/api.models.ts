/** Error JSON returned by every API endpoint (Go: dto.ErrorResponse). */
export interface ApiErrorResponse {
  error: {
    code: string;
    message: string;
    requestId: string;
    fields?: Record<string, string>;
  };
}

/**
 * The error that components receive for every failed request. The API interceptor
 * creates it, so components never have to inspect raw HTTP responses.
 */
export class ApiError extends Error {
  constructor(
    /** HTTP status, or 0 when the server could not be reached. */
    readonly status: number,
    readonly code: string,
    message: string,
    /** One message per invalid form field. */
    readonly fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

/** Result of the health-check endpoints (Go: dto.HealthResponse). */
export interface HealthResponse {
  status: string;
  database?: string;
}

/** Number of organizations on the platform (Go: dto.TenantTotalsResponse). */
export interface TenantTotals {
  total: number;
  active: number;
  inactive: number;
}

/** Full company profile (Go: dto.OrganizationResponse). */
export interface Organization {
  id: string;
  name: string;
  code: string;
  contactName: string;
  contactEmail: string;
  contactPhone: string;
  address: string;
  website: string;
}

// --- Lists ---

/** One page of a list (Go: dto.PageResponse). */
export interface Page<T> {
  items: T[];
  total: number;
  /** The first page is 1. */
  page: number;
  pageSize: number;
}

/** Paging part of every list request. */
export interface PageQuery {
  page: number;
  pageSize: number;
}

export type SortDirection = 'asc' | 'desc';

// --- Platform area (Go: dto/platform.go) ---

export type AccountStatus = 'active' | 'inactive';

/** An organization in the Super Admin's list. */
export interface Tenant {
  id: string;
  name: string;
  code: string;
  contactName: string;
  contactEmail: string;
  contactPhone: string;
  status: AccountStatus;
  createdAt: string;
}

export interface TenantQuery extends PageQuery {
  search: string;
  status: '' | AccountStatus;
  sort: 'name' | 'status' | 'createdAt';
  direction: SortDirection;
}

/** An organization together with its first administrator. */
export interface TenantAdmin {
  id: string;
  fullName: string;
  email: string;
}

export interface RegisterTenantRequest {
  name: string;
  code: string;
  contactPhone: string;
  adminName: string;
  adminEmail: string;
  adminPassword: string;
}

export interface PlatformSettings {
  supportEmail: string;
  maxUploadMb: number;
  sessionHours: number;
}

export type ActivityCategory = 'organizations' | 'sign_ins' | 'support' | 'settings';

export interface ActivityQuery extends PageQuery {
  category: '' | ActivityCategory;
}

export interface ActivityEntry {
  id: string;
  action: string;
  actor: string;
  organization: string;
  createdAt: string;
}

export type SupportStatus = 'pending' | 'approved' | 'rejected' | 'revoked' | 'expired';

export interface SupportGrant {
  id: string;
  organization: { id: string; name: string; code: string };
  requestedBy: string;
  reason: string;
  status: SupportStatus;
  createdAt: string;
  expiresAt: string | null;
}

/** The read-only view of an organization during an approved support access. */
export interface SupportView {
  organization: { id: string; name: string; code: string };
  expiresAt: string;
  users: number;
  projects: number;
  tasks: number;
  newestProjects: { id: string; name: string; status: string; priority: string }[];
}

/** What the login page may know before anybody has signed in. */
export interface PublicInfo {
  supportEmail: string;
}
