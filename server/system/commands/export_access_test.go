package commands

import (
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/stretchr/testify/require"
)

// A module, page or chart is taken by its own check, which is given the
// namespace it is in; a refusal names it within that namespace
func TestExportAccessDeniedChecksEachItem(t *testing.T) {
	var (
		ns    = &composeTypes.Namespace{ID: 1, Slug: "crm"}
		mod   = &composeTypes.Module{ID: 2, NamespaceID: 1, Handle: "deal"}
		page  = &composeTypes.Page{ID: 3, NamespaceID: 1, Handle: "home"}
		blank = &composeTypes.Page{ID: 4, NamespaceID: 1}
		chart = &composeTypes.Chart{ID: 5, NamespaceID: 1, Handle: "pipeline"}
		wf    = &automationTypes.Workflow{ID: 6, Handle: "wf"}

		nodes = envoyx.NodeSet{
			{Resource: ns}, {Resource: mod}, {Resource: page}, {Resource: blank}, {Resource: chart}, {Resource: wf},
			{Resource: &composeTypes.Module{ID: 7, NamespaceID: 1, Handle: "gone"}, Placeholder: true},
		}
		gotNS []*composeTypes.Namespace
	)

	allowAll := ExportAccess{
		Namespace: func(*composeTypes.Namespace) bool { return true },
		Module: func(n *composeTypes.Namespace, _ *composeTypes.Module) bool {
			gotNS = append(gotNS, n)
			return true
		},
		Page:     func(*composeTypes.Namespace, *composeTypes.Page) bool { return true },
		Chart:    func(*composeTypes.Namespace, *composeTypes.Chart) bool { return true },
		Workflow: func(*automationTypes.Workflow) bool { return true },
	}
	require.Empty(t, allowAll.Denied(nodes))
	require.Equal(t, []*composeTypes.Namespace{ns}, gotNS, "a module's check gets its namespace")

	itemsDenied := allowAll
	itemsDenied.Module = func(*composeTypes.Namespace, *composeTypes.Module) bool { return false }
	itemsDenied.Page = func(*composeTypes.Namespace, *composeTypes.Page) bool { return false }
	itemsDenied.Chart = func(*composeTypes.Namespace, *composeTypes.Chart) bool { return false }
	require.Equal(t, []string{"chart crm/pipeline", "module crm/deal", "page crm/4", "page crm/home"}, itemsDenied.Denied(nodes),
		"the namespace's own export does not take what it holds")

	nsDenied := allowAll
	nsDenied.Namespace = func(*composeTypes.Namespace) bool { return false }
	require.Equal(t, []string{"namespace crm"}, nsDenied.Denied(nodes), "an item's checks stand apart from its namespace's")

	require.Equal(t, []string{"module deal"}, ExportAccess{Module: itemsDenied.Module}.Denied(envoyx.NodeSet{{Resource: mod}}),
		"a module whose namespace is not among the nodes is named by its handle")
}
