package actionlog

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/stretchr/testify/require"
)

func TestEnrichImpersonator(t *testing.T) {
	req := require.New(t)

	tm, err := auth.NewTokenIssuer(auth.WithSecretSigner("test"))
	req.NoError(err)

	signed, err := tm.Sign(auth.WithIdentity(auth.Authenticated(2)), auth.WithImpersonator(7))
	req.NoError(err)
	token, err := jwt.Parse(signed)
	req.NoError(err)

	ctx := auth.SetIdentityToContext(context.Background(), auth.IdentityFromToken(token))
	a := enrich(ctx, &Action{})
	req.Equal(uint64(2), a.ActorID)
	req.Equal("7", a.Meta[MetaImpersonatorID])

	a = enrich(auth.SetIdentityToContext(context.Background(), auth.Authenticated(2)), &Action{})
	req.NotContains(a.Meta, MetaImpersonatorID)
}

func TestActorIPAddr(t *testing.T) {
	for in, want := range map[string]string{
		"":                                   "",
		"10.0.0.1":                           "10.0.0.1",
		"10.0.0.1:52344":                     "10.0.0.1",
		"[::1]:52344":                        "::1",
		"2001:db8:85a3::8a2e:370:7334":       "2001:db8:85a3::8a2e:370:7334",
		"[2001:db8:85a3::8a2e:370:7334]:443": "2001:db8:85a3::8a2e:370:7334",
		"203.0.113.195, 70.41.3.18":          "203.0.113.195",
		"203.0.113.195 70.41.3.18":           "203.0.113.195",
	} {
		require.Equal(t, want, actorIPAddr(in), in)
	}
}
