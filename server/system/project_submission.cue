package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_submissionDefs: {
	// Everything on a submission that is not a filterable column.
	ProjectSubmissionMeta: {name: "ProjectSubmissionMeta", fields: [
		// What it covers, in a line ("Whole system", "INC-0042").
		{name: "Scope", type: "string", json: "scope,omitempty"},
		// Why it is due when it is ("15 days from awareness").
		{name: "DueNote", type: "string", json: "dueNote,omitempty"},
		// The report as last generated: its sections and rows, each answer as
		// the project held it then.
		{name: "Sections", slice: true, type: _project_submissionDefs.ProjectSubmissionSection, json: "sections"},
		// When the report was last generated from the project.
		{name: "GeneratedAt", type: "time.Time", ptr: true, json: "generatedAt,omitempty"},
	]}

	// One section of a generated report.
	ProjectSubmissionSection: {name: "ProjectSubmissionSection", fields: [
		{name: "Title", type: "string", json: "title"},
		// The provision it answers ("Annex IV(1)").
		{name: "LegalRef", type: "string", json: "legalRef"},
		{name: "Rows", slice: true, type: _project_submissionDefs.ProjectSubmissionRow, json: "rows"},
	]}

	// One requirement of a generated report and its answer.
	ProjectSubmissionRow: {name: "ProjectSubmissionRow", fields: [
		{name: "Requirement", type: "string", json: "requirement"},
		// Where the project answers it, as the console names the place
		// ("Govern › AI Systems"); empty when nothing in a project can.
		{name: "Where", type: "string", json: "where,omitempty"},
		// The stage and section the place opens ("govern.aiSystems").
		{name: "Area", type: "string", json: "area,omitempty"},
		// The answer read from the project; empty when it held none.
		{name: "Sourced", type: "string", json: "sourced,omitempty"},
		// The answer a person wrote, kept across regenerations.
		{name: "Written", type: "string", json: "written,omitempty"},
		// Who accepted the written answer, and when; unset until accepted.
		{name: "AcceptedBy", type: "uint64", json: "acceptedBy,string,omitempty"},
		{name: "AcceptedAt", type: "time.Time", ptr: true, json: "acceptedAt,omitempty"},
	]}
}

// A compliance submission: one obligation of a regime (the EU AI Act's
// Annex IV technical documentation, its Art. 73 serious incident report, …)
// reported for one version of a project and one of its AI systems. It
// belongs to the whole revision chain and is never copied on branch: a
// submission is what was reported about the version it names.
project_submission: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_submissionDefs
	}

	model: {
		attributes: {
			id:        schema.IdField & {json: "submissionID,string"}
			tenant_id: schema.TenantRefField
			// The chain's root project.
			project_id: schema.ProjectRefField & {
				json: {field: "projectID", string: true}
			}
			// The version it reports on.
			revision_id: {
				ident:      "revisionID"
				expIdent:   "RevisionID"
				goType:     "uint64"
				storeIdent: "rel_revision"
				dal: {type: "ID", default: 0}
				json: {field: "revisionID", string: true}
				sortable: true
			}
			// The AI system it reports on, one of its version's; 0 for none.
			ai_system_id: {
				ident:      "aiSystemID"
				expIdent:   "AiSystemID"
				goType:     "uint64"
				storeIdent: "rel_ai_system"
				dal: {type: "ID", default: 0}
				json: {field: "aiSystemID", string: true}
			}
			// eu_ai_act | iso_42001 | nist_ai_rmf | gdpr
			regime: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// The regime's obligation it answers, by catalogue key ("annex4").
			obligation: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 64}
			}
			// auto | draft | review | submitted | ack | overdue
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// Numbered per chain and regime; shown with the regime's prefix.
			ref_no: {
				ident:    "refNo"
				expIdent: "RefNo"
				goType:   "int"
				sortable: true
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			// The Manage request that opened it; 0 when made by hand.
			request_id: {
				ident:      "requestID"
				expIdent:   "RequestID"
				goType:     "uint64"
				storeIdent: "rel_request"
				dal: {type: "ID", default: 0}
				json: {field: "requestID", string: true}
			}
			due_at:          schema.SortableTimestampNilField
			submitted_at:    schema.SortableTimestampNilField
			acknowledged_at: schema.SortableTimestampNilField
			meta: {
				type: _project_submissionDefs.ProjectSubmissionMeta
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
			"project": {attribute: "project_id"}
		}
	}

	filter: {
		struct: {
			project_submission_id: {goType: "[]uint64", ident: "projectSubmissionID", storeIdent: "id"}
			tenant_id:  schema.TenantFilterField
			project_id: schema.ProjectFilterField
			revision_id: {goType: "uint64", ident: "revisionID", storeIdent: "rel_revision"}
			ai_system_id: {goType: "uint64", ident: "aiSystemID", storeIdent: "rel_ai_system"}
			regime: {goType: "string"}
			obligation: {goType: "string"}
			status: {goType: "[]string"}
			request_id: {goType: "uint64", ident: "requestID", storeIdent: "rel_request"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["project_submission_id", "tenant_id", "project_id", "revision_id", "ai_system_id", "regime", "obligation", "status", "request_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read submission"
			update: description: "Update submission"
			delete: description: "Delete submission"
		}
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for a submission by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
