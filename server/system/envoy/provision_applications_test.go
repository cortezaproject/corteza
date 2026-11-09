package envoy

import (
	"os"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// Every built-in application a new install lists on the home page arrives with
// the line that says what it is for and the group it sits under.
func TestProvisionApplicationsDescribed(t *testing.T) {
	raw, err := os.ReadFile("../../provision/101_applications/0200_applications.yaml")
	require.NoError(t, err)

	var doc struct {
		Applications []types.Application `yaml:"applications"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	require.NotEmpty(t, doc.Applications)

	groups := map[string]bool{"build": true, "run": true, "administer": true}
	listed := 0
	for _, app := range doc.Applications {
		if app.Unify == nil || !app.Unify.Listed {
			continue
		}
		listed++
		require.NotNil(t, app.Meta, "%s has no meta", app.Name)
		require.NotEmpty(t, app.Meta.Description, "%s has no description", app.Name)
		require.True(t, groups[app.Unify.Group], "%s has group %q", app.Name, app.Unify.Group)
	}
	require.Equal(t, 8, listed, "the listed built-in applications")
}
