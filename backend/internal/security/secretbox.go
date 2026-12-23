package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// SecretBox encrypts values that must be read back later, so a copy of the database
// alone does not reveal them. The key is derived from the application's secret.
type SecretBox struct{ gcm cipher.AEAD }

// NewSecretBox creates the box.
func NewSecretBox(secret string) (*SecretBox, error) {
	// The prefix keeps this key different from the one that signs login tokens.
	key := sha256.Sum256([]byte("projectsphere:secretbox:" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("create cipher mode: %w", err)
	}
	return &SecretBox{gcm: gcm}, nil
}

// Seal encrypts a value.
func (b *SecretBox) Seal(value string) string {
	nonce := make([]byte, b.gcm.NonceSize())
	_, _ = rand.Read(nonce[:0])
	return base64.StdEncoding.EncodeToString(b.gcm.Seal(nil, nonce, []byte(value), nil))
}

// Open decrypts a value made by Seal.
func (b *SecretBox) Open(sealed string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return "", errors.New("decrypt: not a sealed value")
	}
	value, err := b.gcm.Open(nil, nil, data, nil)
	if err != nil {
		return "", errors.New("decrypt: wrong key or damaged value")
	}
	return string(value), nil
}
