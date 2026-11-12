package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_applicationDefs: {
			ApplicationMeta: { name: "ApplicationMeta", fields: [
				{ name: "Description", type: "string", json: "description,omitempty" },
				// The preset icon and palette colour of its tile wherever it is shown.
				{ name: "Icon", type: "string", json: "icon,omitempty" },
				{ name: "Color", type: "string", json: "color,omitempty" },
			]}
			ApplicationUnify: { name: "ApplicationUnify", fields: [
				{ name: "Name", type: "string", json: "name,omitempty" },
				{ name: "Listed", type: "bool", json: "listed" },
				{ name: "Url", type: "string", json: "url" },
				{ name: "Config", type: "string", json: "config" },
				{ name: "Icon", type: "string", json: "icon,omitempty" },
				{ name: "IconID", type: "uint64", json: "iconID,string" },
				{ name: "Logo", type: "string", json: "logo,omitempty" },
				{ name: "LogoID", type: "uint64", json: "logoID,string" },
				// "" or "section" opens a shell section or a link; "custom" opens
				// the application's own HTML source in the sandboxed app view.
				{ name: "Kind", type: "string", json: "kind,omitempty" },
				// The instance-wide home application: `/` opens it on entry for a
				// user who has not picked their own. At most one application holds it.
				{ name: "Home", type: "bool", json: "home,omitempty" },
				// The cap, in KB, on a custom application's HTML source; 0 means
				// the default.
				{ name: "SourceMaxSize", type: "int", json: "sourceMaxSize,omitempty" },
				// The home page group: "build", "run" or "administer"; "" is build.
				{ name: "Group", type: "string", json: "group,omitempty" },
			]}
			// What the app view needs to know about the source without loading
			// it: the launcher payload carries this, never the HTML itself.
			ApplicationSourceMeta: { name: "ApplicationSourceMeta", fields: [
				{ name: "Hash", type: "string", json: "hash,omitempty" },
				{ name: "Size", type: "int", json: "size" },
				{ name: "Namespace", type: "string", json: "namespace,omitempty" },
				{ name: "Modules", goType: "[]string", json: "modules,omitempty" },
				// The declared modules the app may also create and change records in.
				{ name: "Writes", goType: "[]string", json: "writes,omitempty" },
				// The declared modules the app may also delete records from.
				{ name: "Deletes", goType: "[]string", json: "deletes,omitempty" },
				// Origins, beyond cdnjs, the page may load scripts, styles, fonts
				// and images from: exact https origins, set with the page.
				{ name: "Origins", goType: "[]string", json: "origins,omitempty" },
				// Handles of the workflows and TAQs the page may run.
				{ name: "Automations", goType: "[]string", json: "automations,omitempty" },
				// Handles of the chatbots the page may open.
				{ name: "Chatbots", goType: "[]string", json: "chatbots,omitempty" },
				// When the viewer is asked before the app changes records, deletes
				// them or runs automations: once per open page (empty), before
				// every call, or never.
				{ name: "AskWrites", type: "string", json: "askWrites,omitempty" },
				{ name: "AskDeletes", type: "string", json: "askDeletes,omitempty" },
				{ name: "AskAutomations", type: "string", json: "askAutomations,omitempty" },
				// Whether a link in the page opens when clicked; off, links do nothing.
				{ name: "Links", type: "bool", json: "links,omitempty" },
				// Whether the viewer is warned before a link opens another site:
				// always (empty) or never.
				{ name: "AskLinks", type: "string", json: "askLinks,omitempty" },
				// Whether the app opens without the topbar, over the whole window.
				{ name: "Fullscreen", type: "bool", json: "fullscreen,omitempty" },
				// The declaration resolved when the page was stored, so the app
				// view needs no search to find what it names.
				{ name: "NamespaceID", type: "uint64", json: "namespaceID,string,omitempty" },
				{ name: "ModuleIDs", goType: "map[string]string", json: "moduleIDs,omitempty" },
				{ name: "UpdatedAt", type: "time.Time", ptr: true, json: "updatedAt,omitempty" },
				{ name: "UpdatedBy", type: "uint64", json: "updatedBy,string,omitempty" },
			]}
			// Whether anyone with the public link may open a custom app, the user
			// every visitor runs as, and how many calls (and writes among them)
			// one visitor address gets a minute.
			ApplicationPublic: { name: "ApplicationPublic", fields: [
				{ name: "Enabled", type: "bool", json: "enabled" },
				{ name: "RunAs", type: "uint64", json: "runAs,string,omitempty" },
				{ name: "CallsPerMinute", type: "int", json: "callsPerMinute" },
				{ name: "WritesPerMinute", type: "int", json: "writesPerMinute" },
				{ name: "UpdatedAt", type: "time.Time", ptr: true, json: "updatedAt,omitempty" },
				{ name: "UpdatedBy", type: "uint64", json: "updatedBy,string,omitempty" },
			]}
		}

application: {
	types: {
		gen: true
		defs: _applicationDefs
	}

	model: {
		attributes: {
			id: schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			name: {
				sortable: true
				dal: {}
				envoy: {
					identifier: true
				}
			}
			enabled: {
				goType: "bool"
				sortable: true,
				dal: { type: "Boolean", default: true }
			}
			weight: {
				goType: "int",
				sortable: true
				dal: { type: "Number", default: 0, meta: { "rdbms:type": "integer" } }
			}
			meta: {
				type: _applicationDefs.ApplicationMeta
				ptr: true
				dal: { type: "JSON", defaultEmptyObject: true }
				omitSetter: true
				omitGetter: true
				json: { field: "meta", omitEmpty: true }
			}
			unify: {
				type: _applicationDefs.ApplicationUnify
				ptr: true
				dal: { type: "JSON", defaultEmptyObject: true }
				omitSetter: true
				omitGetter: true
				json: { field: "unify", omitEmpty: true }
			}
			// The custom app's HTML. Never serialized with the resource: it is
			// read through its own endpoint so list responses stay small.
			source: {
				dal: { type: "Text" }
				json: "-"
			}
			source_meta: {
				type: _applicationDefs.ApplicationSourceMeta
				ptr: true
				dal: { type: "JSON", defaultEmptyObject: true }
				omitSetter: true
				omitGetter: true
				json: { field: "sourceMeta", omitEmpty: true }
				// An exported document is read back by field name, lowercased;
				// a camel-cased key would export and never import again.
				envoy: { yaml: { identKeyEncode: "sourcemeta" } }
			}
			// Public settings and the key of the public link. Never serialized
			// with the resource, which every user lists, and never exported: the
			// run-as user and the key mean nothing on another instance.
			public: {
				type: _applicationDefs.ApplicationPublic
				ptr: true
				dal: { type: "JSON", defaultEmptyObject: true }
				omitSetter: true
				omitGetter: true
				json: "-"
				envoy: { yaml: { omitEncoder: true } }
			}
			public_key: {
				goType: "string"
				dal: { length: 128 }
				json: "-"
				envoy: { yaml: { omitEncoder: true } }
			}
			owner_id:   {
				schema.AttributeUserRef,
				storeIdent: "rel_owner",
				ident: "ownerID"
				json: { field: "ownerID", string: true }
				envoy: {
					store: {
						omitRefFilter: true
					}
					yaml: {
						identKeyAlias: ["owner"]
					}
				}
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": { attribute: "id" }
			// Global: one key names one application wherever it was given out.
			// A project revision's copy holds none until it is published, when
			// it takes the outgoing application's (swapApplications).
			"unique_public_key": {
				fields: [{ attribute: "public_key" }]
				predicate: "public_key != '' AND deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			tenant_id: schema.TenantFilterField
			project_id: schema.ProjectFilterField
			name: {goType: "string"}
			// not sure about the type of flagged_ids
			flagged_ids: {goType: "[]uint64"}
			flags: {goType: "[]string"}
			inc_flags: {goType: "uint"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["name"]
		byValue: ["name", "project_id"]
		byNilState: ["deleted"]
	}

	features: {
		flags: true
		labelResourceType: "application"
	}

	envoy: {
		yaml: {
			supportMappedInput: true
			mappedField: "Name"
			identKeyAlias: ["applications", "apps"]
		}
		store: {
			handleField: "Name"
			customMatchup: true
		}
	}

	rbac: {
		operations: {
			read:
				description: "Read application"
			access:
				description: "Access application"
			update:
				description: "Update application"
			delete:
				description: "Delete application"
			"source.manage":
				description: "Replace the HTML source of a custom application"
			"public.manage":
				description: "Open a custom application to anyone with its link, and choose who it runs as"
		}
	}

	service: {
		// Builders of a project create it in their draft (build on the project).
		projectBuild: true


		undelete: true

		// A project application is read on any version and changed only on a
		// draft: the guard covers update, delete and undelete, not lookup.
		customBodyOps: ["search", "lookup"]
		guard: true

		customFunctions: [
			{
				name: "Flag"
				cap:  "write"
				args: [
					{name: "app", goType: "*types.Application"},
					{name: "ownedBy", goType: "uint64"},
					{name: "f", goType: "string"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
			{
				name: "Unflag"
				cap:  "write"
				args: [
					{name: "app", goType: "*types.Application"},
					{name: "ownedBy", goType: "uint64"},
					{name: "f", goType: "string"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
			{
				name:   "SetSource"
				cap:    "write"
				action: "SourceSet"
				args: [
					{name: "app", goType: "*types.Application"},
					{name: "source", goType: "string"},
					{name: "meta", goType: "*types.ApplicationSourceMeta"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
			{
				name:   "SetPublic"
				cap:    "write"
				action: "PublicSet"
				args: [
					{name: "app", goType: "*types.Application"},
					{name: "settings", goType: "*types.ApplicationPublic"},
					{name: "regenerate", goType: "bool"},
				]
				results: [
					{name: "out", goType: "*types.Application"},
					{name: "err", goType: "error"},
				]
			},
			{
				name:   "Link"
				cap:    "write"
				action: "Link"
				args: [
					{name: "ID", goType: "uint64"},
					{name: "projectID", goType: "uint64"},
				]
				results: [
					{name: "app", goType: "*types.Application"},
					{name: "err", goType: "error"},
				]
			},
			{
				name:   "Unlink"
				cap:    "write"
				action: "Unlink"
				args: [
					{name: "ID", goType: "uint64"},
				]
				results: [
					{name: "app", goType: "*types.Application"},
					{name: "err", goType: "error"},
				]
			},
			{
				name:   "Reorder"
				cap:    "write"
				action: "Reorder"
				args: [
					{name: "order", goType: "[]uint64"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
		]

		updateFields: ["Name", "Enabled", "Weight"]

		hooks: {
			beforeCreate: true
			beforeUpdate: true
		}
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for role by ID

						It returns role even if deleted or suspended
						"""
				}, {
					fields: ["public_key"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: """
						searches for application by its public link key

						It returns only valid applications (not deleted)
						"""
				},
			]

			functions: [
				{
					expIdent: "ReorderApplications"
					// not sure about the ident
					args: [ {ident: "order", goType: "[]uint64"}]
				},
			]
		}
	}
}
