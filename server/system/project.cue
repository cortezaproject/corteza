package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_projectDefs: {
	ProjectStatus: {name: "ProjectStatus", values: [
				{ident: "ProjectStatusDraft", value:      "draft"},
				{ident: "ProjectStatusActive", value:     "active"},
				{ident: "ProjectStatusPublished", value:  "published"},
				{ident: "ProjectStatusArchived", value:   "archived"},
				{ident: "ProjectStatusSuspended", value:  "suspended"},
				{ident: "ProjectStatusDeprecated", value: "deprecated"},
	]}

	// Where a revision stands in the publish approval cycle. Deliberately a
	// separate axis from ProjectStatus: status says what the revision IS
	// (draft/active/deprecated), approval says whether anyone has agreed to put
	// it live. Until 2026-07-31 the whole cycle lived in a browser ref, so it
	// did not survive a reload, a second user never saw a submitted request,
	// and the server published on confirm=true alone.
	ProjectApprovalStatus: {name: "ProjectApprovalStatus", values: [
					{ident: "ProjectApprovalStatusDraft", value:     "draft"},
					{ident: "ProjectApprovalStatusSubmitted", value: "submitted"},
					{ident: "ProjectApprovalStatusApproved", value:  "approved"},
					{ident: "ProjectApprovalStatusRejected", value:  "rejected"},
	]}

	// The six project roles. organisation-owner is implicit: its holders are
	// the members of the bypass roles and it is never stored as a membership.
	ProjectMemberRole: {name: "ProjectMemberRole", values: [
					{ident: "ProjectMemberRoleOrganisationOwner", value:     "organisation-owner"},
					{ident: "ProjectMemberRoleProjectOwner", value:          "project-owner"},
					{ident: "ProjectMemberRoleBuilder", value:               "builder"},
					{ident: "ProjectMemberRoleGovernanceOwner", value:       "governance-owner"},
					{ident: "ProjectMemberRoleExecutiveAuthority", value:    "executive-authority"},
					{ident: "ProjectMemberRoleDataProtectionOfficer", value: "data-protection-officer"},
	]}

	// What a role may do on an area (a stage or a section of one).
	ProjectCapability: {name: "ProjectCapability", values: [
				{ident: "ProjectCapabilityRead", value:    "read"},
				{ident: "ProjectCapabilityEdit", value:    "edit"},
				{ident: "ProjectCapabilityRequest", value: "request"},
				{ident: "ProjectCapabilityGrant", value:   "grant"},
	]}

	ProjectConfig: {name: "ProjectConfig", fields: [
				{name: "FeatureFlags", goType:     "map[string]bool", json:                      "featureFlags,omitempty"},
				{name: "NamespaceID", type:        "uint64", json:                               "namespaceID,string,omitempty"},
				{name: "ResourceManagement", type: _projectDefs.ProjectResourceManagement, json: "resourceManagement,omitempty"},
				// Bookkeeping for the archive shelf: set when archiving actually
				// took the project's namespace out of service, so unarchiving
				// knows to put it back. A draft revision's namespace is
				// deliberately disabled (see CreateRevision), and unarchiving must
				// not be what switches it on -- the flag is how "restore what
				// archiving turned off" stays distinguishable from "enable".
				// Written by the service only; beforeUpdate keeps a client from
				// sending one.
				{name: "RestoreNamespaceOnUnarchive", type: "bool", json: "restoreNamespaceOnUnarchive,omitempty"},
				// Per-project capability matrices, keyed by role; a role with no
				// entry uses its default. Held on the chain root and written only
				// by the role endpoints.
				{name: "Roles", goType: "map[ProjectMemberRole]ProjectRoleMatrix", json: "roles,omitempty"},
				// When each role's matrix was last changed or reset. Held on the
				// chain root and written only by the role endpoints.
				{name: "RolesChangedAt", goType: "map[ProjectMemberRole]time.Time", json: "rolesChangedAt,omitempty"},
	]}

	ProjectResourceManagement: {name: "ProjectResourceManagement", fields: [
						{name: "AI", goType:          "map[string]any", json:                "ai,omitempty"},
						{name: "Infra", goType:       "map[string]any", json:                "infra,omitempty"},
						{name: "Connections", goType: "[]*ProjectPermittedConnection", json: "connections,omitempty"},
	]}

	ProjectMeta: {name: "ProjectMeta", fields: [
				{name: "Short", type:       "string", json: "short,omitempty"},
				{name: "Description", type: "string", json: "description,omitempty"},
				{name: "Icon", type:        "string", json: "icon,omitempty"},
				{name: "Color", type:       "string", json: "color,omitempty"},
				{name: "Tags", slice:       true, type:     "string", json: "tags,omitempty"},
	]}

	ProjectPermittedConnection: {name: "ProjectPermittedConnection", fields: [
						{name: "ID", type:                  "string", json: "id"},
						{name: "Name", type:                "string", json: "name"},
						{name: "Connector", type:           "string", json: "connector,omitempty"},
						{name: "Type", type:                "string", json: "type,omitempty"},
						{name: "Description", type:         "string", json: "description,omitempty"},
						{name: "ActionIfUnavailable", type: "string", json: "actionIfUnavailable,omitempty"},
						{name: "Replacement", type:         "string", json: "replacement,omitempty"},
						{name: "IsAiSystem", type:          "string", json: "isAiSystem,omitempty"},
	]}
}

project: {
	features: {
		labels:            true
		labelResourceType: "project"
	}

	types: {
		gen:  true
		defs: _projectDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			handle:    schema.HandleField
			status: {
				sortable: true
				type:     _projectDefs.ProjectStatus
				dal: {length: 32}
				omitSetter: true
				omitGetter: true
			}
			config: {
				type: _projectDefs.ProjectConfig
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			meta: {
				type: _projectDefs.ProjectMeta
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
			// Revision chain: root project ID, immediate parent revision, and the
			// revision number. Column names are explicit (root_project_id) and differ
			// from the exported idents; no getters/setters are generated.
			root_project_id: {
				ident:      "projectID"
				expIdent:   "ProjectID"
				goType:     "uint64"
				storeIdent: "root_project_id"
				json:       "rootProjectID,string,omitempty"
				dal: {type: "ID", default: 0}
				omitSetter: true
				omitGetter: true
			}
			parent_revision_id: {
				ident:      "parentRevisionID"
				expIdent:   "ParentRevisionID"
				goType:     "uint64"
				storeIdent: "parent_revision_id"
				json:       "parentRevisionID,string,omitempty"
				dal: {type: "ID", default: 0}
				omitSetter: true
				omitGetter: true
			}
			revision: {
				ident:      "revision"
				expIdent:   "Revision"
				goType:     "int"
				storeIdent: "revision"
				json:       "revision,omitempty"
				dal: {type: "Number", default: 0, precision: 0, scale: 0}
				omitSetter: true
				omitGetter: true
			}
			// Archiving is a shelf state the OWNER controls; status is a lifecycle
			// stage the publish machinery controls. They were one field, which is
			// why a live project could be flipped back to "draft" through a plain
			// update and then have its schema edited underneath its own records --
			// there was no way to let a user write the half they own without
			// exposing the half they do not. Splitting them also makes unarchive
			// answerable: status was never overwritten, so there is nothing to
			// guess at when the project comes back off the shelf.
			archived_at: schema.SortableTimestampNilField

			// Publish approval. Server-owned, exactly like status and for the
			// same reason: it is the gate on going live, so a client that could
			// write it could approve its own revision by sending a field.
			// None of these appear in updateFields below.
			//
			// History is NOT kept here -- one row holds the CURRENT standing of
			// the current cycle, and every transition is written to the action
			// log (requestApproval/grantApproval/rejectApproval), which is where
			// "who approved revision 3, and when" is answered.
			approval_status: {
				type: _projectDefs.ProjectApprovalStatus
				dal: {length: 32}
				omitSetter: true
				omitGetter: true
			}
			// Fingerprint of the deployment plan the approval was granted
			// against -- see approvalFingerprint. Publishing recomputes it and
			// refuses on mismatch, which is how an approval is invalidated by
			// further edits without a single write hook anywhere.
			approval_plan: {
				goType: "string"
				json:   "approvalPlan,omitempty"
				dal: {type: "Text", length: 64}
				omitSetter: true
				omitGetter: true
			}
			// Why it was submitted, granted or (most usefully) rejected. One
			// note per cycle: a decision replaces the request's note, since the
			// decision is what the revision's owner has to act on.
			approval_note: {
				goType: "string"
				json:   "approvalNote,omitempty"
				dal: {type: "Text"}
				omitSetter: true
				omitGetter: true
			}
			// Plain ID rather than schema.AttributeUserRef: the ref type exists
			// for envoy's reference filtering and projects are envoy-omitted, so
			// it would buy nothing and only make the column's type harder to
			// state in the upgrade fix.
			approval_submitted_by: {
				goType: "uint64"
				json:   "approvalSubmittedBy,string,omitempty"
				dal: {type: "ID", default: 0}
				omitSetter: true
				omitGetter: true
			}
			approval_submitted_at: schema.SortableTimestampNilField
			approval_decided_by: {
				goType: "uint64"
				json:   "approvalDecidedBy,string,omitempty"
				dal: {type: "ID", default: 0}
				omitSetter: true
				omitGetter: true
			}
			approval_decided_at: schema.SortableTimestampNilField

			created_at: schema.SortableTimestampNowField
			updated_at:  schema.SortableTimestampNilField
			deleted_at:  schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {
				json: {field: "createdBy", string: true}
			}
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": {attribute: "id"}
			"unique_handle": {
				fields: [{attribute: "handle", modifiers: ["LOWERCASE"]}]
				predicate: "handle != '' AND deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			project_id: {goType: "[]uint64", ident: "projectID", storeIdent: "id"}
			root_project_id: {goType: "uint64", ident: "rootProjectID", storeIdent: "root_project_id"}
			tenant_id: schema.TenantFilterField
			handle: {goType: "string"}
			// Status filtering is real and load-bearing (CreateRevision's
			// one-draft gate is built on it) but it cannot ride byValue: the
			// rdbms template only knows how to compare plain string/uint64
			// fields, and ProjectStatus is a named type, so listing it there
			// emits a "not supported" TODO comment instead of a predicate --
			// which is exactly how the gate came to ask for drafts and match
			// every row in the chain. Handled by the f.Project override in
			// server/store/adapters/rdbms/filter.go, same as heads_only.
			status: {goType: "types.ProjectStatus"}
			// Chain-head filtering: return only the row in each revision chain
			// that no other row points at via parent_revision_id. Not a simple
			// column comparison (it's a NOT IN subquery), so it can't ride the
			// byValue mechanism — handled by the rdbms filter override
			// (f.Project in server/store/adapters/rdbms/filter.go).
			heads_only: {goType: "bool"}

			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
			archived: {goType: "filter.State", storeIdent: "archived_at"}
		}

		query: ["handle", "name"]
		byValue: ["project_id", "root_project_id", "handle"]
		byNilState: ["deleted", "archived"]
	}

	rbac: {
		operations: {
			read: description:             "Read project"
			update: description:           "Update project"
			delete: description:           "Delete project"
			"members.manage": description: "Manage project members"
			// Separate from update: branching and publishing are lifecycle
			// operations on the whole chain, and a governance model that can
			// say "may edit the draft" without also saying "may put it live"
			// needs them to be grantable apart. Until 2026-07-30 neither had
			// ANY check -- CreateRevision and Publish are hand-written (they
			// are not generated CRUD) and called no access controller at all,
			// so any authenticated caller could publish any project.
			revise: description:  "Create a revision of a project"
			publish: description: "Publish a project revision"
			// Creating what a draft is built of — agents, chatbots, knowledge
			// bases, automations, custom apps, end-user roles — in that
			// project, in place of the component-wide create.
			build: description: "Build in a project draft"
		}
	}

	envoy: {
		omit: true
	}

	service: {
		customFunctions: [
			{
				name: "SearchMembers"
				cap:  "read"
				args: [{name: "filter", goType: "types.ProjectMemberFilter"}]
				results: [
					{name: "set", goType: "types.ProjectMemberSet"},
					{name: "f", goType:   "types.ProjectMemberFilter"},
					{name: "err", goType: "error"},
				]
			},
			{
				name: "AddMember"
				cap:  "write"
				args: [{name: "m", goType: "*types.ProjectMember"}]
				results: [
					{name: "res", goType: "*types.ProjectMember"},
					{name: "err", goType: "error"},
				]
			},
			{
				name: "RemoveMember"
				cap:  "write"
				args: [
					{name: "projectID", goType: "uint64"},
					{name: "userID", goType:    "uint64"},
					{name: "role", goType:      "types.ProjectMemberRole"},
				]
				results: [
					{name: "err", goType: "error"},
				]
			},
			{
				name: "ListRoles"
				cap:  "read"
				args: [{name: "projectID", goType: "uint64"}]
				results: [
					{name: "set", goType: "types.ProjectRoleSet"},
					{name: "err", goType: "error"},
				]
			},
			{
				name: "UpdateRole"
				cap:  "write"
				args: [
					{name: "projectID", goType: "uint64"},
					{name: "role", goType:      "types.ProjectMemberRole"},
					{name: "matrix", goType:    "types.ProjectRoleMatrix"},
				]
				results: [
					{name: "res", goType: "*types.ProjectRole"},
					{name: "err", goType: "error"},
				]
			},
			{
				name: "ResetRole"
				cap:  "write"
				args: [
					{name: "projectID", goType: "uint64"},
					{name: "role", goType:      "types.ProjectMemberRole"},
				]
				results: [
					{name: "res", goType: "*types.ProjectRole"},
					{name: "err", goType: "error"},
				]
			},
		]

		// The project struct carries extra revision dependencies (nsSvc/dalSvc/
		// dalConns/recordSvc), so the struct + constructor are hand-written in
		// project.go rather than generated (genConstructor is only safe for
		// dependency-free services).

		// projectServices is hand-written in project.go with all extra deps.

		// Create/delete/undelete delegate to hand-written on<Op> handlers
		// (namespace cascade, member seeding, Tx).  Update uses beforeUpdate.
		// Lookup uses afterLookup for label loading.
		lookup:   true
		create:   true
		update:   true
		delete:   true
		undelete: true

		customBodyOps: ["create", "delete", "undelete"]

		// Explicit list because config/meta carry omitSetter:true (a DAL concern)
		// which would wrongly exclude them from the derived settable list.
		// updated_by is included so beforeUpdate can stamp the caller identity.
		//
		// Status is deliberately NOT settable through the generic update. It is
		// written by CreateRevision and Publish alone; a client that could set
		// it could put a draft live without migrating a single record, or flip
		// a live project to draft and edit its schema out from under its own
		// data. Archiving, the one status change a user legitimately makes, is
		// its own field and its own pair of endpoints.
		//
		// The approval_* fields are absent for the same reason, and it is a
		// sharper one: they ARE the publish gate, so a client that could send
		// approvalStatus could approve its own revision without a second person
		// ever seeing it. They move only through RequestApproval/GrantApproval/
		// RejectApproval.
		updateFields: ["Handle", "Config", "Meta", "UpdatedBy"]

		hooks: {
			afterLookup:  true
			beforeUpdate: true
		}
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for project by ID

						It also returns deleted projects.
						"""
				}, {
					fields: ["handle"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: """
						searches for project by handle

						It returns only valid projects (not deleted)
						"""
				},
			]
		}
	}
}
