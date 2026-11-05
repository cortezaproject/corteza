package agentic

import (
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

func TestApplyTaqIcon(t *testing.T) {
	brand := &autoTypes.NgAutomationIcon{Type: "brand", Value: "google-sheets"}
	meta := &autoTypes.NgAutomationMeta{Icon: brand}

	// Only a colour given: the icon it already has, of whatever type, stays.
	require.NoError(t, applyTaqIcon(meta, map[string]any{"color": "orange"}))
	require.Same(t, brand, meta.Icon)
	require.Equal(t, "orange", meta.Color)

	// An icon given is stored named by its class.
	require.NoError(t, applyTaqIcon(meta, map[string]any{"icon": "pi pi-bell"}))
	require.Equal(t, &autoTypes.NgAutomationIcon{Type: "name", Value: "pi pi-bell"}, meta.Icon)

	// An empty one clears it; a colour left out stays.
	require.NoError(t, applyTaqIcon(meta, map[string]any{"icon": ""}))
	require.Nil(t, meta.Icon)
	require.Equal(t, "orange", meta.Color)

	// One the navigation cannot draw is refused.
	require.Error(t, applyTaqIcon(meta, map[string]any{"icon": "pi pi-rocket"}))
	require.Nil(t, meta.Icon)
}
