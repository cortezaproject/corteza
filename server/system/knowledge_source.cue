package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A file or web page a knowledge base searches. Its text is split into
// knowledge passages when it is added or refreshed. Who may see or change a
// source is decided by its knowledge base; a source has no permissions of its
// own. A knowledge base's records are searched live, from its context, and
// have no source rows.
_knowledge_sourceDefs: {
	// How the scanned pages or picture of a file were read: by an AI
	// provider, which turns each page into text.
	KnowledgeSourceScan: {name: "KnowledgeSourceScan", fields: [
		// The pages of the file that hold no text, or 1 for a picture.
		{name: "Pages", type: "int", json: "pages"},
		// How many of them were read; fewer than Pages when the cap cut it.
		{name: "PagesRead", type: "int", json: "pagesRead,omitempty"},
		// The name of the provider that read them.
		{name: "ReadBy", type: "string", json: "readBy,omitempty"},
		// The agent whose provider reads them.
		{name: "AgentID", type: "uint64", json: "agentID,string,omitempty"},
	]}
}

knowledge_source: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen:  true
		defs: _knowledge_sourceDefs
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
			// "waiting", "pending", "ready" or "failed".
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
			// The scanned pages or picture an AI provider reads; none for a
			// source with text of its own.
			scan: {
				type: _knowledge_sourceDefs.KnowledgeSourceScan
				ptr:  true
				dal: {type: "JSON", nullable: true}
				omitSetter: true
				omitGetter: true
				json: {field: "scan", omitEmpty: true}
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
