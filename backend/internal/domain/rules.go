package domain

import (
	"regexp"
	"unicode"
)

// TenantCode allows lowercase words joined by hyphens, such as "acme-labs".
var TenantCode = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const (
	minPasswordLength = 8
	maxPasswordBytes  = 72 // bcrypt cannot use more
)

// PasswordProblem explains why a new password is not acceptable. It returns an
// empty text for a good password.
func PasswordProblem(password string) string {
	var hasLetter, hasDigit bool
	for _, char := range password {
		hasLetter = hasLetter || unicode.IsLetter(char)
		hasDigit = hasDigit || unicode.IsDigit(char)
	}
	switch {
	case len([]rune(password)) < minPasswordLength:
		return "Use at least 8 characters."
	case len(password) > maxPasswordBytes:
		return "This password is too long."
	case !hasLetter || !hasDigit:
		return "Use at least one letter and one number."
	default:
		return ""
	}
}
