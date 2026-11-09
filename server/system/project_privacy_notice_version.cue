package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_privacy_notice_versionDefs: {
	// Everything on a notice version that is not a filterable column.
	ProjectPrivacyNoticeVersionMeta: {name: "ProjectPrivacyNoticeVersionMeta", fields: [
		// The keys of the notice contents the author ticked as covered by the
		// text; a reminder, never checked at publish.
		{name: "Checklist", type: "string", slice: true, json: "checklist"},
	]}
}

// A numbered version of a project's privacy notice, on the chain root and
// shared by every version of the project. A version with no publishedAt is
// the draft; the published version with the highest number is the current
// notice end-users accept.
project_privacy_notice_version: {
	features: {
		labels: false
	}

	types: {
		gen: true
		defs: _project_privacy_notice_versionDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				json: {field: "projectID", string: true}
			}
			// 1, 2, 3… in the order the versions were drafted
			number: {
				goType:   "int"
				sortable: true
				dal: {type: "Number", default: 0, meta: {"rdbms:type": "integer"}}
			}
			title: {
				goType: "string"
				dal: {type: "Text", length: 255}
			}
			// Markdown
			body: {
				goType: "string"
				dal: {type: "Text", length: 0}
			}
			meta: {
				type: _project_privacy_notice_versionDefs.ProjectPrivacyNoticeVersionMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			published_at: schema.SortableTimestampNilField
			published_by: {
				schema.AttributeUserRef
				ident:      "publishedBy"
				storeIdent: "rel_published_by"
				json:       "publishedBy,string"
			}
			created_at: schema.SortableTimestampNowField
			created_by: schema.AttributeUserRef & {json: "createdBy,string"}
			updated_at: schema.SortableTimestampNilField
			updated_by: schema.AttributeUserRef & {json: "updatedBy,string"}
		}

		indexes: {
			"primary": {attribute: "id"}
			"unique_project_number": {
				fields: [{attribute: "project_id"}, {attribute: "number"}]
			}
		}
	}

	filter: {
		struct: {
			project_id: schema.ProjectFilterField
		}

		byValue: ["project_id"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: "searches for a privacy notice version by ID"
				}, {
					fields: ["project_id", "number"]
					description: "searches for a privacy notice version of a project by its number"
				},
			]
		}
	}
}
