package service

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func newCredentialsKey(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 32)
	_, err := rand.Read(raw)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(raw)
}

func rawCredential(t *testing.T, s store.Storer, id uint64) string {
	t.Helper()
	set, err := store.SearchCredentialsRaw(t.Context(), s)
	require.NoError(t, err)
	for _, r := range set {
		if r.ID == id {
			return r.Credentials
		}
	}
	t.Fatalf("credential %d not stored", id)
	return ""
}

// TL;DR: with a key set, a credential is stored sealed and every reader gets
// it back plain, a lookup by value included; boot re-seals what was written
// plain or with the previous key, and with only the previous key left,
// writes everything back plain.
func TestCredentialsSealedAtRest(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	t.Cleanup(func() { _ = types.SetCredentialKeys("", "") })
	keyA, keyB := newCredentialsKey(t), newCredentialsKey(t)

	mk := func(kind, value string) *types.Credential {
		c := &types.Credential{ID: nextID(), OwnerID: 1, Kind: kind, Credentials: types.CredentialSecret(value), CreatedAt: *now()}
		require.NoError(t, store.CreateCredential(ctx, s, c))
		return c
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.MinCost)
	require.NoError(t, err)

	require.NoError(t, types.SetCredentialKeys("", ""))
	legacy := mk("oauth2:google", "refresh-before-the-key")
	password := mk("password", string(hash))
	require.Equal(t, "refresh-before-the-key", rawCredential(t, s, legacy.ID), "with no key a credential is stored plain")

	t.Run("with a key a credential is stored sealed and read plain", func(t *testing.T) {
		require.NoError(t, types.SetCredentialKeys(keyA, ""))
		c := mk("api-key", "sk-secret")

		raw := rawCredential(t, s, c.ID)
		require.True(t, strings.HasPrefix(raw, "enc:v1:"), raw)
		require.NotContains(t, raw, "sk-secret")

		got, err := store.LookupCredentialByID(ctx, s, c.ID)
		require.NoError(t, err)
		require.Equal(t, types.CredentialSecret("sk-secret"), got.Credentials)
	})

	t.Run("a lookup by value still finds a sealed credential", func(t *testing.T) {
		require.NoError(t, types.SetCredentialKeys(keyA, ""))
		link := mk("google", "provider-user-42")
		mk("google", "provider-user-7")

		set, _, err := store.SearchCredentials(ctx, s, types.CredentialFilter{Kind: "google", Credentials: "provider-user-42"})
		require.NoError(t, err)
		require.Len(t, set, 1, "only the credential with that value")
		require.Equal(t, link.ID, set[0].ID)

		set, _, err = store.SearchCredentials(ctx, s, types.CredentialFilter{Kind: "google", Credentials: "provider-user-unknown"})
		require.NoError(t, err)
		require.Empty(t, set, "and none for a value nobody has")
	})

	t.Run("boot seals what was stored plain and leaves password hashes", func(t *testing.T) {
		require.NoError(t, types.SetCredentialKeys(keyA, ""))
		require.NoError(t, ResealCredentials(ctx, zap.NewNop(), s))

		require.True(t, strings.HasPrefix(rawCredential(t, s, legacy.ID), "enc:v1:"))
		require.Equal(t, string(hash), rawCredential(t, s, password.ID))

		got, err := store.LookupCredentialByID(ctx, s, legacy.ID)
		require.NoError(t, err)
		require.Equal(t, types.CredentialSecret("refresh-before-the-key"), got.Credentials)
	})

	t.Run("boot re-seals what the previous key sealed with the current one", func(t *testing.T) {
		before := rawCredential(t, s, legacy.ID)

		require.NoError(t, types.SetCredentialKeys(keyB, keyA))
		require.NoError(t, ResealCredentials(ctx, zap.NewNop(), s))

		after := rawCredential(t, s, legacy.ID)
		require.NotEqual(t, before, after)
		require.False(t, types.CredentialNeedsReseal(after))

		require.NoError(t, types.SetCredentialKeys(keyB, ""))
		got, err := store.LookupCredentialByID(ctx, s, legacy.ID)
		require.NoError(t, err, "the old key is no longer needed")
		require.Equal(t, types.CredentialSecret("refresh-before-the-key"), got.Credentials)
	})

	t.Run("with only the previous key, boot writes everything back plain", func(t *testing.T) {
		require.NoError(t, types.SetCredentialKeys("", keyB))
		require.NoError(t, ResealCredentials(ctx, zap.NewNop(), s))

		require.Equal(t, "refresh-before-the-key", rawCredential(t, s, legacy.ID))
		set, err := store.SearchCredentialsRaw(ctx, s)
		require.NoError(t, err)
		for _, r := range set {
			require.False(t, strings.HasPrefix(r.Credentials, "enc:v1:"), "credential %d is still sealed", r.ID)
		}
	})

	t.Run("a credential sealed with an unknown key does not stop boot", func(t *testing.T) {
		require.NoError(t, types.SetCredentialKeys(keyA, ""))
		c := mk("api-key", "sk-orphan")

		require.NoError(t, types.SetCredentialKeys(keyB, ""))
		require.NoError(t, ResealCredentials(ctx, zap.NewNop(), s))

		_, err := store.LookupCredentialByID(ctx, s, c.ID)
		require.Error(t, err, "it stays unreadable until its key is configured")
	})
}
