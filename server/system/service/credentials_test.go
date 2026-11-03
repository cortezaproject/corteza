package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	internalAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type credentialsAllowAll struct{}

func (credentialsAllowAll) CanManageCredentialsOnUser(context.Context, *types.User) bool {
	return true
}

func TestCredentialsDelete_SignsOutOnPasswordRemoval(t *testing.T) {
	const adminID = 1000

	ctx := context.Background()
	mem, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), mem))
	svc := &credentials{ac: credentialsAllowAll{}, store: mem}

	// Each case owns a user, one credential of the given kind and one token,
	// all keyed by ownerID: the in-memory store is shared between cases.
	setup := func(t *testing.T, ownerID uint64, kind string) {
		require.NoError(t, store.CreateUser(ctx, mem, &types.User{
			ID: ownerID, Email: fmt.Sprintf("owner-%d@example.test", ownerID), Kind: types.NormalUser, CreatedAt: time.Now(),
		}))
		require.NoError(t, store.CreateCredential(ctx, mem, &types.Credential{
			ID: ownerID + 1, OwnerID: ownerID, Kind: kind, Credentials: "x", CreatedAt: time.Now(),
		}))
		require.NoError(t, store.CreateAuthOa2token(ctx, mem, &types.AuthOa2token{
			ID: ownerID + 2, UserID: ownerID, Access: "a", Refresh: "r", Code: "c",
			CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour), Data: []byte("{}"),
		}))
	}

	tokens := func(t *testing.T, ownerID uint64) int {
		tt, _, err := store.SearchAuthOa2tokens(ctx, mem, types.AuthOa2tokenFilter{UserID: ownerID})
		require.NoError(t, err)
		return len(tt)
	}

	as := func(id uint64) context.Context {
		return internalAuth.SetIdentityToContext(context.Background(), internalAuth.Authenticated(id))
	}

	t.Run("someone else removing a password signs the owner out", func(t *testing.T) {
		setup(t, 1100, credentialsTypePassword)
		require.NoError(t, svc.Delete(as(adminID), 1100, 1101))
		require.Equal(t, 0, tokens(t, 1100))
	})

	t.Run("the owner removing their own password stays signed in", func(t *testing.T) {
		setup(t, 1200, credentialsTypePassword)
		require.NoError(t, svc.Delete(as(1200), 1200, 1201))
		require.Equal(t, 1, tokens(t, 1200))
	})

	t.Run("removing another kind of credential keeps the owner signed in", func(t *testing.T) {
		setup(t, 1300, "google")
		require.NoError(t, svc.Delete(as(adminID), 1300, 1301))
		require.Equal(t, 1, tokens(t, 1300))
	})
}
