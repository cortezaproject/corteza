package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A file or web page a knowledge base searches. Its text is split into
// knowledge passages when it is added or refreshed. Who may see or change a
// source is decided by its knowledge base; a source has no permissions of its
// own. A knowledge base's records are searched live, from its context, and
// have no source rows.
knowledge_source: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen: true
	}

	model: {
		ident: "knowledge_sources"
		attributes: {
			id:         schema.IdField & {json: "knowledgeSourceID,string"}
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField & {json: {field: "projectID", string: true}}
			knowledge_base_id: {
				ident:      "knowledgeBaseID"
				goType:     "uint64"
				storeIdent: "rel_knowledge_base"
				dal: {type: "Ref", refModelResType: "corteza::system:knowledge-base"}
				json: {field: "knowledgeBaseID", string: true}
			}
			// "file" or "url".
			kind: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			title: {
				goType: "string"
				dal: {type: "Text", length: 512}
			}
			// The uploaded file, for a file source.
			attachment_id: {
				ident:      "attachmentID"
				goType:     "uint64"
				storeIdent: "rel_attachment"
				dal: {type: "Ref", refModelResType: "corteza::system:attachment", default: 0}
				json: {field: "attachmentID", string: true, omitEmpty: true}
			}
			// The page's address, for a URL source.
			url: {
				expIdent: "URL"
				goType: "string"
				dal: {type: "Text", length: 2048}
				json: {field: "url", omitEmpty: true}
			}
			// "pending", "ready" or "failed".
			status: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// Why the last indexing failed.
			error: {
				goType: "string"
				dal: {type: "Text", length: 1024}
				json: {field: "error", omitEmpty: true}
			}
			// How many passages the source was split into.
			passages: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			// A hash of the text last indexed; a refresh that finds the same
			// text keeps its passages.
			content_hash: {
				goType: "string"
				dal: {type: "Text", length: 64}
				json: {field: "contentHash", omitEmpty: true}
			}
			indexed_at: schema.SortableTimestampNilField & {json: {field: "indexedAt", omitEmpty: true}}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {json: {field: "createdBy", string: true}}
			updated_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": {attribute: "id"}
			"knowledge_base": {fields: [{attribute: "knowledge_base_id"}]}
		}
	}

	filter: {
		struct: {
			knowledge_source_id: {goType: "[]uint64", ident: "knowledgeSourceID", storeIdent: "id"}
			knowledge_base_id: {goType: "[]uint64", ident: "knowledgeBaseID", storeIdent: "rel_knowledge_base"}
			attachment_id: {goType: "uint64", ident: "attachmentID", storeIdent: "rel_attachment"}
		}
		byValue: ["knowledge_source_id", "knowledge_base_id", "attachment_id"]
	}

	envoy: {omit: true}

	store: {
		api: {
			lookups: [
				{fields: ["id"], description: "searches for a knowledge source by ID"},
			]
		}
	}
}
