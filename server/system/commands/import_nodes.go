package commands

import (
	"context"
	"errors"
	"fmt"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"sort"
	"strconv"
	"strings"
	"time"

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

// leftoversWithin keeps the leftovers of the namespaces the import carries
// under one of those slugs
func leftoversWithin(ll composeEnvoy.LeftoverSet, nodes envoyx.NodeSet, slugs map[string]bool) (out composeEnvoy.LeftoverSet) {
	ids := map[uint64]bool{}
	for _, n := range nodes {
		if n.ResourceType != composeTypes.NamespaceResourceType || n.Placeholder || n.Resource == nil {
			continue
		}
		for _, id := range n.Identifiers.Slice {
			if slugs[id] {
				ids[n.Resource.GetID()] = true
			}
		}
	}
	for _, l := range ll {
		if ids[l.NamespaceID] {
			out = append(out, l)
		}
	}
	return
}

// PartialPruneHint tells the command line how to import a bundle of chosen
// resources that was asked to prune
const PartialPruneHint = "; import it without --prune"

// NameMatchHint tells the command line how to answer for what was found by
// its name; a refusal carries it
const NameMatchHint = " (import with --name-matches update or --name-matches skip)"

// What happens to a stored resource found by its name alone
const (
	NameMatchUpdate = "update"
	NameMatchSkip   = "skip"
)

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

		// LeftoversWithin, when not nil, names by slug the only namespaces
		// compared for what they hold beyond the import, and pruned
		LeftoversWithin map[string]bool

		// CopyExistingWorkflows imports a workflow or TAQ this instance holds
		// as a copy next to it instead of replacing it
		CopyExistingWorkflows bool

		// NameMatches answers, by a plan line's ref, what happens to a
		// stored resource found by its name alone: NameMatchUpdate or
		// NameMatchSkip. NameMatchesAll answers for every one not named.
		// An import that writes and leaves one unanswered is refused.
		NameMatches    map[string]string
		NameMatchesAll string

		// Diff adds to each update the fields it changes. A plan gets them
		// only on a store with transactions, where the check writes
		// everything and rolls it back; elsewhere it is refused.
		Diff bool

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

		// MatchedByName tells the stored resource was found by its name
		// alone; Ref is what the import's name matches answer it by, and
		// Choice the answer, empty while there is none
		MatchedByName bool           `json:"matchedByName,omitempty"`
		Ref           string         `json:"ref,omitempty"`
		Choice        string         `json:"choice,omitempty"`
		Matched       *ImportMatched `json:"matched,omitempty"`

		// Changes are the fields an update changes, when the import was
		// asked for them
		Changes []ImportChange `json:"changes,omitempty"`

		// stored is the ID the resource has here
		stored uint64
	}

	// ImportMatched is the stored resource a plan line found by its name
	ImportMatched struct {
		Name string `json:"name"`
		// Namespace is the name of the namespace it is in, for a module,
		// page or chart
		Namespace string    `json:"namespace,omitempty"`
		CreatedAt time.Time `json:"createdAt"`
		// Members is how many a role has here
		Members *int `json:"members,omitempty"`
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
	refs, err := answerNameMatches(nodes, opt)
	if err != nil {
		return
	}
	platform, nodes, err := planPlatformImport(ctx, s, nodes)
	if err != nil {
		return
	}
	if err = composeEnvoy.MatchNamespacesByName(ctx, s, nodes); err != nil {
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
			return report, unresolvedRefsRefusal(strings.Join(missing, "\n  "))
		}
	}

	var (
		checked bool

		// a store without transactions cannot undo a write, so a check
		// there stops before the first one
		rollsBack = opt.CheckOnly && transactional(ctx, s)
	)
	if opt.CheckOnly && opt.Diff && !rollsBack {
		return report, errPlanDiff
	}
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
		if opt.LeftoversWithin != nil {
			report.Leftovers = leftoversWithin(report.Leftovers, nodes, opt.LeftoversWithin)
		}
		if report.Items, err = planItems(ctx, s, nodes, refs, workflows.Result(), taqs.Items(), opt.Envoy.MergeAlg == envoyx.OnConflictSkip); err != nil {
			return
		}
		report.Items = sortItems(append(report.Items, platform.builtin...))
		if !opt.CheckOnly {
			if err = unansweredNameMatches(report.Items); err != nil {
				return
			}
		}
		var before importStates
		if opt.Diff {
			if before, err = snapshotUpdates(ctx, s, report.Items); err != nil {
				return
			}
		}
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
		if opt.Diff {
			if err = addChanges(ctx, s, report.Items, before); err != nil {
				return
			}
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

// importRefusal is a refusal worded for the person running the import;
// unresolved marks one for references neither the import nor this instance
// holds
type importRefusal struct {
	msg        string
	unresolved bool
}

func (r *importRefusal) Error() string { return r.msg }

// unresolvedRefsRefusal refuses the references listed, which neither the
// import nor this instance holds
func unresolvedRefsRefusal(list string) error {
	return &importRefusal{msg: "references not found in the import or on this instance" + UnresolvedHint + ":\n  " + list, unresolved: true}
}

// refusedForUnresolved tells whether err refuses an import for references
// neither it nor this instance holds
func refusedForUnresolved(err error) bool {
	r := (*importRefusal)(nil)
	return errors.As(err, &r) && r.unresolved
}

// unresolvedRefusal words the references a workflow or TAQ names and nothing
// holds as a refusal; any other error is returned as it is
func unresolvedRefusal(err error) error {
	if un := (automationEnvoy.UnresolvedRefsError{}); errors.As(err, &un) {
		return unresolvedRefsRefusal(un.Holder + ": " + un.List())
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

// errPlanDiff refuses a plan asked for its changes on a store that cannot
// undo a write
var errPlanDiff = fmt.Errorf("this database cannot undo a trial import, so a plan cannot list the fields an update changes; plan without them")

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
func planItems(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, refs map[*envoyx.Node]string, wf automationEnvoy.WorkflowImportResult, taqs []automationEnvoy.TAQImportItem, skipExisting bool) (out []ImportItem, err error) {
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
			here   *ImportMatched
			hereNs uint64
		)
		switch res := n.Resource.(type) {
		case *composeTypes.Namespace:
			it = ImportItem{Kind: selectionNamespace, Handle: res.Slug, Name: res.Name}
			var x *composeTypes.Namespace
			if x, found = store.LookupComposeNamespaceByID(ctx, s, id); x != nil {
				here = &ImportMatched{Name: x.Name, CreatedAt: x.CreatedAt}
			}
		case *composeTypes.Module:
			it = ImportItem{Kind: selectionModule, Handle: res.Handle, Name: res.Name}
			within = res.NamespaceID
			var x *composeTypes.Module
			if x, found = store.LookupComposeModuleByID(ctx, s, id); x != nil {
				here, hereNs = &ImportMatched{Name: x.Name, CreatedAt: x.CreatedAt}, x.NamespaceID
			}
		case *composeTypes.Page:
			it = ImportItem{Kind: selectionPage, Handle: res.Handle, Name: res.Title}
			within = res.NamespaceID
			var x *composeTypes.Page
			if x, found = store.LookupComposePageByID(ctx, s, id); x != nil {
				here, hereNs = &ImportMatched{Name: x.Title, CreatedAt: x.CreatedAt}, x.NamespaceID
			}
		case *composeTypes.Chart:
			it = ImportItem{Kind: selectionChart, Handle: res.Handle, Name: res.Name}
			within = res.NamespaceID
			var x *composeTypes.Chart
			if x, found = store.LookupComposeChartByID(ctx, s, id); x != nil {
				here, hereNs = &ImportMatched{Name: x.Name, CreatedAt: x.CreatedAt}, x.NamespaceID
			}
		case *types.Role:
			it = ImportItem{Kind: selectionRole, Handle: res.Handle, Name: res.Name}
			var x *types.Role
			if x, found = store.LookupRoleByID(ctx, s, id); x != nil && n.MatchedByName {
				here = &ImportMatched{Name: x.Name, CreatedAt: x.CreatedAt}
				mm, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{RoleID: x.ID})
				if err != nil {
					return nil, err
				}
				members := len(mm)
				here.Members = &members
			}
		case *types.Application:
			it = ImportItem{Kind: selectionApplication, Handle: res.Name}
			_, found = store.LookupApplicationByID(ctx, s, id)
		case *types.Template:
			it = ImportItem{Kind: selectionTemplate, Handle: res.Handle, Name: res.Meta.Short}
			_, found = store.LookupTemplateByID(ctx, s, id)
		default:
			continue
		}

		it.stored = id
		switch {
		case found == store.ErrNotFound:
			it.Action = ImportActionCreate
		case found != nil:
			return nil, found
		case skipExisting || n.Config.MergeAlg == envoyx.OnConflictSkip:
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
		if n.MatchedByName {
			it.MatchedByName, it.Ref, it.Matched = true, refs[n], here
			if here != nil && hereNs != 0 {
				ns, err := store.LookupComposeNamespaceByID(ctx, s, hereNs)
				if err != nil {
					return nil, err
				}
				here.Namespace = ns.Name
			}
			switch n.Config.NameMatch {
			case envoyx.OnConflictReplace:
				it.Choice = NameMatchUpdate
			case envoyx.OnConflictSkip:
				it.Choice = NameMatchSkip
			}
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
			it := ImportItem{Kind: selectionWorkflow, Handle: w.Handle, Name: w.Name, Action: action, stored: w.WorkflowID}
			if w.CopyOf != "" {
				it.Reason = "next to " + w.CopyOf
			}
			out = append(out, it)
		}
	}

	for _, a := range taqs {
		it := ImportItem{Kind: selectionTAQ, Handle: a.Handle, Name: a.Name, Action: a.Action, stored: a.ID}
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

// answerNameMatches gives each node the answer for a stored resource found by
// its name alone, before anything is matched, and returns the ref each node
// is answered by: its kind and the ID, or else the first name, the import
// gives it
func answerNameMatches(nodes envoyx.NodeSet, opt ImportOptions) (refs map[*envoyx.Node]string, err error) {
	alg := func(choice string) (envoyx.EnvoyConfig, error) {
		var c envoyx.EnvoyConfig
		switch choice {
		case "":
		case NameMatchUpdate:
			c.NameMatch = envoyx.OnConflictReplace
		case NameMatchSkip:
			c.NameMatch = envoyx.OnConflictSkip
		default:
			return c, fmt.Errorf("unknown answer %q for what was found by its name: it is %s or %s", choice, NameMatchUpdate, NameMatchSkip)
		}
		return c, nil
	}

	all, err := alg(opt.NameMatchesAll)
	if err != nil {
		return nil, err
	}
	refs = make(map[*envoyx.Node]string, len(nodes))
	for _, n := range nodes {
		if n.Placeholder || n.Resource == nil {
			continue
		}
		ids, names := n.Identifiers.IdentsAsStrings()
		switch {
		case len(ids) > 0:
			refs[n] = shortKind(n.ResourceType) + ":" + ids[0]
		case len(names) > 0:
			refs[n] = shortKind(n.ResourceType) + ":" + names[0]
		default:
			continue
		}
		c := all
		if choice, ok := opt.NameMatches[refs[n]]; ok {
			if c, err = alg(choice); err != nil {
				return nil, err
			}
		}
		n.Config.NameMatch = c.NameMatch
	}
	return refs, nil
}

// unansweredNameMatches refuses an import that leaves a stored resource found
// by its name alone without an answer, naming each
func unansweredNameMatches(items []ImportItem) error {
	var open []string
	for _, it := range items {
		if it.MatchedByName && it.Choice == "" {
			open = append(open, fmt.Sprintf("%s %s (%s)", it.Kind, it.Handle, it.Name))
		}
	}
	if len(open) == 0 {
		return nil
	}
	return &importRefusal{msg: fmt.Sprintf(
		"found here by name alone, so nothing tells they are the same; answer update or skip for each"+NameMatchHint+":\n  %s",
		strings.Join(open, "\n  "),
	)}
}
