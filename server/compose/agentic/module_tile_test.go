package agentic

import (
	"testing"

	"github.com/jmoiron/sqlx/types"
	"github.com/stretchr/testify/require"
)

func TestApplyModuleTile(t *testing.T) {
	ui := types.JSONText(`{"ui":{"admin":{"fields":["a"]}}}`)

	t.Run("sets both and keeps the rest of meta", func(t *testing.T) {
		out, err := applyModuleTile(map[string]any{"icon": "pi pi-box", "color": "teal"}, ui)
		require.NoError(t, err)
		require.JSONEq(t, `{"ui":{"admin":{"fields":["a"]}},"icon":"pi pi-box","color":"teal"}`, string(out))
	})

	t.Run("leaves meta alone without either argument", func(t *testing.T) {
		out, err := applyModuleTile(map[string]any{"name": "x"}, ui)
		require.NoError(t, err)
		require.Equal(t, string(ui), string(out))
	})

	t.Run("changes only the argument given", func(t *testing.T) {
		in := types.JSONText(`{"icon":"pi pi-box","color":"teal"}`)
		out, err := applyModuleTile(map[string]any{"color": "rose"}, in)
		require.NoError(t, err)
		require.JSONEq(t, `{"icon":"pi pi-box","color":"rose"}`, string(out))
	})

	t.Run("an empty argument clears its key", func(t *testing.T) {
		in := types.JSONText(`{"icon":"pi pi-box","color":"teal"}`)
		out, err := applyModuleTile(map[string]any{"icon": "", "color": ""}, in)
		require.NoError(t, err)
		require.JSONEq(t, `{}`, string(out))
	})

	t.Run("starts from no meta", func(t *testing.T) {
		out, err := applyModuleTile(map[string]any{"icon": "pi pi-truck"}, nil)
		require.NoError(t, err)
		require.JSONEq(t, `{"icon":"pi pi-truck"}`, string(out))
	})

	t.Run("refuses an icon or colour the drawer cannot draw, and sets nothing", func(t *testing.T) {
		_, err := applyModuleTile(map[string]any{"icon": "pi pi-nope"}, ui)
		require.ErrorContains(t, err, "not one of the presets")
		_, err = applyModuleTile(map[string]any{"color": "chartreuse"}, ui)
		require.ErrorContains(t, err, "not one of the palette hues")
	})
}

func TestNewModuleTileArgs(t *testing.T) {
	t.Run("gives the default icon when none is named", func(t *testing.T) {
		out, err := applyModuleTile(newModuleTileArgs(map[string]any{"name": "x", "color": "teal"}), nil)
		require.NoError(t, err)
		require.JSONEq(t, `{"icon":"pi pi-database","color":"teal"}`, string(out))
	})

	t.Run("keeps the icon named, and an empty one means none", func(t *testing.T) {
		out, err := applyModuleTile(newModuleTileArgs(map[string]any{"icon": "pi pi-box"}), nil)
		require.NoError(t, err)
		require.JSONEq(t, `{"icon":"pi pi-box"}`, string(out))

		out, err = applyModuleTile(newModuleTileArgs(map[string]any{"icon": ""}), nil)
		require.NoError(t, err)
		require.JSONEq(t, `{}`, string(out))
	})
}
