package expr

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

const (
	tokenBytesDefault = 32
	tokenBytesMin     = 16
	tokenBytesMax     = 64
)

// randomToken is a secret from the operating system's secure source: n random
// bytes (32 when none is given) as URL-safe base64 without padding.
func randomToken(n ...int) (string, error) {
	return RandomToken(n...)
}

// RandomToken is randomToken for any caller that mints secrets.
func RandomToken(n ...int) (string, error) {
	size := tokenBytesDefault
	switch len(n) {
	case 0:
	case 1:
		size = n[0]
	default:
		return "", fmt.Errorf("randomToken takes at most one argument, got %d", len(n))
	}

	if size < tokenBytesMin || size > tokenBytesMax {
		return "", fmt.Errorf("randomToken takes %d to %d bytes, got %d", tokenBytesMin, tokenBytesMax, size)
	}

	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("randomToken: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
