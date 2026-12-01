package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

// Copying a revision's system-scoped resources into its draft.
//
// CreateRevision clones the compose namespace via the compose envoy path, which
// carries modules, pages, layouts and charts. This file carries what that path
// cannot: the resources scoped by PROJECT rather than by namespace -- agents,
// knowledge bases, chatbots, TAQs, workflows and their triggers, connections,
// roles. Without them a branch produces a
// draft holding the parent's data model and none of its logic or access model,
// whose deployment plan then reports every one of them as a deletion.
//
// WHY THIS IS HAND-WRITTEN. Envoy is the obvious tool: rewiring references
// across an ID remap is exactly what it does, and it is how the namespace
// clone works. It cannot do it for system resources. Two independent blockers:
//
//   - Scope resolution is generated for compose only: getScopeNodes outside
//     compose is a stub, so a project-scoped decode silently reads every row
//     of that type in the store rather than the project's.
//   - There is no matchup at all outside compose. The matchup<X> functions
//     that decide whether an encoded node updates an existing row or creates
//     one are generated only for compose (see matchupModules in
//     compose/envoy/store_encode.gen.go, which searches EVERY row unscoped and
//     matches on any identifier). The system component generates none, so an
//     encode here has no defined create-vs-update behaviour to rely on.
//
// Both are fixable only by generating real scope support for system resources,
// which rewrites the encode path of every system type. That is a deliberate
// infrastructure project, not part of a branch-copy fix.
//
// ORDER MATTERS. Resources are copied in dependency order so that by the time
// a resource is copied, everything it can reference has already been copied and
// has an entry in the id map. See cloneProjectResources.
//
// WHAT HAPPENS TO A REFERENCE. Every reference out of a copied resource falls
// into one of three cases, and getting them confused is how a draft ends up
// driving live data:
//
//   - Copied with the revision (the namespace, its modules, and every kind
//     this file copies): remapped to the copy's ID. Missing this is the whole
//     bug -- a copied agent that still names the parent's modules reads and
//     writes the LIVE revision.
//   - Shared with the rest of the system (project-less knowledge bases, LLM
//     providers, users, service accounts): left untouched. Those rows are not part of the
//     revision and the draft must keep pointing at the same ones.
//   - Part of the parent revision but with no copy (a module the namespace
//     clone did not match): DROPPED, and logged. The draft loses a binding the
//     user can re-add; the alternative is a draft resource driving the live
//     revision, which is the failure this file exists to prevent.
//
// projectCloneIDs maps a parent revision's resource IDs to their copies in the
// draft, per resource kind. References are remapped through it as each kind is
// copied.
//
// Keyed by the resourceref kind constants rather than by Go type so the map can
// carry compose IDs too: refs from system resources into the cloned namespace
// (a trigger constraint naming a module, say) resolve against the same map.
type projectCloneIDs map[string]map[uint64]uint64

func (m projectCloneIDs) set(kind string, old, new uint64) {
	if old == 0 || new == 0 {
		return
	}
	if m[kind] == nil {
		m[kind] = make(map[uint64]uint64)
	}
	m[kind][old] = new
}

// get resolves a reference to its copy. A reference that has no copy is
// returned unchanged and reported as not remapped, which is the correct
// outcome for the many refs that point at resources living OUTSIDE the project
// (project-less knowledge bases, LLM providers, users) -- those are shared, not copied, and
// the draft must keep pointing at the same row.
func (m projectCloneIDs) get(kind string, old uint64) (new uint64, remapped bool) {
	if kk, ok := m[kind]; ok {
		if n, ok := kk[old]; ok {
			return n, true
		}
	}
	return old, false
}

// lookupAny resolves a reference whose KIND the caller cannot name.
//
// RBAC rule resources are the case this exists for: a rule's path segments are
// the ids of the resource and of each of its parents, one level per segment,
// and which level is which depends on the resource type. IDs are snowflakes
// though -- unique across every kind -- so an id can be resolved without
// knowing what it names, and a segment that matches nothing is left alone.
func (m projectCloneIDs) lookupAny(old uint64) (new uint64, remapped bool) {
	if old == 0 {
		return old, false
	}
	for _, kk := range m {
		if n, ok := kk[old]; ok {
			return n, true
		}
	}
	return old, false
}

// kindProjectAiSystem is a clone-local id-map key. AI systems are not graph
// resources and have no resourceref kind of their own, but FRIA scenarios name
// them by ID and so must remap through the same machinery as everything else.
const kindProjectAiSystem = "human::system:project-ai-system"

// kindProjectFriaScenario is the clone-local id-map key of risk scenarios,
// which runtime enforcements name by ID.
const kindProjectFriaScenario = "human::system:project-fria-scenario"

type (
	// projectClone is the state one branch copy runs against: the two
	// revisions, the ID map built up as kinds are copied, and what is known
	// about which resources the parent revision owns.
	projectClone struct {
		parent, draft *types.Project

		// Where the parent revision is read from. A branch reads it from the
		// store it writes the draft to; an installed package reads it from
		// the store the package was loaded into.
		src store.Storer

		ids projectCloneIDs

		// The parent namespace's slug and the clone's; the clone renames it.
		parentNsSlug, draftNsSlug string

		// fromPackage is set when the parent is read from a package rather
		// than from this instance; its role rules then pass the grant ceiling
		fromPackage bool

		// beyondCeiling lists the package's role rules the installer could
		// not have granted, which refuses the install
		beyondCeiling []string

		// owned answers "is this resource part of the revision being
		// branched?" per kind, memoised -- see ownedByParent.
		owned map[string]map[uint64]bool

		// The TAQ copies, kept so their agent references can be repointed once
		// agents have been copied. TAQs and agents reference EACH OTHER, so one
		// of the two directions cannot be resolved in a single ordered pass --
		// see cloneProjectResources.
		copiedTAQs []*automationTypes.NgAutomation

		// The workflow copies, kept so their references to kinds copied after
		// them (agents, roles, other workflows) are repointed at the end.
		copiedWorkflows []*automationTypes.Workflow

		// The namespaces of the chain's other versions, loaded on first use.
		chainNs map[uint64]bool
	}

	// droppedRef is a reference the copy could not carry into the draft.
	droppedRef struct {
		kind string
		id   uint64
	}
)

// newProjectClone builds the reference state for one branch copy: the compose
// side is already cloned by the time this runs, so its ID mapping (cloned, as
// the namespace clone reported it) is seeded up front and every kind copied
// afterwards remaps against it.
func newProjectClone(ctx context.Context, src, s store.Storer, parent, draft *types.Project, cloned composeTypes.NamespaceCloneIDs) (*projectClone, error) {
	c := &projectClone{
		parent: parent,
		draft:  draft,
		src:    src,
		ids:    make(projectCloneIDs),
		owned:  make(map[string]map[uint64]bool),
	}

	parentNs, err := store.LookupComposeNamespaceByID(ctx, c.src, parent.Config.NamespaceID)
	if err != nil {
		return nil, fmt.Errorf("load parent revision namespace: %w", err)
	}
	draftNs, err := store.LookupComposeNamespaceByID(ctx, s, draft.Config.NamespaceID)
	if err != nil {
		return nil, fmt.Errorf("load draft revision namespace: %w", err)
	}

	c.parentNsSlug, c.draftNsSlug = parentNs.Slug, draftNs.Slug
	c.ids.set(resourceref.KindComposeNamespace, parentNs.ID, draftNs.ID)
	c.setOwned(resourceref.KindComposeNamespace, parentNs.ID, true)

	// Modules are also matched by HANDLE, which the clone carries across
	// unchanged (the identity the publish diff uses across revisions; see
	// diffModules). The clone's own ID map, applied after, wins where both
	// answer.
	parentMods, _, err := store.SearchComposeModules(ctx, c.src, composeTypes.ModuleFilter{NamespaceID: parentNs.ID})
	if err != nil {
		return nil, fmt.Errorf("load parent revision modules: %w", err)
	}
	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draftNs.ID})
	if err != nil {
		return nil, fmt.Errorf("load draft revision modules: %w", err)
	}

	draftByHandle := make(map[string]uint64, len(draftMods))
	for _, m := range draftMods {
		if m.Handle != "" {
			draftByHandle[m.Handle] = m.ID
		}
	}

	for _, m := range parentMods {
		// Ownership is recorded for every module in the parent's namespace,
		// matched or not: an unmatched one is still part of the revision being
		// branched, so a reference to it must not survive into the draft. The
		// remap drops what it cannot repoint.
		c.setOwned(resourceref.KindComposeModule, m.ID, true)

		if m.Handle == "" {
			continue
		}
		if id, ok := draftByHandle[m.Handle]; ok {
			c.ids.set(resourceref.KindComposeModule, m.ID, id)
		}
	}

	// Modules, module fields, pages, page layouts and charts, keyed by the
	// compose resource type, which is the resourceref kind.
	for kind, kk := range cloned {
		for old, new := range kk {
			c.ids.set(kind, old, new)
		}
	}

	return c, nil
}

func (c *projectClone) setOwned(kind string, id uint64, owned bool) {
	if id == 0 {
		return
	}
	if c.owned[kind] == nil {
		c.owned[kind] = make(map[uint64]bool)
	}
	c.owned[kind][id] = owned
}

// ownedByParent reports whether a referenced resource belongs to the parent
// revision -- the test that separates "part of what is being branched" from
// "shared infrastructure both revisions legitimately point at".
//
// Answers are memoised per kind + id: the agents of one project tend to name
// the same handful of automations.
func (c *projectClone) ownedByParent(ctx context.Context, s store.Storer, kind string, id uint64) (bool, error) {
	if id == 0 {
		return false, nil
	}
	if kk, ok := c.owned[kind]; ok {
		if known, ok := kk[id]; ok {
			return known, nil
		}
	}

	var (
		owned bool
		err   error
	)

	switch kind {
	case resourceref.KindNgAutomation:
		var au *automationTypes.NgAutomation
		if au, err = store.LookupAutomationNgAutomationByID(ctx, c.src, id); err == nil {
			owned = au.ProjectID == c.parent.ID
		}

	case resourceref.KindAutomationWorkflow:
		var wf *automationTypes.Workflow
		if wf, err = store.LookupAutomationWorkflowByID(ctx, c.src, id); err == nil {
			owned = wf.ProjectID == c.parent.ID
		}

	default:
		// Kinds whose ownership is settled up front (the namespace and its
		// modules, seeded by newProjectClone) never reach the switch. Anything
		// else is not something this pass can classify, and guessing "owned"
		// would drop a reference the draft needs -- treat it as shared.
		return false, nil
	}

	if err != nil {
		if !errors.IsNotFound(err) {
			return false, err
		}
		// A reference to a row that no longer exists is already broken, and it
		// is not this pass's job to tidy that up: dropping it would report a
		// change the branch did not make. Carry it over untouched.
		owned = false
	}

	c.setOwned(kind, id, owned)
	return owned, nil
}

// carryRef decides what becomes of one reference out of a copied resource:
// remapped to its copy, kept as it is, or dropped. See the three cases in this
// file's header comment.
func (c *projectClone) carryRef(ctx context.Context, s store.Storer, kind string, id uint64) (newID uint64, keep bool, err error) {
	if id == 0 {
		return id, true, nil
	}

	if mapped, ok := c.ids.get(kind, id); ok {
		return mapped, true, nil
	}

	owned, err := c.ownedByParent(ctx, s, kind, id)
	if err != nil {
		return id, false, err
	}

	return id, !owned, nil
}

// cloneProjectResources copies every system-scoped resource of the parent
// revision into the draft, remapping references as it goes.
//
// Runs inside CreateRevision's flow AFTER the namespace clone, so the compose
// side already has its new IDs.
func (svc *project) cloneProjectResources(ctx context.Context, s store.Storer, parent, draft *types.Project, cloned composeTypes.NamespaceCloneIDs) (err error) {
	return svc.cloneProjectResourcesFrom(ctx, s, s, parent, draft, cloned)
}

// cloneProjectResourcesFrom is cloneProjectResources with the parent revision
// read from src.
func (svc *project) cloneProjectResourcesFrom(ctx context.Context, src, s store.Storer, parent, draft *types.Project, cloned composeTypes.NamespaceCloneIDs) (err error) {
	c, err := newProjectClone(ctx, src, s, parent, draft, cloned)
	if err != nil {
		return err
	}
	c.fromPackage = src != s

	return svc.runProjectClone(ctx, s, c)
}

// runProjectClone copies the parent's resources, read from c.src, into the
// draft in s.
func (svc *project) runProjectClone(ctx context.Context, s store.Storer, c *projectClone) (err error) {

	// Dependency order: a resource may only reference kinds copied before it.
	// Connections are named by TAQ and workflow steps; workflows are named by
	// TAQ steps; TAQs, workflows and knowledge bases are named by agents;
	// agents are named by chatbots; roles' RBAC rules name everything,
	// including the compose resources the namespace clone already minted.
	if err = svc.cloneProjectConnections(ctx, s, c); err != nil {
		return fmt.Errorf("copy configured connections into revision: %w", err)
	}

	if err = svc.cloneProjectWorkflows(ctx, s, c); err != nil {
		return fmt.Errorf("copy workflows into revision: %w", err)
	}

	if err = svc.cloneProjectTAQs(ctx, s, c); err != nil {
		return fmt.Errorf("copy automations into revision: %w", err)
	}

	if err = svc.cloneProjectKnowledgeBases(ctx, s, c); err != nil {
		return fmt.Errorf("copy knowledge bases into revision: %w", err)
	}

	if err = svc.cloneProjectAgents(ctx, s, c); err != nil {
		return fmt.Errorf("copy agents into revision: %w", err)
	}

	// The one reference the ordering cannot serve. A TAQ step may invoke an
	// agent (agentRun/agentPrompt) while an agent's tool list names TAQs, so
	// whichever kind is copied first has a reference the map cannot answer yet.
	// TAQs go first -- agents carry far more references and copying them
	// half-remapped would be the worse trade -- and their agent refs are
	// repointed here, once the agent copies exist.
	if err = svc.repointTAQAgentRefs(ctx, s, c); err != nil {
		return fmt.Errorf("repoint automation agent references: %w", err)
	}

	if err = svc.cloneProjectChatbots(ctx, s, c); err != nil {
		return fmt.Errorf("copy chatbots into revision: %w", err)
	}

	if err = svc.cloneProjectRiskFrameworks(ctx, s, c); err != nil {
		return fmt.Errorf("copy risk frameworks into revision: %w", err)
	}

	if err = svc.cloneProjectAiSystems(ctx, s, c); err != nil {
		return fmt.Errorf("copy AI systems into revision: %w", err)
	}

	if err = svc.cloneProjectRuntimeEnforcements(ctx, s, c); err != nil {
		return fmt.Errorf("copy runtime enforcements into revision: %w", err)
	}

	if err = svc.cloneProjectMonitoringRules(ctx, s, c); err != nil {
		return fmt.Errorf("copy monitoring rules into revision: %w", err)
	}

	if err = svc.cloneProjectPolicies(ctx, s, c); err != nil {
		return fmt.Errorf("copy policies into revision: %w", err)
	}

	if err = svc.cloneProjectSensitiveData(ctx, s, c); err != nil {
		return fmt.Errorf("copy sensitive data register into revision: %w", err)
	}

	if err = svc.cloneProjectDpias(ctx, s, c); err != nil {
		return fmt.Errorf("copy DPIA processes into revision: %w", err)
	}

	if err = svc.cloneProjectExternalForms(ctx, s, c); err != nil {
		return fmt.Errorf("copy external forms into revision: %w", err)
	}

	if err = svc.cloneProjectPwas(ctx, s, c); err != nil {
		return fmt.Errorf("copy progressive web apps into revision: %w", err)
	}

	if err = svc.cloneProjectCdns(ctx, s, c); err != nil {
		return fmt.Errorf("copy content delivery networks into revision: %w", err)
	}

	if err = svc.cloneProjectKnowledgeRegister(ctx, s, c); err != nil {
		return fmt.Errorf("copy knowledge register into revision: %w", err)
	}

	if err = svc.cloneProjectApplications(ctx, s, c); err != nil {
		return fmt.Errorf("copy custom applications into revision: %w", err)
	}

	if err = svc.cloneProjectRoles(ctx, s, c); err != nil {
		return fmt.Errorf("copy roles into revision: %w", err)
	}

	if err = svc.cloneProjectLabels(ctx, s, c); err != nil {
		return fmt.Errorf("copy labels into revision: %w", err)
	}

	if err = cloneComposeResourceLabels(ctx, s, c); err != nil {
		return fmt.Errorf("copy compose labels into revision: %w", err)
	}

	if err = cloneResourceTranslations(ctx, s, c); err != nil {
		return fmt.Errorf("copy translations into revision: %w", err)
	}

	if err = svc.repointWorkflowRefs(ctx, s, c); err != nil {
		return fmt.Errorf("repoint workflow references: %w", err)
	}

	// Last: page blocks name TAQs, workflows, agents, chatbots and roles, all
	// copied above.
	if err = svc.repointPageReferences(ctx, s, c); err != nil {
		return fmt.Errorf("repoint page references: %w", err)
	}

	return
}

// cloneProjectConnections copies the parent's configured connections.
//
// Copied first because everything downstream can name one: a TAQ or workflow
// step calls a connector's generated function (conn_{connectorID}_{operation})
// with a configurationID argument, so a draft whose steps still carried the
// parent's configuration IDs would call the LIVE connection -- with the live
// credentials, against the live system.
func (svc *project) cloneProjectConnections(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	cc, _, err := store.SearchConfiguredConnections(ctx, c.src, types.ConfiguredConnectionFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	// human/connection-id and human/connection-revision are stamped by
	// beforeCreate (configured_connection.go) and live in the label table, which
	// the store search does not join in. Without loading them the copies would
	// carry an empty label set and lose the link back to the connection
	// definition they were configured from.
	if err = label.Load(ctx, c.src, toLabeledConfiguredConnections(cc)...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range cc {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		// The one reference a configured connection holds into the revision:
		// which namespace its discovered data model was written into.
		cp.Config.NamespaceID, _ = c.ids.get(resourceref.KindComposeNamespace, cp.Config.NamespaceID)
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateConfiguredConnection(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.ids.set(resourceref.KindConfiguredConnection, src.ID, cp.ID)
	}

	return
}

// cloneProjectTAQs copies the parent's project automations.
//
// Disabled: StateInclusive because a project TAQ is created disabled and only
// enabled once its logic is built (the same reason the project graph asks for
// it) -- the default excludes them, which would silently drop every TAQ a
// revision has not switched on yet.
func (svc *project) cloneProjectTAQs(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	aa, _, err := store.SearchAutomationNgAutomations(ctx, c.src, automationTypes.NgAutomationFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	// labels live in their own table, which the store search does not join in
	if err = label.Load(ctx, c.src, toLabeledNgAutomations(aa)...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range aa {
		// Clone() covers Meta and Scope -- both POINTERS, so a plain struct copy
		// would have the draft and the parent share them. It does NOT cover
		// Steps, which is a slice of POINTERS, and steps are exactly what the
		// remap below rewrites: without the deep copy, repointing the draft's
		// steps would rewrite the parent revision's own automation in place.
		cp := *src.Clone()
		cp.Steps = cloneTAQSteps(src.Steps)

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		c.remapTAQSteps(&cp)

		var dropped []droppedRef
		if dropped, err = c.remapTAQTriggers(ctx, s, &cp); err != nil {
			return err
		}

		if err = store.CreateAutomationNgAutomation(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.reportDroppedRefs("automation", cp.ID, cp.Handle, dropped)

		c.ids.set(resourceref.KindNgAutomation, src.ID, cp.ID)
		c.copiedTAQs = append(c.copiedTAQs, &cp)
	}

	return
}

func toLabeledNgAutomations(set automationTypes.NgAutomationSet) []label.LabeledResource {
	ll := make([]label.LabeledResource, len(set))
	for i := range set {
		ll[i] = set[i]
	}

	return ll
}

// cloneTAQSteps deep-copies a step set, including each step's argument list.
// Everything the remap writes to has to be the copy's own.
func cloneTAQSteps(ss automationTypes.NgAutomationStepSet) automationTypes.NgAutomationStepSet {
	if ss == nil {
		return nil
	}

	out := make(automationTypes.NgAutomationStepSet, 0, len(ss))
	for _, s := range ss {
		if s == nil {
			out = append(out, nil)
			continue
		}

		cp := *s
		if s.Arguments != nil {
			cp.Arguments = make([]*automationTypes.Expr, 0, len(s.Arguments))
			for _, arg := range s.Arguments {
				if arg == nil {
					cp.Arguments = append(cp.Arguments, nil)
					continue
				}
				argCp := *arg
				cp.Arguments = append(cp.Arguments, &argCp)
			}
		}
		out = append(out, &cp)
	}

	return out
}

// remapTAQSteps repoints one copied automation's steps at the draft.
//
// Constant arguments bound to a resource-typed parameter are rewritten -- the
// module a composeRecords step writes to, the namespace it works in, the agent
// it invokes, the configured connection a connector step calls. Left alone, a
// draft TAQ writes to the LIVE module.
//
// Trigger constraints are remapped separately, by remapTAQTriggers.
func (c *projectClone) remapTAQSteps(cp *automationTypes.NgAutomation) {
	for _, step := range cp.Steps {
		if step == nil {
			continue
		}

		kinds := automationTypes.NgAutomationStepParamKinds(step)
		if len(kinds) == 0 {
			continue
		}

		for _, arg := range step.Arguments {
			if arg == nil || arg.Value == nil {
				continue
			}

			kind, is := kinds[arg.ArgKey()]
			if !is {
				continue
			}

			id, err := strconv.ParseUint(cast.ToString(arg.Value), 10, 64)
			if err != nil {
				// A handle, an expression, or anything else that is not an ID:
				// handles survive the clone, so there is nothing to rewrite.
				continue
			}

			if mapped, ok := c.ids.get(kind, id); ok {
				// Written back as a string on purpose. Every ID in this system
				// is a snowflake, which does not survive JSON's float64, so the
				// stored form is always a string -- and these values round-trip
				// through JSON on every read.
				arg.Value = strconv.FormatUint(mapped, 10)
			}
		}
	}
}

// repointTAQAgentRefs closes the TAQ/agent reference cycle: TAQ copies are
// stored before any agent is copied, so their agentRun/agentPrompt steps still
// name the parent's agents. With the agent id map complete, those arguments are
// rewritten and the changed rows updated.
//
// Runs over the in-memory copies rather than re-reading them, so it sees the
// same structs the create wrote.
func (svc *project) repointTAQAgentRefs(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	if len(c.ids[resourceref.KindAgent]) == 0 {
		return nil
	}

	for _, cp := range c.copiedTAQs {
		changed := false

		for _, step := range cp.Steps {
			if step == nil {
				continue
			}

			kinds := automationTypes.NgAutomationStepParamKinds(step)
			for _, arg := range step.Arguments {
				if arg == nil || arg.Value == nil || kinds[arg.ArgKey()] != resourceref.KindAgent {
					continue
				}

				id, parseErr := strconv.ParseUint(cast.ToString(arg.Value), 10, 64)
				if parseErr != nil {
					continue
				}
				if mapped, ok := c.ids.get(resourceref.KindAgent, id); ok {
					arg.Value = strconv.FormatUint(mapped, 10)
					changed = true
				}
			}
		}

		if !changed {
			continue
		}

		if err = store.UpdateAutomationNgAutomation(ctx, s, cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectKnowledgeBases copies the parent's knowledge bases into the
// draft, handles unchanged (unique per project), with their compose context
// repointed at the cloned namespace and modules.
func (svc *project) cloneProjectKnowledgeBases(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	kk, _, err := store.SearchKnowledgeBases(ctx, c.src, types.KnowledgeBaseFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	// Labels live in their own table, which the store search does not join in.
	if err = label.Load(ctx, c.src, toLabeledKnowledgeBases(kk)...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range kk {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		var dropped []droppedRef
		if dropped, err = c.remapKnowledgeBaseContext(ctx, s, &cp); err != nil {
			return err
		}

		if err = store.CreateKnowledgeBase(ctx, s, &cp); err != nil {
			return err
		}

		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.reportDroppedRefs("knowledge-base", cp.ID, cp.Handle, dropped)

		c.ids.set(resourceref.KindKnowledgeBase, src.ID, cp.ID)

		if err = cloneKnowledgeSources(ctx, c.src, s, src.ID, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneKnowledgeSources copies a knowledge base's files and pages, with their
// passages, onto its copy. A copied file source reads the same stored file;
// the file is deleted only once no source reads it.
func cloneKnowledgeSources(ctx context.Context, src, s store.Storer, fromID uint64, to *types.KnowledgeBase) error {
	sources, _, err := store.SearchKnowledgeSources(ctx, src, types.KnowledgeSourceFilter{KnowledgeBaseID: []uint64{fromID}})
	if err != nil || len(sources) == 0 {
		return err
	}

	ids := make([]uint64, len(sources))
	newID := map[uint64]uint64{}
	for i, from := range sources {
		ids[i] = from.ID
		cp := *from
		cp.ID = nextID()
		cp.KnowledgeBaseID = to.ID
		cp.ProjectID = to.ProjectID
		cp.TenantID = to.TenantID
		newID[from.ID] = cp.ID
		if err = store.CreateKnowledgeSource(ctx, s, &cp); err != nil {
			return err
		}
	}

	passages, _, err := store.SearchKnowledgePassages(ctx, src, types.KnowledgePassageFilter{SourceID: ids})
	if err != nil || len(passages) == 0 {
		return err
	}
	copies := make([]*types.KnowledgePassage, len(passages))
	for i, from := range passages {
		cp := *from
		cp.ID = nextID()
		cp.KnowledgeBaseID = to.ID
		cp.SourceID = newID[from.SourceID]
		cp.TenantID = to.TenantID
		copies[i] = &cp
	}
	return store.CreateKnowledgePassage(ctx, s, copies...)
}

// remapKnowledgeBaseContext repoints a copied knowledge base's namespaces and
// modules at the draft; a parent module with no copy is dropped and reported.
func (c *projectClone) remapKnowledgeBaseContext(ctx context.Context, s store.Storer, cp *types.KnowledgeBase) (dropped []droppedRef, err error) {
	if cp.Context == nil {
		return nil, nil
	}

	for i := range cp.Context.Namespaces {
		nsCtx := &cp.Context.Namespaces[i]
		nsCtx.NamespaceID, _ = c.ids.get(resourceref.KindComposeNamespace, nsCtx.NamespaceID)

		mods := make(types.KnowledgeBaseIDList, 0, len(nsCtx.ModuleIDs))
		for _, id := range nsCtx.ModuleIDs {
			var (
				mapped uint64
				keep   bool
			)
			if mapped, keep, err = c.carryRef(ctx, s, resourceref.KindComposeModule, id); err != nil {
				return nil, err
			}
			if !keep {
				dropped = append(dropped, droppedRef{resourceref.KindComposeModule, id})
				continue
			}
			mods = append(mods, mapped)
		}
		nsCtx.ModuleIDs = mods

		// the fields chosen for each module follow it; a dropped module's go
		fields := make([]types.KnowledgeBaseModuleFields, 0, len(nsCtx.Fields))
		for _, mf := range nsCtx.Fields {
			var (
				mapped uint64
				keep   bool
			)
			if mapped, keep, err = c.carryRef(ctx, s, resourceref.KindComposeModule, mf.ModuleID); err != nil {
				return nil, err
			}
			if keep {
				mf.ModuleID = mapped
				fields = append(fields, mf)
			}
		}
		nsCtx.Fields = fields
	}

	return dropped, nil
}

// cloneProjectAgents copies the parent's agents into the draft.
//
// Handles are carried over unchanged -- deliberately. The publish diff
// identifies resources across revisions by kind + handle (diffSources in
// project_revision.go), so a renamed copy would read as a removal plus an
// addition and the diff would be useless. That is only possible because the
// agent handle index is scoped per project (see agent.cue's
// unique_handle_per_project); a global index would make a same-handle copy
// impossible to store at all.
func (svc *project) cloneProjectAgents(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	aa, _, err := store.SearchAgents(ctx, c.src, types.AgentFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	// Labels are a separate table and the store search does not join them in
	// (the agent service loads them explicitly too, in onLookup). Without this
	// the copies below would faithfully carry an empty label set.
	if err = label.Load(ctx, c.src, toLabeledAgents(aa)...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range aa {
		// Deep copy, not `cp := *src`. The remap below writes into
		// Access.Tools (allow lists and TAQ/workflow names), and a struct copy
		// shares every one of them with the source -- rewriting them in place
		// would repoint the PARENT revision's agent at the draft.
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		// A copy is a new agent on its first version. Inheriting the source's
		// counter would have the draft's agent claim an edit history it does
		// not have, and onUpdate bumps from whatever is stored.
		cp.Revision = 1
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		var dropped []droppedRef
		if dropped, err = c.remapAgentAccess(ctx, s, &cp); err != nil {
			return err
		}

		if err = store.CreateAgent(ctx, s, &cp); err != nil {
			return err
		}

		// Labels live in their own table and store.CreateAgent does not touch
		// them -- the agent service pairs the two calls the same way (onCreate
		// in agent.go). Without this the copy silently loses every label the
		// source carried, including the ones other features filter on.
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.reportDroppedRefs("agent", cp.ID, cp.Handle, dropped)

		c.ids.set(resourceref.KindAgent, src.ID, cp.ID)
	}

	return
}

// cloneProjectChatbots copies the parent's chatbots into the draft.
//
// Handles are carried over unchanged for the same reason agents' are -- the
// publish diff matches on kind + handle -- which is why the chatbot handle index
// moved from global to per-project (system/chatbot.cue).
//
// The WIDGET KEY does not follow that rule. It is the public embed id a customer
// has pasted into their site, and its uniqueness is global on purpose, so the
// copy takes a fresh throwaway key. The canonical key is handed over at PUBLISH,
// when the outgoing chatbot's key is suffixed out of the way and the newly live
// copy inherits it -- see swapChatbotWidgetKeys. That is what keeps an embed
// working across a publish without ever having two chatbots claim one key.
func (svc *project) cloneProjectChatbots(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	cc, _, err := store.SearchChatbots(ctx, c.src, types.ChatbotFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	if err = label.Load(ctx, c.src, toLabeledChatbots(cc)...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range cc {
		// Chatbot.Clone() copies Handoff and Styling but NOT Scenarios, which is
		// a slice -- and scenarios are what the remap below rewrites. Without
		// this the draft and the parent would share the backing array and
		// repointing the draft's agent bindings would repoint the parent's.
		cp := *src.Clone()
		cp.Scenarios = append(types.ChatbotScenarios(nil), src.Scenarios...)

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		if cp.WidgetKey, err = generateChatbotWidgetKey(); err != nil {
			return err
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		var dropped []droppedRef
		if dropped, err = c.remapChatbotRefs(ctx, s, &cp); err != nil {
			return err
		}

		if err = store.CreateChatbot(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.reportDroppedRefs("chatbot", cp.ID, cp.Handle, dropped)

		c.ids.set(resourceref.KindChatbot, src.ID, cp.ID)
	}

	return
}

// remapChatbotRefs repoints a copied chatbot's agent bindings and automation
// hooks at the draft.
func (c *projectClone) remapChatbotRefs(ctx context.Context, s store.Storer, cp *types.Chatbot) (dropped []droppedRef, err error) {
	if dropped, err = c.remapChatbotHook(ctx, s, &cp.Handoff.Automation.OnRequested, dropped); err != nil {
		return nil, err
	}
	if dropped, err = c.remapChatbotHook(ctx, s, &cp.Handoff.Automation.OnAccepted, dropped); err != nil {
		return nil, err
	}

	for i := range cp.Scenarios {
		sc := &cp.Scenarios[i]

		var (
			mapped uint64
			keep   bool
		)
		if mapped, keep, err = c.carryRef(ctx, s, resourceref.KindAgent, sc.AgentID); err != nil {
			return nil, err
		}
		if !keep {
			// A scenario pointing at an agent of the parent revision that no
			// copy exists for is cleared rather than left in place: an unbound
			// scenario is visibly incomplete in the editor, whereas one still
			// naming the live agent looks correct and is not.
			dropped = append(dropped, droppedRef{resourceref.KindAgent, sc.AgentID})
			sc.AgentID = 0
		} else {
			sc.AgentID = mapped
		}

		if dropped, err = c.remapChatbotHook(ctx, s, &sc.Automation.Before, dropped); err != nil {
			return nil, err
		}
		if dropped, err = c.remapChatbotHook(ctx, s, &sc.Automation.After, dropped); err != nil {
			return nil, err
		}
	}

	return dropped, nil
}

// remapChatbotHook rewrites one automation hook. The hook names its automation
// as the string "corteza::automation:ng-automation/{id}" (see
// chatbotSession.invokeAutomation), so the ID is rewritten inside the ref.
func (c *projectClone) remapChatbotHook(
	ctx context.Context,
	s store.Storer,
	h *types.ChatbotAutomationHook,
	dropped []droppedRef,
) ([]droppedRef, error) {
	if h.Automation == "" {
		return dropped, nil
	}

	prefix := resourceref.KindNgAutomation + "/"
	idStr, found := strings.CutPrefix(h.Automation, prefix)
	if !found {
		return dropped, nil
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return dropped, nil
	}

	mapped, keep, err := c.carryRef(ctx, s, resourceref.KindNgAutomation, id)
	if err != nil {
		return nil, err
	}
	if !keep {
		h.Automation = ""
		return append(dropped, droppedRef{resourceref.KindNgAutomation, id}), nil
	}

	h.Automation = prefix + strconv.FormatUint(mapped, 10)
	return dropped, nil
}

// cloneProjectAiSystems copies the parent's AI systems, the resource entries
// that say what each one is made of, and the FRIA scenarios assessed against
// them.
//
// AI systems and FRIA scenarios are PER REVISION -- their ProjectID is the
// revision's own id, not the chain root the work items use -- so a branch that
// did not copy them produced a draft whose whole Govern step was empty, and
// whose deployment plan the reviewer had nothing to read against.
func (svc *project) cloneProjectAiSystems(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	ss, _, err := store.SearchProjectAiSystems(ctx, c.src, types.ProjectAiSystemFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	for _, src := range ss {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.UpdatedAt, cp.DeletedAt = nil, nil

		if err = store.CreateProjectAiSystem(ctx, s, &cp); err != nil {
			return err
		}

		c.ids.set(kindProjectAiSystem, src.ID, cp.ID)

		if err = svc.cloneProjectAiSystemEntries(ctx, s, c, src.ID, cp.ID); err != nil {
			return err
		}
	}

	return svc.cloneProjectFriaScenarios(ctx, s, c)
}

// cloneProjectAiSystemEntries copies the membership rows that record which
// project resources make up one AI system.
//
// Each entry names its resource as a "kind/id" string, so it is remapped through
// the same id map every other reference uses. An entry naming something the copy
// does not own -- an entry for a resource kind this pass does not carry, say --
// is dropped: the alternative is an AI system in the draft that claims a
// resource belonging to the live revision, which is precisely the misstatement
// the FRIA record must not make.
func (svc *project) cloneProjectAiSystemEntries(
	ctx context.Context,
	s store.Storer,
	c *projectClone,
	srcSystemID, newSystemID uint64,
) (err error) {
	ee, _, err := store.SearchProjectAiSystemEntrys(ctx, c.src, types.ProjectAiSystemEntryFilter{
		ProjectAiSystemID: srcSystemID,
	})
	if err != nil {
		return err
	}

	for _, src := range ee {
		ref, ok := c.remapResourceRef(src.ResourceRef)
		if !ok {
			if DefaultLogger != nil {
				DefaultLogger.Warn(
					"revision copy dropped an AI system entry that could not be repointed at the draft",
					zap.Uint64("projectID", c.draft.ID),
					zap.Uint64("projectAiSystemID", newSystemID),
					zap.String("resourceRef", src.ResourceRef),
				)
			}
			continue
		}

		cp := *src.Clone()
		cp.ID = nextID()
		cp.ProjectAiSystemID = newSystemID
		cp.ResourceRef = ref
		cp.CreatedAt = *now()

		if err = store.CreateProjectAiSystemEntry(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectFriaScenarios copies the FRIA scenarios, rebinding each to the
// copied AI system it assesses.
func (svc *project) cloneProjectFriaScenarios(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	ff, _, err := store.SearchProjectFriaScenarios(ctx, c.src, types.ProjectFriaScenarioFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range ff {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		// The draft's copies of the systems it is linked to; a system the
		// draft has no copy of drops out.
		cp.Meta.AiSystemIDs = nil
		for _, sysID := range src.Meta.AiSystemIDs {
			if mapped, ok := c.ids.get(kindProjectAiSystem, sysID); ok {
				cp.Meta.AiSystemIDs = append(cp.Meta.AiSystemIDs, mapped)
			}
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectFriaScenario(ctx, s, &cp); err != nil {
			return err
		}

		c.ids.set(kindProjectFriaScenario, src.ID, cp.ID)
	}

	return
}

// cloneProjectRiskFrameworks copies the custom risk frameworks. Scenarios
// name a framework by handle, which the copy keeps, so nothing is remapped.
func (svc *project) cloneProjectRiskFrameworks(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	ff, _, err := store.SearchProjectRiskFrameworks(ctx, c.src, types.ProjectRiskFrameworkFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range ff {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectRiskFramework(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectPolicies copies the policies; they are per revision like the
// FRIA scenarios.
func (svc *project) cloneProjectPolicies(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	pp, _, err := store.SearchProjectPolicys(ctx, c.src, types.ProjectPolicyFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range pp {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectPolicy(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// composeLabelKinds pairs each compose kind the namespace clone copies with the
// kind its labels are stored under.
var composeLabelKinds = map[string]string{
	resourceref.KindComposeNamespace: "compose:namespace",
	resourceref.KindComposeModule:    "compose:module",
	resourceref.KindComposePage:      "compose:page",
	resourceref.KindComposeChart:     "compose:chart",
}

// cloneComposeResourceLabels gives the namespace clone's copies the labels of
// the resources they were copied from; the clone itself carries none.
func cloneComposeResourceLabels(ctx context.Context, s store.Storer, c *projectClone) error {
	for refKind, labelKind := range composeLabelKinds {
		ids := c.ids[refKind]
		if len(ids) == 0 {
			continue
		}

		src := make([]uint64, 0, len(ids))
		for old := range ids {
			src = append(src, old)
		}

		ll, _, err := store.SearchLabels(ctx, c.src, labelTypes.LabelFilter{Kind: labelKind, ResourceID: src})
		if err != nil {
			return err
		}

		for _, l := range ll {
			cp := *l
			cp.ResourceID = ids[l.ResourceID]
			if err = store.UpsertLabel(ctx, s, &cp); err != nil {
				return err
			}
		}
	}

	return nil
}

// cloneProjectLabels copies the project's own label catalogue. The copied
// resources keep their label keys, so the same keys resolve to the copies.
func (svc *project) cloneProjectLabels(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	dd, _, err := store.SearchLabelDefinitions(ctx, c.src, types.LabelDefinitionFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range dd {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateLabelDefinition(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectKnowledgeRegister copies the Data Governance knowledge register
// entries; they are per revision like the sensitive data register. The Build
// knowledge base an entry is bound to follows the id map, so the copy governs
// the draft's own copy of it.
func (svc *project) cloneProjectKnowledgeRegister(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	kk, _, err := store.SearchProjectKnowledgeRegisters(ctx, c.src, types.ProjectKnowledgeRegisterFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range kk {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		if cp.KnowledgeBaseID != 0 {
			if mapped, ok := c.ids.get(resourceref.KindKnowledgeBase, cp.KnowledgeBaseID); ok {
				cp.KnowledgeBaseID = mapped
			}
		}
		for i, raw := range cp.Meta.ModuleIDs {
			id, _ := strconv.ParseUint(raw, 10, 64)
			if mapped, ok := c.ids.get(resourceref.KindComposeModule, id); ok {
				cp.Meta.ModuleIDs[i] = strconv.FormatUint(mapped, 10)
			}
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectKnowledgeRegister(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectRuntimeEnforcements copies the runtime enforcements, each bound
// to the draft's copies of its AI system, risk scenario and checked agent or
// chatbot. A reference with no copy is cleared: left as it was, the draft's
// enforcement would claim to check the live version's agent.
func (svc *project) cloneProjectRuntimeEnforcements(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	rr, _, err := store.SearchProjectRuntimeEnforcements(ctx, c.src, types.ProjectRuntimeEnforcementFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range rr {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		if mapped, ok := c.ids.get(kindProjectAiSystem, src.AiSystemID); ok {
			cp.AiSystemID = mapped
		} else {
			cp.AiSystemID = 0
		}
		if mapped, ok := c.ids.get(kindProjectFriaScenario, src.RiskScenarioID); ok {
			cp.RiskScenarioID = mapped
		} else {
			cp.RiskScenarioID = 0
		}
		if ref, ok := c.remapResourceRef(src.ResourceRef); ok && ref != src.ResourceRef {
			cp.ResourceRef = ref
		} else {
			cp.ResourceRef = ""
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectRuntimeEnforcement(ctx, s, &cp); err != nil {
			return err
		}
		c.ids.set(types.ProjectRuntimeEnforcementResourceType, src.ID, cp.ID)
	}

	return
}

// cloneProjectMonitoringRules copies the monitoring rules, each bound to the
// draft's copy of its risk scenario and of every resource a step names. A
// target with no copy is cleared, so the step watches the event on any of the
// draft's resources rather than on one of the live version's.
func (svc *project) cloneProjectMonitoringRules(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	rr, _, err := store.SearchProjectMonitoringRules(ctx, c.src, types.ProjectMonitoringRuleFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range rr {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		if mapped, ok := c.ids.get(kindProjectFriaScenario, src.RiskScenarioID); ok {
			cp.RiskScenarioID = mapped
		} else {
			cp.RiskScenarioID = 0
		}
		for i, st := range cp.Meta.Steps {
			if st.Target == "" {
				continue
			}
			if ref, ok := c.remapResourceRef(st.Target); ok && ref != st.Target {
				cp.Meta.Steps[i].Target = ref
			} else {
				cp.Meta.Steps[i].Target = ""
			}
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectMonitoringRule(ctx, s, &cp); err != nil {
			return err
		}
	}

	invalidateMonitoringRules()
	return
}

// cloneProjectSensitiveData copies the Sensitive Data Registry entries; they
// are per revision like the FRIA scenarios. The module a database-field
// location names follows the id map.
func (svc *project) cloneProjectSensitiveData(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	dd, _, err := store.SearchProjectSensitiveDatas(ctx, c.src, types.ProjectSensitiveDataFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range dd {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		for i, l := range cp.Meta.Locations {
			id, _ := strconv.ParseUint(l.ModuleID, 10, 64)
			if mapped, ok := c.ids.get(resourceref.KindComposeModule, id); ok {
				cp.Meta.Locations[i].ModuleID = strconv.FormatUint(mapped, 10)
			}
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectSensitiveData(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectDpias copies the DPIA processes; they are per revision like the
// sensitive data register. Each resource ref follows the id map, and one naming
// something of the parent the copy does not own is dropped, as an AI system
// entry is.
func (svc *project) cloneProjectDpias(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	dd, _, err := store.SearchProjectDpias(ctx, c.src, types.ProjectDpiaFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range dd {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.Meta.Resources = make([]string, 0, len(src.Meta.Resources))
		for _, ref := range src.Meta.Resources {
			mapped, ok := c.remapResourceRef(ref)
			if !ok {
				if DefaultLogger != nil {
					DefaultLogger.Warn(
						"revision copy dropped a DPIA process resource that could not be repointed at the draft",
						zap.Uint64("projectID", c.draft.ID),
						zap.Uint64("projectDpiaID", cp.ID),
						zap.String("resourceRef", ref),
					)
				}
				continue
			}
			cp.Meta.Resources = append(cp.Meta.Resources, mapped)
		}
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectDpia(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectExternalForms copies the external forms. The auth client each
// links and the member maintaining it belong to the whole chain, so they are
// kept as they are.
func (svc *project) cloneProjectExternalForms(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	ff, _, err := store.SearchProjectExternalForms(ctx, c.src, types.ProjectExternalFormFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range ff {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectExternalForm(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectPwas copies the progressive web apps. The auth client each
// links and the member maintaining it belong to the whole chain, so they are
// kept as they are.
func (svc *project) cloneProjectPwas(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	ww, _, err := store.SearchProjectPwas(ctx, c.src, types.ProjectPwaFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range ww {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectPwa(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectCdns copies the content delivery networks. The AI system each
// names is repointed at its copy; the member who decided it belongs to the
// whole chain, so it is kept as it is.
func (svc *project) cloneProjectCdns(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	cc, _, err := store.SearchProjectCdns(ctx, c.src, types.ProjectCdnFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range cc {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.AiSystemID, _ = c.ids.get(kindProjectAiSystem, src.AiSystemID)
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		if err = store.CreateProjectCdn(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// cloneProjectRoles copies the parent's project roles, their members and their
// RBAC rules.
//
// Roles are PER REVISION, deliberately -- unlike project membership, which is
// chain-wide. A revision's access model is part of what a revision IS: it is
// reviewed with the revision and deployed with it, and a draft that edited the
// live revision's permissions would be changing production before anyone
// approved it.
//
// Handles are the one thing that cannot be carried over: a project role's
// handle is proj_<projectID>_<suffix> (minted by the role service on create),
// so the copy re-mints its own with the draft's id. That is why the publish diff
// compares project roles on the SUFFIX -- see diffSources.
func (svc *project) cloneProjectRoles(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	rr, _, err := store.SearchRoles(ctx, c.src, types.RoleFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
		Archived:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}
	if len(rr) == 0 {
		return nil
	}

	if err = label.Load(ctx, c.src, toLabeledRoles(rr)...); err != nil {
		return err
	}

	// Rules carry no project scope and the store filter cannot narrow by role,
	// so they are loaded once and grouped in memory -- the same shape the
	// project graph uses.
	rules, _, err := store.SearchRbacRules(ctx, c.src, rbac.RuleFilter{})
	if err != nil {
		return err
	}
	byRole := make(map[uint64]rbac.RuleSet, len(rr))
	for _, rule := range rules {
		byRole[rule.RoleID] = append(byRole[rule.RoleID], rule)
	}

	copies := make(types.RoleSet, 0, len(rr))
	for _, src := range rr {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.Handle = projectRoleHandle(c.draft.ID, src.Handle)
		cp.CreatedAt = *now()
		cp.UpdatedAt, cp.DeletedAt = nil, nil

		if err = store.CreateRole(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.ids.set(resourceref.KindRole, src.ID, cp.ID)

		if err = svc.cloneRoleMembers(ctx, c.src, s, src.ID, cp.ID); err != nil {
			return err
		}
		if err = svc.cloneRoleRules(ctx, s, c, byRole[src.ID], cp.ID); err != nil {
			return err
		}

		copies = append(copies, &cp)
	}

	if len(c.beyondCeiling) > 0 {
		return fmt.Errorf(
			"refused: the package's roles grant what you do not hold yourself, and a permission can only be passed on by someone who has it: %s. Nothing was installed",
			strings.Join(c.beyondCeiling, "; "),
		)
	}

	// An owner role's condition names its base role, which has a copy of its own.
	for _, cp := range copies {
		baseID, ok := OwnerRoleBase(cp)
		if !ok {
			continue
		}
		mapped, remapped := c.ids.get(resourceref.KindRole, baseID)
		if remapped {
			cp.Meta.Context = ownerRoleContext(mapped)
		} else {
			// The base role was not copied; the owner role is left deleted.
			cp.DeletedAt = now()
		}
		if err = store.UpdateRole(ctx, s, cp); err != nil {
			return err
		}
	}

	store.AfterCommit(ctx, func() { announceCopiedRoles(ctx, copies) })

	return
}

// announceCopiedRoles makes roles written straight to the store live in RBAC:
// their rules by reloading them, the roles through the role event the RBAC
// role registry rebuilds on.
func announceCopiedRoles(ctx context.Context, rr types.RoleSet) {
	if g := rbac.Global(); g != nil {
		g.Reload(ctx)
	}

	for _, r := range rr {
		eventbus.Service().Dispatch(ctx, event.RoleAfterCreate(r, r))
	}
}

// cloneRoleMembers carries a copied role's membership over.
//
// A role without its members is not a copy of the access model, it is an empty
// shell that grants nothing -- and the draft would report every project user as
// gone. Membership is a user reference, which is shared infrastructure, so the
// user ids are carried across untouched.
func (svc *project) cloneRoleMembers(ctx context.Context, src, s store.Storer, srcRoleID, newRoleID uint64) (err error) {
	mm, _, err := store.SearchRoleMembers(ctx, src, types.RoleMemberFilter{RoleID: srcRoleID})
	if err != nil {
		return err
	}

	for _, m := range mm {
		if err = store.CreateRoleMember(ctx, s, &types.RoleMember{
			RoleID:   newRoleID,
			Resource: m.Resource,
		}); err != nil {
			return err
		}
	}

	return
}

// cloneRoleRules rewrites a role's RBAC rules onto the draft's own resources.
//
// A rule names its subject as an rbac resource string -- "kind/parentID/id",
// with a level per path segment -- so every numeric segment is looked up in the
// id map. IDs are snowflakes and unique across kinds, so a segment can be
// resolved without knowing which level it is.
//
// A segment the copy does not own is left as it is: plenty of rules grant on
// resources outside the revision (a component-level grant, a shared connection),
// and rewriting or dropping those would silently change what the role can do.
func (svc *project) cloneRoleRules(
	ctx context.Context,
	s store.Storer,
	c *projectClone,
	rules rbac.RuleSet,
	newRoleID uint64,
) (err error) {
	for _, src := range rules {
		cp := rbac.Rule{
			RoleID:    newRoleID,
			Resource:  c.remapRbacResource(src.Resource),
			Operation: src.Operation,
			Access:    src.Access,
		}

		if c.fromPackage && !c.ownsRbacResource(src.Resource) && rbac.EnforceGrantCeiling(ctx, &cp) != nil {
			c.beyondCeiling = append(c.beyondCeiling, fmt.Sprintf("%s %q on %s", accessWord(cp.Access), cp.Operation, cp.Resource))
			continue
		}

		if err = store.CreateRbacRule(ctx, s, &cp); err != nil {
			return err
		}
	}

	return
}

// projectRoleHandle mints a project role handle for the given revision.
//
// A proj_<projectID>_<suffix> handle has its revision id replaced; a handle in
// any other shape is taken whole as the suffix. Handles are unique per project,
// but a bare handle resolves a role across every project (LookupRoleByHandle,
// FindByAny, workflow role constraints), so the revision id keeps them apart.
func projectRoleHandle(projectID uint64, handle string) string {
	suffix := handle

	if rest, found := strings.CutPrefix(handle, "proj_"); found {
		if _, name, found := strings.Cut(rest, "_"); found {
			suffix = name
		}
	}

	return fmt.Sprintf("proj_%d_%s", projectID, suffix)
}

// remapResourceRef rewrites a "kind/id" resource reference through the id map.
// Reports false when the reference names something of the parent revision that
// this pass did not copy, so the caller can drop it.
func (c *projectClone) remapResourceRef(ref string) (string, bool) {
	kind, idStr, found := strings.Cut(ref, "/")
	if !found {
		return ref, true
	}

	// An older entry spells a compose resource with its namespace
	// ("<kind>/<namespaceID>/<id>"); the resource's own id is the last segment.
	if i := strings.LastIndex(idStr, "/"); i >= 0 {
		idStr = idStr[i+1:]
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return ref, true
	}

	if mapped, ok := c.ids.get(kind, id); ok {
		return kind + "/" + strconv.FormatUint(mapped, 10), true
	}

	// Not in the map. Either it is shared with the rest of the system (keep) or
	// it belongs to the parent revision and nothing copied it (drop).
	if c.owned[kind][id] {
		return ref, false
	}

	return ref, true
}

// remapRbacResource rewrites every ID segment of an rbac resource string.
// ownsRbacResource is whether every ID a rule's resource names is one the
// copy makes; a rule on the component, a type wildcard or anything else
// outside the copy is not
func (c *projectClone) ownsRbacResource(res string) bool {
	pp := strings.Split(res, "/")
	named := false
	for i := 1; i < len(pp); i++ {
		id, err := strconv.ParseUint(pp[i], 10, 64)
		if err != nil {
			continue
		}
		named = true
		if _, ok := c.ids.lookupAny(id); !ok {
			return false
		}
	}

	return named
}

func accessWord(a rbac.Access) string {
	switch a {
	case rbac.Allow:
		return "allow"
	case rbac.Deny:
		return "deny"
	default:
		return "inherit"
	}
}

func (c *projectClone) remapRbacResource(res string) string {
	pp := strings.Split(res, "/")
	if len(pp) < 2 {
		return res
	}

	for i := 1; i < len(pp); i++ {
		id, err := strconv.ParseUint(pp[i], 10, 64)
		if err != nil {
			// A wildcard, or an empty segment. Both stay.
			continue
		}
		if mapped, ok := c.ids.lookupAny(id); ok {
			pp[i] = strconv.FormatUint(mapped, 10)
		}
	}

	return strings.Join(pp, "/")
}

// remapAllowList repoints one access scope list at the draft. An entry on the
// namespace of another version of the chain is the same application's, an
// earlier branch's leftover, and moves to the draft's namespace with its
// modules matched by handle.
func (c *projectClone) remapAllowList(ctx context.Context, s store.Storer, list []types.AgentAccessAllow) (kept []types.AgentAccessAllow, dropped []droppedRef, err error) {
	draftNs, _ := c.ids.get(resourceref.KindComposeNamespace, c.parent.Config.NamespaceID)

	kept = list[:0]
	for _, allow := range list {
		older, err := c.olderVersionNamespace(ctx, s, allow.NamespaceID)
		if err != nil {
			return nil, nil, err
		}
		if older {
			allow.NamespaceID = draftNs
		} else {
			allow.NamespaceID, _ = c.ids.get(resourceref.KindComposeNamespace, allow.NamespaceID)
		}

		mods := make(types.AgentAccessIDList, 0, len(allow.ModuleIDs))
		for _, id := range allow.ModuleIDs {
			var (
				mapped uint64
				keep   bool
			)
			if older {
				mapped, keep, err = c.moduleByHandle(ctx, s, id, draftNs)
			} else {
				mapped, keep, err = c.carryRef(ctx, s, resourceref.KindComposeModule, id)
			}
			if err != nil {
				return nil, nil, err
			}
			if !keep {
				dropped = append(dropped, droppedRef{resourceref.KindComposeModule, id})
				continue
			}
			mods = append(mods, mapped)
		}

		// An allow entry with an EMPTY module list covers every module in
		// its namespace (checkAllow, system/agentic/policy), so emptying a
		// scoped entry would silently WIDEN it from three modules to the
		// whole namespace. Drop the entry instead. With no entries left the
		// tool denies outright, which is the fail-closed end of this.
		if len(mods) == 0 && len(allow.ModuleIDs) > 0 {
			continue
		}

		allow.ModuleIDs = mods
		kept = append(kept, allow)
	}
	return kept, dropped, nil
}

// olderVersionNamespace reports whether nsID is the namespace of a version of
// the parent's chain other than the parent itself.
func (c *projectClone) olderVersionNamespace(ctx context.Context, s store.Storer, nsID uint64) (bool, error) {
	if nsID == 0 || nsID == c.parent.Config.NamespaceID {
		return false, nil
	}
	if c.chainNs == nil {
		vv, err := chainVersions(ctx, c.src, c.parent.RootProjectID())
		if err != nil {
			return false, err
		}
		c.chainNs = make(map[uint64]bool, len(vv))
		for _, v := range vv {
			if v.ID != c.parent.ID && v.ID != c.draft.ID && v.Config.NamespaceID != 0 {
				c.chainNs[v.Config.NamespaceID] = true
			}
		}
	}
	return c.chainNs[nsID], nil
}

// moduleByHandle finds the draft namespace's module of the same handle as
// module id; keep is false when there is none.
func (c *projectClone) moduleByHandle(ctx context.Context, s store.Storer, id, draftNs uint64) (uint64, bool, error) {
	mod, err := store.LookupComposeModuleByID(ctx, c.src, id)
	if errors.IsNotFound(err) {
		return id, false, nil
	}
	if err != nil {
		return id, false, err
	}
	same, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, draftNs, mod.Handle)
	if errors.IsNotFound(err) {
		return id, false, nil
	}
	if err != nil {
		return id, false, err
	}
	return same.ID, true, nil
}

// remapAgentAccess repoints one copied agent's access model at the draft, and
// reports the references it could not carry.
func (c *projectClone) remapAgentAccess(ctx context.Context, s store.Storer, cp *types.Agent) (dropped []droppedRef, err error) {
	// Knowledge bases are copied before agents; one with no copy lives outside
	// the parent revision and is shared.
	if len(cp.Behavior.KnowledgeBases) > 0 {
		kbs := make(types.KnowledgeBaseIDList, len(cp.Behavior.KnowledgeBases))
		for i, id := range cp.Behavior.KnowledgeBases {
			kbs[i], _ = c.ids.get(resourceref.KindKnowledgeBase, id)
		}
		cp.Behavior.KnowledgeBases = kbs
	}

	var lost []droppedRef
	if cp.Access.Allow, lost, err = c.remapAllowList(ctx, s, cp.Access.Allow); err != nil {
		return nil, err
	}
	dropped = append(dropped, lost...)
	for i := range cp.Access.Tools {
		tool := &cp.Access.Tools[i]
		if tool.Allow, lost, err = c.remapAllowList(ctx, s, tool.Allow); err != nil {
			return nil, err
		}
		dropped = append(dropped, lost...)
	}

	// TAQs and workflows are copied before agents, so a "taq_<id>" /
	// "workflow_<id>" grant remaps through the id map; a parent-owned one with
	// no copy is dropped (carryRef).
	if len(cp.Access.Tools) > 0 {
		kept := cp.Access.Tools[:0]
		for _, tool := range cp.Access.Tools {
			m, ok := types.ParseAgentMintedTool(tool.Name)
			if !ok || m.ID == 0 {
				kept = append(kept, tool)
				continue
			}

			kind := resourceref.KindNgAutomation
			if m.Workflow {
				kind = resourceref.KindAutomationWorkflow
			}

			var (
				mapped uint64
				keep   bool
			)
			if mapped, keep, err = c.carryRef(ctx, s, kind, m.ID); err != nil {
				return nil, err
			}
			if !keep {
				dropped = append(dropped, droppedRef{kind, m.ID})
				continue
			}
			tool.Name = types.AgentMintedToolName(m.Workflow, mapped)
			kept = append(kept, tool)
		}
		cp.Access.Tools = kept
	}

	return dropped, nil
}

// reportDropped surfaces the references a copy could not carry into the draft.
//
// A warning rather than a failure: the copy is still the best available draft
// of the resource, and failing the whole branch over a tool binding the user
// can re-add would be the worse trade. It does have to be visible though --
// an agent that came back quietly narrower is otherwise a support call with
// nothing to go on.
func (c *projectClone) reportDroppedRefs(kind string, id uint64, handle string, dropped []droppedRef) {
	if len(dropped) == 0 || DefaultLogger == nil {
		return
	}

	refs := make([]string, len(dropped))
	for i, d := range dropped {
		refs[i] = fmt.Sprintf("%s/%d", d.kind, d.id)
	}

	DefaultLogger.Warn(
		"revision copy dropped references that could not be repointed at the draft",
		zap.Uint64("projectID", c.draft.ID),
		zap.String("resourceKind", kind),
		zap.Uint64("resourceID", id),
		zap.String("resourceHandle", handle),
		zap.Strings("refs", refs),
	)
}
