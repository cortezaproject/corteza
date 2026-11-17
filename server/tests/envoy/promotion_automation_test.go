package envoy

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

func promoImportParams(ctx context.Context, t *testing.T, src string, params map[string]any) error {
	f, err := os.CreateTemp(t.TempDir(), "*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(src)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + f.Name()}})
	if err != nil {
		return err
	}
	pp := map[string]any{"storer": defaultStore, "dal": defaultDal}
	for k, v := range params {
		pp[k] = v
	}
	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeStore, Params: pp}
	gg, err := defaultEnvoy.Bake(ctx, p, nil, nodes...)
	if err != nil {
		return err
	}
	return defaultEnvoy.Encode(ctx, p, gg)
}

const promoStagingAutomation = `
workflow:
  wf_deal:
    enabled: true
    meta: { name: Deal lookup }
    steps:
      - id: 1
        kind: function
        ref: composeRecordsLookup
        arguments:
          - { target: module, type: Handle, value: deal }
          - { target: namespace, type: Handle, value: crm }
    triggers:
      - enabled: true
        stepID: 1
        resourceType: corteza::compose:record
        eventType: afterCreate
        constraints:
          - { name: module.handle, values: [deal] }
          - { name: namespace.handle, values: [crm] }
`

type promoWorkflowState struct {
	module, moduleType, namespace, namespaceType string
	constraints                                  map[string][]string
}

func promoWorkflow(ctx context.Context, t *testing.T, handle string) (out promoWorkflowState) {
	w, err := store.LookupAutomationWorkflowByHandle(ctx, defaultStore, handle)
	require.NoError(t, err, handle)
	for _, a := range w.Steps[0].Arguments {
		switch a.Target {
		case "module":
			out.module, out.moduleType = fmt.Sprint(a.Value), a.Type
		case "namespace":
			out.namespace, out.namespaceType = fmt.Sprint(a.Value), a.Type
		}
	}
	tt, _, err := store.SearchAutomationTriggers(ctx, defaultStore, automationTypes.TriggerFilter{WorkflowID: []string{fmt.Sprint(w.ID)}})
	require.NoError(t, err)
	require.Len(t, tt, 1)
	out.constraints = map[string][]string{}
	for _, c := range tt[0].Constraints {
		out.constraints[c.Name] = c.Values
	}
	return
}

// stagingWithIDs imports the staging CRM and workflow, then points the step
// and the trigger at the module and namespace by ID, the way the builder can
// store them.
func promoStagingWithIDs(ctx context.Context, t *testing.T) (nsID, dealID uint64) {
	req := require.New(t)
	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	req.NoError(promoImport(ctx, t, promoStagingAutomation))

	nsID = promoNamespace(ctx, t, "crm").ID
	dealID = promoModule(ctx, t, nsID, "deal").ID

	w, err := store.LookupAutomationWorkflowByHandle(ctx, defaultStore, "wf_deal")
	req.NoError(err)
	w.Steps[0].Arguments[0].Value, w.Steps[0].Arguments[0].Type = fmt.Sprint(dealID), "ID"
	w.Steps[0].Arguments[1].Value, w.Steps[0].Arguments[1].Type = fmt.Sprint(nsID), "ID"
	req.NoError(store.UpdateAutomationWorkflow(ctx, defaultStore, w))

	tt, _, err := store.SearchAutomationTriggers(ctx, defaultStore, automationTypes.TriggerFilter{WorkflowID: []string{fmt.Sprint(w.ID)}})
	req.NoError(err)
	tt[0].Constraints = automationTypes.TriggerConstraintSet{
		{Name: "moduleID", Values: []string{fmt.Sprint(dealID)}},
		{Name: "namespace.id", Values: []string{fmt.Sprint(nsID)}},
	}
	req.NoError(store.UpdateAutomationTrigger(ctx, defaultStore, tt[0]))
	return
}

func TestPromotionCarriesWorkflowReferencesByHandle(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	nsID, dealID := promoStagingWithIDs(ctx, t)

	full := promoExport(ctx, t, map[string]envoyx.ResourceFilter{
		types.NamespaceResourceType: {}, types.ModuleResourceType: {}, types.ChartResourceType: {},
		types.PageResourceType: {}, types.PageLayoutResourceType: {},
		automationTypes.WorkflowResourceType: {},
	})
	workflowOnly := promoExport(ctx, t, map[string]envoyx.ResourceFilter{automationTypes.WorkflowResourceType: {}})

	for _, bundle := range []string{full, workflowOnly} {
		wf := bundle[strings.Index(bundle, "workflow:"):]
		if i := strings.Index(wf, "\nnamespace:"); i > 0 {
			wf = wf[:i]
		}
		req.NotContains(wf, fmt.Sprint(dealID), "the module ID stays home")
		req.NotContains(wf, fmt.Sprint(nsID), "the namespace ID stays home")
	}

	want := promoWorkflowState{
		module: "deal", moduleType: "Handle", namespace: "crm", namespaceType: "Handle",
		constraints: map[string][]string{"module.handle": {"deal"}, "namespace.handle": {"crm"}},
	}

	t.Run("full bundle into production", func(t *testing.T) {
		cleanup(t)
		require.NoError(t, promoImport(ctx, t, promoProductionCompose))
		require.NoError(t, promoImport(ctx, t, full))
		require.Equal(t, want, promoWorkflow(ctx, t, "wf_deal"))
	})

	t.Run("workflow-only bundle into production", func(t *testing.T) {
		cleanup(t)
		require.NoError(t, promoImport(ctx, t, promoProductionCompose))
		require.NoError(t, promoImport(ctx, t, workflowOnly))
		require.Equal(t, want, promoWorkflow(ctx, t, "wf_deal"))
	})

	t.Run("workflow-only bundle into an instance without the module", func(t *testing.T) {
		cleanup(t)
		require.NoError(t, promoImport(ctx, t, "namespace:\n  crm: { name: CRM, enabled: true }\n"))
		err := promoImport(ctx, t, workflowOnly)
		require.Error(t, err)
		require.Contains(t, err.Error(), `module "deal"`)
	})
}

func TestPromotionRefusesWorkflowIDsMissingHere(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	const legacy = `
namespace:
  crm: { name: CRM, enabled: true, modules: { deal: { name: Deal } } }
workflow:
  wf_legacy:
    enabled: true
    meta: { name: Legacy }
    steps:
      - id: 1
        kind: function
        ref: composeRecordsLookup
        arguments:
          - { target: module, type: ID, value: "%s" }
          - { target: namespace, type: Handle, value: crm }
`

	cleanup(t)
	err := promoImport(ctx, t, fmt.Sprintf(legacy, "424242424242424242"))
	req.Error(err)
	req.Contains(err.Error(), `module "424242424242424242"`)

	cleanup(t)
	req.NoError(promoImportParams(ctx, t, fmt.Sprintf(legacy, "424242424242424242"), map[string]any{"allowUnresolved": true}))

	// An ID that exists here is kept as it is
	cleanup(t)
	req.NoError(promoImport(ctx, t, "namespace:\n  crm: { name: CRM, enabled: true, modules: { deal: { name: Deal } } }\n"))
	dealID := promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").ID
	req.NoError(promoImport(ctx, t, fmt.Sprintf(legacy, fmt.Sprint(dealID))))
	w, err := store.LookupAutomationWorkflowByHandle(ctx, defaultStore, "wf_legacy")
	req.NoError(err)
	req.Equal(fmt.Sprint(dealID), fmt.Sprint(w.Steps[0].Arguments[0].Value))
	cleanup(t)
}
