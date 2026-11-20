package commands

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseExportSelections(t *testing.T) {
	got, err := ParseExportSelections([]string{
		"application:Sales, EU: desk",
		"role:sales,taq:on_deal, module:crm/deal",
	})
	require.NoError(t, err)
	require.Equal(t, []ExportSelection{
		{Kind: "application", Handle: "Sales, EU: desk"},
		{Kind: "role", Handle: "sales"},
		{Kind: "taq", Handle: "on_deal"},
		{Kind: "module", Namespace: "crm", Handle: "deal"},
	}, got)

	_, err = ParseExportSelections([]string{"no kind here"})
	require.Error(t, err)
}
