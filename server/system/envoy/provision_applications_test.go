package envoy

import (
	"os"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// Every built-in application a new install lists arrives with the line that
// says what it is for.
func TestProvisionApplicationsDescribed(t *testing.T) {
	raw, err := os.ReadFile("../../provision/101_applications/0200_applications.yaml")
	require.NoError(t, err)

	var doc struct {
		Applications []types.Application `yaml:"applications"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	require.NotEmpty(t, doc.Applications)

	listed := 0
	for _, app := range doc.Applications {
		if app.Unify == nil || !app.Unify.Listed {
			continue
		}
		listed++
		require.NotNil(t, app.Meta, "%s has no meta", app.Name)
		require.NotEmpty(t, app.Meta.Description, "%s has no description", app.Name)
	}
	require.Equal(t, 10, listed, "the listed built-in applications")
}
