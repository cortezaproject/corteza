package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	GraphSource struct {
		ResourceType string
		Kind         string

		ID     uint64
		Name   string
		Handle string

		Refs []resourceref.Ref

		// Content is the resource as stored, which the gate fingerprint hashes.
		Content any
	}

	externalLoader func(ctx context.Context, resourceType string, id uint64) (*GraphSource, error)

	projectGraphService struct {
		store store.Storer
		ac    projectAccessController
	}
)

var DefaultProjectGraph *projectGraphService

func ProjectGraph(s store.Storer) *projectGraphService {
	return &projectGraphService{store: s, ac: DefaultAccessControl}
}

// Graph is the public entry point and carries the access check. The internal
// fetch below is deliberately left unguarded: its other caller (diffResources,
// for the deployment plan) has already checked read on both revisions, and a
// second check there would only be a chance to disagree with the first.
//
// Without the check here this endpoint hands the full resource list -- module
// names and IDs -- to a caller refused a plain read of the same project.
func (s *projectGraphService) Graph(ctx context.Context, projectID uint64) (*types.ProjectGraph, error) {
	proj, err := store.LookupProjectByID(ctx, s.store, projectID)
	if err != nil {
		return nil, err
	}

	if !s.ac.CanReadProject(ctx, proj) {
		return nil, ProjectErrNotAllowedToRead()
	}

	hidden := hiddenGraphKinds(ctx, projectID)

	ctx, sources, err := s.fetch(ctx, projectID)
	if err != nil {
		return nil, err
	}

	sources = withoutKinds(filterSources(sources), hidden)

	return s.transform(ctx, sources)
}

// graphKindSections are, by graph kind, the sections it is shown in; a kind
// not listed is read with the project.
var graphKindSections = map[string][]string{
	"connection":     types.ConfiguredConnectionSections,
	"automation":     types.AutomationSections,
	"workflow":       types.AutomationSections,
	"agent":          types.AgentSections,
	"chatbot":        types.ChatbotSections,
	"knowledge-base": types.KnowledgeBaseSections,
	"role":           types.RoleSections,
	"user":           types.RoleSections,
}

// hiddenGraphKinds are the graph kinds the caller's project roles do not read.
func hiddenGraphKinds(ctx context.Context, projectID uint64) map[string]bool {
	hidden := map[string]bool{}
	for kind, areas := range graphKindSections {
		if !ReadsProjectSection(ctx, projectID, areas...) {
			hidden[kind] = true
		}
	}
	return hidden
}

// withoutKinds drops the sources of hidden kinds and every reference to one.
func withoutKinds(sources []*GraphSource, hidden map[string]bool) []*GraphSource {
	if len(hidden) == 0 {
		return sources
	}
	out := sources[:0]
	for _, src := range sources {
		if hidden[src.Kind] {
			continue
		}
		refs := src.Refs[:0]
		for _, ref := range src.Refs {
			if !hidden[graphTargetKind[ref.Kind()]] {
				refs = append(refs, ref)
			}
		}
		src.Refs = refs
		out = append(out, src)
	}
	return out
}

func (s *projectGraphService) fetch(ctx context.Context, projectID uint64) (context.Context, []*GraphSource, error) {
	proj, err := store.LookupProjectByID(ctx, s.store, projectID)
	if err != nil {
		return ctx, nil, err
	}

	ctx = scope.SetScopeToContext(ctx, scope.Scope{TenantID: proj.TenantID, ProjectID: projectID})

	sources, err := s.loadSources(ctx, projectID)
	if err != nil {
		return ctx, nil, err
	}

	return ctx, sources, nil
}

// graphNodeKinds is the set of GraphSource.Kind values shown on the project
// graph. Sources of any other kind (knowledge-base, role, …) are dropped whole.
var graphNodeKinds = map[string]bool{
	"module":     true,
	"page":       true,
	"chart":      true,
	"connection": true,
	"automation": true,
	"workflow":   true,
	"agent":      true,
	"chatbot":    true,
	"role":       true,
	"user":       true,
	"app":        true,
}

// graphTargetKind maps a ref's target resource type to its displayed node kind.
// Refs whose target type is absent (llm-provider, knowledge-base, namespace,
// page-layout, template) are dropped.
var graphTargetKind = map[string]string{
	resourceref.KindComposeModule:        "module",
	resourceref.KindComposePage:          "page",
	resourceref.KindComposeChart:         "chart",
	resourceref.KindNgAutomation:         "automation",
	resourceref.KindAutomationWorkflow:   "workflow",
	resourceref.KindAgent:                "agent",
	resourceref.KindChatbot:              "chatbot",
	resourceref.KindDalConnection:        "connection",
	resourceref.KindConfiguredConnection: "connection",
	// Users reference the access roles they belong to.
	resourceref.KindRole:        "role",
	resourceref.KindApplication: "app",
}

// graphEdgeKinds is the allowed set of unordered node-kind pairs, mirroring the
// resource-relationship matrix. Keys are sorted so direction does not matter.
var graphEdgeKinds = map[[2]string]bool{
	{"module", "module"}:         true,
	{"module", "page"}:           true,
	{"chart", "module"}:          true,
	{"automation", "module"}:     true,
	{"agent", "module"}:          true,
	{"chart", "page"}:            true,
	{"automation", "page"}:       true,
	{"agent", "page"}:            true,
	{"chatbot", "page"}:          true,
	{"automation", "connection"}: true,
	{"agent", "automation"}:      true,
	{"automation", "chatbot"}:    true,
	{"agent", "chatbot"}:         true,
	{"module", "workflow"}:       true,
	{"page", "workflow"}:         true,
	{"connection", "workflow"}:   true,
	{"agent", "workflow"}:        true,
	{"workflow", "workflow"}:     true,
	{"role", "workflow"}:         true,
	// Access roles grant on the deployed app's pages and the records behind
	// them; their RBAC edges land on page/module nodes.
	{"module", "role"}: true,
	{"page", "role"}:   true,
	// Project users belong to access roles (user → role membership edges).
	{"role", "user"}: true,
	// Custom apps read and write the modules their source declares.
	{"app", "module"}: true,
}

func filterSources(sources []*GraphSource) []*GraphSource {
	out := sources[:0]
	for _, src := range sources {
		if !graphNodeKinds[src.Kind] {
			continue
		}
		src.Refs = filterRefs(src.Kind, src.Refs)
		out = append(out, src)
	}
	return out
}

func filterRefs(srcKind string, refs []resourceref.Ref) []resourceref.Ref {
	out := refs[:0]
	for _, ref := range refs {
		targetKind, ok := graphTargetKind[ref.Kind()]
		if !ok {
			continue
		}
		if graphEdgeKinds[graphEdgeKey(srcKind, targetKind)] {
			out = append(out, ref)
		}
	}
	return out
}

func graphEdgeKey(a, b string) [2]string {
	if a > b {
		a, b = b, a
	}
	return [2]string{a, b}
}

func (s *projectGraphService) transform(ctx context.Context, sources []*GraphSource) (*types.ProjectGraph, error) {
	return assembleProjectGraph(ctx, sources, s.loadExternal)
}

func (s *projectGraphService) loadSources(ctx context.Context, projectID uint64) ([]*GraphSource, error) {
	var out []*GraphSource

	// Configured connections are loaded as first-class nodes so a project's
	// connections appear whether or not anything references them. They are keyed
	// by KindConfiguredConnection + configurationID — the same identity an
	// automation step uses (conn_{id}_{op}) — so automation→connection refs
	// merge onto these nodes instead of resolving to Missing.
	ccx, _, err := store.SearchConfiguredConnections(ctx, s.store, types.ConfiguredConnectionFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, c := range ccx {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindConfiguredConnection,
			Kind:         "connection",
			ID:           c.ID,
			Name:         firstNonEmpty(c.Name, c.Connection.Meta.Short, c.Connection.Handle),
			Handle:       c.Connection.Handle,
			Content:      configuredConnectionContent(c),
		})
	}

	mm, _, err := store.SearchComposeModules(ctx, s.store, composeTypes.ModuleFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	if len(mm) > 0 {
		ff, _, err := store.SearchComposeModuleFields(ctx, s.store, composeTypes.ModuleFieldFilter{ModuleID: mm.IDs()})
		if err != nil {
			return nil, err
		}
		for _, m := range mm {
			m.Fields = ff.FilterByModule(m.ID)
		}
	}
	for _, m := range mm {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindComposeModule,
			Kind:         "module",
			ID:           m.ID,
			Name:         m.Name,
			Handle:       m.Handle,
			Refs:         m.ResourceRefs(),
		})
	}

	pp, _, err := store.SearchComposePages(ctx, s.store, composeTypes.PageFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, p := range pp {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindComposePage,
			Kind:         "page",
			ID:           p.ID,
			Name:         firstNonEmpty(p.Title, p.Handle),
			Handle:       p.Handle,
			Content:      p,
			Refs:         p.ResourceRefs(),
		})
	}

	cc, _, err := store.SearchComposeCharts(ctx, s.store, composeTypes.ChartFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, c := range cc {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindComposeChart,
			Kind:         "chart",
			ID:           c.ID,
			Name:         firstNonEmpty(c.Name, c.Handle),
			Handle:       c.Handle,
			Content:      c,
			Refs:         c.ResourceRefs(),
		})
	}

	// Disabled: StateInclusive — project TAQs are created disabled and only
	// enabled once their logic is built, so without this the graph would drop
	// every freshly-created automation (the default StateExcluded means "only
	// enabled"). Mirrors the listing query the wizard uses.
	aa, _, err := store.SearchAutomationNgAutomations(ctx, s.store, automationTypes.NgAutomationFilter{
		ProjectID: projectID,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, a := range aa {
		name := a.Handle
		if a.Meta != nil && a.Meta.Short != "" {
			name = a.Meta.Short
		}
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindNgAutomation,
			Kind:         "automation",
			ID:           a.ID,
			Name:         firstNonEmpty(name, a.Handle),
			Handle:       a.Handle,
			Content:      a,
			Refs:         a.ResourceRefs(),
		})
	}

	// Workflows with their triggers' refs (the modules they fire on).
	ww, _, err := store.SearchAutomationWorkflows(ctx, s.store, automationTypes.WorkflowFilter{
		ProjectID:   projectID,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	if len(ww) > 0 {
		tt, _, err := store.SearchAutomationTriggers(ctx, s.store, automationTypes.TriggerFilter{
			WorkflowID: id.Strings(ww.IDs()...),
			Disabled:   filter.StateInclusive,
		})
		if err != nil {
			return nil, err
		}
		for _, w := range ww {
			refs := w.ResourceRefs()
			for _, t := range tt.FilterByWorkflowID(w.ID) {
				for _, ref := range t.ResourceRefs() {
					// A trigger names its own workflow.
					if ref.Kind() != resourceref.KindAutomationWorkflow {
						refs = append(refs, ref)
					}
				}
			}

			name := w.Handle
			if w.Meta != nil && w.Meta.Name != "" {
				name = w.Meta.Name
			}
			out = append(out, &GraphSource{
				ResourceType: resourceref.KindAutomationWorkflow,
				Kind:         "workflow",
				ID:           w.ID,
				Name:         name,
				Handle:       w.Handle,
				Refs:         refs,
				Content:      workflowContent{w, tt.FilterByWorkflowID(w.ID)},
			})
		}
	}

	ag, _, err := store.SearchAgents(ctx, s.store, types.AgentFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	modulesByNamespace := make(map[uint64][]uint64)
	for _, m := range mm {
		modulesByNamespace[m.NamespaceID] = append(modulesByNamespace[m.NamespaceID], m.ID)
	}
	for _, a := range ag {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindAgent,
			Kind:         "agent",
			ID:           a.ID,
			Name:         firstNonEmpty(a.Meta.Short, a.Handle),
			Handle:       a.Handle,
			Content:      a,
			Refs:         append(a.ResourceRefs(), agentNamespaceRefs(a, modulesByNamespace)...),
		})
	}

	cb, _, err := store.SearchChatbots(ctx, s.store, types.ChatbotFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, c := range cb {
		out = append(out, &GraphSource{
			ResourceType: types.ChatbotResourceType,
			Kind:         "chatbot",
			ID:           c.ID,
			Name:         firstNonEmpty(c.Name, c.Handle),
			Handle:       c.Handle,
			Content:      c,
			Refs:         c.ResourceRefs(),
		})
	}

	apps, _, err := store.SearchApplications(ctx, s.store, types.ApplicationFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, a := range apps {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindApplication,
			Kind:         "app",
			ID:           a.ID,
			Name:         a.Name,
			Content:      applicationContent{a, a.Source},
			Refs:         applicationRefs(a),
		})
	}

	kk, _, err := store.SearchKnowledgeBases(ctx, s.store, types.KnowledgeBaseFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, k := range kk {
		out = append(out, &GraphSource{
			ResourceType: resourceref.KindKnowledgeBase,
			Kind:         "knowledge-base",
			ID:           k.ID,
			Name:         firstNonEmpty(k.Title, k.Handle),
			Handle:       k.Handle,
			Content:      k,
			Refs:         k.ResourceRefs(),
		})
	}

	// roles: their edges come from RBAC rules, not a ResourceRefs() extractor.
	// Roles are project-scoped, so narrow the search by projectID to this
	// project's roles; rules carry no project scope and the store filter can't
	// narrow by role, so load all rules once and group them by role in memory.
	rr, _, err := store.SearchRoles(ctx, s.store, types.RoleFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	if len(rr) > 0 {
		rules, _, err := store.SearchRbacRules(ctx, s.store, rbac.RuleFilter{})
		if err != nil {
			return nil, err
		}

		byRole := make(map[uint64]rbac.RuleSet, len(rr))
		for _, rule := range rules {
			byRole[rule.RoleID] = append(byRole[rule.RoleID], rule)
		}

		for _, r := range rr {
			// Show every project role as a node; its edges come from whatever
			// RBAC grants it has on graph resources (none yet → standalone node,
			// until the Permissions step wires its grants).
			out = append(out, &GraphSource{
				ResourceType: resourceref.KindRole,
				Kind:         "role",
				ID:           r.ID,
				Name:         firstNonEmpty(r.Name, r.Handle),
				Handle:       r.Handle,
				Refs:         roleRuleRefs(byRole[r.ID]),
				Content:      roleContent{r, sortedRules(byRole[r.ID])},
			})
		}

		// users: a project user is a member of one or more project roles. Emit a
		// node per user with an edge to each role they hold (user → role).
		userRoleIDs := make(map[uint64][]uint64)
		for _, r := range rr {
			mm, _, err := store.SearchRoleMembers(ctx, s.store, types.RoleMemberFilter{RoleID: r.ID})
			if err != nil {
				return nil, err
			}
			for _, m := range mm {
				if uid := rbac.ResourceID(m.Resource); uid > 0 {
					userRoleIDs[uid] = append(userRoleIDs[uid], r.ID)
				}
			}
		}
		// End-users are global (rel_project = 0) and belong to no project, so they
		// are looked up with a tenant-only scope on ctx. Project resources above are
		// narrowed explicitly by ProjectID in each store filter (the store ignores
		// ambient ctx scope — that is a service-layer concern the graph bypasses).
		userCtx := scope.SetScopeToContext(ctx, scope.Scope{TenantID: scope.GetScopeFromContext(ctx).TenantID})
		for uid, roleIDs := range userRoleIDs {
			u, err := store.LookupUserByID(userCtx, s.store, uid)
			if err != nil {
				// skip users that can't be resolved (deleted, cross-tenant, …)
				continue
			}
			refs := make([]resourceref.Ref, 0, len(roleIDs))
			for _, rid := range roleIDs {
				refs = append(refs, resourceref.Make(resourceref.KindRole, rid, resourceref.ReasonUserRole))
			}
			out = append(out, &GraphSource{
				ResourceType: types.UserResourceType,
				Kind:         "user",
				ID:           uid,
				Name:         firstNonEmpty(u.Name, u.Email, u.Handle, u.Username),
				Handle:       u.Handle,
				Refs:         refs,
			})
		}
	}

	return out, nil
}

func (s *projectGraphService) loadExternal(ctx context.Context, resourceType string, id uint64) (*GraphSource, error) {
	switch resourceType {
	case resourceref.KindDalConnection:
		c, err := store.LookupConnectionByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "connection", ID: c.ID, Name: firstNonEmpty(c.Meta.Short, c.Handle), Handle: c.Handle}, nil

	case resourceref.KindLlmProvider:
		p, err := store.LookupLlmProviderByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "llm-provider", ID: p.ID, Name: p.Handle, Handle: p.Handle}, nil

	case resourceref.KindAutomationWorkflow:
		w, err := store.LookupAutomationWorkflowByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "workflow", ID: w.ID, Name: firstNonEmpty(w.Meta.Name, w.Handle), Handle: w.Handle}, nil

	case resourceref.KindRole:
		r, err := store.LookupRoleByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "role", ID: r.ID, Name: firstNonEmpty(r.Name, r.Handle), Handle: r.Handle}, nil

	case resourceref.KindTemplate:
		t, err := store.LookupTemplateByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "template", ID: t.ID, Name: t.Handle, Handle: t.Handle}, nil

	case resourceref.KindComposeNamespace:
		ns, err := store.LookupComposeNamespaceByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "namespace", ID: ns.ID, Name: firstNonEmpty(ns.Name, ns.Slug), Handle: ns.Slug}, nil

	case resourceref.KindComposePageLayout:
		l, err := store.LookupComposePageLayoutByID(ctx, s.store, id)
		if err != nil {
			return nil, ignoreNotFound(err)
		}
		return &GraphSource{ResourceType: resourceType, Kind: "page-layout", ID: l.ID, Name: firstNonEmpty(l.Meta.Title, l.Handle), Handle: l.Handle}, nil
	}

	return nil, nil
}

func assembleProjectGraph(ctx context.Context, sources []*GraphSource, loadExternal externalLoader) (g *types.ProjectGraph, err error) {
	type (
		nodeKey struct {
			resourceType string
			id           uint64
		}
		edgeKey struct {
			a uint64
			b uint64
		}
	)

	g = &types.ProjectGraph{
		Nodes: []*types.ProjectGraphNode{},
		Edges: []*types.ProjectGraphEdge{},
	}

	var (
		nodes       = make(map[nodeKey]bool)
		nodesByKind = make(map[string][]uint64)
		handles     = make(map[string]map[string]uint64)
	)

	addNode := func(src *GraphSource, external bool) {
		key := nodeKey{src.ResourceType, src.ID}
		if nodes[key] {
			return
		}
		nodes[key] = true
		nodesByKind[src.ResourceType] = append(nodesByKind[src.ResourceType], src.ID)

		g.Nodes = append(g.Nodes, &types.ProjectGraphNode{
			ID:       src.ID,
			Kind:     src.Kind,
			Name:     src.Name,
			External: external,
		})

		if src.Handle != "" {
			if handles[src.ResourceType] == nil {
				handles[src.ResourceType] = make(map[string]uint64)
			}
			handles[src.ResourceType][src.Handle] = src.ID
		}
	}

	for _, src := range sources {
		addNode(src, false)
	}

	// One edge per source → target; a second reason for the same pair joins
	// Reasons, and a pair any ref names directly is not a wildcard link.
	edges := make(map[edgeKey]*types.ProjectGraphEdge)
	addEdge := func(sourceID, targetID uint64, reason string, wildcard bool) {
		ek := edgeKey{sourceID, targetID}
		if e := edges[ek]; e != nil {
			if !slices.Contains(e.Reasons, reason) {
				e.Reasons = append(e.Reasons, reason)
			}
			e.Wildcard = e.Wildcard && wildcard
			return
		}

		e := &types.ProjectGraphEdge{
			SourceID: sourceID,
			TargetID: targetID,
			Reason:   reason,
			Reasons:  []string{reason},
			Wildcard: wildcard,
		}
		edges[ek] = e
		g.Edges = append(g.Edges, e)
	}

	for _, src := range sources {
		for _, ref := range src.Refs {
			if ref.Unresolved {
				g.Warnings = append(g.Warnings, &types.ProjectGraphWarning{
					SourceID: src.ID,
					Kind:     ref.Kind(),
					Reason:   ref.Reason,
				})
				continue
			}

			// wildcard ref (RBAC role grant on a whole kind): fan out to every
			// in-scope node of the kind, skipping the source's self-edge.
			if ref.Wildcard {
				for _, targetID := range nodesByKind[ref.Kind()] {
					if targetID == src.ID && ref.Kind() == src.ResourceType {
						continue
					}
					addEdge(src.ID, targetID, ref.Reason, true)
				}
				continue
			}

			miss := func() {
				g.Missing = append(g.Missing, &types.ProjectGraphMissingRef{
					SourceID:    src.ID,
					Kind:        ref.Kind(),
					TargetID:    ref.ID(),
					TargetIdent: ref.Label,
					Reason:      ref.Reason,
				})
			}

			targetID := ref.ID()
			if targetID == 0 {
				targetID = handles[ref.Kind()][ref.Label]
			}
			if targetID == 0 {
				miss()
				continue
			}

			if !nodes[nodeKey{ref.Kind(), targetID}] {
				ext, err := loadExternal(ctx, ref.Kind(), targetID)
				if err != nil {
					return nil, fmt.Errorf("load external %s %d: %w", ref.Kind(), targetID, err)
				}
				if ext == nil {
					miss()
					continue
				}

				addNode(ext, true)
			}

			addEdge(src.ID, targetID, ref.Reason, ref.Reason == resourceref.ReasonAgentNamespace)
		}
	}

	return
}

// graphResourceKinds is the set of rbac/resourceref kinds that correspond to
// project-graph nodes. Role RBAC rules on any other resource (records, grants,
// settings, users, …) are not graph edges and are ignored.
var graphResourceKinds = map[string]bool{
	resourceref.KindComposeNamespace:   true,
	resourceref.KindComposeModule:      true,
	resourceref.KindComposeChart:       true,
	resourceref.KindComposePage:        true,
	resourceref.KindComposePageLayout:  true,
	resourceref.KindAutomationWorkflow: true,
	resourceref.KindNgAutomation:       true,
	resourceref.KindDalConnection:      true,
	resourceref.KindLlmProvider:        true,
	resourceref.KindKnowledgeBase:      true,
	resourceref.KindAgent:              true,
	resourceref.KindChatbot:            true,
	resourceref.KindRole:               true,
	resourceref.KindTemplate:           true,
}

// roleRuleRefs converts a role's RBAC rules into graph refs. A rule on a
// specific resource yields a direct ref; a rule on a whole kind (trailing
// wildcard, e.g. "corteza::compose:module/*/*") yields a wildcard ref the
// assembler fans out to every in-scope node of the kind. Rules on non-graph
// resources are skipped; allow and deny both count as a relationship. Refs are
// deduplicated so a role's many per-operation rules collapse to one edge.
func roleRuleRefs(rules rbac.RuleSet) []resourceref.Ref {
	var (
		out  = make([]resourceref.Ref, 0, len(rules))
		seen = make(map[string]bool)
	)

	for _, rule := range rules {
		kind := rbac.ResourceType(rule.Resource)
		if !graphResourceKinds[kind] {
			continue
		}

		var ref resourceref.Ref
		if id := rbac.ResourceID(rule.Resource); id > 0 {
			ref = resourceref.Make(kind, id, resourceref.ReasonRoleRbac)
		} else {
			ref = resourceref.MakeWildcard(kind, resourceref.ReasonRoleRbac)
		}
		if ref.IsEmpty() {
			continue
		}

		key := ref.Resource
		if ref.Wildcard {
			key = "*" + ref.Resource
		}
		if seen[key] {
			continue
		}
		seen[key] = true

		out = append(out, ref)
	}

	return out
}

func ignoreNotFound(err error) error {
	if errors.IsNotFound(err) {
		return nil
	}
	return err
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// agentNamespaceRefs are the project modules an agent reaches through an
// access entry naming a namespace and no modules, which allows every module in
// it; each module once.
func agentNamespaceRefs(a *types.Agent, modulesByNamespace map[uint64][]uint64) (out []resourceref.Ref) {
	allows := slices.Clone(a.Access.Allow)
	for _, tool := range a.Access.Tools {
		allows = append(allows, tool.Allow...)
	}

	seen := make(map[uint64]bool)
	for _, allow := range allows {
		if len(allow.ModuleIDs) > 0 || seen[allow.NamespaceID] {
			continue
		}
		seen[allow.NamespaceID] = true
		for _, id := range modulesByNamespace[allow.NamespaceID] {
			out = append(out, resourceref.Make(resourceref.KindComposeModule, id, resourceref.ReasonAgentNamespace))
		}
	}
	return out
}

// applicationRefs are the modules a custom application's source declares, in
// declaration order.
func applicationRefs(a *types.Application) (out []resourceref.Ref) {
	if a.SourceMeta == nil {
		return nil
	}
	for _, handle := range a.SourceMeta.Modules {
		id, _ := strconv.ParseUint(a.SourceMeta.ModuleIDs[handle], 10, 64)
		out = resourceref.Append(out, resourceref.Make(resourceref.KindComposeModule, id, resourceref.ReasonApplicationModule))
	}
	return out
}
