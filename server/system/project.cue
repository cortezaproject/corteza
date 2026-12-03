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
				// The version's capability matrices, keyed by role; a role with no
				// entry uses its default. Copied when a draft is branched and
				// written only by the role endpoints, on a draft.
				{name: "Roles", goType: "map[ProjectMemberRole]ProjectRoleMatrix", json: "roles,omitempty"},
				// When each role's matrix was last changed or reset on this
				// version. Written only by the role endpoints.
				{name: "RolesChangedAt", goType: "map[ProjectMemberRole]time.Time", json: "rolesChangedAt,omitempty"},
				// Whether Roles holds this version's own matrices; where it is
				// unset, an upgrade copies the chain root's onto the version.
				{name: "RolesPerVersion", goType: "bool", json: "rolesPerVersion,omitempty"},
				// The version's approval gates; nil carries the default set.
				// Written only by the gates endpoint.
				{name: "Gates", goType: "*ProjectGates", json: "gates,omitempty"},
				// Whether the version's own code may not load from cdnjs, the
				// platform's default CDN. Written only by the CDN endpoint.
				{name: "CdnjsOff", type: "bool", json: "cdnjsOff,omitempty"},
	]}

	// Which areas a version gates, and how a gate is signed.
	ProjectGates: {name: "ProjectGates", fields: [
		// Stages; comply is always present.
		{name: "Keys", slice: true, type: "string", json: "keys"},
		// The project role that signs every gate; empty for each gate's own.
		{name: "Signatory", goType: "ProjectMemberRole", json: "signatory,omitempty"},
		// all | two | one
		{name: "Quorum", type: "string", json: "quorum"},
		// The project role that may raise requests; empty for any role with
		// Request approval.
		{name: "Requester", goType: "ProjectMemberRole", json: "requester,omitempty"},
		// required | optional | none: the approver's note at sign-off.
		{name: "Evidence", type: "string", json: "evidence"},
		// change | 90d | never
		{name: "Lapse", type: "string", json: "lapse"},
	]}

	// The sign-off requests raised against a version's gates.
	ProjectApprovals: {name: "ProjectApprovals", fields: [
		{name: "Requests", goType: "[]*ProjectApproval", json: "requests,omitempty"},
	]}

	ProjectApproval: {name: "ProjectApproval", fields: [
		{name: "ID", type: "string", json: "id"},
		{name: "Gate", type: "string", json: "gate"},
		// open | signed | sent-back
		{name: "Status", type: "string", json: "status"},
		{name: "Note", type: "string", json: "note,omitempty"},
		{name: "RequestedBy", type: "uint64", json: "requestedBy,string"},
		{name: "RequestedAt", type: "time.Time", ptr: true, json: "requestedAt,omitempty"},
		// The fingerprint of what the gate covers when the request was
		// raised; a change there moves it.
		{name: "Fingerprint", type: "string", json: "fingerprint,omitempty"},
		// "gate": the fingerprint covers the gate's own area; empty: the
		// whole version, as every request raised before gates had areas.
		{name: "FingerprintScope", type: "string", json: "fingerprintScope,omitempty"},
		{name: "Signatures", goType: "[]*ProjectApprovalSignature", json: "signatures,omitempty"},
		{name: "SignedAt", type: "time.Time", ptr: true, json: "signedAt,omitempty"},
		{name: "SentBackBy", type: "uint64", json: "sentBackBy,string,omitempty"},
		{name: "SentBackAt", type: "time.Time", ptr: true, json: "sentBackAt,omitempty"},
		{name: "SentBackNote", type: "string", json: "sentBackNote,omitempty"},
		// normal | emergency; empty on a request raised before change types,
		// which reads as normal.
		{name: "ChangeType", type: "string", json: "changeType,omitempty"},
		// When a decision is due: the desk's target for the change type,
		// counted from when the request was raised.
		{name: "DecideBy", type: "time.Time", ptr: true, json: "decideBy,omitempty"},
	]}

	// One role's signature on a request.
	ProjectApprovalSignature: {name: "ProjectApprovalSignature", fields: [
		{name: "Role", goType: "ProjectMemberRole", json: "role"},
		{name: "By", type: "uint64", json: "by,string"},
		{name: "At", type: "time.Time", ptr: true, json: "at,omitempty"},
		{name: "Note", type: "string", json: "note,omitempty"},
	]}

	ProjectResourceManagement: {name: "ProjectResourceManagement", fields: [
						{name: "AI", goType:          "*ProjectAIProviders", json:           "ai,omitempty"},
						{name: "Infra", goType:       "*ProjectInfrastructure", json:        "infra,omitempty"},
						{name: "Connections", goType: "[]*ProjectPermittedConnection", json: "connections,omitempty"},
	]}

	// The LLM providers a version's agents may run on, and the one a new
	// agent starts on.
	ProjectAIProviders: {name: "ProjectAIProviders", fields: [
		{name: "Providers", slice: true, type: "string", json: "providers"},
		{name: "Default", type: "string", json: "default,omitempty"},
	]}

	// The infrastructure a version is declared to run on, and where its
	// backups are held.
	ProjectInfrastructure: {name: "ProjectInfrastructure", fields: [
		{name: "Entries", goType: "[]*ProjectInfrastructureEntry", json: "entries"},
		{name: "Backup", type: "bool", json: "backup"},
		{name: "BackupAt", slice: true, type: "string", json: "backupAt"},
	]}

	ProjectInfrastructureEntry: {name: "ProjectInfrastructureEntry", fields: [
		{name: "ID", type: "string", json: "id"},
		{name: "Name", type: "string", json: "name"},
		// Runs the version in production, rather than only holding backups.
		{name: "Production", type: "bool", json: "production"},
		// Run by the project itself rather than as a managed service.
		{name: "SelfHosted", type: "bool", json: "selfHosted"},
		// Where it fails over to, a region or site; empty when none is declared.
		{name: "Failover", type: "string", json: "failover,omitempty"},
	]}

	ProjectMeta: {name: "ProjectMeta", fields: [
				{name: "Short", type:       "string", json: "short,omitempty"},
				{name: "Description", type: "string", json: "description,omitempty"},
				{name: "Icon", type:        "string", json: "icon,omitempty"},
				{name: "Color", type:       "string", json: "color,omitempty"},
				{name: "Tags", slice:       true, type:     "string", json: "tags,omitempty"},
				// What the project works in, e.g. "Procurement · ERP".
				{name: "Domain", type: "string", json: "domain,omitempty"},
				{name: "Privacy", goType: "*ProjectPrivacy", json: "privacy,omitempty"},
				// The written quality management system (EU AI Act Art. 17).
				{name: "Qms", type: "string", json: "qms,omitempty"},
				// When and by whom the QMS text last changed; set by the server.
				{name: "QmsUpdatedAt", type: "time.Time", ptr: true, json: "qmsUpdatedAt,omitempty"},
				{name: "QmsUpdatedBy", type: "uint64", json: "qmsUpdatedBy,string,omitempty"},
	]}

	// The project's standing under the GDPR and its Data Protection Officer,
	// picked from the members holding that role, with the contact details
	// Art. 37(7) has published.
	ProjectPrivacy: {name: "ProjectPrivacy", fields: [
		{name: "GdprRole", type: "string", json: "gdprRole,omitempty"},
		{name: "DpoUserID", type: "uint64", json: "dpoUserID,string,omitempty"},
		{name: "DpoEmail", type: "string", json: "dpoEmail,omitempty"},
		{name: "DpoPhone", type: "string", json: "dpoPhone,omitempty"},
		{name: "DpoAddress", type: "string", json: "dpoAddress,omitempty"},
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

			// Gate sign-off requests. Server-owned: they ARE the publish gate,
			// so none of it is in updateFields; the gate endpoints alone write
			// it, and every transition is in the action log.
			approvals: {
				type: _projectDefs.ProjectApprovals
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}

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
			"root_project": {
				fields: [{attribute: "root_project_id"}]
				predicate: "deleted_at IS NULL"
			}
			"parent_revision": {
				fields: [{attribute: "parent_revision_id"}]
				predicate: "deleted_at IS NULL"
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
			export: description:           "Export project as a package"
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
		customFunctionImports: ["\"time\""]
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
					{name: "updatedAt", goType: "*time.Time"},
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
		// Approvals are absent for the same reason, and it is a sharper one:
		// they ARE the publish gate, so a client that could send them could
		// sign its own version without a second person ever seeing it.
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
