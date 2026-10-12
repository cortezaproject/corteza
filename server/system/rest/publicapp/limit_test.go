package publicapp

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

func TestLimiter(t *testing.T) {
	now := time.Unix(600, 0)
	l := &limiter{now: func() time.Time { return now }}
	app := &types.Application{ID: 1, Public: &types.ApplicationPublic{CallsPerMinute: 3, WritesPerMinute: 1}}
	other := &types.Application{ID: 2, Public: &types.ApplicationPublic{CallsPerMinute: 3, WritesPerMinute: 1}}

	require.True(t, l.allow(app, "a", true), "a first write")
	require.False(t, l.allow(app, "a", true), "a second write is over the writes limit")
	require.True(t, l.allow(app, "a", false), "reads still go through")
	require.True(t, l.allow(app, "a", false))
	require.False(t, l.allow(app, "a", false), "over the calls limit")

	require.True(t, l.allow(app, "b", true), "another address counts apart")
	require.True(t, l.allow(other, "a", true), "another app counts apart")

	now = now.Add(time.Minute)
	require.True(t, l.allow(app, "a", true), "a new minute starts over")
}

func TestLimiterDefaults(t *testing.T) {
	l := newLimiter()
	app := &types.Application{ID: 1}
	for i := 0; i < 10; i++ {
		require.True(t, l.allow(app, "a", true))
	}
	require.False(t, l.allow(app, "a", true), "ten writes a minute when nothing is set")
}

func TestIsOpen(t *testing.T) {
	open := func() *types.Application {
		return &types.Application{
			Enabled:   true,
			Unify:     &types.ApplicationUnify{Kind: "custom"},
			Public:    &types.ApplicationPublic{Enabled: true, RunAs: 9},
			PublicKey: "k",
		}
	}
	require.True(t, IsOpen(open()))

	for name, change := range map[string]func(*types.Application){
		"disabled":    func(a *types.Application) { a.Enabled = false },
		"deleted":     func(a *types.Application) { a.DeletedAt = &time.Time{} },
		"not custom":  func(a *types.Application) { a.Unify.Kind = "" },
		"not public":  func(a *types.Application) { a.Public.Enabled = false },
		"no run-as":   func(a *types.Application) { a.Public.RunAs = 0 },
		"no key":      func(a *types.Application) { a.PublicKey = "" },
		"no settings": func(a *types.Application) { a.Public = nil },
		"no unify":    func(a *types.Application) { a.Unify = nil },
	} {
		app := open()
		change(app)
		require.False(t, IsOpen(app), name)
	}
}
