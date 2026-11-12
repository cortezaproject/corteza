package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// TL;DR: one token per provider account: connecting a second account of the
// same provider keeps the first account's token for the connections using it,
// and connecting the same account again still shares one token.
func TestOAuth2CredentialPerAccount(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &configuredConnection{store: s}
	const user = 41

	work, err := svc.upsertOAuth2Credential(ctx, user, "google", "work@example.com", "refresh-work", "https://oauth2.example/token", 0)
	require.NoError(t, err)

	again, err := svc.upsertOAuth2Credential(ctx, user, "google", "work@example.com", "refresh-work-2", "https://oauth2.example/token", 0)
	require.NoError(t, err)
	require.Equal(t, work.ID, again.ID, "the same account shares one token")

	home, err := svc.upsertOAuth2Credential(ctx, user, "google", "home@example.com", "refresh-home", "https://oauth2.example/token", 0)
	require.NoError(t, err)
	require.NotEqual(t, work.ID, home.ID, "another account gets its own token")

	stored, err := s.LookupCredentialByID(ctx, work.ID)
	require.NoError(t, err)
	require.Equal(t, types.CredentialSecret("refresh-work-2"), stored.Credentials, "and the first account's token is left alone")

	t.Run("a token saved before accounts were recorded is matched by its label", func(t *testing.T) {
		const owner = 42
		legacy := &types.Credential{ID: nextID(), OwnerID: owner, Kind: "oauth2:google", Label: "google old@example.com", Credentials: "refresh-old", CreatedAt: *now()}
		require.NoError(t, s.CreateCredential(ctx, legacy))

		got, err := svc.upsertOAuth2Credential(ctx, owner, "google", "OLD@example.com", "refresh-old-2", "", 0)
		require.NoError(t, err)
		require.Equal(t, legacy.ID, got.ID)

		other, err := svc.upsertOAuth2Credential(ctx, owner, "google", "new@example.com", "refresh-new", "", 0)
		require.NoError(t, err)
		require.NotEqual(t, legacy.ID, other.ID)
	})

	t.Run("with no email the connection keeps the token it uses", func(t *testing.T) {
		const owner = 43
		a, err := svc.upsertOAuth2Credential(ctx, owner, "google", "a@example.com", "refresh-a", "", 0)
		require.NoError(t, err)
		b, err := svc.upsertOAuth2Credential(ctx, owner, "google", "b@example.com", "refresh-b", "", 0)
		require.NoError(t, err)

		got, err := svc.upsertOAuth2Credential(ctx, owner, "google", "", "refresh-b-2", "", b.ID)
		require.NoError(t, err)
		require.Equal(t, b.ID, got.ID)

		stored, err := s.LookupCredentialByID(ctx, a.ID)
		require.NoError(t, err)
		require.Equal(t, types.CredentialSecret("refresh-a"), stored.Credentials, "the other account is left alone")
	})

	t.Run("a token with no account recorded is taken for the first account that consents", func(t *testing.T) {
		const owner = 44
		anon, err := svc.upsertOAuth2Credential(ctx, owner, "github", "", "refresh-anon", "", 0)
		require.NoError(t, err)

		got, err := svc.upsertOAuth2Credential(ctx, owner, "github", "dev@example.com", "refresh-dev", "", 0)
		require.NoError(t, err)
		require.Equal(t, anon.ID, got.ID)
		require.Equal(t, "dev@example.com", credentialAccount(got, "github"))
	})
}
