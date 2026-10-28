package app

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_allFeaturesDisabled: {
	labels: false
	paging: false
	sorting: false
	checkFn: false
}

resources: { [key=_]: {"handle": key, "component": "system", "platform": "corteza" } & schema.#PkgResource } & {
	"rbac-rule": {
		package: {
			ident: "rbac"
			import: "github.com/crusttech/human/server/pkg/rbac"
		}

		ident: "rule"
		identPlural: "rules"
		expIdent: "Rule"

		features: _allFeaturesDisabled


		model: {
			ident: "rbac_rules"
			attributes: {
				role_id:   {
					goType: "uint64",
					ident: "roleID",
					storeIdent: "rel_role"
					dal: { type: "Ref", refModelResType: "corteza::system:role" }
				}
				resource:  {
					dal: { length: 512 }
				}
				operation: {
					dal: { length: 50 }
				}
				access:    {
					goType: "types.Access"
					dal: { type: "Number", meta: { "rdbms:type": "integer" } }
				}
			}

			indexes: {
				"primary": { attributes: [ "role_id", "resource", "operation" ] }
			}
		}

		store: {
			ident: "rbacRule"

			api: {
				functions: [
					{
						expIdent: "TransferRbacRules"
						args: [
							{ident: "src", goType: "uint64"},
							{ident: "dst", goType: "uint64"},
						]
						return: []
					},
				]
			}
		}
	}

	"label": {
		package: {
			ident: "labels"
			import: "github.com/crusttech/human/server/pkg/label/types"
		}

		ident: "label"
		identPlural: "labels"
		expIdent: "Label"

		features: _allFeaturesDisabled

		model: {
			attributes: {
				kind: {
			 		dal: { length: 64 }
				}
				resource_id: {
			 		goType: "uint64",
			 		ident: "resourceID",
			 		storeIdent: "rel_resource"
			 		dal: { type: "ID" }
			 	}
				name: {
			 		ignoreCase: true
			 		dal: { length: 512 }
				}
				value: {
					goType: "types.LabelValue"
			 		dal: { type: "JSON"}
					omitSetter: true
					omitGetter: true
				}
			}

			indexes: {
				"primary": { attributes: ["kind", "resource_id", "name"] }
				"unique_kind_res_name": {
					fields: [
					  { attribute: "kind" },
						{ attribute: "resource_id" },
					 	{ attribute: "name", modifiers: [ "LOWERCASE" ] },
					]

				}
			}
		}

		filter: {
			expIdent: "LabelFilter"
			struct: {
				kind: {}
				rel_resource: { goType: "[]uint64", ident: "resourceID" }
				limit: { goType: "uint" }
			}

			byValue: ["kind" , "rel_resource", ]
		}

		store: {
			api: {
				lookups: [
					{
						fields: ["kind", "resource_id", "name"]
						description: """
							searches for label by kind, resource ID and name
							"""
					},
				]

				functions: [
					{
						expIdent: "DeleteExtraLabels"
						args: [
							{ident: "kind", goType: "string"},
							{ident: "resourceId", goType: "uint64"},
							{ident: "name", goType: "string", spread: true},
						]
						return: []
					},
				]
			}
		}
	}

	"flag": {
		package: {
			ident: "flag"
			import: "github.com/crusttech/human/server/pkg/flag/types"
		}

		ident: "flag"
		identPlural: "flags"
		expIdent: "Flag"

		features: _allFeaturesDisabled

		model: {
			attributes: {
				kind: {
					dal: { length: 64 }
				}
				resource_id: {
					goType: "uint64",
					ident: "resourceID",
					storeIdent: "rel_resource"
					dal: { type: "ID" }
				}
				owned_by:   schema.AttributeUserRef
		  	name:        {
		  		ignoreCase: true
					dal: { length: 512 }
				}
				active: {
					goType: "bool"
					dal: { type: "Boolean" }
				}
			}

			indexes: {
				"primary": { attributes: ["kind", "resource_id", "owned_by", "name"] }
				"unique_kind_res_owner_name": {
					 fields: [
						 { attribute: "kind" },
						 { attribute: "resource_id" },
						 { attribute: "owned_by" },
						 { attribute: "name", modifiers: [ "LOWERCASE" ] },
					 ]
				}
			}
		}

		filter: {
			expIdent: "FlagFilter"
			struct: {
				kind: {}
				resource_id: { goType: "[]uint64",
				ident: "resourceID", storeIdent: "rel_resource" }
				owned_by: { goType: "[]uint64", ident: "ownedBy" }
				name: { goType: "[]string", ident: "name" }
			}

			byValue: ["kind", "resource_id", "owned_by", "name", ]
		}

		store: {
			api: {
				lookups: [
					{
						fields: ["kind", "resource_id", "owned_by", "name"]
						description: """
							searches for flag by kind, resource ID, owner and name
							"""
					},
				]
			}
		}
	}

	"actionlog": {
		package: {
			ident: "actionlog"
			import: "github.com/crusttech/human/server/pkg/actionlog"
		}

		ident: "action"
		identPlural: "action"
		expIdent: "Action"

		features: {
			labels: false
			paging: false
			checkFn: false
		}

		model: {
			ident: "actionlog"
			attributes: {
  			id:        schema.IdField
				timestamp: schema.SortableTimestampField & { storeIdent: "ts" }
				actor_ip_addr: {
					ident: "actorIPAddr"
					dal: { type: "Text", length: 64 }
				}
				actor_id: {
					goType: "uint64",
					ident: "actorID"
					dal: { type: "Ref", refModelResType: "corteza::system:user" }
				}
				agent_id: {
					ident: "agentID"
					expIdent: "AgentID"
					goType: "uint64"
					storeIdent: "rel_agent"
					dal: { type: "ID", default: 0 }
				}
				auth_client_id: {
					ident: "authClientID"
					expIdent: "AuthClientID"
					goType: "uint64"
					storeIdent: "rel_auth_client"
					dal: { type: "ID", default: 0 }
				}
				invoker_id: {
					ident: "invokerID"
					expIdent: "InvokerID"
					goType: "uint64"
					storeIdent: "rel_invoker"
					dal: { type: "ID", default: 0 }
				}
				request_origin: {
					dal: { type: "Text", length: 32 }
				}
				request_id:  {
					ident: "requestID"
					dal: { type: "Text", length: 256 }
				}
				trace_id: {
					ident: "traceID"
					expIdent: "TraceID"
					dal: { type: "Text", length: 256 }
				}
				parent_action_id: {
					ident: "parentActionID"
					expIdent: "ParentActionID"
					goType: "uint64"
					storeIdent: "rel_parent_action"
					dal: { type: "ID", default: 0 }
				}
				resource:  {
					dal: { type: "Text", length: 512 }
				}
				tenant_id: schema.TenantRefField
				project_id: schema.ProjectRefField
				root_project_id: {
					ident: "rootProjectID"
					expIdent: "RootProjectID"
					goType: "uint64"
					storeIdent: "rel_root_project"
					dal: { type: "ID", default: 0 }
				}
				resource_project_id: {
					ident: "resourceProjectID"
					expIdent: "ResourceProjectID"
					goType: "uint64"
					storeIdent: "rel_resource_project"
					dal: { type: "ID", default: 0 }
				}
				resource_revision_id: {
					ident: "resourceRevisionID"
					expIdent: "ResourceRevisionID"
					goType: "uint64"
					storeIdent: "rel_resource_revision"
					dal: { type: "ID", default: 0 }
				}
				action: {
					dal: { type: "Text", length: 64 }
				}
				error: {
					dal: {}
				}
				severity: {
					goType: "types.Severity"
					dal: { type: "Number", default: 0, meta: { "rdbms:type": "integer" } }
				}
				description: {
					dal: {}
				}
				meta:  {
					goType: "types.Meta"
					dal: { type: "JSON", defaultEmptyObject: true }
				}
				delta: {
					goType: "types.Delta"
					dal: { type: "JSON", nullable: true }
				}
				old_state: {
					goType: "types.OldState"
					dal: { type: "JSON", nullable: true }
				}
			}

			indexes: {
				"primary": { attribute: "id" }
				"action": { attribute: "action"}
				"actor_id": { attribute: "actor_id"}
				"rel_resource": { attribute: "resource"}
				"ts": { attribute: "timestamp"}
			}
		}

		filter: {
			expIdent: "Filter"
			struct: {
				from_timestamp: { goType: "*time.Time" }
				to_timestamp: { goType: "*time.Time" }
				before_action_id: { goType: "uint64", ident: "beforeActionID" }
				actor_id: { goType: "[]uint64", ident: "actorID" }
				origin: { storeIdent: "request_origin" }
				trace_id: { ident: "traceID" }
				agent_id: { goType: "uint64", ident: "agentID", storeIdent: "rel_agent" }
				auth_client_id: { goType: "uint64", ident: "authClientID", storeIdent: "rel_auth_client" }
				resource: {}
				tenant_id: schema.TenantFilterField
				project_id: schema.ProjectFilterField
				root_project_id: { goType: "uint64", ident: "rootProjectID", storeIdent: "rel_root_project" }
				resource_project_id: { goType: "uint64", ident: "resourceProjectID", storeIdent: "rel_resource_project" }
				resource_revision_id: { goType: "uint64", ident: "resourceRevisionID", storeIdent: "rel_resource_revision" }
				action: {}
				limit: { goType: "uint" }
			}

			byValue: ["action", "resource", "origin", "trace_id", "agent_id", "auth_client_id", "actor_id", "tenant_id", "project_id", "root_project_id", "resource_project_id", "resource_revision_id" ]
		}

		store: {
			ident: "actionlog"

			api: {
				lookups: [
					{
						fields: ["id"]
						description: """
							searches for action log by ID
							"""
					},
				]

				functions: [
					{
						expIdent: "ActionlogReport"
						args: [ {ident: "rr", goType: "types.ReportRequest"}]
						return: [ "types.ReportRowSet"]
					},
					{
						// newest action on each project, by the project owning the affected resource
						expIdent: "ActionlogLastByResourceProject"
						args: [ {ident: "projectIDs", goType: "[]uint64"}]
						return: [ "types.LastActions"]
					},
				]
			}
		}
	}

	"resource-activity": {
		package: {
			ident: "discovery"
			import: "github.com/crusttech/human/server/discovery/types"
		}

		ident: "resourceActivity"
		identPlural: "resourceActivities"
		expIdent: "ResourceActivity"
		expIdentPlural: "ResourceActivities"

		features: _allFeaturesDisabled

		model: {
			ident: "resource_activity_log"
			attributes: {
				id: schema.IdField
				timestamp: schema.SortableTimestampField & { storeIdent: "ts" }
				resource_type: {
					dal: {}
				}
				resource_action: {
					dal: {}
				}
				resource_id: {
					goType: "uint64",
					ident: "resourceID",
					storeIdent: "rel_resource"
					dal: { type: "ID" }
				}
				meta: {
					goType: "rawJson"
					dal: { type: "JSON", defaultEmptyObject: true }
				}
			}

			indexes: {
				"primary": { attribute: "id" }
				"resource": { attribute: "resource_id" }
			}
		}

		filter: {
			expIdent: "ResourceActivityFilter"
			struct: {
				from_timestamp: { goType: "*time.Time" }
				to_timestamp: { goType: "*time.Time" }
			}
		}

		store: {
			ident: "resourceActivity"

			api: {
				lookups: []
			}
		}
	}
}
