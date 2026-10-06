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
