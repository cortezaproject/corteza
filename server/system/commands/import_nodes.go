package commands

import (
	"context"
	"errors"
	"fmt"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"sort"
	"strconv"
	"strings"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// UnresolvedHint tells the command line how to import references nothing
// holds; a refusal carries it
const UnresolvedHint = " (import with --allow-unresolved to keep them as they are)"

// What an import does with a resource it holds
const (
	ImportActionCreate = "create"
	ImportActionUpdate = "update"
	ImportActionSkip   = "skip"
	ImportActionCopy   = "copy"
	ImportActionRefuse = "refuse"
)

type (
	ImportOptions struct {
		Envoy envoyx.EnvoyConfig

		// AllowUnresolved imports references neither the import nor this
		// instance holds as they are
		AllowUnresolved bool

		// Prune removes what the namespaces the import updates hold beyond it
		Prune bool

		// CopyExistingWorkflows imports a workflow or TAQ this instance holds
		// as a copy next to it instead of replacing it
		CopyExistingWorkflows bool

		// CheckOnly writes nothing and reports the leftovers. On a store
		// with transactions the whole import runs and is rolled back, so
		// what would refuse it refuses the check; on one without, it stops
		// before the first write.
		CheckOnly bool
	}

	ImportReport struct {
		// Leftovers are the resources the updated namespaces hold that the
		// import does not carry
		Leftovers composeEnvoy.LeftoverSet

		// Pruned tells the leftovers were removed
		Pruned bool

		// Workflows lists what the import did with each workflow
		Workflows automationEnvoy.WorkflowImportResult

		// TAQs lists what the import did with each TAQ
		TAQs []automationEnvoy.TAQImportItem

		// Items is the plan: what happens to each resource the import holds
		Items []ImportItem
	}

	// ImportItem is one line of an import's plan
	ImportItem struct {
		Kind   string `json:"kind"`
		Handle string `json:"handle"`
		Name   string `json:"name,omitempty"`

		// Action is one of the ImportAction values; Reason says why, for a
		// refusal
		Action string `json:"action"`
		Reason string `json:"reason,omitempty"`
	}
)

// ImportNodes imports decoded nodes into the store in one transaction. The
// instance's roles stand in for the ones the import names without carrying,
// and a reference that neither the import nor the instance holds refuses the
// import unless AllowUnresolved. An import that would update a namespace of a
// project is refused. A workflow is matched among the workflows of no project;
// an updated one keeps only the triggers the import carries for it, unless the
// import carries none. A TAQ is matched among the TAQs of no project and
// arrives with the triggers the import carries in it.
func ImportNodes(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, providers []envoyx.Provider, nodes envoyx.NodeSet, opt ImportOptions) error {
	_, err := ImportNodesReport(ctx, s, dl, svc, providers, nodes, opt)
	return err
}

// ImportNodesReport imports as ImportNodes does and reports what the updated
// namespaces hold beyond the import, removed in the same transaction with
// Prune.
func ImportNodesReport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, providers []envoyx.Provider, nodes envoyx.NodeSet, opt ImportOptions) (report ImportReport, err error) {
	params := map[string]any{
		"storer":          s,
		"dal":             dl,
		"allowUnresolved": opt.AllowUnresolved,
	}

	workflowMode := automationEnvoy.WorkflowModeUpdate
	switch {
	case opt.CopyExistingWorkflows:
		workflowMode = automationEnvoy.WorkflowModeCopy
	case opt.Envoy.MergeAlg == envoyx.OnConflictSkip:
		workflowMode = automationEnvoy.WorkflowModeSkip
	}
	workflows, nodes, err := automationEnvoy.PlanWorkflowImport(ctx, s, nodes, nil, workflowMode)
	if err != nil {
		return
	}
	taqs, nodes, err := automationEnvoy.PlanTAQImport(ctx, s, nodes, workflowMode)
	if err != nil {
		return
	}
	platform, nodes, err := planPlatformImport(ctx, s, nodes)
	if err != nil {
		return
	}

	roles, _, err := svc.Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeStore,
		Params: params,
		Filter: map[string]envoyx.ResourceFilter{types.RoleResourceType: {}},
	})
	if err != nil {
		return
	}
	for _, r := range roles {
		if carried(nodes, r) {
			continue
		}
		r.Placeholder = true
		nodes = append(nodes, r)
	}

	// agents and chatbots the page blocks name by handle take their IDs here
	missingBlockRefs, err := composeEnvoy.ResolvePageBlockRefs(ctx, s, nodes)
	if err != nil {
		return
	}

	ep := envoyx.EncodeParams{Type: envoyx.EncodeTypeStore, Params: params}
	ep.Envoy = opt.Envoy

	gg, err := svc.Bake(ctx, ep, providers, nodes...)
	if err != nil {
		return
	}

	// what the import refers to and does not carry is taken from this
	// instance, to be found rather than written
	held, err := targetPlaceholders(ctx, s, dl, svc, gg)
	if err != nil {
		return
	}
	if len(held) > 0 {
		nodes = append(nodes, held...)
		gg = envoyx.BuildDepGraph(nodes...)
	}

	if !opt.AllowUnresolved {
		missing, err := composeEnvoy.UnresolvedRefs(ctx, s, dl, svc, gg)
		if err != nil {
			return report, err
		}
		missing = append(missing, missingBlockRefs...)
		if len(missing) > 0 {
			return report, fmt.Errorf("references not found in the import or on this instance"+UnresolvedHint+":\n  %s", strings.Join(missing, "\n  "))
		}
	}

	var (
		checked bool

		// a store without transactions cannot undo a write, so a check
		// there stops before the first one
		rollsBack = opt.CheckOnly && transactional(ctx, s)
	)
	err = store.Tx(ctx, s, func(ctx context.Context, s store.Storer) (err error) {
		ep.Params["storer"] = s
		if err = svc.Prepare(ctx, ep, gg); err != nil {
			return
		}
		if err = workflows.Settle(ctx, s, 0); err != nil {
			return
		}
		if err = platform.settle(ctx, s, nodes, opt.AllowUnresolved); err != nil {
			return
		}
		if err = taqs.Settle(ctx, s, nodes, 0, opt.AllowUnresolved); err != nil {
			return unresolvedRefusal(err)
		}
		owned, err := composeEnvoy.ProjectNamespaces(ctx, s, nodes)
		if err != nil {
			return
		}
		if len(owned) > 0 {
			return fmt.Errorf("namespaces that belong to a project change through a project package, not an import: %s", strings.Join(owned, ", "))
		}
		if report.Leftovers, err = composeEnvoy.Leftovers(ctx, s, gg, nodes); err != nil {
			return
		}
		if report.Items, err = planItems(ctx, s, nodes, workflows.Result(), taqs.Items(), opt.Envoy.MergeAlg == envoyx.OnConflictSkip); err != nil {
			return
		}
		report.Items = sortItems(append(report.Items, platform.builtin...))
		if opt.CheckOnly && !rollsBack {
			checked = true
			return errCheckOnly
		}
		if err = svc.Encode(ctx, ep, gg); err != nil {
			return unresolvedRefusal(err)
		}
		if err = workflows.ReplaceTriggers(ctx, s, false); err != nil {
			return
		}
		if opt.CheckOnly {
			// everything was written, so every refusal an import can meet
			// was met; the transaction is rolled back
			checked = true
			return errCheckOnly
		}
		if opt.Prune && len(report.Leftovers) > 0 {
			if err = composeEnvoy.PruneLeftovers(ctx, s, dl, report.Leftovers); err != nil {
				return
			}
			report.Pruned = true
		}
		return
	})
	// a store may wrap the error its transaction ends with
	if checked {
		return report, nil
	}
	// the refusal as it was raised, without what the store wrapped it in
	if r := (*importRefusal)(nil); errors.As(err, &r) {
		err = r
	}
	if err == nil {
		report.Workflows = workflows.Result()
		report.TAQs = taqs.Items()
	}
	return
}

// importRefusal is a refusal worded for the person running the import
type importRefusal struct{ msg string }

func (r *importRefusal) Error() string { return r.msg }

// unresolvedRefusal words the references a workflow or TAQ names and nothing
// holds as a refusal; any other error is returned as it is
func unresolvedRefusal(err error) error {
	if un := (automationEnvoy.UnresolvedRefsError{}); errors.As(err, &un) {
		return &importRefusal{fmt.Sprintf("references not found in the import or on this instance"+UnresolvedHint+":\n  %s: %s", un.Holder, un.List())}
	}
	return err
}

// transactional tells whether the store runs a transaction it can roll back
func transactional(ctx context.Context, s store.Storer) (yes bool) {
	_ = store.Tx(ctx, s, func(_ context.Context, tx store.Storer) error {
		yes = tx != s
		return nil
	})
	return
}

// errCheckOnly rolls back the transaction of an import that only checks
var errCheckOnly = fmt.Errorf("import checked, nothing written")

// carried tells whether the import holds a node for the same resource
func carried(nodes envoyx.NodeSet, r *envoyx.Node) bool {
	for _, n := range nodes {
		if n.ResourceType == r.ResourceType && n.Identifiers.HasIntersection(r.Identifiers) {
			return true
		}
	}
	return false
}

// targetPlaceholders decodes the namespaces, modules, pages and charts the
// graph refers to without holding them, as placeholders
func targetPlaceholders(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, gg *envoyx.DepGraph) (out envoyx.NodeSet, err error) {
	seen := make(map[string]bool)
	for n, refs := range gg.NodesMissingRefs() {
		if n.Placeholder {
			continue
		}
		for field, ref := range refs {
			switch ref.ResourceType {
			case composeTypes.NamespaceResourceType, composeTypes.ModuleResourceType, composeTypes.PageResourceType, composeTypes.ChartResourceType:
			default:
				continue
			}
			// step arguments and a TAQ's triggers are resolved when the
			// workflow or TAQ is saved
			if strings.HasPrefix(field, "Steps.") || strings.HasPrefix(field, "Triggers.") || len(ref.Identifiers.Slice) == 0 {
				continue
			}

			key := fmt.Sprintf("%s %v %v", ref.ResourceType, ref.Scope.Identifiers.Slice, ref.Identifiers.Slice)
			if seen[key] {
				continue
			}
			seen[key] = true

			nn, err := composeEnvoy.LookupRef(ctx, s, dl, svc, ref)
			if err != nil {
				return nil, fmt.Errorf("cannot look up %s %v: %w", ref.ResourceType, ref.Identifiers.Slice, err)
			}
			for _, t := range nn {
				if t.ResourceType != ref.ResourceType || envoyx.NodeForRef(envoyx.Ref{ResourceType: t.ResourceType, Identifiers: t.Identifiers, Scope: t.Scope}, out...) != nil {
					continue
				}
				// found under the name the import knows its namespace by
				if !ref.Scope.IsEmpty() && t.Scope.ResourceType == ref.Scope.ResourceType {
					for _, id := range ref.Scope.Identifiers.Slice {
						t.Scope.Identifiers = t.Scope.Identifiers.Add(id)
					}
				}
				t.Placeholder = true
				out = append(out, t)
			}
		}
	}
	return
}

// planItems says what a prepared import does with each namespace, module,
// page, chart, role, application and template it holds, and with each
// workflow and TAQ. A prepared node carries the ID of the stored resource it
// was matched to.
func planItems(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, wf automationEnvoy.WorkflowImportResult, taqs []automationEnvoy.TAQImportItem, skipExisting bool) (out []ImportItem, err error) {
	slugs := make(map[uint64]string)
	for _, n := range nodes {
		if ns, ok := n.Resource.(*composeTypes.Namespace); ok {
			slugs[ns.ID] = ns.Slug
		}
	}

	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}

		var (
			it     ImportItem
			id     = n.Resource.GetID()
			within uint64
			found  error
		)
		switch res := n.Resource.(type) {
		case *composeTypes.Namespace:
			it = ImportItem{Kind: selectionNamespace, Handle: res.Slug, Name: res.Name}
			_, found = store.LookupComposeNamespaceByID(ctx, s, id)
		case *composeTypes.Module:
			it = ImportItem{Kind: selectionModule, Handle: res.Handle, Name: res.Name}
			within = res.NamespaceID
			_, found = store.LookupComposeModuleByID(ctx, s, id)
		case *composeTypes.Page:
			it = ImportItem{Kind: selectionPage, Handle: res.Handle, Name: res.Title}
			within = res.NamespaceID
			_, found = store.LookupComposePageByID(ctx, s, id)
		case *composeTypes.Chart:
			it = ImportItem{Kind: selectionChart, Handle: res.Handle, Name: res.Name}
			within = res.NamespaceID
			_, found = store.LookupComposeChartByID(ctx, s, id)
		case *types.Role:
			it = ImportItem{Kind: selectionRole, Handle: res.Handle, Name: res.Name}
			_, found = store.LookupRoleByID(ctx, s, id)
		case *types.Application:
			it = ImportItem{Kind: selectionApplication, Handle: res.Name}
			_, found = store.LookupApplicationByID(ctx, s, id)
		case *types.Template:
			it = ImportItem{Kind: selectionTemplate, Handle: res.Handle, Name: res.Meta.Short}
			_, found = store.LookupTemplateByID(ctx, s, id)
		default:
			continue
		}

		switch {
		case found == store.ErrNotFound:
			it.Action = ImportActionCreate
		case found != nil:
			return nil, found
		case skipExisting:
			it.Action = ImportActionSkip
		default:
			it.Action = ImportActionUpdate
		}

		if it.Handle == "" {
			it.Handle = strconv.FormatUint(id, 10)
		}
		slug := slugs[within]
		if _, names := n.Scope.Identifiers.Idents(); slug == "" && len(names) > 0 && it.Kind != selectionNamespace {
			slug = names[0]
		}
		if slug != "" {
			it.Handle = slug + "/" + it.Handle
		}
		out = append(out, it)
	}

	for action, set := range map[string][]automationEnvoy.WorkflowImportItem{
		ImportActionCreate: wf.Created,
		ImportActionUpdate: wf.Updated,
		ImportActionCopy:   wf.Copied,
		ImportActionSkip:   wf.Skipped,
	} {
		for _, w := range set {
			it := ImportItem{Kind: selectionWorkflow, Handle: w.Handle, Name: w.Name, Action: action}
			if w.CopyOf != "" {
				it.Reason = "next to " + w.CopyOf
			}
			out = append(out, it)
		}
	}

	for _, a := range taqs {
		it := ImportItem{Kind: selectionTAQ, Handle: a.Handle, Name: a.Name, Action: a.Action}
		if it.Handle == "" {
			it.Handle = strconv.FormatUint(a.ID, 10)
		}
		if a.CopyOf != "" {
			it.Reason = "next to " + a.CopyOf
		}
		out = append(out, it)
	}

	return sortItems(out), nil
}

// sortItems orders plan lines by kind, then handle
func sortItems(out []ImportItem) []ImportItem {
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Handle < out[j].Handle
	})
	return out
}
