package security

import (
	"strings"
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	const password = "Correct-Horse-1"

	first, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(first, password) {
		t.Error("the hash must not contain the password")
	}
	if first == second {
		t.Error("the same password must give different hashes (random salt)")
	}
	if !PasswordMatches(first, password) {
		t.Error("the correct password was rejected")
	}
	if PasswordMatches(first, "wrong") {
		t.Error("a wrong password was accepted")
	}
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Error("a password over 72 bytes must be refused, not silently cut")
	}
}
