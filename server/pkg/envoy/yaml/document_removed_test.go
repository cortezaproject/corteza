package yaml

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The old envoy document refuses Corteza reports by name as well.
func TestDocumentRefusesReports(t *testing.T) {
	err := yaml.NewDecoder(strings.NewReader("reports:\n  legacy:\n    meta: {name: Legacy}\n")).Decode(&Document{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "the Corteza Reporter was removed from @Human")
}
