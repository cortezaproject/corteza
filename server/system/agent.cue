package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_agentDefs: {
	AgentMeta: {name: "AgentMeta", fields: [
				{name: "Short", type:         "string", json: "short"},
				{name: "Description", type:   "string", json: "description,omitempty"},
				// Who Home's Ask and the Assistant with its drawer offer the agent to,
				// and which of those places leave it out
				{name: "Offer", type:         _agentDefs.AgentOffer, json: "offer"},
				{name: "System", type:        "string", json: "system,omitempty"},
				// A preset icon class and a palette hue for the agent's tile; empty
				// means its kind's icon in its concern's hue.
				{name: "Icon", type:          "string", json: "icon,omitempty"},
				{name: "Color", type:         "string", json: "color,omitempty"},
				// The chat does not show the model's thinking.
				{name: "HideReasoning", type: "bool", json: "hideReasoning,omitempty"},
				// The chat does not show the tools the agent calls.
				{name: "HideToolUsage", type: "bool", json: "hideToolUsage,omitempty"},
				// The chat draws none of the agent's results as views, and the
				// agent is not given the tools that only draw one.
				{name: "HideViews", type: "bool", json: "hideViews,omitempty"},
				// People can send the agent files with a message; nil is off and
				// never set, which the shipped Assistant's provisioning turns on.
				{name: "AcceptFiles", ptr: true, type: "bool", json: "acceptFiles,omitempty"},
				// The agent's provider transcribes scanned pages and pictures sent
				// with a message; it takes effect only while AcceptFiles is on.
				{name: "ReadScans", ptr: true, type: "bool", json: "readScans,omitempty"},
	]}

	AgentOffer: {name: "AgentOffer", fields: [
				{name: "Everyone", type:     "bool", json:   "everyone,omitempty"},
				{name: "Roles", slice:       true, type:     "string", json: "roles,omitempty"},
				{name: "Users", slice:       true, type:     "string", json: "users,omitempty"},
				// The places the agent is not offered in: "home" (Home's Ask),
				// "assistant" (the Assistant and its drawer); empty is both.
				{name: "NotIn", slice:       true, type:     "string", json: "notIn,omitempty"},
	]}

	AgentBehavior: {name: "AgentBehavior", fields: [
				{name: "SystemPrompt", type:        "string", json:              "systemPrompt,omitempty"},
				{name: "Rules", slice:              true, type:                  "string", json: "rules,omitempty"},
				{name: "PlatformRules", type:       _agentDefs.AgentPlatformRules, json: "platformRules,omitempty"},
				{name: "KnowledgeBases", goType:    "KnowledgeBaseIDList", json: "knowledgeBases,omitempty"},
	]}

	// Switches for the runtime's own prompt blocks; nil is on.
	AgentPlatformRules: {name: "AgentPlatformRules", fields: [
				{name: "Grounding", ptr:      true, type: "bool", json: "grounding,omitempty"},
				{name: "Citations", ptr:      true, type: "bool", json: "citations,omitempty"},
				{name: "ConfirmDeletes", ptr: true, type: "bool", json: "confirmDeletes,omitempty"},
	]}

	AgentExecution: {name: "AgentExecution", fields: [
				{name: "Model", type:  _agentDefs.AgentExecutionModel, json:  "model"},
				{name: "Limits", type: _agentDefs.AgentExecutionLimits, json: "limits"},
	]}

	AgentExecutionModel: {name: "AgentExecutionModel", fields: [
					{name: "LLMProviderID", type: "uint64", json: "llmProviderID,string,omitempty"},
					{name: "Model", type:         "string", json: "model,omitempty"},
					{name: "Temperature", ptr:    true, type:     "float64", json: "temperature,omitempty"},
					{name: "Effort", type:        "string", json: "effort,omitempty"},
	]}

	AgentExecutionLimits: {name: "AgentExecutionLimits", fields: [
					{name: "MaxIterations", type:  "int", json:     "maxIterations,omitempty"},
					{name: "Timeout", type:        "string", json:  "timeout"},
					{name: "SoftLimitRatio", type: "float64", json: "softLimitRatio,omitempty"},
					{name: "Budget", type:         "int", json:     "budget"},
					{name: "OutputTokens", type:   "int", json:     "outputTokens"},
	]}

	AgentAccess: {name: "AgentAccess", fields: [
				{name: "Tools", goType:     "[]AgentAccessTool", json:           "tools,omitempty"},
				{name: "Allow", slice:      true, type:                          _agentDefs.AgentAccessAllow, json: "allow,omitempty"},
	]}

	AgentAccessTool: {name: "AgentAccessTool", fields: [
				{name: "Name", type:        "string", json:                          "name"},
				{name: "Group", type:       "string", json:                          "group,omitempty"},
				{name: "MaxRisk", type:     "string", json:                          "maxRisk,omitempty"},
				{name: "Permission", type:  "string", json:                          "permission,omitempty"},
				{name: "Description", type: "string", json:                          "description"},
				{name: "Allow", slice:      true, type:                              _agentDefs.AgentAccessAllow, json: "allow"},
				{name: "Context", type:     _agentDefs.AgentAccessToolContext, json: "context,omitempty"},
	]}

	AgentAccessToolContext: {name: "AgentAccessToolContext", fields: [
					{name: "Defaults", goType:  "map[string]any", json: "defaults,omitempty"},
					{name: "Overrides", goType: "map[string]any", json: "overrides,omitempty"},
	]}

	AgentAccessAllow: {name: "AgentAccessAllow", fields: [
					{name: "NamespaceID", type: "uint64", json:            "namespaceID,string"},
					{name: "ModuleIDs", goType: "AgentAccessIDList", json: "moduleIDs"},
	]}
}

agent: {
	types: {
		gen: true
		idLists: ["AgentAccessIDList"]

		defs: _agentDefs
	}

	features: {
		labels:            true
		labelResourceType: "agent"
	}

	model: {
		attributes: {
			id:         schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			handle:     schema.HandleField
			status: {
				sortable: true
				goType:   "string"
				dal: {length: 32}
			}
			revision: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			meta: {
				type: _agentDefs.AgentMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			// Virtual sortable mapped onto meta->>'short'.
			name: {
				sortableJSON: {json: "meta.short", accessor: "Meta.Short", nullable: false}
				store:      false
				goType:     "string"
				omitSetter: true
				omitGetter: true
				envoy: {yaml: {omitEncoder: true}}
			}
			behavior: {
				type: _agentDefs.AgentBehavior
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			execution: {
				type: _agentDefs.AgentExecution
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			access: {
				type: _agentDefs.AgentAccess
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}

			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {
				// hand-written tag has no omitempty (record is always created)
				json: {field: "createdBy", string: true}
			}
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": {attribute: "id"}
			// Scoped to the project (2026-07-30), not global. A project revision
			// branch copies its agents, so the parent revision and its draft
			// necessarily hold same-handled agents at once -- a global unique
			// handle makes that impossible. It is also what the publish diff
			// already assumes: diffSources identifies resources across revisions
			// by kind + handle, which only works if a handle can repeat across
			// revisions. Widening a unique constraint keeps every currently
			// valid dataset valid.
			"unique_handle_per_project": {
				fields: [{attribute: "project_id"}, {attribute: "handle", modifiers: ["LOWERCASE"]}]
				predicate: "handle != '' AND deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			agent_id: {goType: "[]uint64", ident: "agentID", storeIdent: "id"}
			tenant_id:  schema.TenantFilterField
			project_id: schema.ProjectFilterField
			handle: {goType: "string"}
			status: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["handle", "name"]
		byValue: ["agent_id", "project_id", "handle", "status"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read agent"
			run: description:    "Run agent"
			update: description: "Update agent"
			delete: description: "Delete agent"
		}
	}

	service: {
		// Builders of a project create it in their draft (build on the project).
		projectBuild: true

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		genAccessController: true

		extraServices: false

		undelete: false

		customBodyOps: ["lookup", "search", "create", "update"]

		customFunctions: []

		hooks: {
			beforeDelete: true
		}
	}

	refs: {
		items: [
			{path: "Behavior.KnowledgeBases", kind:       "KindKnowledgeBase", reason:      "ReasonAgentKnowledgeBase", iter: "sliceID"},
			{path: "Execution.Model.LLMProviderID", kind: "KindLlmProvider", reason:        "ReasonAgentLlmProvider"},
		]
		extended: true
	}

	// Envoy stays omitted -- revisited 2026-07-30, after trying the opposite.
	//
	// Un-omitting looks like the way to make a revision branch copy agents:
	// envoy exists to rewire references across an ID remap, which is the whole
	// problem a branch copy has to solve. It does not work here. Scope
	// resolution is generated for compose only (getScopeNodes is a stub outside
	// compose), so a project-scoped decode silently reads every agent in the
	// store; and the system component generates no matchup at all, so an encode
	// has no defined create-vs-update behaviour to rely on.
	//
	// CORRECTION (2026-07-30): this comment previously cited "matchupAgents in
	// system/envoy/store_encode.gen.go" as proof a copy would move its source.
	// No such function exists -- that mechanism is compose's (matchupModules)
	// and was never verified against agents.
	//
	// Both are fixable only by generating real scope support for system
	// resources, which rewrites the encode path of every system type -- far too
	// much blast radius for a branch-copy fix. The branch copies agents by hand
	// instead; see system/service/project_revision.go.
	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for agent by ID

						It also returns deleted agents.
						"""
				}, {
					// Project-scoped to match unique_handle_per_project above --
					// a bare handle no longer identifies one agent. Safe to
					// change: nothing outside generated store code called the
					// global LookupAgentByHandle.
					fields: ["project_id", "handle"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: """
						searches for agent by project and handle

						It returns only valid agents (not deleted)
						"""
				},
			]
		}
	}
}
