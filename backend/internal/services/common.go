package services

import "projectsphere/backend/internal/domain"

// Actor is the logged-in user who performs an action, with the address they use.
// Services need both to write the history.
type Actor struct {
	domain.Identity
	IPAddress string
}

// Page is one page of a list together with the number of all matches.
type Page[T any] struct {
	Items []T
	Total int
}
