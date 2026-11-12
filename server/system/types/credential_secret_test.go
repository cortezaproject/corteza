package types

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func newCredentialKey(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 32)
	_, err := rand.Read(raw)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(raw)
}

func storedCredential(t *testing.T, v CredentialSecret) string {
	t.Helper()
	out, err := v.Value()
	require.NoError(t, err)
	return out.(string)
}

func openedCredential(t *testing.T, stored string) (CredentialSecret, error) {
	t.Helper()
	var v CredentialSecret
	err := v.Scan(stored)
	return v, err
}

func TestCredentialSecret(t *testing.T) {
	t.Cleanup(func() { _ = SetCredentialKeys("", "") })
	keyA, keyB := newCredentialKey(t), newCredentialKey(t)

	t.Run("with no key a value is stored and read as it is", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys("", ""))
		require.Equal(t, "token", storedCredential(t, "token"))
		v, err := openedCredential(t, "token")
		require.NoError(t, err)
		require.Equal(t, CredentialSecret("token"), v)
	})

	t.Run("with a key a value is sealed and opens back", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		stored := storedCredential(t, "token")
		require.True(t, strings.HasPrefix(stored, "enc:v1:"))
		require.NotContains(t, stored, "token")

		v, err := openedCredential(t, stored)
		require.NoError(t, err)
		require.Equal(t, CredentialSecret("token"), v)
	})

	t.Run("equal values seal equally, so a lookup by value matches", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		require.Equal(t, storedCredential(t, "same"), storedCredential(t, "same"))
		require.NotEqual(t, storedCredential(t, "same"), storedCredential(t, "other"))
	})

	t.Run("a plain value written before the key still reads", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		v, err := openedCredential(t, "legacy")
		require.NoError(t, err)
		require.Equal(t, CredentialSecret("legacy"), v)
	})

	t.Run("a bcrypt hash is never sealed", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		hash, err := bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.MinCost)
		require.NoError(t, err)
		require.Equal(t, string(hash), storedCredential(t, CredentialSecret(hash)))
		require.False(t, CredentialNeedsReseal(string(hash)))
	})

	t.Run("the previous key opens what it sealed", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		stored := storedCredential(t, "token")

		require.NoError(t, SetCredentialKeys(keyB, keyA))
		v, err := openedCredential(t, stored)
		require.NoError(t, err)
		require.Equal(t, CredentialSecret("token"), v)
		require.True(t, CredentialNeedsReseal(stored), "and it is re-sealed with the current one")
		require.False(t, CredentialNeedsReseal(storedCredential(t, "token")))
	})

	t.Run("an unknown key does not open, and says which settings it tried", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		stored := storedCredential(t, "token")

		require.NoError(t, SetCredentialKeys(keyB, ""))
		_, err := openedCredential(t, stored)
		require.ErrorContains(t, err, "CREDENTIALS_ENCRYPTION_KEY")

		require.NoError(t, SetCredentialKeys("", ""))
		_, err = openedCredential(t, stored)
		require.Error(t, err)
	})

	t.Run("with only the previous key, sealed values are written back plain", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		stored := storedCredential(t, "token")

		require.NoError(t, SetCredentialKeys("", keyA))
		require.True(t, CredentialNeedsReseal(stored))
		v, err := openedCredential(t, stored)
		require.NoError(t, err)
		require.Equal(t, "token", storedCredential(t, v))
		require.False(t, CredentialNeedsReseal("token"))
	})

	t.Run("with a key, plain values need sealing", func(t *testing.T) {
		require.NoError(t, SetCredentialKeys(keyA, ""))
		require.True(t, CredentialNeedsReseal("legacy"))
		require.False(t, CredentialNeedsReseal(""))
	})

	t.Run("a malformed key is refused", func(t *testing.T) {
		require.ErrorContains(t, SetCredentialKeys("not base64!", ""), "not base64")
		require.ErrorContains(t, SetCredentialKeys(base64.StdEncoding.EncodeToString([]byte("short")), ""), "must be 32")
		require.ErrorContains(t, SetCredentialKeys("", "not base64!"), "previous")
	})
}
