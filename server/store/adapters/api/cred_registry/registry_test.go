package cred_registry

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type (
	mockStore struct {
		lookups []uint64
		updates int
	}

	// expiringCred always needs a refresh and carries state to persist
	expiringCred struct{ id uint64 }
)

func (c *expiringCred) ConnectionID() uint64                        { return c.id }
func (c *expiringCred) AuthType() string                            { return "test" }
func (c *expiringCred) GetAccessToken() string                      { return "token" }
func (c *expiringCred) NeedsRefresh() bool                          { return true }
func (c *expiringCred) Refresh(context.Context, *http.Client) error { return nil }
func (c *expiringCred) MarshalState() map[string]any {
	return map[string]any{"accessToken": "token"}
}

func (m *mockStore) LookupDalConnectionByID(ctx context.Context, id uint64) (*types.DalConnection, error) {
	m.lookups = append(m.lookups, id)
	return &types.DalConnection{
		ID: id,
		Config: types.DalConnectionConfig{
			DAL: &types.DalConnectionConfigDAL{
				Params: map[string]any{
					"auth": map[string]any{
						"method": "oauth2_client_credentials",
						"params": map[string]any{},
					},
				},
			},
		},
	}, nil
}

func (m *mockStore) UpdateDalConnection(ctx context.Context, conn ...*types.DalConnection) error {
	m.updates++
	return nil
}

func TestRegistry_StoreAndGet(t *testing.T) {
	reg, err := New(&mockStore{}, zap.NewNop())
	require.NoError(t, err)
	require.NotNil(t, reg)

	cred := NewBearerCredential(1, "test-token")

	err = reg.Store(cred, nil)
	require.NoError(t, err)

	retrieved, err := reg.Get(1)
	require.NoError(t, err)
	require.Equal(t, "test-token", retrieved.GetAccessToken())
}

func TestCredential_NeedsRefresh(t *testing.T) {
	cred := &OAuth2ClientCredsCredential{
		connID:    1,
		ExpiresAt: time.Now().Add(3 * time.Minute), // Expires in 3 minutes
	}

	// Should need refresh (< 5 min buffer)
	require.True(t, cred.NeedsRefresh())

	cred.ExpiresAt = time.Now().Add(10 * time.Minute)
	// Should not need refresh (> 5 min buffer)
	require.False(t, cred.NeedsRefresh())
}

func TestRegistry_PersistOnlyWithPersister(t *testing.T) {
	ctx := context.Background()
	st := &mockStore{}
	reg, err := New(st, zap.NewNop())
	require.NoError(t, err)
	defer reg.Close()

	require.NoError(t, reg.Store(&expiringCred{id: 1}, nil))
	require.NoError(t, reg.Store(&expiringCred{id: 2}, reg.PersistToDal))

	_, err = reg.GetAccessToken(ctx, 1)
	require.NoError(t, err)
	require.Empty(t, st.lookups, "memory-only credential must not be looked up as a DAL connection")

	_, err = reg.GetAccessToken(ctx, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{2}, st.lookups)
	require.Equal(t, 1, st.updates)

	require.NoError(t, reg.Store(&expiringCred{id: 2}, nil))
	_, err = reg.GetAccessToken(ctx, 2)
	require.NoError(t, err)
	require.Equal(t, 1, st.updates, "re-storing without a persister drops the old one")
}
