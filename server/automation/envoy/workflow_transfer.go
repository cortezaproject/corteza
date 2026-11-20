package envoy

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
)

// A workflow file carries instance-level workflows and their triggers from one
// instance to another. A workflow of the file is matched to one of this
// instance by ID, then by handle, among the workflows that belong to no
// project; a project's workflow is never matched, updated or written into.
// Triggers match by ID only, so an update replaces the stored triggers of the
// workflow with the file's.

// WorkflowMode is what an import does with one workflow of a file
type WorkflowMode string

const (
	// WorkflowModeUpdate replaces the workflow this instance holds, and its
	// triggers, with the file's; a workflow not held here is created
	WorkflowModeUpdate WorkflowMode = "update"

	// WorkflowModeCopy creates the workflow next to the one this instance
	// holds, under a free handle
	WorkflowModeCopy WorkflowMode = "copy"

	// WorkflowModeSkip leaves the workflow out of the import
	WorkflowModeSkip WorkflowMode = "skip"
)

type (
	// WorkflowReview is what a workflow file holds, matched to this instance
	WorkflowReview struct {
		Workflows  []WorkflowReviewItem `json:"workflows"`
		Unresolved []UnresolvedRef      `json:"unresolved"`

		// CanCreate tells the caller may create workflows; filled by the caller
		CanCreate bool `json:"canCreate"`
	}

	WorkflowReviewItem struct {
		// Key names the workflow in the import modes: its handle, or its ID in
		// the file when it has no handle
		Key    string `json:"key"`
		Handle string `json:"handle"`
		Name   string `json:"name"`

		// Exists tells this instance holds the workflow; WorkflowID is its ID here
		Exists     bool   `json:"exists"`
		WorkflowID uint64 `json:"workflowID,string,omitempty"`

		// Triggers is the number of triggers the file carries for it
		Triggers int `json:"triggers"`

		// CanUpdate tells the caller may update the workflow held here; filled
		// by the caller
		CanUpdate bool `json:"canUpdate"`

		Existing *types.Workflow `json:"-"`
	}

	// PlannedWorkflow is one workflow of an import, as it will be written
	PlannedWorkflow struct {
		Key    string
		Handle string
		Name   string

		// Action is create, update, copy or skip
		Action string

		// Existing is the workflow this instance holds
		Existing *types.Workflow

		// RunAs is the user the file's workflow runs as on this instance
		RunAs uint64
	}

	// WorkflowImportResult lists what an import wrote and left out
	WorkflowImportResult struct {
		Created []WorkflowImportItem `json:"created"`
		Updated []WorkflowImportItem `json:"updated"`
		Copied  []WorkflowImportItem `json:"copied"`
		Skipped []WorkflowImportItem `json:"skipped"`
	}

	WorkflowImportItem struct {
		WorkflowID uint64 `json:"workflowID,string,omitempty"`
		Handle     string `json:"handle"`
		Name       string `json:"name"`

		// CopyOf is the handle of the workflow a copy was made next to
		CopyOf string `json:"copyOf,omitempty"`
	}

	WorkflowImportOptions struct {
		// Modes are keyed by WorkflowReviewItem.Key, whatever its case; a
		// workflow not listed is updated
		Modes map[string]WorkflowMode

		// AllowUnresolved imports references neither the file nor this
		// instance holds as they are
		AllowUnresolved bool

		// UserID owns and creates what the import creates
		UserID uint64

		// Authorize refuses an import the caller may not make
		Authorize func(context.Context, []PlannedWorkflow) error
	}

	// WorkflowImport is a file's workflows planned for an import: what each
	// becomes, and the nodes that carry it
	WorkflowImport struct {
		entries []*workflowEntry
	}

	workflowEntry struct {
		node *envoyx.Node
		res  *types.Workflow

		triggers   []*envoyx.Node
		triggerRes map[*envoyx.Node]*types.Trigger

		key      string
		existing *types.Workflow
		mode     WorkflowMode
		copyOf   string
		runAs    uint64

		// copied are the identifiers the file knows a copied workflow by
		copied envoyx.Identifiers

		// keep are the IDs the file's triggers are stored under
		keep map[uint64]bool
	}
)

const (
	workflowActionCreate = "create"
	workflowActionUpdate = "update"
	workflowActionCopy   = "copy"
	workflowActionSkip   = "skip"
)

func (e *workflowEntry) name() string {
	if e.res.Meta != nil && e.res.Meta.Name != "" {
		return e.res.Meta.Name
	}
	return e.res.Handle
}

// label names the workflow in a message
func (e *workflowEntry) label() string {
	if e.res.Handle != "" {
		return e.res.Handle
	}
	if n := e.name(); n != "" {
		return n
	}
	return e.key
}

func (e *workflowEntry) action() string {
	switch {
	case e.mode == WorkflowModeSkip:
		return workflowActionSkip
	case e.existing == nil:
		return workflowActionCreate
	case e.mode == WorkflowModeCopy:
		return workflowActionCopy
	default:
		return workflowActionUpdate
	}
}

// workflowKey is the handle, or the workflow's ID in the file
func workflowKey(n *envoyx.Node, wf *types.Workflow) string {
	if wf.Handle != "" {
		return wf.Handle
	}
	if ids, _ := n.Identifiers.Idents(); len(ids) > 0 {
		return strconv.FormatUint(ids[0], 10)
	}
	if wf.ID > 0 {
		return strconv.FormatUint(wf.ID, 10)
	}
	return ""
}

// CheckWorkflowNodes refuses decoded nodes that are not a workflow file: only
// workflows and the triggers of workflows the file carries, each workflow
// named once
func CheckWorkflowNodes(nodes envoyx.NodeSet) error {
	others := map[string]bool{}
	for _, n := range nodes {
		if n.Placeholder {
			continue
		}
		switch n.ResourceType {
		case types.WorkflowResourceType, types.TriggerResourceType:
		default:
			others[kindLabel(n.ResourceType)] = true
		}
	}
	if len(others) > 0 {
		kk := make([]string, 0, len(others))
		for k := range others {
			kk = append(kk, k)
		}
		sort.Strings(kk)
		return fmt.Errorf("a workflow file carries workflows and their triggers only; this one also holds: %s", strings.Join(kk, ", "))
	}

	entries, orphans := fileWorkflows(nodes)
	if len(orphans) > 0 {
		return fmt.Errorf("the file carries triggers of workflows it does not carry: %s", orphanLabels(orphans))
	}
	if len(entries) == 0 {
		return fmt.Errorf("the file carries no workflows")
	}

	seen := map[string]bool{}
	for _, e := range entries {
		k := strings.ToLower(e.key)
		if k == "" {
			return fmt.Errorf("the file carries a workflow with neither a handle nor an ID")
		}
		if seen[k] {
			return fmt.Errorf("the file carries workflow %q more than once", e.key)
		}
		seen[k] = true
	}
	return nil
}

func orphanLabels(nn envoyx.NodeSet) string {
	ss := make([]string, 0, len(nn))
	for _, n := range nn {
		ss = append(ss, n.References["WorkflowID"].Identifiers.FriendlyIdentifier())
	}
	return strings.Join(ss, ", ")
}

// fileWorkflows pairs the file's workflows with their triggers; orphans are
// triggers of workflows the file does not carry
func fileWorkflows(nodes envoyx.NodeSet) (entries []*workflowEntry, orphans envoyx.NodeSet) {
	for _, n := range nodes {
		if n.Placeholder || n.ResourceType != types.WorkflowResourceType {
			continue
		}
		wf, ok := n.Resource.(*types.Workflow)
		if !ok {
			continue
		}
		entries = append(entries, &workflowEntry{
			node:       n,
			res:        wf,
			key:        workflowKey(n, wf),
			triggerRes: map[*envoyx.Node]*types.Trigger{},
			mode:       WorkflowModeUpdate,
		})
	}

	for _, n := range nodes {
		if n.Placeholder || n.ResourceType != types.TriggerResourceType {
			continue
		}
		t, ok := n.Resource.(*types.Trigger)
		if !ok {
			continue
		}
		ref := n.References["WorkflowID"]
		var owner *workflowEntry
		for _, e := range entries {
			if e.node.Identifiers.HasIntersection(ref.Identifiers) {
				owner = e
				break
			}
		}
		if owner == nil {
			orphans = append(orphans, n)
			continue
		}
		owner.triggers = append(owner.triggers, n)
		owner.triggerRes[n] = t
	}
	return
}

// newID is the ID a workflow new to this instance takes: the one the file
// knows it by while no workflow here has it, so the next import of the file
// finds it again even without a handle; a copy always takes a new one
func (e *workflowEntry) newID(ctx context.Context, s store.Storer) (uint64, error) {
	if e.mode == WorkflowModeCopy {
		return id.Next(), nil
	}

	ids, _ := e.node.Identifiers.Idents()
	for _, i := range ids {
		if i == 0 {
			continue
		}
		_, err := store.LookupAutomationWorkflowByID(ctx, s, i)
		if err == store.ErrNotFound {
			return i, nil
		}
		if err != nil {
			return 0, err
		}
	}
	return id.Next(), nil
}

// instanceWorkflow finds the workflow of no project the node names, by ID
// first, then by handle, whatever its state short of deleted
func instanceWorkflow(ctx context.Context, s store.Storer, n *envoyx.Node) (*types.Workflow, error) {
	ids, hh := n.Identifiers.Idents()
	for _, i := range ids {
		wf, err := store.LookupAutomationWorkflowByID(ctx, s, i)
		if err == store.ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		if wf.ProjectID == 0 && wf.DeletedAt == nil {
			return wf, nil
		}
	}
	for _, h := range hh {
		wf, err := store.LookupAutomationWorkflowByProjectIDHandle(ctx, s, 0, h)
		if err == store.ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		return wf, nil
	}
	return nil, nil
}

// ReviewWorkflowImport matches a workflow file to this instance and lists
// every reference neither holds; it writes nothing and leaves the nodes as
// they are
func ReviewWorkflowImport(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) (out WorkflowReview, err error) {
	if err = CheckWorkflowNodes(nodes); err != nil {
		return
	}

	entries, _ := fileWorkflows(nodes)
	out.Workflows = make([]WorkflowReviewItem, 0, len(entries))
	for _, e := range entries {
		if e.existing, err = instanceWorkflow(ctx, s, e.node); err != nil {
			return
		}
		item := WorkflowReviewItem{
			Key:      e.key,
			Handle:   e.res.Handle,
			Name:     e.name(),
			Triggers: len(e.triggers),
			Existing: e.existing,
		}
		if e.existing != nil {
			item.Exists = true
			item.WorkflowID = e.existing.ID
		}
		out.Workflows = append(out.Workflows, item)
	}

	out.Unresolved, err = UnresolvedWorkflowRefs(ctx, s, nodes)
	return
}

// UnresolvedWorkflowRefs lists every reference the file's workflows and
// triggers hold that neither the file nor this instance resolves; it leaves
// the nodes as they are
func UnresolvedWorkflowRefs(ctx context.Context, s store.Storer, nodes envoyx.NodeSet) (out []UnresolvedRef, err error) {
	entries, _ := fileWorkflows(nodes)

	carried := func(v string) bool {
		for _, e := range entries {
			if e.node.Identifiers.HasIntersection(envoyx.MakeIdentifiers(v)) {
				return true
			}
		}
		return false
	}

	r := refResolver{ctx: ctx, s: s}
	resolve := func(kind, v string, nsID uint64) (uint64, bool, bool, error) {
		if kind == resourceref.KindAutomationWorkflow && carried(v) {
			return 0, true, true, nil
		}
		return r.resolve(kind, v, nsID)
	}

	out = []UnresolvedRef{}
	for _, e := range entries {
		var missing []UnresolvedRef
		if missing, err = stepRefs(resolve, e.res, false); err != nil {
			return
		}

		_, m, err := runAsUser(ctx, s, e.node)
		if err != nil {
			return nil, err
		}
		if m != nil {
			missing = append(missing, *m)
		}

		for _, t := range e.triggers {
			mt, err := triggerRefs(resolve, e.triggerRes[t], false)
			if err != nil {
				return nil, err
			}
			missing = append(missing, mt...)
		}

		for _, m := range missing {
			m.Workflow = e.label()
			out = append(out, m)
		}
	}
	return
}

// InstanceWorkflow is the workflow of this instance an imported one updates:
// among the workflows of no project, by ID and then by handle; nil when the
// import creates it
func InstanceWorkflow(ctx context.Context, s store.Storer, n *envoyx.Node) (*types.Workflow, error) {
	return instanceWorkflow(ctx, s, n)
}

// PlanWorkflowImport matches the file's workflows to this instance and
// applies the modes to the nodes before they are baked: a copy takes a free
// handle and leaves its IDs behind so it matches nothing, and a skipped
// workflow leaves the import with its triggers. A workflow modes do not name
// takes fallback; a fallback skip leaves out only the workflows this instance
// holds, and creates the rest.
func PlanWorkflowImport(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, modes map[string]WorkflowMode, fallback WorkflowMode) (wi *WorkflowImport, out envoyx.NodeSet, err error) {
	if fallback == "" {
		fallback = WorkflowModeUpdate
	}

	byKey := make(map[string]WorkflowMode, len(modes))
	for k, m := range modes {
		switch m {
		case WorkflowModeUpdate, WorkflowModeCopy, WorkflowModeSkip:
		default:
			return nil, nil, fmt.Errorf("workflow %q: unknown import mode %q; use update, copy or skip", k, m)
		}
		byKey[strings.ToLower(k)] = m
	}

	wi = &WorkflowImport{}
	wi.entries, _ = fileWorkflows(nodes)

	// handles a copy may not take: those of the file's workflows
	taken := map[string]bool{}
	for _, e := range wi.entries {
		if e.res.Handle != "" {
			taken[strings.ToLower(e.res.Handle)] = true
		}
	}

	drop := map[*envoyx.Node]bool{}
	for _, e := range wi.entries {
		if e.existing, err = instanceWorkflow(ctx, s, e.node); err != nil {
			return
		}
		if e.existing == nil {
			// nothing to conflict with: a project's workflow the generic
			// matching finds by this handle is not this one
			e.node.Config.MergeAlg = envoyx.OnConflictReplace
		}

		mode, named := byKey[strings.ToLower(e.key)]
		if !named {
			mode = fallback
			if mode == WorkflowModeSkip && e.existing == nil {
				mode = WorkflowModeUpdate
			}
		}
		if mode == WorkflowModeUpdate && e.existing != nil && e.node.Config.MergeAlg == envoyx.OnConflictSkip {
			mode = WorkflowModeSkip
		}
		e.mode = mode

		if u, _, err := runAsUser(ctx, s, e.node); err != nil {
			return nil, nil, err
		} else if u != nil {
			e.runAs = u.ID
		}

		switch {
		case mode == WorkflowModeSkip:
			drop[e.node] = true
			for _, t := range e.triggers {
				drop[t] = true
			}
			for _, n := range nodes {
				if refersTo(n, e.node.Identifiers) {
					drop[n] = true
				}
			}

		case mode == WorkflowModeCopy && e.existing != nil:
			if err = e.makeCopy(ctx, s, nodes, taken); err != nil {
				return
			}
		}
	}

	wi.followCopies()

	out = make(envoyx.NodeSet, 0, len(nodes))
	for _, n := range nodes {
		if !drop[n] {
			out = append(out, n)
		}
	}
	return
}

// followCopies points the sub-workflow steps of every workflow the import
// writes at the copy, where the workflow they run is imported as one
func (wi *WorkflowImport) followCopies() {
	copies := map[string]string{}
	for _, e := range wi.entries {
		if e.copyOf == "" || e.res.Handle == "" {
			continue
		}
		for _, was := range e.copied.Slice {
			copies[strings.ToLower(was)] = e.res.Handle
		}
	}
	if len(copies) == 0 {
		return
	}

	for _, e := range wi.entries {
		if e.mode == WorkflowModeSkip {
			continue
		}
		for i, st := range e.res.Steps {
			for _, a := range st.Arguments {
				if types.WorkflowStepParamKinds(st)[a.Target] != resourceref.KindAutomationWorkflow {
					continue
				}
				v, ok := constantArg(a)
				if !ok {
					continue
				}
				h, ok := copies[strings.ToLower(v)]
				if !ok {
					continue
				}

				a.Value = h
				a.Type = "Handle"
				key := fmt.Sprintf("Steps.%d.Arguments.%s", i, a.Target)
				if ref, ok := e.node.References[key]; ok {
					ref.Identifiers = envoyx.MakeIdentifiers(h)
					e.node.References[key] = ref
				}
			}
		}
	}
}

// refersTo tells the node references the workflow by something other than a
// step argument
func refersTo(n *envoyx.Node, wf envoyx.Identifiers) bool {
	for k, ref := range n.References {
		if strings.Contains(k, ".") || ref.ResourceType != types.WorkflowResourceType {
			continue
		}
		if ref.Identifiers.HasIntersection(wf) {
			return true
		}
	}
	return false
}

// makeCopy turns the entry into a new workflow next to the existing one: a
// free handle, " (copy)" after its name, and identifiers nothing matches; its
// triggers follow it
func (e *workflowEntry) makeCopy(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, taken map[string]bool) (err error) {
	e.copyOf = e.existing.Handle

	if e.res.Handle != "" {
		var h string
		if h, err = freeCopyHandle(ctx, s, e.res.Handle, taken); err != nil {
			return
		}
		taken[strings.ToLower(h)] = true
		e.res.Handle = h
	}

	if e.res.Meta == nil {
		e.res.Meta = &types.WorkflowMeta{}
	}
	if e.res.Meta.Name == "" {
		e.res.Meta.Name = e.copyOf
	}
	e.res.Meta.Name = strings.TrimSpace(e.res.Meta.Name + " (copy)")
	e.res.ID = 0

	old := e.node.Identifiers
	e.copied = old
	fresh := envoyx.MakeIdentifiers(strconv.FormatUint(id.Next(), 10), e.res.Handle)
	e.node.Identifiers = fresh

	for _, n := range nodes {
		if n == e.node {
			continue
		}
		for k, ref := range n.References {
			if strings.Contains(k, ".") || ref.ResourceType != types.WorkflowResourceType || !ref.Identifiers.HasIntersection(old) {
				continue
			}
			ref.Identifiers = fresh
			n.References[k] = ref
		}
	}

	for _, t := range e.triggers {
		e.triggerRes[t].ID = 0
		t.Identifiers = envoyx.MakeIdentifiers(strconv.FormatUint(id.Next(), 10))
	}
	return
}

// freeCopyHandle returns <handle>_copy, or the first of <handle>_copy2,
// _copy3, ... that no workflow of no project and no workflow of the file holds
func freeCopyHandle(ctx context.Context, s store.Storer, base string, taken map[string]bool) (string, error) {
	for i := 1; i < 1000; i++ {
		h := base + "_copy"
		if i > 1 {
			h += strconv.Itoa(i)
		}
		if taken[strings.ToLower(h)] {
			continue
		}
		_, err := store.LookupAutomationWorkflowByProjectIDHandle(ctx, s, 0, h)
		if err == store.ErrNotFound {
			return h, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("workflow %q: no free handle for a copy", base)
}

// Planned lists the workflows of the import as they will be written
func (wi *WorkflowImport) Planned() []PlannedWorkflow {
	out := make([]PlannedWorkflow, 0, len(wi.entries))
	for _, e := range wi.entries {
		out = append(out, PlannedWorkflow{
			Key:      e.key,
			Handle:   e.res.Handle,
			Name:     e.name(),
			Action:   e.action(),
			Existing: e.existing,
			RunAs:    e.runAs,
		})
	}
	return out
}

// Settle runs after the import is prepared and before it is encoded. It puts
// each workflow, and each of its triggers, under the ID this instance holds it
// by, or a new one, overriding what the generic matching chose: that matching
// sees only enabled workflows and triggers, and finds a project's workflow by
// its handle. userID creates and owns what is new.
func (wi *WorkflowImport) Settle(ctx context.Context, s store.Storer, userID uint64) (err error) {
	now := time.Now()

	for _, e := range wi.entries {
		if e.mode == WorkflowModeSkip {
			continue
		}

		wf := e.res
		ex := e.existing
		if e.mode == WorkflowModeCopy {
			ex = nil
		}

		var stored map[uint64]*types.Trigger
		if ex != nil {
			switch e.node.Config.MergeAlg {
			case envoyx.OnConflictPanic:
				return fmt.Errorf("workflow %q already exists", e.label())
			case envoyx.OnConflictSkip:
				aux := *ex
				e.node.Resource = &aux
				continue
			}

			wf.ID = ex.ID
			wf.TenantID = ex.TenantID
			wf.CreatedAt = ex.CreatedAt
			wf.CreatedBy = ex.CreatedBy
			if wf.OwnedBy == 0 {
				wf.OwnedBy = ex.OwnedBy
			}
			if strings.EqualFold(wf.Handle, ex.Handle) {
				wf.Handle = ex.Handle
			}
			wf.UpdatedAt = &now
			if userID > 0 {
				wf.UpdatedBy = userID
			}
			wf.KeepSecrets(ex)

			var tt types.TriggerSet
			if tt, err = workflowTriggers(ctx, s, ex.ID); err != nil {
				return
			}
			stored = make(map[uint64]*types.Trigger, len(tt))
			for _, t := range tt {
				stored[t.ID] = t
			}
		} else {
			if wf.ID, err = e.newID(ctx, s); err != nil {
				return
			}
			wf.TenantID = 0
			wf.CreatedAt = now
			wf.CreatedBy = userID
			if wf.OwnedBy == 0 {
				wf.OwnedBy = userID
			}
			wf.UpdatedAt = nil
			wf.UpdatedBy = 0
		}
		wf.ProjectID = 0
		wf.DeletedAt = nil
		wf.DeletedBy = 0
		e.node.Resource = wf

		// a step of another workflow in the file that runs this one holds
		// its ID by now, and finds it in the import by that
		e.node.Identifiers = e.node.Identifiers.Add(wf.ID)

		e.keep = map[uint64]bool{}
		for _, tn := range e.triggers {
			t := e.triggerRes[tn]

			var match *types.Trigger
			if stored != nil {
				ids, _ := tn.Identifiers.Idents()
				for _, i := range ids {
					if match = stored[i]; match != nil {
						break
					}
				}
			}

			if match != nil {
				t.ID = match.ID
				t.TenantID = match.TenantID
				t.CreatedAt = match.CreatedAt
				t.CreatedBy = match.CreatedBy
				if t.OwnedBy == 0 {
					t.OwnedBy = match.OwnedBy
				}
				t.UpdatedAt = &now
				if userID > 0 {
					t.UpdatedBy = userID
				}
			} else {
				t.ID = id.Next()
				t.TenantID = 0
				t.CreatedAt = now
				t.CreatedBy = userID
				if t.OwnedBy == 0 {
					t.OwnedBy = userID
				}
				t.UpdatedAt = nil
				t.UpdatedBy = 0
			}
			t.WorkflowID = wf.ID
			t.ProjectID = 0
			t.DeletedAt = nil
			t.DeletedBy = 0
			tn.Resource = t
			e.keep[t.ID] = true
		}
	}
	return
}

// workflowTriggers returns the triggers the workflow holds, enabled or not
func workflowTriggers(ctx context.Context, s store.Storer, workflowID uint64) (tt types.TriggerSet, err error) {
	tt, _, err = store.SearchAutomationTriggers(ctx, s, types.TriggerFilter{
		WorkflowID: id.Strings(workflowID),
		Disabled:   filter.StateInclusive,
	})
	return
}

// ReplaceTriggers runs after the import is encoded: each updated workflow
// keeps only the triggers the file carries for it, and the rest are deleted
// as the trigger service deletes them. A file that carries no triggers for a
// workflow leaves its stored ones alone unless whenNone.
func (wi *WorkflowImport) ReplaceTriggers(ctx context.Context, s store.Storer, whenNone bool) (err error) {
	for _, e := range wi.entries {
		if e.existing == nil || e.mode != WorkflowModeUpdate || e.node.Config.MergeAlg == envoyx.OnConflictSkip {
			continue
		}
		if len(e.triggers) == 0 && !whenNone {
			continue
		}

		var tt types.TriggerSet
		if tt, err = workflowTriggers(ctx, s, e.existing.ID); err != nil {
			return
		}
		for _, t := range tt {
			if e.keep[t.ID] {
				continue
			}
			now := time.Now()
			t.DeletedAt = &now
			if err = store.UpdateAutomationTrigger(ctx, s, t); err != nil {
				return
			}
		}
	}
	return
}

// Result lists what the import wrote and left out
func (wi *WorkflowImport) Result() (out WorkflowImportResult) {
	out = WorkflowImportResult{
		Created: []WorkflowImportItem{},
		Updated: []WorkflowImportItem{},
		Copied:  []WorkflowImportItem{},
		Skipped: []WorkflowImportItem{},
	}
	for _, e := range wi.entries {
		item := WorkflowImportItem{WorkflowID: e.res.ID, Handle: e.res.Handle, Name: e.name()}
		switch e.action() {
		case workflowActionSkip:
			item.WorkflowID = 0
			if e.existing != nil {
				item.WorkflowID = e.existing.ID
			}
			out.Skipped = append(out.Skipped, item)
		case workflowActionCreate:
			out.Created = append(out.Created, item)
		case workflowActionCopy:
			item.CopyOf = e.copyOf
			out.Copied = append(out.Copied, item)
		default:
			out.Updated = append(out.Updated, item)
		}
	}
	return
}

// WorkflowIDs are the IDs of the workflows the import wrote
func (r WorkflowImportResult) WorkflowIDs() (out []uint64) {
	for _, set := range [][]WorkflowImportItem{r.Created, r.Updated, r.Copied} {
		for _, i := range set {
			out = append(out, i.WorkflowID)
		}
	}
	return
}

// UnresolvedWorkflowsError refuses an import holding references neither the
// file nor this instance resolves
type UnresolvedWorkflowsError struct {
	Missing []UnresolvedRef
}

// List names each missing reference with the workflow that holds it
func (e UnresolvedWorkflowsError) List() string {
	ss := make([]string, len(e.Missing))
	for i, m := range e.Missing {
		ss[i] = m.Workflow + ", " + m.String()
	}
	return strings.Join(ss, "; ")
}

func (e UnresolvedWorkflowsError) Error() string {
	return "references not found in the file or on this instance (import with allowUnresolved to keep them as they are): " + e.List()
}

// ImportWorkflows imports a workflow file in one transaction: the modes are
// applied, the caller authorizes the plan, and unresolved references refuse
// the whole import before anything is written unless AllowUnresolved
func ImportWorkflows(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, nodes envoyx.NodeSet, opt WorkflowImportOptions) (out WorkflowImportResult, err error) {
	if err = CheckWorkflowNodes(nodes); err != nil {
		return
	}

	wi, nodes, err := PlanWorkflowImport(ctx, s, nodes, opt.Modes, WorkflowModeUpdate)
	if err != nil {
		return
	}

	if opt.Authorize != nil {
		if err = opt.Authorize(ctx, wi.Planned()); err != nil {
			return
		}
	}

	if !opt.AllowUnresolved {
		var missing []UnresolvedRef
		if missing, err = UnresolvedWorkflowRefs(ctx, s, nodes); err != nil {
			return
		}
		if len(missing) > 0 {
			return out, UnresolvedWorkflowsError{Missing: missing}
		}
	}

	if len(nodes) == 0 {
		return wi.Result(), nil
	}

	ep := envoyx.EncodeParams{
		Type: envoyx.EncodeTypeStore,
		Params: map[string]any{
			paramsKeyStorer:          s,
			"dal":                    dl,
			paramsKeyAllowUnresolved: opt.AllowUnresolved,
		},
		Envoy: envoyx.EnvoyConfig{MergeAlg: envoyx.OnConflictReplace},
	}

	gg, err := svc.Bake(ctx, ep, nil, nodes...)
	if err != nil {
		return
	}

	err = store.Tx(ctx, s, func(ctx context.Context, s store.Storer) (err error) {
		ep.Params[paramsKeyStorer] = s
		if err = svc.Prepare(ctx, ep, gg); err != nil {
			return
		}
		if err = wi.Settle(ctx, s, opt.UserID); err != nil {
			return
		}
		if err = svc.Encode(ctx, ep, gg); err != nil {
			return
		}
		return wi.ReplaceTriggers(ctx, s, true)
	})
	if err != nil {
		return
	}

	return wi.Result(), nil
}

// ExportWorkflows writes the workflows, with their triggers, as envoy YAML;
// module and namespace IDs travel as handles
func ExportWorkflows(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, workflowIDs []uint64) (_ []byte, err error) {
	if len(workflowIDs) == 0 {
		return nil, fmt.Errorf("no workflows to export")
	}

	// One decode per workflow: a decode adds its filter's identifiers to every
	// node it returns, so two IDs in one filter would make each workflow, and
	// each trigger, answer to both
	var nodes envoyx.NodeSet
	for _, wID := range workflowIDs {
		if wID == 0 {
			return nil, fmt.Errorf("invalid workflow ID 0")
		}

		var nn envoyx.NodeSet
		nn, _, err = svc.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeStore,
			Params: map[string]any{paramsKeyStorer: s, "dal": dl},
			Filter: map[string]envoyx.ResourceFilter{
				types.WorkflowResourceType: {Identifiers: envoyx.MakeIdentifiers(wID)},
			},
		})
		if err != nil {
			return
		}
		if len(envoyx.NodesForResourceType(types.WorkflowResourceType, nn...)) != 1 {
			return nil, fmt.Errorf("workflow %d not found", wID)
		}
		nodes = append(nodes, nn...)
	}

	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeIo, Params: map[string]any{}}
	gg, err := svc.Bake(ctx, p, nil, nodes...)
	if err != nil {
		return
	}

	var buf bytes.Buffer
	p.Params["writer"] = io.Writer(&buf)
	if err = svc.Encode(ctx, p, gg); err != nil {
		return
	}
	return buf.Bytes(), nil
}
