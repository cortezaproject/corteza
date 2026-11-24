package envoy

import (
	"bytes"
	"context"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/stretchr/testify/require"
)

// deletedMeanwhile is a store whose listings also name a namespace, a
// workflow and a TAQ that are no longer there: what another session deleted
// between an export's listing and its decode
type deletedMeanwhile struct {
	store.Storer
}

// IDs no row holds
const (
	goneNamespaceID uint64 = 1<<62 + 1
	goneWorkflowID  uint64 = 1<<62 + 2
	goneTAQID       uint64 = 1<<62 + 3
)

func (s deletedMeanwhile) SearchComposeNamespaces(ctx context.Context, f composeTypes.NamespaceFilter) (composeTypes.NamespaceSet, composeTypes.NamespaceFilter, error) {
	set, f, err := s.Storer.SearchComposeNamespaces(ctx, f)
	if err == nil && len(f.NamespaceID) == 0 && f.Slug == "" {
		set = append(set, &composeTypes.Namespace{ID: goneNamespaceID, Slug: "gone_meanwhile", Name: "Gone meanwhile"})
	}
	return set, f, err
}

func (s deletedMeanwhile) SearchAutomationWorkflows(ctx context.Context, f automationTypes.WorkflowFilter) (automationTypes.WorkflowSet, automationTypes.WorkflowFilter, error) {
	set, f, err := s.Storer.SearchAutomationWorkflows(ctx, f)
	if err == nil && len(f.WorkflowID) == 0 && f.Handle == "" {
		set = append(set, &automationTypes.Workflow{ID: goneWorkflowID, Handle: "gone_meanwhile"})
	}
	return set, f, err
}

func (s deletedMeanwhile) SearchAutomationNgAutomations(ctx context.Context, f automationTypes.NgAutomationFilter) (automationTypes.NgAutomationSet, automationTypes.NgAutomationFilter, error) {
	set, f, err := s.Storer.SearchAutomationNgAutomations(ctx, f)
	if err == nil && len(f.AutomationID) == 0 && f.Handle == "" {
		set = append(set, &automationTypes.NgAutomation{ID: goneTAQID, Handle: "gone_meanwhile"})
	}
	return set, f, err
}

func TestExportSkipsWhatIsDeletedMeanwhile(t *testing.T) {
	ctx := context.Background()
	selectionStaging(ctx, t)
	s := deletedMeanwhile{defaultStore}

	t.Run("a chosen namespace exports beside one deleted meanwhile", func(t *testing.T) {
		var file bytes.Buffer
		req := commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "namespace", Handle: "crm"}}}
		part, err := commands.ExportSelectionFile(ctx, s, defaultDal, defaultEnvoy, req, commands.ExportAccess{}, &file)
		require.NoError(t, err)
		require.Contains(t, items(part.Holds), "namespace crm")
		require.NotContains(t, file.String(), "gone_meanwhile")
	})

	t.Run("the instance export leaves out what was deleted meanwhile", func(t *testing.T) {
		var file bytes.Buffer
		part, err := commands.ExportInstanceFile(ctx, s, defaultDal, defaultEnvoy, &file)
		require.NoError(t, err)
		for _, it := range part.Holds {
			require.NotEqual(t, "gone_meanwhile", it.Handle, "%s gone_meanwhile is listed as held", it.Kind)
		}
		require.NotContains(t, file.String(), "gone_meanwhile")
	})
}
