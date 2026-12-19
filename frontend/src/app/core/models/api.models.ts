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
