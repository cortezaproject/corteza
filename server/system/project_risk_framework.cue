package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_risk_frameworkDefs: {
	// A custom risk framework's vocabulary and UI copy. The built-in
	// fundamental-rights framework is not a row: it is the implicit framework
	// with handle "rights".
	ProjectRiskFrameworkMeta: {name: "ProjectRiskFrameworkMeta", fields: [
		{name: "Short", type: "string", json: "short,omitempty"},
		{name: "Subtitle", type: "string", json: "subtitle,omitempty"},
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
		{name: "Chapters", slice: true, type: "string", json: "chapters,omitempty"},
		{name: "Values", slice: true, type: _project_risk_frameworkDefs.ProjectRiskFrameworkValue, json: "values,omitempty"},
		{name: "Parties", slice: true, type: "string", json: "parties,omitempty"},
		{name: "Groups", slice: true, type: _project_risk_frameworkDefs.ProjectRiskFrameworkGroup, json: "groups,omitempty"},
		{name: "TriggersHarm", slice: true, type: _project_risk_frameworkDefs.ProjectRiskFrameworkOption, json: "triggersHarm,omitempty"},
		{name: "VectorsHarm", slice: true, type: _project_risk_frameworkDefs.ProjectRiskFrameworkOption, json: "vectorsHarm,omitempty"},
		{name: "TriggersBenefit", slice: true, type: _project_risk_frameworkDefs.ProjectRiskFrameworkOption, json: "triggersBenefit,omitempty"},
		{name: "VectorsBenefit", slice: true, type: _project_risk_frameworkDefs.ProjectRiskFrameworkOption, json: "vectorsBenefit,omitempty"},
		{name: "FramingHarm", type: "string", json: "framingHarm,omitempty"},
		{name: "FramingBenefit", type: "string", json: "framingBenefit,omitempty"},
		// Per-framework UI copy (valuesTitle, partiesLabel, groupsNote, ...).
		{name: "Labels", goType: "map[string]string", json: "labels,omitempty"},
	]}

	// One value the framework protects, grouped under a chapter.
	ProjectRiskFrameworkValue: {name: "ProjectRiskFrameworkValue", fields: [
		{name: "Chapter", type: "string", json: "chapter,omitempty"},
		{name: "Label", type: "string", json: "label,omitempty"},
		{name: "Ref", type: "string", json: "ref,omitempty"},
	]}

	// One priority group of people.
	ProjectRiskFrameworkGroup: {name: "ProjectRiskFrameworkGroup", fields: [
		{name: "Label", type: "string", json: "label,omitempty"},
		{name: "Note", type: "string", json: "note,omitempty"},
	]}

	// One selectable trigger or vector.
	ProjectRiskFrameworkOption: {name: "ProjectRiskFrameworkOption", fields: [
		{name: "Label", type: "string", json: "label,omitempty"},
		{name: "Blurb", type: "string", json: "blurb,omitempty"},
		{name: "Icon", type: "string", json: "icon,omitempty"},
	]}
}

project_risk_framework: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_risk_frameworkDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				// hand-written tag has no omitempty (owning project ref)
				json: {field: "projectID", string: true}
			}
			// What a FRIA scenario's meta.framework names; "rights" is reserved
			// for the built-in framework.
			handle: schema.HandleField
			name: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			meta: {
				type: _project_risk_frameworkDefs.ProjectRiskFrameworkMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {json: "createdBy,string"}
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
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
			project_risk_framework_id: {goType: "[]uint64", ident: "projectRiskFrameworkID", storeIdent: "id"}
			tenant_id:                 schema.TenantFilterField
			project_id:                schema.ProjectFilterField
			handle:                    {goType: "string"}
			deleted:                   {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["name"]
		byValue: ["project_risk_framework_id", "project_id", "handle"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read risk framework"
			update: description: "Update risk framework"
			delete: description: "Delete risk framework"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of its section write it in a project draft.
		projectSections: ["context.riskScenarios", "govern.riskScenarios"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Handle", "Name", "UpdatedBy"]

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
					description: """
						searches for risk framework by ID

						It also returns deleted risk frameworks.
						"""
				},
				{
					fields: ["project_id", "handle"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: "searches for risk framework by project and handle; returns only non-deleted"
				},
			]
		}
	}
}
