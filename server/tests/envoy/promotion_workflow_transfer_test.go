package envoy

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/stretchr/testify/require"
)

// wfDecode decodes a workflow file the way the import endpoints do
func wfDecode(ctx context.Context, t *testing.T, src string) envoyx.NodeSet {
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(src)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	require.NoError(t, err)
	return nodes
}

func wfImport(ctx context.Context, t *testing.T, src string, opt automationEnvoy.WorkflowImportOptions) (automationEnvoy.WorkflowImportResult, error) {
	return automationEnvoy.ImportWorkflows(ctx, defaultStore, defaultDal, defaultEnvoy, wfDecode(ctx, t, src), opt)
}

func wfReview(ctx context.Context, t *testing.T, src string) automationEnvoy.WorkflowReview {
	rv, err := automationEnvoy.ReviewWorkflowImport(ctx, defaultStore, wfDecode(ctx, t, src))
	require.NoError(t, err)
	return rv
}

func wfExport(ctx context.Context, t *testing.T, ids ...uint64) string {
	out, err := automationEnvoy.ExportWorkflows(ctx, defaultStore, defaultDal, defaultEnvoy, ids)
	require.NoError(t, err)
	return string(out)
}

// wfAll returns every workflow of the handle, in any project and state short
// of deleted
func wfAll(ctx context.Context, t *testing.T, handle string) automationTypes.WorkflowSet {
	ww, _, err := store.SearchAutomationWorkflows(ctx, defaultStore, automationTypes.WorkflowFilter{
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	require.NoError(t, err)
	out := automationTypes.WorkflowSet{}
	for _, w := range ww {
		if strings.EqualFold(w.Handle, handle) {
			out = append(out, w)
		}
	}
	return out
}

// wfOne returns the one workflow of no project with the handle
func wfOne(ctx context.Context, t *testing.T, handle string) *automationTypes.Workflow {
	w, err := store.LookupAutomationWorkflowByProjectIDHandle(ctx, defaultStore, 0, handle)
	require.NoError(t, err, handle)
	return w
}

// wfTriggers returns the IDs of the workflow's triggers that are not deleted
func wfTriggers(ctx context.Context, t *testing.T, workflowID uint64) []string {
	tt, _, err := store.SearchAutomationTriggers(ctx, defaultStore, automationTypes.TriggerFilter{
		WorkflowID: []string{fmt.Sprint(workflowID)},
		Disabled:   filter.StateInclusive,
	})
	require.NoError(t, err)
	out := make([]string, 0, len(tt))
	for _, tr := range tt {
		out = append(out, fmt.Sprint(tr.ID))
	}
	sort.Strings(out)
	return out
}

// wfStagingFile is a workflow file from another instance: its IDs mean
// nothing here
const wfStagingFile = `
workflow:
  - handle: wf_deal
    id: 424242424242420001
    enabled: true
    meta: { name: Deal lookup }
    steps:
      - id: 1
        kind: function
        ref: composeRecordsLookup
        arguments:
          - { target: module, type: Handle, value: deal }
          - { target: namespace, type: Handle, value: crm }
trigger:
  - id: 424242424242420011
    workflowID: wf_deal
    enabled: true
    stepID: 1
    resourceType: corteza::compose:record
    eventType: afterCreate
    constraints:
      - { name: module.handle, values: [deal] }
      - { name: namespace.handle, values: [crm] }
  - id: 424242424242420012
    workflowID: wf_deal
    enabled: false
    stepID: 1
    resourceType: corteza::compose:record
    eventType: afterUpdate
    constraints:
      - { name: namespace.handle, values: [crm] }
`

func TestWorkflowTransferCarriesModuleByHandle(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	nsID, dealID := promoStagingWithIDs(ctx, t)
	file := wfExport(ctx, t, wfOne(ctx, t, "wf_deal").ID)
	req.NotContains(file, fmt.Sprint(dealID), "the module ID stays home")
	req.NotContains(file, fmt.Sprint(nsID), "the namespace ID stays home")

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionCompose))
	prodDeal := promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal")
	req.NotEqual(dealID, prodDeal.ID, "production holds the module under another ID")

	rv := wfReview(ctx, t, file)
	req.Empty(rv.Unresolved)

	res, err := wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)
	req.Len(res.Created, 1)
	req.Equal(promoWorkflowState{
		module: "deal", moduleType: "Handle", namespace: "crm", namespaceType: "Handle",
		constraints: map[string][]string{"module.handle": {"deal"}, "namespace.handle": {"crm"}},
	}, promoWorkflow(ctx, t, "wf_deal"))
	cleanup(t)
}

func TestWorkflowTransferModes(t *testing.T) {
	var (
		ctx = context.Background()
	)

	t.Run("update twice keeps one workflow and the file's triggers", func(t *testing.T) {
		req := require.New(t)
		cleanup(t)
		req.NoError(promoImport(ctx, t, promoProductionCompose))

		res, err := wfImport(ctx, t, wfStagingFile, automationEnvoy.WorkflowImportOptions{})
		req.NoError(err)
		req.Len(res.Created, 1)

		res, err = wfImport(ctx, t, wfStagingFile, automationEnvoy.WorkflowImportOptions{})
		req.NoError(err)
		req.Len(res.Updated, 1)

		req.Len(wfAll(ctx, t, "wf_deal"), 1)
		wf := wfOne(ctx, t, "wf_deal")
		req.Len(wfTriggers(ctx, t, wf.ID), 2, "the file's two triggers, not four")

		// a file from this instance keeps the trigger IDs
		before := wfTriggers(ctx, t, wf.ID)
		_, err = wfImport(ctx, t, wfExport(ctx, t, wf.ID), automationEnvoy.WorkflowImportOptions{})
		req.NoError(err)
		req.Equal(before, wfTriggers(ctx, t, wf.ID))
	})

	t.Run("a disabled workflow is updated, not duplicated", func(t *testing.T) {
		req := require.New(t)
		wf := wfOne(ctx, t, "wf_deal")
		wf.Enabled = false
		req.NoError(store.UpdateAutomationWorkflow(ctx, defaultStore, wf))

		res, err := wfImport(ctx, t, wfStagingFile, automationEnvoy.WorkflowImportOptions{})
		req.NoError(err)
		req.Len(res.Updated, 1)
		req.Len(wfAll(ctx, t, "wf_deal"), 1)
		req.Equal(wf.ID, wfOne(ctx, t, "wf_deal").ID)
	})

	t.Run("copy makes a second workflow with its own triggers", func(t *testing.T) {
		req := require.New(t)
		orig := wfOne(ctx, t, "wf_deal")
		origTriggers := wfTriggers(ctx, t, orig.ID)

		rv := wfReview(ctx, t, wfStagingFile)
		req.Len(rv.Workflows, 1)
		req.True(rv.Workflows[0].Exists)
		req.Equal(orig.ID, rv.Workflows[0].WorkflowID)
		req.Equal(2, rv.Workflows[0].Triggers)

		modes := map[string]automationEnvoy.WorkflowMode{"WF_DEAL": automationEnvoy.WorkflowModeCopy}
		res, err := wfImport(ctx, t, wfStagingFile, automationEnvoy.WorkflowImportOptions{Modes: modes})
		req.NoError(err)
		req.Len(res.Copied, 1)
		req.Equal("wf_deal_copy", res.Copied[0].Handle)
		req.Equal("wf_deal", res.Copied[0].CopyOf)

		cp := wfOne(ctx, t, "wf_deal_copy")
		req.NotEqual(orig.ID, cp.ID)
		req.Equal("Deal lookup (copy)", cp.Meta.Name)
		req.Len(wfTriggers(ctx, t, cp.ID), 2)
		req.Equal(origTriggers, wfTriggers(ctx, t, orig.ID), "the original keeps its triggers")

		res, err = wfImport(ctx, t, wfStagingFile, automationEnvoy.WorkflowImportOptions{Modes: modes})
		req.NoError(err)
		req.Equal("wf_deal_copy2", res.Copied[0].Handle)
	})

	t.Run("skip leaves the workflow and its triggers as they are", func(t *testing.T) {
		req := require.New(t)
		orig := wfOne(ctx, t, "wf_deal")
		origTriggers := wfTriggers(ctx, t, orig.ID)

		changed := strings.Replace(wfStagingFile, "Deal lookup", "Changed", 1)
		changed = strings.Replace(changed, "id: 424242424242420011", "id: 424242424242420099", 1)
		res, err := wfImport(ctx, t, changed, automationEnvoy.WorkflowImportOptions{
			Modes: map[string]automationEnvoy.WorkflowMode{"wf_deal": automationEnvoy.WorkflowModeSkip},
		})
		req.NoError(err)
		req.Len(res.Skipped, 1)
		req.Equal(orig.ID, res.Skipped[0].WorkflowID)

		after := wfOne(ctx, t, "wf_deal")
		req.Equal("Deal lookup", after.Meta.Name)
		req.Equal(orig.UpdatedAt, after.UpdatedAt)
		req.Equal(origTriggers, wfTriggers(ctx, t, orig.ID))
		cleanup(t)
	})
}

func TestWorkflowTransferUnresolved(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const file = `
workflow:
  - handle: wf_ghost
    enabled: true
    runAs: ghost@example.org
    meta: { name: Ghost }
    steps:
      - id: 7
        kind: function
        ref: composeRecordsLookup
        arguments:
          - { target: module, type: Handle, value: nope }
          - { target: namespace, type: Handle, value: crm }
trigger:
  - workflowID: wf_ghost
    enabled: true
    stepID: 7
    resourceType: corteza::compose:record
    eventType: afterCreate
    constraints:
      - { name: module.handle, values: [nope] }
      - { name: namespace.handle, values: [crm] }
`

	cleanup(t)
	req.NoError(promoImport(ctx, t, "namespace:\n  crm: { name: CRM, enabled: true }\n"))

	rv := wfReview(ctx, t, file)
	req.ElementsMatch([]automationEnvoy.UnresolvedRef{
		{Workflow: "wf_ghost", In: "step", StepID: 7, Argument: "module", Kind: "module", Value: "nope"},
		{Workflow: "wf_ghost", In: "workflow", Argument: "runAs", Kind: "user", Value: "ghost@example.org"},
		{Workflow: "wf_ghost", In: "trigger", StepID: 7, Argument: "module.handle", Kind: "module", Value: "nope"},
	}, rv.Unresolved)

	_, err := wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{})
	req.Error(err)
	req.Contains(err.Error(), `module "nope"`)
	req.Empty(wfAll(ctx, t, "wf_ghost"), "nothing is written")

	res, err := wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{AllowUnresolved: true})
	req.NoError(err)
	req.Len(res.Created, 1)
	req.Len(wfTriggers(ctx, t, wfOne(ctx, t, "wf_ghost").ID), 1)
	cleanup(t)
}

func TestWorkflowTransferNeverTouchesAProjectsWorkflow(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionCompose))

	projectWf := &automationTypes.Workflow{
		ID:        id.Next(),
		ProjectID: id.Next(),
		Handle:    "wf_deal",
		Enabled:   true,
		Meta:      &automationTypes.WorkflowMeta{Name: "Project deal"},
		CreatedAt: time.Now(),
	}
	req.NoError(store.CreateAutomationWorkflow(ctx, defaultStore, projectWf))
	projectTrigger := &automationTypes.Trigger{
		ID:           id.Next(),
		ProjectID:    projectWf.ProjectID,
		WorkflowID:   projectWf.ID,
		Enabled:      true,
		ResourceType: "corteza::compose:record",
		EventType:    "afterDelete",
		CreatedAt:    time.Now(),
	}
	req.NoError(store.CreateAutomationTrigger(ctx, defaultStore, projectTrigger))

	rv := wfReview(ctx, t, wfStagingFile)
	req.False(rv.Workflows[0].Exists, "a project's workflow is not this file's")

	res, err := wfImport(ctx, t, wfStagingFile, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)
	req.Len(res.Created, 1)

	stored, err := store.LookupAutomationWorkflowByID(ctx, defaultStore, projectWf.ID)
	req.NoError(err)
	req.Equal("Project deal", stored.Meta.Name)
	req.Equal(projectWf.ProjectID, stored.ProjectID)
	req.Equal([]string{fmt.Sprint(projectTrigger.ID)}, wfTriggers(ctx, t, projectWf.ID))

	created := wfOne(ctx, t, "wf_deal")
	req.NotEqual(projectWf.ID, created.ID)
	req.Len(wfTriggers(ctx, t, created.ID), 2)
	cleanup(t)
}

func TestWorkflowTransferRefusesOtherResources(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	_, err := automationEnvoy.ReviewWorkflowImport(ctx, defaultStore, wfDecode(ctx, t, promoStagingCompose+promoStagingAutomation[len("\n"):]))
	req.Error(err)
	req.Contains(err.Error(), "workflows and their triggers only")
	req.Contains(err.Error(), "namespace")

	_, err = automationEnvoy.ReviewWorkflowImport(ctx, defaultStore, wfDecode(ctx, t, "trigger:\n  - { workflowID: elsewhere, eventType: onManual, resourceType: corteza::system }\n"))
	req.Error(err)
	req.Contains(err.Error(), "elsewhere")
}

func TestWorkflowTransferCLI(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionCompose))

	req.NoError(promoCLIImport(ctx, t, wfStagingFile, commands.ImportOptions{}))
	req.NoError(promoCLIImport(ctx, t, wfStagingFile, commands.ImportOptions{}))
	wf := wfOne(ctx, t, "wf_deal")
	req.Len(wfAll(ctx, t, "wf_deal"), 1)
	req.Len(wfTriggers(ctx, t, wf.ID), 2, "an update replaces the triggers")

	// a file without triggers leaves the stored ones alone
	noTriggers := wfStagingFile[:strings.Index(wfStagingFile, "trigger:")]
	req.NoError(promoCLIImport(ctx, t, noTriggers, commands.ImportOptions{}))
	req.Len(wfTriggers(ctx, t, wf.ID), 2)

	req.NoError(promoCLIImport(ctx, t, wfStagingFile, commands.ImportOptions{CopyExistingWorkflows: true}))
	cp := wfOne(ctx, t, "wf_deal_copy")
	req.Len(wfTriggers(ctx, t, cp.ID), 2)
	req.Len(wfTriggers(ctx, t, wf.ID), 2)
	cleanup(t)
}

func TestWorkflowTransferExportKeepsEachTriggerWithItsWorkflow(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const two = `
workflow:
  - handle: wf_first
    enabled: true
    meta: { name: First }
    steps: [{ id: 1, kind: termination }]
  - handle: wf_second
    enabled: true
    meta: { name: Second }
    steps: [{ id: 1, kind: termination }]
trigger:
  - { workflowID: wf_first, enabled: true, stepID: 1, resourceType: system, eventType: onManual }
  - { workflowID: wf_second, enabled: true, stepID: 1, resourceType: system, eventType: onTimestamp }
`

	cleanup(t)
	_, err := wfImport(ctx, t, two, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)

	first, second := wfOne(ctx, t, "wf_first"), wfOne(ctx, t, "wf_second")
	file := wfExport(ctx, t, first.ID, second.ID)

	cleanup(t)
	_, err = wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)

	for handle, event := range map[string]string{"wf_first": "onManual", "wf_second": "onTimestamp"} {
		tt, _, err := store.SearchAutomationTriggers(ctx, defaultStore, automationTypes.TriggerFilter{
			WorkflowID: []string{fmt.Sprint(wfOne(ctx, t, handle).ID)},
			Disabled:   filter.StateInclusive,
		})
		req.NoError(err)
		req.Len(tt, 1, handle)
		req.Equal(event, tt[0].EventType, handle)
	}
}

func TestWorkflowTransferKeepsSessionsSetting(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	_, err := wfImport(ctx, t, "workflow:\n  - { handle: wf_kept, enabled: true, keepSessions: 7, steps: [{ id: 1, kind: termination }] }\n", automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)
	req.Equal(7, wfOne(ctx, t, "wf_kept").KeepSessions)

	file := wfExport(ctx, t, wfOne(ctx, t, "wf_kept").ID)
	cleanup(t)
	_, err = wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)
	req.Equal(7, wfOne(ctx, t, "wf_kept").KeepSessions, "the export's own file")
}

func TestWorkflowTransferCallersFollowACopy(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const src = `
workflow:
  - handle: wf_caller
    enabled: true
    steps:
      - { id: 1, kind: exec-workflow, arguments: [{ target: workflow, type: Handle, value: wf_callee }] }
  - handle: wf_callee
    enabled: true
    steps: [{ id: 1, kind: termination }]
`
	// the handle of the workflow the caller's step runs, named by handle or ID
	runs := func(handle string) string {
		v := fmt.Sprint(wfOne(ctx, t, handle).Steps[0].Arguments[0].Value)
		if wID, err := strconv.ParseUint(v, 10, 64); err == nil {
			w, err := store.LookupAutomationWorkflowByID(ctx, defaultStore, wID)
			require.NoError(t, err)
			return w.Handle
		}
		return v
	}

	cleanup(t)
	_, err := wfImport(ctx, t, src, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)
	req.Equal("wf_callee", runs("wf_caller"))

	t.Run("an updated caller runs the copy", func(t *testing.T) {
		_, err := wfImport(ctx, t, src, automationEnvoy.WorkflowImportOptions{Modes: map[string]automationEnvoy.WorkflowMode{"wf_callee": automationEnvoy.WorkflowModeCopy}})
		require.NoError(t, err)
		require.Equal(t, "wf_callee_copy", runs("wf_caller"))
	})

	t.Run("a copied caller runs the copy made with it", func(t *testing.T) {
		_, err := wfImport(ctx, t, src, automationEnvoy.WorkflowImportOptions{Modes: map[string]automationEnvoy.WorkflowMode{
			"wf_caller": automationEnvoy.WorkflowModeCopy, "wf_callee": automationEnvoy.WorkflowModeCopy,
		}})
		require.NoError(t, err)
		require.Equal(t, "wf_callee_copy2", runs("wf_caller_copy"))
	})

	t.Run("a skipped caller is left alone", func(t *testing.T) {
		before := runs("wf_caller")
		_, err := wfImport(ctx, t, src, automationEnvoy.WorkflowImportOptions{Modes: map[string]automationEnvoy.WorkflowMode{
			"wf_caller": automationEnvoy.WorkflowModeSkip, "wf_callee": automationEnvoy.WorkflowModeCopy,
		}})
		require.NoError(t, err)
		require.Equal(t, before, runs("wf_caller"))
	})
}

func TestWorkflowTransferWholeStoreExport(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const src = `
workflow:
  - { handle: wf_on, enabled: true, steps: [{ id: 1, kind: termination }] }
  - { handle: wf_off, enabled: false, steps: [{ id: 1, kind: termination }] }
  - { handle: wf_sub, enabled: true, meta: { subworkflow: true }, steps: [{ id: 1, kind: termination }] }
`
	cleanup(t)
	_, err := wfImport(ctx, t, src, automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)
	req.NoError(store.CreateAutomationWorkflow(ctx, defaultStore, &automationTypes.Workflow{
		ID: id.Next(), ProjectID: id.Next(), Handle: "wf_of_project", Enabled: true, CreatedAt: time.Now(),
	}))

	file := promoExport(ctx, t, map[string]envoyx.ResourceFilter{automationTypes.WorkflowResourceType: {}})
	req.Contains(file, "handle: wf_on")
	req.Contains(file, "handle: wf_off", "a disabled workflow travels")
	req.Contains(file, "handle: wf_sub", "a sub-workflow travels")
	req.NotContains(file, "wf_of_project", "a project's workflow travels in its package")
}

func TestWorkflowTransferSubWorkflowHandleIsNotAProjects(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const src = `
workflow:
  - handle: wf_caller
    enabled: true
    steps:
      - { id: 1, kind: exec-workflow, arguments: [{ target: workflow, type: Handle, value: wf_elsewhere }] }
`
	cleanup(t)
	req.NoError(store.CreateAutomationWorkflow(ctx, defaultStore, &automationTypes.Workflow{
		ID: id.Next(), ProjectID: id.Next(), Handle: "wf_elsewhere", Enabled: true, CreatedAt: time.Now(),
	}))

	rv := wfReview(ctx, t, src)
	req.Len(rv.Unresolved, 1, "only a project holds the handle")
	req.Equal("wf_elsewhere", rv.Unresolved[0].Value)
}

func TestWorkflowTransferCLIPanicIgnoresAProjectsHandle(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(store.CreateAutomationWorkflow(ctx, defaultStore, &automationTypes.Workflow{
		ID: id.Next(), ProjectID: id.Next(), Handle: "wf_shared", Enabled: true, CreatedAt: time.Now(),
	}))

	const src = "workflow:\n  - { handle: wf_shared, enabled: true, steps: [{ id: 1, kind: termination }] }\n"
	req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{Envoy: envoyx.EnvoyConfig{MergeAlg: envoyx.OnConflictPanic}}), "only a project holds the handle")
	req.Error(promoCLIImport(ctx, t, src, commands.ImportOptions{Envoy: envoyx.EnvoyConfig{MergeAlg: envoyx.OnConflictPanic}}), "the instance holds it by now")

	cleanup(t)
	req.NoError(store.CreateAutomationWorkflow(ctx, defaultStore, &automationTypes.Workflow{
		ID: id.Next(), ProjectID: id.Next(), Handle: "wf_shared", Enabled: true, CreatedAt: time.Now(),
	}))
	req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{Envoy: envoyx.EnvoyConfig{MergeAlg: envoyx.OnConflictSkip}}))
	req.NotNil(wfOne(ctx, t, "wf_shared"), "skipping what exists still creates what only a project holds")
}

func TestWorkflowTransferWithoutAHandleIsFoundAgain(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	// two workflows with no handle and the same name, as a builder leaves them
	const src = `
workflow:
  - { id: 424242424242420101, enabled: true, meta: { name: Test }, steps: [{ id: 1, kind: termination }] }
  - { id: 424242424242420102, enabled: true, meta: { name: Test }, steps: [{ id: 1, kind: termination }] }
`
	cleanup(t)
	for i := 0; i < 2; i++ {
		req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{}))
		req.Len(wfAll(ctx, t, ""), 2, "import %d", i+1)
	}

	// a copy is a workflow of its own
	req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{CopyExistingWorkflows: true}))
	req.Len(wfAll(ctx, t, ""), 4)
}

func TestWorkflowTransferCLINamesTheWorkflowItRefuses(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const src = `
workflow:
  - id: 424242424242420201
    enabled: true
    meta: { name: Recalculate the total }
    steps:
      - id: 11
        kind: function
        ref: composeRecordsLookup
        arguments:
          - { target: namespace, type: Handle, value: nowhere }
`
	cleanup(t)
	err := promoCLIImport(ctx, t, src, commands.ImportOptions{})
	req.Error(err)
	req.Contains(err.Error(), `workflow "Recalculate the total": step 11 argument namespace: namespace "nowhere"`)
	req.Contains(err.Error(), "--allow-unresolved")
	req.NotContains(err.Error(), "corteza::")
	req.NotContains(err.Error(), "failed to")
	req.Empty(wfAll(ctx, t, ""))
}
