package security

// Time-based one-time codes (RFC 6238), as made by authenticator apps: a 6-digit
// number that changes every 30 seconds.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"time"
)

const totpPeriod = 30 // seconds

var totpEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewTOTPSecret returns a random 160-bit key in the form authenticator apps accept.
func NewTOTPSecret() string {
	key := make([]byte, 20)
	_, _ = rand.Read(key) // never fails
	return totpEncoding.EncodeToString(key)
}

// TOTPURI is the link an authenticator app on the same device can open.
func TOTPURI(secret, email string) string {
	return "otpauth://totp/ProjectSphere:" + url.PathEscape(email) + "?issuer=ProjectSphere&secret=" + secret
}

// TOTPStep is the number of the 30-second window that contains the time.
func TOTPStep(at time.Time) int64 { return at.Unix() / totpPeriod }

// TOTPCode is the code for one window, or an empty text for an unreadable secret.
func TOTPCode(secret string, step int64) string {
	key, err := totpEncoding.DecodeString(secret)
	if err != nil {
		return ""
	}
	mac := hmac.New(sha1.New, key)
	_ = binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	number := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", number%1_000_000)
}

// MatchTOTP returns the window of the code. One window before and after is accepted,
// because the clock of a phone is never exactly right.
func MatchTOTP(secret, code string, now time.Time) (int64, bool) {
	current := TOTPStep(now)
	for _, step := range []int64{current - 1, current, current + 1} {
		expected := TOTPCode(secret, step)
		if expected != "" && subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}
