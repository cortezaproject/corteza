package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a connection whose credential cannot load is logged once, skipped
// with growing backoff, and logged again only when the cause changes or it
// recovers.
func TestConnectionPollHealth_LogOnceAndBackOff(t *testing.T) {
	h := &connectionPollHealth{failing: map[uint64]*pollFailure{}}
	t0 := time.Unix(1_000_000, 0)
	down := errors.New("token URL unresolved")

	require.True(t, h.due(1, t0))
	require.True(t, h.fail(1, down, t0), "first failure is logged")
	require.False(t, h.due(1, t0.Add(30*time.Second)))
	require.True(t, h.due(1, t0.Add(time.Minute)))

	require.False(t, h.fail(1, down, t0.Add(time.Minute)), "same cause is not logged again")
	require.False(t, h.due(1, t0.Add(2*time.Minute)), "second failure waits 2m")
	require.True(t, h.due(1, t0.Add(3*time.Minute)))

	now := t0
	for i := 0; i < 10; i++ {
		h.fail(1, down, now)
	}
	require.False(t, h.due(1, now.Add(pollBackoffMax-time.Second)))
	require.True(t, h.due(1, now.Add(pollBackoffMax)), "backoff is capped")

	require.True(t, h.fail(1, errors.New("credential missing"), now), "a new cause is logged")

	require.True(t, h.ok(1), "recovery of a failing connection is reported")
	require.False(t, h.ok(1), "a healthy connection reports nothing")
	require.True(t, h.due(1, now))
	require.True(t, h.due(2, now), "other connections are unaffected")
}

// unreachableAppstore is an app store that cannot be reached.
type unreachableAppstore struct{ oneEntryAppstore }

func (unreachableAppstore) GetOAuthApp(context.Context, string) (*appstore.OAuthApp, error) {
	return nil, errors.New("dial tcp 127.0.0.1:2281: connect: connection refused")
}

// TL;DR: when an OAuth credential cannot be loaded, the error names why —
// instead of the poll later failing with "credential not found".
func TestEnsureOAuth2Credential_NamesTheCause(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	reg, err := cred_registry.New(s, zap.NewNop())
	require.NoError(t, err)
	cred_registry.SetDefault(reg)
	t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })

	prevSettings, prevConn := CurrentSettings, DefaultConnection
	t.Cleanup(func() { CurrentSettings, DefaultConnection = prevSettings, prevConn })
	CurrentSettings = &types.AppSettings{}
	DefaultConnection = nil

	credID := nextID()
	require.NoError(t, store.CreateCredential(ctx, s, &types.Credential{ID: credID, Credentials: "refresh-token"}))

	conn := &types.Connection{}
	conn.Service.Auth = types.ConnectionAuth{Method: "oauth2_authorization_code", OAuthApp: "google"}
	cc := func(credentialID uint64) *types.ConfiguredConnection {
		c := &types.ConfiguredConnection{ID: nextID()}
		c.Config.CredentialID = credentialID
		return c
	}

	err = ensureOAuth2Credential(ctx, s, cc(0), conn)
	require.ErrorContains(t, err, "no stored OAuth credential")

	err = ensureOAuth2Credential(ctx, s, cc(credID), conn)
	require.ErrorContains(t, err, `OAuth app "google" is not configured`)

	CurrentSettings.Connection.OAuth.Apps = types.ConnectionOAuthAppSet{{Handle: "google", ClientID: "id", ClientSecret: "secret"}}

	err = ensureOAuth2Credential(ctx, s, cc(nextID()), conn)
	require.ErrorContains(t, err, "could not be loaded")

	err = ensureOAuth2Credential(ctx, s, cc(credID), conn)
	require.ErrorContains(t, err, "not in the appstore catalog or settings")

	DefaultConnection = &connection{services: &connectionServices{catalog: unreachableAppstore{}}}
	err = ensureOAuth2Credential(ctx, s, cc(credID), conn)
	require.ErrorContains(t, err, "appstore lookup failed")
	require.ErrorContains(t, err, "connection refused")

	CurrentSettings.Connection.OAuth.Apps[0].TokenURL = "https://oauth2.googleapis.com/token"
	ok := cc(credID)
	require.NoError(t, ensureOAuth2Credential(ctx, s, ok, conn))
	_, err = cred_registry.Default().Get(ok.ID)
	require.NoError(t, err, "a resolved credential lands in the registry")
}

// countingAppstore answers OAuth app lookups with a token URL and counts them.
type countingAppstore struct {
	oneEntryAppstore
	calls *int
}

func (f countingAppstore) GetOAuthApp(_ context.Context, handle string) (*appstore.OAuthApp, error) {
	*f.calls++
	return &appstore.OAuthApp{Handle: handle, TokenURL: "https://catalog.example/token"}, nil
}

// TL;DR: an installed OAuth connection refreshes its token without the
// appstore. Example: the appstore went down and every Google trigger stopped,
// because the token URL was fetched from it on every credential load.
func TestEnsureOAuth2Credential_TokenURLLivesOnTheCredential(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	reg, err := cred_registry.New(s, zap.NewNop())
	require.NoError(t, err)
	cred_registry.SetDefault(reg)
	t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })

	prevSettings, prevConn := CurrentSettings, DefaultConnection
	t.Cleanup(func() { CurrentSettings, DefaultConnection = prevSettings, prevConn })
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Connection.OAuth.Apps = types.ConnectionOAuthAppSet{{Handle: "google", ClientID: "id", ClientSecret: "secret"}}

	conn := &types.Connection{}
	conn.Service.Auth = types.ConnectionAuth{Method: "oauth2_authorization_code", OAuthApp: "google"}
	cc := func(credentialID uint64) *types.ConfiguredConnection {
		c := &types.ConfiguredConnection{ID: nextID()}
		c.Config.CredentialID = credentialID
		return c
	}
	loaded := func(c *types.ConfiguredConnection) {
		t.Helper()
		_, err := cred_registry.Default().Get(c.ID)
		require.NoError(t, err)
	}

	t.Run("connecting keeps the token URL, and refresh needs no appstore", func(t *testing.T) {
		svc := &configuredConnection{store: s}
		rec, err := svc.upsertOAuth2Credential(ctx, nextID(), "google", "me@example.com", "refresh-token", "https://oauth2.googleapis.com/token", 0)
		require.NoError(t, err)
		require.Equal(t, "https://oauth2.googleapis.com/token", credentialTokenURL(rec))

		DefaultConnection = &connection{services: &connectionServices{catalog: unreachableAppstore{}}}
		c := cc(rec.ID)
		require.NoError(t, ensureOAuth2Credential(ctx, s, c, conn))
		loaded(c)
	})

	t.Run("an older credential asks the appstore once and keeps the answer", func(t *testing.T) {
		credID := nextID()
		require.NoError(t, store.CreateCredential(ctx, s, &types.Credential{ID: credID, Credentials: "refresh-token"}))

		calls := 0
		DefaultConnection = &connection{services: &connectionServices{catalog: countingAppstore{calls: &calls}}}
		require.NoError(t, ensureOAuth2Credential(ctx, s, cc(credID), conn))
		require.Equal(t, 1, calls)

		stored, err := store.LookupCredentialByID(ctx, s, credID)
		require.NoError(t, err)
		require.Equal(t, "https://catalog.example/token", credentialTokenURL(stored))

		DefaultConnection = &connection{services: &connectionServices{catalog: unreachableAppstore{}}}
		c := cc(credID)
		require.NoError(t, ensureOAuth2Credential(ctx, s, c, conn), "the kept URL works with the appstore down")
		loaded(c)
	})

	t.Run("reconnecting keeps other meta and an existing URL when none is given", func(t *testing.T) {
		svc := &configuredConnection{store: s}
		owner := nextID()
		rec, err := svc.upsertOAuth2Credential(ctx, owner, "google", "", "refresh-token", "https://oauth2.googleapis.com/token", 0)
		require.NoError(t, err)

		rec, err = svc.upsertOAuth2Credential(ctx, owner, "google", "", "", "", 0)
		require.NoError(t, err)
		require.Equal(t, "https://oauth2.googleapis.com/token", credentialTokenURL(rec))
	})
}
