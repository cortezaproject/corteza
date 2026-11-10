package service

import (
	"context"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// noExternal is the loadExternal stub for tests with no out-of-scope targets.
func noExternal(context.Context, string, uint64) (*GraphSource, error) { return nil, nil }

func TestAssembleProjectGraphIDRefs(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Lead"},
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 2, Name: "Opportunity", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonModuleFieldRef),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphNode{
		{ID: 1, Kind: "module", Name: "Lead"},
		{ID: 2, Kind: "module", Name: "Opportunity"},
	}, g.Nodes)

	require.Equal(t, []*types.ProjectGraphEdge{
		{SourceID: 2, TargetID: 1, Reason: resourceref.ReasonModuleFieldRef, Reasons: []string{resourceref.ReasonModuleFieldRef}},
	}, g.Edges)

	require.Empty(t, g.Missing)
}

func TestAssembleProjectGraphHandleResolution(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Lead", Handle: "lead"},
		{ResourceType: resourceref.KindNgAutomation, Kind: "automation", ID: 5, Name: "Lead Scoring", Refs: []resourceref.Ref{
			resourceref.MakeIdent(resourceref.KindComposeModule, "lead", resourceref.ReasonTriggerModule),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphEdge{
		{SourceID: 5, TargetID: 1, Reason: resourceref.ReasonTriggerModule, Reasons: []string{resourceref.ReasonTriggerModule}},
	}, g.Edges)

	require.Empty(t, g.Missing)
}

func TestAssembleProjectGraphExternalTarget(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Lead", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindDalConnection, 40, resourceref.ReasonModuleConnection),
		}},
		// second ref to same connection must reuse the node and dedup the edge
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 2, Name: "Quote", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindDalConnection, 40, resourceref.ReasonModuleConnection),
		}},
	}

	loadExternal := func(_ context.Context, rt string, id uint64) (*GraphSource, error) {
		if rt != resourceref.KindDalConnection || id != 40 {
			return nil, nil
		}
		return &GraphSource{ResourceType: rt, Kind: "connection", ID: 40, Name: "Google Sheets"}, nil
	}

	g, err := assembleProjectGraph(context.Background(), sources, loadExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphNode{
		{ID: 1, Kind: "module", Name: "Lead"},
		{ID: 2, Kind: "module", Name: "Quote"},
		{ID: 40, Kind: "connection", Name: "Google Sheets", External: true},
	}, g.Nodes)

	require.Equal(t, []*types.ProjectGraphEdge{
		{SourceID: 1, TargetID: 40, Reason: resourceref.ReasonModuleConnection, Reasons: []string{resourceref.ReasonModuleConnection}},
		{SourceID: 2, TargetID: 40, Reason: resourceref.ReasonModuleConnection, Reasons: []string{resourceref.ReasonModuleConnection}},
	}, g.Edges)
}

func TestAssembleProjectGraphMissingRefs(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Lead", Refs: []resourceref.Ref{
			// ID target absent, no external loader hit
			resourceref.Make(resourceref.KindComposeModule, 99, resourceref.ReasonModuleFieldRef),
			// handle resolves to nothing
			resourceref.MakeIdent(resourceref.KindComposeModule, "ghost", resourceref.ReasonModuleFieldRef),
			// target kind the external loader does not know
			resourceref.Make(resourceref.KindLlmProvider, 7, resourceref.ReasonAgentLlmProvider),
			// external loader returns nil (deleted resource)
			resourceref.Make(resourceref.KindDalConnection, 41, resourceref.ReasonModuleConnection),
		}},
	}

	// every external lookup misses
	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)
	require.Empty(t, g.Edges)

	require.Equal(t, []*types.ProjectGraphMissingRef{
		{SourceID: 1, Kind: resourceref.KindComposeModule, TargetID: 99, Reason: resourceref.ReasonModuleFieldRef},
		{SourceID: 1, Kind: resourceref.KindComposeModule, TargetIdent: "ghost", Reason: resourceref.ReasonModuleFieldRef},
		{SourceID: 1, Kind: resourceref.KindLlmProvider, TargetID: 7, Reason: resourceref.ReasonAgentLlmProvider},
		{SourceID: 1, Kind: resourceref.KindDalConnection, TargetID: 41, Reason: resourceref.ReasonModuleConnection},
	}, g.Missing)
}

func TestAssembleProjectGraphEdgeDedup(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Lead"},
		// two fields referencing the same module collapse into one edge
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 2, Name: "Opportunity", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonModuleFieldRef),
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonModuleFieldRef),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)
	require.Len(t, g.Edges, 1)
}

func TestAssembleProjectGraphDynamicWarnings(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindNgAutomation, Kind: "automation", ID: 5, Name: "Scoring", Refs: []resourceref.Ref{
			resourceref.MakeDynamic(resourceref.KindComposeModule, resourceref.ReasonStepArgument),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)
	require.Empty(t, g.Edges)
	require.Empty(t, g.Missing)

	require.Equal(t, []*types.ProjectGraphWarning{
		{SourceID: 5, Kind: resourceref.KindComposeModule, Reason: resourceref.ReasonStepArgument},
	}, g.Warnings)
}

// TestProjectGraphNgAutomationResolution drives a realistic NgAutomation config
// through the real extractor and assembler: trigger constraint by handle,
// constant step argument, connection function, computed argument and a dangling
// target all resolve to their respective graph outputs.
func TestProjectGraphNgAutomationResolution(t *testing.T) {
	au := automationTypes.NgAutomation{
		ID: 500,
		Triggers: automationTypes.NgAutomationTriggerSet{
			{
				ResourceType: "compose:record",
				EventType:    "afterCreate",
				Constraints: []automationTypes.NgTriggerConstraint{
					{Name: "module", Values: []automationTypes.NgTriggerConstraintValue{{Value: "lead"}}},
				},
			},
		},
		Steps: automationTypes.NgAutomationStepSet{
			{Kind: "function", Ref: "composeRecordsCreate", Arguments: []*automationTypes.Expr{
				{Target: "module", Value: "1002"},
			}},
			{Kind: "function", Ref: "conn_7_sheetAppend", Arguments: []*automationTypes.Expr{
				{Target: "configurationID", Value: "40"},
				{Target: "range", Value: "A1"},
			}},
			{Kind: "function", Ref: "composeRecordsSearch", Arguments: []*automationTypes.Expr{
				{Target: "module", Expr: "scope.mod"},
			}},
			// references a module that no longer exists
			{Kind: "function", Ref: "composeRecordsUpdate", Arguments: []*automationTypes.Expr{
				{Target: "module", Value: "9999"},
			}},
		},
	}

	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1001, Name: "Lead", Handle: "lead"},
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1002, Name: "Opportunity", Handle: "opportunity"},
		// what a real store-backed loader will produce
		{ResourceType: resourceref.KindNgAutomation, Kind: "automation", ID: au.ID, Name: "Lead Scoring", Refs: au.ResourceRefs()},
	}

	loadExternal := func(_ context.Context, rt string, id uint64) (*GraphSource, error) {
		if rt != resourceref.KindConfiguredConnection || id != 40 {
			return nil, nil
		}
		return &GraphSource{ResourceType: rt, Kind: "connection", ID: 40, Name: "Google Sheets"}, nil
	}

	g, err := assembleProjectGraph(context.Background(), sources, loadExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphEdge{
		// trigger constraint resolved through the module handle index
		{SourceID: 500, TargetID: 1001, Reason: resourceref.ReasonTriggerModule, Reasons: []string{resourceref.ReasonTriggerModule}},
		// constant step argument resolved by ID
		{SourceID: 500, TargetID: 1002, Reason: resourceref.ReasonStepArgument, Reasons: []string{resourceref.ReasonStepArgument}},
		// connector step's configured connection resolved to an external connection node
		{SourceID: 500, TargetID: 40, Reason: resourceref.ReasonStepConnection, Reasons: []string{resourceref.ReasonStepConnection}},
	}, g.Edges)

	require.Equal(t, []*types.ProjectGraphWarning{
		{SourceID: 500, Kind: resourceref.KindComposeModule, Reason: resourceref.ReasonStepArgument},
	}, g.Warnings)

	require.Equal(t, []*types.ProjectGraphMissingRef{
		{SourceID: 500, Kind: resourceref.KindComposeModule, TargetID: 9999, Reason: resourceref.ReasonStepArgument},
	}, g.Missing)

	byID := make(map[uint64]*types.ProjectGraphNode)
	for _, n := range g.Nodes {
		byID[n.ID] = n
	}
	require.Len(t, g.Nodes, 4)
	require.True(t, byID[40].External)
}

// TestRoleRuleRefs drives RBAC rules through the role->resource extractor:
// specific resources resolve by ID, whole-kind grants (trailing wildcard)
// become wildcard refs, per-operation duplicates collapse, and rules on
// non-graph resources (users, records) are dropped.
func TestRoleRuleRefs(t *testing.T) {
	rules := rbac.RuleSet{
		{RoleID: 1, Resource: "corteza::compose:module/12/34", Operation: "read"},
		{RoleID: 1, Resource: "corteza::compose:module/12/34", Operation: "update"}, // dup -> collapse
		{RoleID: 1, Resource: "corteza::compose:module/*/*", Operation: "read"},     // whole kind -> wildcard
		{RoleID: 1, Resource: "corteza::compose:page/*/55", Operation: "delete"},    // specific page, any namespace
		{RoleID: 1, Resource: "corteza::system:user/*", Operation: "read"},          // non-graph -> skip
		{RoleID: 1, Resource: "corteza::compose:record/12/34/7", Operation: "read"}, // non-graph -> skip
	}

	require.Equal(t, []resourceref.Ref{
		resourceref.Make(resourceref.KindComposeModule, 34, resourceref.ReasonRoleRbac),
		resourceref.MakeWildcard(resourceref.KindComposeModule, resourceref.ReasonRoleRbac),
		resourceref.Make(resourceref.KindComposePage, 55, resourceref.ReasonRoleRbac),
	}, roleRuleRefs(rules))
}

// TestAssembleProjectGraphWildcardFanout verifies a wildcard role ref expands
// to one edge per in-scope node of the kind and skips the role's self-edge.
func TestAssembleProjectGraphWildcardFanout(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Lead"},
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 2, Name: "Quote"},
		{ResourceType: resourceref.KindRole, Kind: "role", ID: 10, Name: "Admin", Refs: []resourceref.Ref{
			resourceref.MakeWildcard(resourceref.KindComposeModule, resourceref.ReasonRoleRbac),
			// wildcard over roles must not produce a 10 -> 10 self-edge
			resourceref.MakeWildcard(resourceref.KindRole, resourceref.ReasonRoleRbac),
		}},
		{ResourceType: resourceref.KindRole, Kind: "role", ID: 11, Name: "Editor", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonRoleRbac),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphEdge{
		{SourceID: 10, TargetID: 1, Reason: resourceref.ReasonRoleRbac, Reasons: []string{resourceref.ReasonRoleRbac}, Wildcard: true},
		{SourceID: 10, TargetID: 2, Reason: resourceref.ReasonRoleRbac, Reasons: []string{resourceref.ReasonRoleRbac}, Wildcard: true},
		{SourceID: 10, TargetID: 11, Reason: resourceref.ReasonRoleRbac, Reasons: []string{resourceref.ReasonRoleRbac}, Wildcard: true},
		{SourceID: 11, TargetID: 1, Reason: resourceref.ReasonRoleRbac, Reasons: []string{resourceref.ReasonRoleRbac}},
	}, g.Edges)

	require.Empty(t, g.Missing)
}

// TestProjectGraphLeavesOutHiddenKinds — a member whose roles hide Agents gets
// no agent in the graph, and nothing that points at one names it.
func TestProjectGraphLeavesOutHiddenKinds(t *testing.T) {
	const projectID = 70
	member, outsider := nextID(), nextID()
	readers := map[string][]uint64{}
	for _, area := range types.ProjectSectionAreas() {
		if area != "build.agents" {
			readers[area] = []uint64{member}
		}
	}
	projectaccess.SetLookup(func(id uint64) projectaccess.Access {
		return projectaccess.Access{Members: []uint64{member}, SectionReaders: readers}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	sources := func() []*GraphSource {
		return []*GraphSource{
			{ResourceType: resourceref.KindAgent, Kind: "agent", ID: 1, Name: "Triage"},
			{ResourceType: types.ChatbotResourceType, Kind: "chatbot", ID: 2, Name: "Help", Refs: []resourceref.Ref{
				resourceref.Make(resourceref.KindAgent, 1, resourceref.ReasonChatbotAgent),
			}},
		}
	}

	hidden := hiddenGraphKinds(asUser(member), projectID)
	require.Equal(t, map[string]bool{"agent": true}, hidden)
	g, err := assembleProjectGraph(context.Background(), withoutKinds(sources(), hidden), noExternal)
	require.NoError(t, err)
	require.Equal(t, []*types.ProjectGraphNode{{ID: 2, Kind: "chatbot", Name: "Help"}}, g.Nodes)
	require.Empty(t, g.Edges)
	require.Empty(t, g.Missing, "the reference is dropped, not reported missing")

	require.Empty(t, hiddenGraphKinds(asUser(outsider), projectID), "the matrix governs members only")
}

// TestAssembleProjectGraphKeepsDirection — A → B and B → A are two edges, and a
// second reason for one pair joins its Reasons instead of adding an edge.
func TestAssembleProjectGraphKeepsDirection(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Ticket", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 2, resourceref.ReasonModuleFieldRef),
		}},
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 2, Name: "Customer", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonModuleFieldRef),
		}},
		{ResourceType: resourceref.KindNgAutomation, Kind: "automation", ID: 5, Name: "Draft", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonTriggerModule),
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonStepArgument),
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonTriggerModule),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphEdge{
		{SourceID: 1, TargetID: 2, Reason: resourceref.ReasonModuleFieldRef, Reasons: []string{resourceref.ReasonModuleFieldRef}},
		{SourceID: 2, TargetID: 1, Reason: resourceref.ReasonModuleFieldRef, Reasons: []string{resourceref.ReasonModuleFieldRef}},
		{SourceID: 5, TargetID: 1, Reason: resourceref.ReasonTriggerModule, Reasons: []string{resourceref.ReasonTriggerModule, resourceref.ReasonStepArgument}},
	}, g.Edges)
}

// TestAssembleProjectGraphWildcardNamedDirectly — a pair a ref also names
// directly is not a wildcard link; a namespace grant's links are.
func TestAssembleProjectGraphWildcardNamedDirectly(t *testing.T) {
	sources := []*GraphSource{
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 1, Name: "Ticket"},
		{ResourceType: resourceref.KindComposeModule, Kind: "module", ID: 2, Name: "Customer"},
		{ResourceType: resourceref.KindRole, Kind: "role", ID: 10, Name: "Agent", Refs: []resourceref.Ref{
			resourceref.MakeWildcard(resourceref.KindComposeModule, resourceref.ReasonRoleRbac),
			resourceref.Make(resourceref.KindComposeModule, 1, resourceref.ReasonRoleRbac),
		}},
		{ResourceType: resourceref.KindAgent, Kind: "agent", ID: 20, Name: "Triage", Refs: []resourceref.Ref{
			resourceref.Make(resourceref.KindComposeModule, 2, resourceref.ReasonAgentNamespace),
		}},
	}

	g, err := assembleProjectGraph(context.Background(), sources, noExternal)
	require.NoError(t, err)

	require.Equal(t, []*types.ProjectGraphEdge{
		{SourceID: 10, TargetID: 1, Reason: resourceref.ReasonRoleRbac, Reasons: []string{resourceref.ReasonRoleRbac}},
		{SourceID: 10, TargetID: 2, Reason: resourceref.ReasonRoleRbac, Reasons: []string{resourceref.ReasonRoleRbac}, Wildcard: true},
		{SourceID: 20, TargetID: 2, Reason: resourceref.ReasonAgentNamespace, Reasons: []string{resourceref.ReasonAgentNamespace}, Wildcard: true},
	}, g.Edges)
}

// TestAgentNamespaceRefs — an access entry naming a namespace and no modules
// reaches every project module in it, once, whether it sits on the agent or
// on a tool; an entry listing modules adds nothing here.
func TestAgentNamespaceRefs(t *testing.T) {
	a := &types.Agent{Access: types.AgentAccess{
		Allow: []types.AgentAccessAllow{{NamespaceID: 7}},
		Tools: []types.AgentAccessTool{
			{Name: "records", Allow: []types.AgentAccessAllow{{NamespaceID: 7}, {NamespaceID: 8, ModuleIDs: []uint64{81}}}},
		},
	}}
	byNamespace := map[uint64][]uint64{7: {71, 72}, 8: {81, 82}}

	require.Equal(t, []resourceref.Ref{
		resourceref.Make(resourceref.KindComposeModule, 71, resourceref.ReasonAgentNamespace),
		resourceref.Make(resourceref.KindComposeModule, 72, resourceref.ReasonAgentNamespace),
	}, agentNamespaceRefs(a, byNamespace))
}
