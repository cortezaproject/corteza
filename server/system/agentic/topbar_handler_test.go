package agentic

import (
	"encoding/json"
	"errors"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func topbarTools(t *testing.T) *callRegistrar {
	t.Helper()
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	TopbarHandler(reg)
	return reg
}

func TestTopbarLookup(t *testing.T) {
	cs := &sysTypes.AppSettings{}
	cs.UI.Topbar.HideNotifications = true
	withSettings(t, cs, nil)

	out, err := topbarTools(t).call(t, "system_topbar_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, true, out["hideNotifications"])
	assert.Equal(t, false, out["hideProfile"])
	assert.Equal(t, []any{}, out["profileLinks"])
	assert.Contains(t, out["url"], "/admin/ui/appearance")
}

// An update writes the whole value, with what was not sent kept as it was.
func TestTopbarUpdate_KeepsWhatWasNotSent(t *testing.T) {
	cs := &sysTypes.AppSettings{}
	cs.UI.Topbar.HideNotifications = true
	written := withSettings(t, cs, nil)

	_, err := topbarTools(t).call(t, "system_topbar_update", map[string]any{
		"showSearch":           true,
		"hideMessagingSidebar": true,
		"profileLinks":         `[{"handle":"Help","url":"https://example.test/help","newTab":true}]`,
	})
	require.NoError(t, err)

	require.Len(t, *written, 1)
	assert.Equal(t, "ui.topbar", (*written)[0].Name)
	var got map[string]any
	require.NoError(t, json.Unmarshal((*written)[0].Value, &got))
	assert.Equal(t, true, got["showSearch"])
	assert.Equal(t, true, got["hideMessagingSidebar"])
	assert.Equal(t, true, got["hideNotifications"], "a switch that was not sent is kept")
	assert.Equal(t, []any{map[string]any{"handle": "Help", "url": "https://example.test/help", "newTab": true}}, got["profileLinks"])
	assert.Equal(t, []any{}, got["pageButtons"])
}

func TestTopbarUpdate_RefusesALinkTheBarCannotOpenSafely(t *testing.T) {
	for _, link := range []string{"javascript:alert(1)", "//evil.test", ""} {
		written := withSettings(t, &sysTypes.AppSettings{}, nil)
		_, err := topbarTools(t).call(t, "system_topbar_update", map[string]any{
			"pageButtons": `[{"label":"Docs","url":"` + link + `"}]`,
		})
		require.Error(t, err, link)
		assert.Empty(t, *written, link)
	}
}

func TestTopbarUpdate_NeedsSomethingToChange(t *testing.T) {
	written := withSettings(t, &sysTypes.AppSettings{}, nil)
	_, err := topbarTools(t).call(t, "system_topbar_update", map[string]any{})
	require.Error(t, err)
	assert.Empty(t, *written)
}

func TestTopbar_RefusedWithoutSettingsAccess(t *testing.T) {
	written := withSettings(t, &sysTypes.AppSettings{}, errors.New("not allowed to read settings"))
	reg := topbarTools(t)

	_, err := reg.call(t, "system_topbar_lookup", map[string]any{})
	require.Error(t, err)
	_, err = reg.call(t, "system_topbar_update", map[string]any{"showSearch": true})
	require.Error(t, err)
	assert.Empty(t, *written)
}
