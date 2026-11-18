package commands

import (
	"strings"
	"testing"

	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

func TestPrintLeftovers(t *testing.T) {
	left := composeEnvoy.LeftoverSet{
		{ResourceType: composeTypes.ModuleResourceType, Namespace: "crm", Name: "legacy_notes"},
		{ResourceType: composeTypes.ModuleFieldResourceType, Namespace: "crm", Parent: "deal", Name: "old_stage"},
	}

	var kept strings.Builder
	printLeftovers(&kept, ImportReport{Leftovers: left})
	require.Equal(t, "not in the import (kept):\n  module crm/legacy_notes\n  field crm/deal.old_stage\nimport again with --prune to remove them\n", kept.String())

	var removed strings.Builder
	printLeftovers(&removed, ImportReport{Leftovers: left, Pruned: true})
	require.Equal(t, "not in the import (removed):\n  module crm/legacy_notes\n  field crm/deal.old_stage\n", removed.String())

	var none strings.Builder
	printLeftovers(&none, ImportReport{})
	require.Empty(t, none.String())
}
