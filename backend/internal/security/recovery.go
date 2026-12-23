package security

import (
	"crypto/rand"
	"strings"
)

// NewRecoveryCode returns a random code such as "K7QF2-M9XRT-4HBNC-WZ6PD". It has
// 100 bits of randomness, so it cannot be guessed.
func NewRecoveryCode() string {
	letters := rand.Text()[:20]
	return strings.Join([]string{letters[0:5], letters[5:10], letters[10:15], letters[15:20]}, "-")
}

// NormalizeRecoveryCode removes what people change when they type a code: hyphens,
// spaces and lower case.
func NormalizeRecoveryCode(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
}
