package actionlog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The catalogue is generated from the action definitions; this holds it to
// them, so a definition added without running codegen fails here.
func TestCatalogueIsCurrent(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "*", "service", "*_actions.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	var want []string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		require.NoError(t, err)

		var def struct {
			Resource string `yaml:"resource"`
			Actions  []struct {
				Action string `yaml:"action"`
			} `yaml:"actions"`
		}
		require.NoError(t, yaml.Unmarshal(raw, &def), f)
		for _, a := range def.Actions {
			want = append(want, def.Resource+"."+a.Action)
		}
	}

	got := make([]string, len(Catalogue))
	for i, e := range Catalogue {
		got[i] = e.Event
	}
	require.ElementsMatch(t, want, got, "the catalogue is stale: run make codegen")
	require.True(t, InCatalogue("compose:record.update"))
	require.False(t, InCatalogue("compose:record.explode"))
}
