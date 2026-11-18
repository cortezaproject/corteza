package handlers

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type (
	revokeTestTokens struct {
		deleted [][2]uint64
	}

	revokeTestClients struct {
		redirectTestClientService
		revoked [][2]uint64
	}
)

func (*revokeTestTokens) SearchByUserID(context.Context, uint64) (types.AuthOa2tokenSet, error) {
	return nil, nil
}

func (s *revokeTestTokens) DeleteByUserIDClientID(_ context.Context, userID, clientID uint64) error {
	s.deleted = append(s.deleted, [2]uint64{userID, clientID})
	return nil
}

func (*revokeTestTokens) DeleteByUserID(context.Context, uint64) error { return nil }

func (s *revokeTestClients) Revoke(_ context.Context, userID, clientID uint64) error {
	s.revoked = append(s.revoked, [2]uint64{userID, clientID})
	return nil
}

func Test_clientsProc_revokeDeletesTheClientsTokens(t *testing.T) {
	const clientID uint64 = 4242

	user := makeMockUser()
	tokens := &revokeTestTokens{}
	clients := &revokeTestClients{}

	h := prepareClientAuthHandlers(&authServiceMocked{}, &settings.Settings{})
	h.TokenService = tokens
	h.ClientService = clients

	req := &http.Request{PostForm: url.Values{"revoke": {strconv.FormatUint(clientID, 10)}}}
	authReq := prepareClientAuthReq(h, req, user)

	require.NoError(t, h.clientsProc(authReq))
	require.Equal(t, [][2]uint64{{user.ID, clientID}}, tokens.deleted)
	require.Equal(t, [][2]uint64{{user.ID, clientID}}, clients.revoked)
}
