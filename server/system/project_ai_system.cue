package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_ai_systemDefs: {
			ProjectAiSystemMeta: { name: "ProjectAiSystemMeta", fields: [
				{name: "Short", type: "string", json: "short"},
				{name: "Description", type: "string", json: "description,omitempty"},
				// IntendedPurpose is free prose (EU AI Act Art. 11 / Annex IV
				// technical documentation), so it lives in the JSON meta blob
				// rather than in a column of its own.
				{name: "IntendedPurpose", type: "string", json: "intendedPurpose,omitempty"},
				// Who uses or is affected by the system's output, as written by
				// the project; vulnerable groups named here carry into its risk
				// scenarios.
				{name: "ExpectedEndUsers", type: "string", json: "expectedEndUsers,omitempty"},
				// The answers to the EU AI Act classification questions; the
				// risk class is worked out from them.
				{name: "Classification", type: _project_ai_systemDefs.ProjectAiSystemClassification, ptr: true, json: "classification,omitempty"},
				// What the project records about the system's human oversight
				// (Art. 14), one prose answer per point.
				{name: "Oversight", type: _project_ai_systemDefs.ProjectAiSystemOversight, ptr: true, json: "oversight,omitempty"},
				// What deployers (Art. 13) and the people interacting with the
				// system (Art. 50) are told, one prose answer per point.
				{name: "Transparency", type: _project_ai_systemDefs.ProjectAiSystemTransparency, ptr: true, json: "transparency,omitempty"},
				// The preset icon and palette colour of its tile wherever it is shown.
				{ name: "Icon", type: "string", json: "icon,omitempty" },
				{ name: "Color", type: "string", json: "color,omitempty" },
			]}
			// One answer per classification step, by the step's key. A step
			// left unanswered is empty; a multi-choice step holds every option
			// picked, "none" alone when none applies.
			ProjectAiSystemClassification: { name: "ProjectAiSystemClassification", fields: [
				{name: "AI", type: "string", json: "ai,omitempty"},
				{name: "Excl", type: "string", json: "excl,omitempty"},
				{name: "Prohib", type: "string", slice: true, json: "prohib,omitempty"},
				{name: "Annex1", type: "string", json: "annex1,omitempty"},
				{name: "Annex3", type: "string", json: "annex3,omitempty"},
				{name: "Profiling", type: "string", json: "profiling,omitempty"},
				{name: "Derog", type: "string", json: "derog,omitempty"},
				{name: "Transp", type: "string", slice: true, json: "transp,omitempty"},
				{name: "Role", type: "string", json: "role,omitempty"},
			]}
			// The Art. 14 points, each free prose; an empty one is not yet
			// recorded.
			ProjectAiSystemOversight: { name: "ProjectAiSystemOversight", fields: [
				{name: "Measures", type: "string", json: "measures,omitempty"},
				{name: "Who", type: "string", json: "who,omitempty"},
				{name: "Competence", type: "string", json: "competence,omitempty"},
				{name: "Capacity", type: "string", json: "capacity,omitempty"},
				{name: "Interpret", type: "string", json: "interpret,omitempty"},
				{name: "Stop", type: "string", json: "stop,omitempty"},
				{name: "Override", type: "string", json: "override,omitempty"},
				{name: "Bias", type: "string", json: "bias,omitempty"},
				{name: "TwoPerson", type: "string", json: "twoperson,omitempty"},
			]}
			// The Art. 13(3) instructions-for-use points and the Art. 50
			// notices, each free prose; an empty one is not yet recorded.
			ProjectAiSystemTransparency: { name: "ProjectAiSystemTransparency", fields: [
				{name: "Provider", type: "string", json: "provider,omitempty"},
				{name: "Characteristics", type: "string", json: "characteristics,omitempty"},
				{name: "Risks", type: "string", json: "risks,omitempty"},
				{name: "Metrics", type: "string", json: "metrics,omitempty"},
				{name: "InputData", type: "string", json: "inputdata,omitempty"},
				{name: "OversightInfo", type: "string", json: "oversightinfo,omitempty"},
				{name: "Lifetime", type: "string", json: "lifetime,omitempty"},
				{name: "Logs", type: "string", json: "logs,omitempty"},
				{name: "Disclosure", type: "string", json: "disclosure,omitempty"},
				{name: "Marking", type: "string", json: "marking,omitempty"},
				{name: "Emotion", type: "string", json: "emotion,omitempty"},
			]}
		}

project_ai_system: {
	features: {
		labels:        false
	}

	types: {
		gen: true
		jsonTypesPtr: ["ProjectAiSystemClassification", "ProjectAiSystemOversight", "ProjectAiSystemTransparency"]
		defs: _project_ai_systemDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				// hand-written tag has no omitempty (owning project ref)
				json: {field: "projectID", string: true}
			}
			handle: schema.HandleField
			// EU AI Act Art. 6 risk classification of the AI system:
			// prohibited | high | limited | minimal. Deliberately a plain
			// string column — no DB-level enum constraint — so the vocabulary
			// can follow the regulation without a schema migration.
			risk_class: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			meta: {
				type: _project_ai_systemDefs.ProjectAiSystemMeta
				dal: { type: "JSON", defaultEmptyObject: true }
				omitSetter: true
				omitGetter: true
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": {attribute: "id"}
			"unique_handle_per_project": {
				fields: [{attribute: "project_id"}, {attribute: "handle", modifiers: ["LOWERCASE"]}]
				predicate: "handle != '' AND deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			project_ai_system_id: {goType: "[]uint64", ident: "projectAiSystemID", storeIdent: "id"}
			tenant_id:            schema.TenantFilterField
			project_id:           schema.ProjectFilterField
			project_ids:          {goType: "[]uint64", ident: "projectIDs", storeIdent: "rel_project"}
			handle:               {goType: "string"}
			risk_class:           {goType: "string"}
			deleted:              {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["handle"]
		byValue: ["project_ai_system_id", "project_id", "project_ids", "handle", "risk_class"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:               "Read AI system"
			update: description:             "Update AI system"
			delete: description:             "Delete AI system"
			// the members of an AI system are project RESOURCES, not people
			"resources.manage": description: "Manage AI system resources"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices: false

		customFunctions: [
			{
				name: "MemberList"
				cap:  "read"
				args: [{name: "projectAiSystemID", goType: "uint64"}]
				results: [
					{name: "set", goType: "types.ProjectAiSystemEntrySet"},
					{name: "err", goType: "error"},
				]
			},
			{
				name: "MemberAdd"
				cap:  "write"
				args: [
					{name: "projectAiSystemID", goType: "uint64"},
					{name: "resourceRef", goType: "string"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
			{
				name: "MemberRemove"
				cap:  "write"
				args: [
					{name: "projectAiSystemID", goType: "uint64"},
					{name: "resourceRef", goType: "string"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
		]


		// Editors of Govern › AI Systems write it in a project draft.
		projectSections: ["govern.aiSystems"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		omitUpdateFields: ["handle"]

		hooks: {
			beforeCreate: true
			beforeUpdate: true
			beforeDelete: true
		}
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: "searches for AI system by ID"
				},
				{
					fields: ["project_id", "handle"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: "searches for AI system by project and handle; returns only non-deleted"
				},
			]
		}
	}
}
