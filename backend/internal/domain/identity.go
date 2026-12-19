package domain

import "github.com/google/uuid"

// Identity is the logged-in user of a request. It is built from the database by
// the authentication middleware. It is the only source of the tenant ID.
type Identity struct {
	UserID   uuid.UUID
	TenantID *uuid.UUID // nil for a Super Admin
	Role     Role
}
