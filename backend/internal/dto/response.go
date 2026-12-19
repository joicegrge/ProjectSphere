// Package dto (Data Transfer Objects) defines the JSON shapes of the API.
//
// DTOs are separate from database entities, so private columns such as a
// password hash can never be sent to the client by accident.
package dto

// ErrorResponse is the single shape used for every API error.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody describes what went wrong.
type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"` // matches request_id in the server logs

	// Fields maps a field name to its problem. Only set for validation errors.
	Fields map[string]string `json:"fields,omitempty"`
}

// HealthResponse is returned by the health-check endpoints.
type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database,omitempty"`
}
