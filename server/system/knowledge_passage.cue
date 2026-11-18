package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A piece of a knowledge source's text, the unit a knowledge search ranks and
// returns. Written when its source is indexed and replaced whole when it is
// indexed again; never edited.
knowledge_passage: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen: true
	}

	model: {
		ident: "knowledge_passages"
		attributes: {
			id:        schema.IdField & {json: "knowledgePassageID,string"}
			tenant_id: schema.TenantRefField
			knowledge_base_id: {
				ident:      "knowledgeBaseID"
				goType:     "uint64"
				storeIdent: "rel_knowledge_base"
				dal: {type: "Ref", refModelResType: "corteza::system:knowledge-base"}
				json: {field: "knowledgeBaseID", string: true}
			}
			source_id: {
				ident:      "sourceID"
				goType:     "uint64"
				storeIdent: "rel_source"
				dal: {type: "Ref", refModelResType: "corteza::system:knowledge-source"}
				json: {field: "sourceID", string: true}
			}
			// The passage's place in its source.
			ordinal: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			// Where the passage sits in its document: "p. 3", a heading, a
			// range of rows.
			ref: {
				goType: "string"
				dal: {type: "Text", length: 512}
				json: {field: "ref", omitEmpty: true}
			}
			heading: {
				goType: "string"
				dal: {type: "Text", length: 512}
				json: {field: "heading", omitEmpty: true}
			}
			text: {
				goType: "string"
				dal: {type: "Text"}
			}
		}

		indexes: {
			"primary": {attribute: "id"}
			"knowledge_base": {fields: [{attribute: "knowledge_base_id"}]}
			"source": {fields: [{attribute: "source_id"}, {attribute: "ordinal"}]}
		}
	}

	filter: {
		struct: {
			knowledge_base_id: {goType: "[]uint64", ident: "knowledgeBaseID", storeIdent: "rel_knowledge_base"}
			source_id: {goType: "[]uint64", ident: "sourceID", storeIdent: "rel_source"}
		}
		byValue: ["knowledge_base_id", "source_id"]
	}

	envoy: {omit: true}

	store: {
		api: {
			lookups: [
				{fields: ["id"], description: "searches for a knowledge passage by ID"},
			]
		}
	}
}
