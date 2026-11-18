package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_knowledge_baseDefs: {
			KnowledgeBaseContext: { name: "KnowledgeBaseContext", fields: [
				{ name: "Namespaces", slice: true, type: _knowledge_baseDefs.KnowledgeBaseNamespaceContext, json: "namespaces" },
			]}
			KnowledgeBaseNamespaceContext: { name: "KnowledgeBaseNamespaceContext", fields: [
				{ name: "NamespaceID", type: "uint64", json: "namespaceID,string" },
				{ name: "ModuleIDs", goType: "KnowledgeBaseIDList", json: "moduleIDs" },
				// The fields of each module whose values a knowledge search
				// reads; a module with none listed is not searched.
				{ name: "Fields", slice: true, type: _knowledge_baseDefs.KnowledgeBaseModuleFields, json: "fields,omitempty" },
			]}
			KnowledgeBaseModuleFields: { name: "KnowledgeBaseModuleFields", fields: [
				{ name: "ModuleID", type: "uint64", json: "moduleID,string" },
				{ name: "Fields", slice: true, type: "string", json: "fields" },
			]}
		}

knowledge_base: {
	features: {
		labels:            true
		labelResourceType: "knowledgeBase"
	}

	types: {
		gen: true
		idLists: ["KnowledgeBaseIDList"]
		defs: _knowledge_baseDefs
	}

	model: {
		attributes: {
			id:     schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			handle: schema.HandleField
			title: {
				goType: "string"
				dal: { length: 512 }
			}
			description: {
				goType: "string"
				dal: { type: "Text" }
				// hand-written tag is `description,omitempty`; convention (plain
				// string) would drop omitempty
				json: { field: "description", omitEmpty: true }
			}
			context: {
				type: _knowledge_baseDefs.KnowledgeBaseContext
				ptr: true
				dal: { type: "JSON", nullable: true }
				omitSetter: true
				omitGetter: true
				// hand-written tag is `context,omitempty`; convention (non
				// ID/ref/time) would drop omitempty
				json: { field: "context", omitEmpty: true }
			}

			// Whether each question an agent is asked is searched in this
			// knowledge base before the agent answers, rather than only when
			// the agent calls its search tool.
			auto_retrieve: {
				goType: "bool"
				dal: {type: "Boolean"}
				json: {field: "autoRetrieve", omitEmpty: true}
			}

			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			// hand-written tag is `createdBy,string` (NO omitempty); the ref
			// convention would emit `createdBy,string,omitempty`
			created_by: schema.AttributeUserRef & { json: { field: "createdBy", "string": true } }
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": { attribute: "id" }
			"unique_handle_per_project": {
				fields: [{attribute: "project_id"}, {attribute: "handle", modifiers: ["LOWERCASE"]}]
				predicate: "handle != '' AND deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			knowledge_base_id: {goType: "[]uint64", ident: "knowledgeBaseID", storeIdent: "id"}
			tenant_id: schema.TenantFilterField
			project_id: schema.ProjectFilterField
			handle: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["handle", "title"]
		byValue: ["knowledge_base_id", "project_id", "handle"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read knowledge base"
			update: description: "Update knowledge base"
			delete: description: "Delete knowledge base"
		}
	}

	refs: {
		extended: true
	}

	service: {
		// Builders of a project create it in their draft (build on the project).
		projectBuild: true

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		extraServices:       false
		genAccessController: true

		undelete: true

		filterProp: "search"

		customBodyOps: ["lookup", "update", "undelete"]

		hooks: {
			beforeCreate: true
			beforeDelete: true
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
						searches for knowledge base by ID

						It also returns deleted knowledge bases.
						"""
				}, {
					fields: ["project_id", "handle"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: """
						searches for knowledge base by project and handle

						It returns only valid knowledge bases (not deleted)
						"""
				},
			]
		}
	}
}
