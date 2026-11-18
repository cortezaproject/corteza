package auth

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestTokenServiceDeleteByUserIDClientID(t *testing.T) {
	const (
		userID   uint64 = 100
		otherID  uint64 = 200
		clientID uint64 = 10
		keptID   uint64 = 20
	)

	ctx := context.Background()
	mem, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), mem))

	for i, tk := range []struct{ user, client uint64 }{
		{userID, clientID}, {userID, clientID}, {userID, keptID}, {otherID, clientID},
	} {
		require.NoError(t, store.CreateAuthOa2token(ctx, mem, &types.AuthOa2token{
			ID: uint64(i + 1), UserID: tk.user, ClientID: tk.client, Access: "a", Refresh: "r", Code: "c",
			CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour), Data: []byte("{}"),
		}))
	}

	svc := tokenService{store: mem}
	require.NoError(t, svc.DeleteByUserIDClientID(ctx, userID, clientID))

	left := func(user uint64) []uint64 {
		set, err := svc.SearchByUserID(ctx, user)
		require.NoError(t, err)
		out := []uint64{}
		for _, tk := range set {
			out = append(out, tk.ClientID)
		}
		return out
	}

	require.Equal(t, []uint64{keptID}, left(userID), "only the revoked client's tokens go")
	require.Equal(t, []uint64{clientID}, left(otherID), "another user's tokens for the client stay")
}
