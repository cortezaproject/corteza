package app

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/stretchr/testify/require"
)

// Provisioning on its own, as the provision command runs it, brings up the
// envoy service its configuration import needs
func TestProvisionOnItsOwn(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)

	prev := envoyx.Initialized()
	var kept *envoyx.Service
	if prev {
		kept = envoyx.Global()
	}
	envoyx.SetGlobal(nil)
	t.Cleanup(func() { envoyx.SetGlobal(kept) })

	a := New()
	a.Opt = options.Init()
	a.Opt.DB.DSN = "sqlite3://file::memory:?cache=shared&mode=memory"
	a.Opt.Upgrade.Always = true
	a.Opt.Provision.Always = true
	a.Opt.Auth.Secret = string(rand.Bytes(32))
	a.Opt.Locale.Path = "../../locale"
	a.Opt.Locale.DevelopmentMode = true

	require.NotPanics(t, func() {
		require.NoError(t, a.Provision(ctx))
	})
	require.True(t, envoyx.Initialized())
}
