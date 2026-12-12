package app

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type apigwSettingsAllowAll struct{}

func (apigwSettingsAllowAll) CanReadSettings(context.Context) bool   { return true }
func (apigwSettingsAllowAll) CanManageSettings(context.Context) bool { return true }

// withApigwSettingsStore points the settings service at an empty in-memory
// store for the length of the test.
func withApigwSettingsStore(t *testing.T) (context.Context, store.Storer, *types.AppSettings) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	require.NoError(t, store.TruncateSettingValues(ctx, s))

	current := &types.AppSettings{}
	prev := sysService.DefaultSettings
	sysService.DefaultSettings = sysService.Settings(ctx, s, zap.NewNop(), apigwSettingsAllowAll{}, nil, current, options.WebappOpt{})
	t.Cleanup(func() { sysService.DefaultSettings = prev })

	return ctx, s, current
}

func apigwEnv(profiler, global, follow bool) options.ApigwOpt {
	return options.ApigwOpt{
		Enabled:              true,
		ProfilerEnabled:      profiler,
		ProfilerGlobal:       global,
		ProxyFollowRedirects: follow,
		ProxyOutboundTimeout: 30 * time.Second,
	}
}

func storeSetting(t *testing.T, ctx context.Context, s store.Storer, name string, val interface{}) {
	v := &types.SettingValue{Name: name, UpdatedAt: time.Now()}
	require.NoError(t, v.SetSetting(val))
	require.NoError(t, store.UpsertSettingValue(ctx, s, v))
}

func storedApigw(t *testing.T, ctx context.Context, s store.Storer) (profiler, global, follow bool) {
	get := func(name string) bool {
		v, err := store.LookupSettingValueByNameOwnedBy(ctx, s, name, 0)
		require.NoError(t, err, name)
		return v.Bool()
	}

	return get("apigw.profiler.enabled"), get("apigw.profiler.global"), get("apigw.proxy.follow-redirects")
}

func bootApigw(t *testing.T, ctx context.Context, current *types.AppSettings, opt options.ApigwOpt) {
	require.NoError(t, applyApigwOptionsToSettings(ctx, zap.NewNop(), opt, current))
}

// The settings the Integration gateway card saves take their APIGW_* value
// when nothing is stored, and again only when that value changes.
func TestApigwOptionsSeedTheCardSettings(t *testing.T) {
	t.Run("nothing stored takes the environment", func(t *testing.T) {
		ctx, s, current := withApigwSettingsStore(t)

		bootApigw(t, ctx, current, apigwEnv(true, false, true))

		p, g, f := storedApigw(t, ctx, s)
		require.Equal(t, []bool{true, false, true}, []bool{p, g, f})
	})

	t.Run("a saved value outlives restarts with the same environment", func(t *testing.T) {
		ctx, s, current := withApigwSettingsStore(t)
		env := apigwEnv(true, false, true)

		bootApigw(t, ctx, current, env)
		storeSetting(t, ctx, s, "apigw.profiler.enabled", false)
		storeSetting(t, ctx, s, "apigw.proxy.follow-redirects", false)

		bootApigw(t, ctx, current, env)
		bootApigw(t, ctx, current, env)

		p, g, f := storedApigw(t, ctx, s)
		require.Equal(t, []bool{false, false, false}, []bool{p, g, f})
	})

	t.Run("a changed environment value is applied, the rest stay as saved", func(t *testing.T) {
		ctx, s, current := withApigwSettingsStore(t)

		bootApigw(t, ctx, current, apigwEnv(true, false, true))
		storeSetting(t, ctx, s, "apigw.profiler.enabled", false)
		storeSetting(t, ctx, s, "apigw.proxy.follow-redirects", false)

		bootApigw(t, ctx, current, apigwEnv(true, true, true))

		p, g, f := storedApigw(t, ctx, s)
		require.Equal(t, []bool{false, true, false}, []bool{p, g, f})

		bootApigw(t, ctx, current, apigwEnv(true, true, true))
		p, g, f = storedApigw(t, ctx, s)
		require.Equal(t, []bool{false, true, false}, []bool{p, g, f})
	})

	t.Run("first start over saved values keeps them and records the environment", func(t *testing.T) {
		ctx, s, current := withApigwSettingsStore(t)
		storeSetting(t, ctx, s, "apigw.profiler.enabled", false)
		storeSetting(t, ctx, s, "apigw.profiler.global", true)
		storeSetting(t, ctx, s, "apigw.proxy.follow-redirects", false)

		bootApigw(t, ctx, current, apigwEnv(true, false, true))

		p, g, f := storedApigw(t, ctx, s)
		require.Equal(t, []bool{false, true, false}, []bool{p, g, f})

		bootApigw(t, ctx, current, apigwEnv(true, false, false))
		p, g, f = storedApigw(t, ctx, s)
		require.Equal(t, []bool{false, true, false}, []bool{p, g, f}, "follow-redirects false equals what is stored")

		bootApigw(t, ctx, current, apigwEnv(true, false, true))
		p, g, f = storedApigw(t, ctx, s)
		require.Equal(t, []bool{false, true, true}, []bool{p, g, f}, "follow-redirects changed back to true")
	})

	t.Run("enabled and the outbound timeout follow the environment at every start", func(t *testing.T) {
		ctx, s, current := withApigwSettingsStore(t)
		env := apigwEnv(true, false, true)

		bootApigw(t, ctx, current, env)
		storeSetting(t, ctx, s, "apigw.enabled", false)
		storeSetting(t, ctx, s, "apigw.proxy.outbound-timeout", time.Second)

		bootApigw(t, ctx, current, env)

		enabled, err := store.LookupSettingValueByNameOwnedBy(ctx, s, "apigw.enabled", 0)
		require.NoError(t, err)
		require.True(t, enabled.Bool())
		require.Equal(t, 30*time.Second, current.Apigw.Proxy.OutboundTimeout)
	})

	t.Run("the remembered environment is not part of the decoded settings", func(t *testing.T) {
		ctx, s, current := withApigwSettingsStore(t)

		bootApigw(t, ctx, current, apigwEnv(false, true, false))

		_, err := store.LookupSettingValueByNameOwnedBy(ctx, s, "apigw.env-applied", 0)
		require.NoError(t, err)
		require.False(t, current.Apigw.Profiler.Enabled)
		require.True(t, current.Apigw.Profiler.Global)
		require.False(t, current.Apigw.Proxy.FollowRedirects)
	})
}
