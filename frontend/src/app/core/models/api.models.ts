/** Error returned by every API endpoint (Go: dto.ErrorResponse). */
export interface ApiErrorResponse {
  error: {
    code: string;
    message: string;
    requestId: string;
  };
}

/** Result of the health-check endpoints (Go: dto.HealthResponse). */
export interface HealthResponse {
  status: string;
  database?: string;
}
