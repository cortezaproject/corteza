package provision

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: the former product name and the placeholder address older installs
// were provisioned with are replaced; a sender an admin set is left alone.
func Test_clearSenderPlaceholders(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	read := func(name string) (string, bool) {
		v, err := store.LookupSettingValueByNameOwnedBy(ctx, s, name, 0)
		if errors.IsNotFound(err) {
			return "", false
		}
		require.NoError(t, err)
		return v.String(), true
	}

	require.NoError(t, store.CreateSettingValue(ctx, s,
		types.MakeSettingValue("auth.mail.from-name", "Corteza"),
		types.MakeSettingValue("auth.mail.from-address", "info@example.tld"),
	))
	require.NoError(t, clearSenderPlaceholders(ctx, zap.NewNop(), s))

	name, _ := read("auth.mail.from-name")
	require.Equal(t, "@Human", name)
	_, has := read("auth.mail.from-address")
	require.False(t, has, "the placeholder address is removed")

	require.NoError(t, store.DeleteSettingValueByOwnedByName(ctx, s, 0, "auth.mail.from-name"))
	require.NoError(t, store.CreateSettingValue(ctx, s,
		types.MakeSettingValue("auth.mail.from-name", "Acme Support"),
		types.MakeSettingValue("auth.mail.from-address", "help@acme.test"),
	))
	require.NoError(t, clearSenderPlaceholders(ctx, zap.NewNop(), s))

	name, _ = read("auth.mail.from-name")
	addr, _ := read("auth.mail.from-address")
	require.Equal(t, "Acme Support", name)
	require.Equal(t, "help@acme.test", addr)
}
