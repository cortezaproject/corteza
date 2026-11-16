package envoy

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// A new install has the search on: the provisioned top bar setting decodes
// into the value the settings service reads.
func TestProvisionEnablesSearch(t *testing.T) {
	raw, err := os.ReadFile("../../provision/001_settings/ui.yaml")
	require.NoError(t, err)

	var doc yaml.Node
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	root := doc.Content[0]
	require.Equal(t, "settings", root.Content[0].Value)

	nodes, err := (&auxYamlDoc{}).unmarshalSettingsNode(root.Content[1])
	require.NoError(t, err)
	require.Len(t, nodes, 1)

	setting := nodes[0].Resource.(*types.SettingValue)
	require.Equal(t, "ui.topbar", setting.Name)

	var topbar struct {
		ShowSearch bool `json:"showSearch"`
	}
	require.NoError(t, json.Unmarshal(setting.Value, &topbar))
	require.True(t, topbar.ShowSearch)
}
