// Package security contains password hashing and, later, token handling.
package security

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// bcryptCost sets how slow hashing is. Slow is good here: one login barely
// notices it, but guessing millions of stolen hashes becomes impractical.
const bcryptCost = 12

// HashPassword turns a password into a one-way hash. bcrypt adds a random salt,
// so two users with the same password get different hashes. It returns an error
// for passwords longer than 72 bytes, which is bcrypt's limit.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// PasswordMatches reports whether the password belongs to the stored hash.
func PasswordMatches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
