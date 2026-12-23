package security

import "testing"

// The key "12345678901234567890" and the results are from RFC 6238.
func TestTOTPCodeMatchesTheStandard(t *testing.T) {
	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	for seconds, want := range map[int64]string{59: "287082", 1111111109: "081804", 2000000000: "279037"} {
		if got := TOTPCode(secret, seconds/totpPeriod); got != want {
			t.Errorf("code at %d = %s, want %s", seconds, got, want)
		}
	}
}
