package types

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql/driver"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
)

type (
	// CredentialSecret is a credential's value as the database keeps it:
	// sealed on write once a credentials key is set, opened on read with the
	// current or the previous key, and passed through as it is otherwise.
	//
	// Sealing is deterministic (the nonce is derived from the value), so a
	// lookup by value still matches. Bcrypt hashes stay as they are: they are
	// no secret, and a lost key must not lock out password sign-in.
	CredentialSecret string

	credentialKey struct {
		id   string
		aead cipher.AEAD
		mac  []byte
	}
)

const (
	credentialSealedPrefix = "enc:v1:"
	credentialKeyBytes     = 32
)

var credentialKeys struct {
	sync.RWMutex
	current, previous *credentialKey
}

// SetCredentialKeys installs the keys credentials are sealed with (current)
// and still opened with (previous); each is 32 bytes, base64, or empty for
// none
func SetCredentialKeys(current, previous string) error {
	cur, err := parseCredentialKey("current", current)
	if err != nil {
		return err
	}
	prev, err := parseCredentialKey("previous", previous)
	if err != nil {
		return err
	}
	if cur != nil && prev != nil && cur.id == prev.id {
		prev = nil
	}

	credentialKeys.Lock()
	defer credentialKeys.Unlock()
	credentialKeys.current, credentialKeys.previous = cur, prev
	return nil
}

// CredentialKeysSet reports which credentials keys are installed
func CredentialKeysSet() (current, previous bool) {
	credentialKeys.RLock()
	defer credentialKeys.RUnlock()
	return credentialKeys.current != nil, credentialKeys.previous != nil
}

// CredentialNeedsReseal reports whether a value as stored is not in the form
// the current key writes: plain with a key set, sealed with another key, or
// sealed with no key set
func CredentialNeedsReseal(stored string) bool {
	if stored == "" || isBcryptHash(stored) {
		return false
	}

	credentialKeys.RLock()
	cur := credentialKeys.current
	credentialKeys.RUnlock()

	if cur == nil {
		return strings.HasPrefix(stored, credentialSealedPrefix)
	}
	return !strings.HasPrefix(stored, credentialSealedPrefix+cur.id+":")
}

// Value seals the secret with the current key, when one is set
func (v CredentialSecret) Value() (driver.Value, error) {
	s := string(v)
	if s == "" || isBcryptHash(s) || strings.HasPrefix(s, credentialSealedPrefix) {
		return s, nil
	}

	credentialKeys.RLock()
	cur := credentialKeys.current
	credentialKeys.RUnlock()

	if cur == nil {
		return s, nil
	}
	return cur.seal(s), nil
}

// Scan opens a sealed value with the key it names
func (v *CredentialSecret) Scan(src any) error {
	var s string
	switch t := src.(type) {
	case nil:
	case string:
		s = t
	case []byte:
		s = string(t)
	default:
		return fmt.Errorf("cannot scan %T into a credential", src)
	}

	if !strings.HasPrefix(s, credentialSealedPrefix) {
		*v = CredentialSecret(s)
		return nil
	}

	opened, err := openCredential(s)
	if err != nil {
		return err
	}
	*v = CredentialSecret(opened)
	return nil
}

func openCredential(sealed string) (string, error) {
	id, body, ok := strings.Cut(strings.TrimPrefix(sealed, credentialSealedPrefix), ":")
	if !ok {
		return "", fmt.Errorf("stored credential is not in the sealed form")
	}

	credentialKeys.RLock()
	cur, prev := credentialKeys.current, credentialKeys.previous
	credentialKeys.RUnlock()

	for _, k := range []*credentialKey{cur, prev} {
		if k != nil && k.id == id {
			return k.open(body)
		}
	}

	return "", fmt.Errorf("stored credential is sealed with key %s, which is neither CREDENTIALS_ENCRYPTION_KEY nor CREDENTIALS_ENCRYPTION_KEY_PREVIOUS", id)
}

func parseCredentialKey(which, encoded string) (*credentialKey, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return nil, nil
	}

	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("the %s credentials encryption key is not base64: %w", which, err)
	}
	if len(raw) != credentialKeyBytes {
		return nil, fmt.Errorf("the %s credentials encryption key is %d bytes, it must be %d (generate one with: openssl rand -base64 32)", which, len(raw), credentialKeyBytes)
	}

	derive := func(label string) []byte {
		m := hmac.New(sha256.New, raw)
		m.Write([]byte(label))
		return m.Sum(nil)
	}

	block, err := aes.NewCipher(derive("credentials encryption"))
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	sum := sha256.Sum256(raw)
	return &credentialKey{
		id:   hex.EncodeToString(sum[:4]),
		aead: aead,
		mac:  derive("credentials nonce"),
	}, nil
}

func (k *credentialKey) seal(plain string) string {
	m := hmac.New(sha256.New, k.mac)
	m.Write([]byte(plain))
	nonce := m.Sum(nil)[:k.aead.NonceSize()]

	out := k.aead.Seal(append([]byte{}, nonce...), nonce, []byte(plain), []byte(k.id))
	return credentialSealedPrefix + k.id + ":" + base64.RawURLEncoding.EncodeToString(out)
}

func (k *credentialKey) open(body string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil || len(raw) < k.aead.NonceSize() {
		return "", fmt.Errorf("stored credential sealed with key %s is damaged", k.id)
	}

	n := k.aead.NonceSize()
	plain, err := k.aead.Open(nil, raw[:n], raw[n:], []byte(k.id))
	if err != nil {
		return "", fmt.Errorf("stored credential sealed with key %s does not open with it", k.id)
	}
	return string(plain), nil
}

// isBcryptHash reports whether s is a bcrypt password hash
func isBcryptHash(s string) bool {
	return len(s) == 60 && (strings.HasPrefix(s, "$2a$") || strings.HasPrefix(s, "$2b$") || strings.HasPrefix(s, "$2y$"))
}
