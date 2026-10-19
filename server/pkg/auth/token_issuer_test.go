package auth

import (
	"testing"

	"github.com/lestrrat-go/jwx/jwt"
	"github.com/stretchr/testify/require"
)

func TestIdentityDecoding(t *testing.T) {
	var (
		req = require.New(t)
		ii  = []Identifiable{
			&identity{id: 1, memberOf: []uint64{}},
			&identity{id: 2, memberOf: []uint64{2, 3, 4}},
		}

		tm, err = NewTokenIssuer(WithSecretSigner("test"))
	)

	req.NoError(err)

	for _, i := range ii {
		t.Run(i.String(), func(t *testing.T) {
			var (
				req    = require.New(t)
				token  jwt.Token
				signed []byte
			)

			signed, err = tm.Sign(WithIdentity(i))
			req.NoError(err)

			token, err = jwt.Parse(signed)
			req.NoError(err)

			ift := IdentityFromToken(token)

			req.Equal(i.Identity(), ift.Identity())
			req.Equal(i.Roles(), ift.Roles())
		})

	}
}

func TestImpersonatorDecoding(t *testing.T) {
	var (
		req     = require.New(t)
		tm, err = NewTokenIssuer(WithSecretSigner("test"))
	)
	req.NoError(err)

	signed, err := tm.Sign(WithIdentity(&identity{id: 2, memberOf: []uint64{3}}), WithImpersonator(7))
	req.NoError(err)
	token, err := jwt.Parse(signed)
	req.NoError(err)
	req.Equal(uint64(7), IdentityFromToken(token).ImpersonatorID())
	req.Equal(uint64(7), IdentityWithAgent(IdentityFromToken(token), 9).ImpersonatorID())

	signed, err = tm.Sign(WithIdentity(&identity{id: 2}))
	req.NoError(err)
	token, err = jwt.Parse(signed)
	req.NoError(err)
	req.Zero(IdentityFromToken(token).ImpersonatorID())
}

func TestClientDecoding(t *testing.T) {
	var (
		req     = require.New(t)
		tm, err = NewTokenIssuer(WithSecretSigner("test"))
	)
	req.NoError(err)

	signed, err := tm.Sign(WithIdentity(&identity{id: 2}), WithClientID(42))
	req.NoError(err)
	token, err := jwt.Parse(signed)
	req.NoError(err)
	req.Equal(uint64(42), IdentityFromToken(token).ClientID())
	req.Equal(uint64(42), IdentityWithAgent(IdentityFromToken(token), 9).ClientID())
}
