package rdbms

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	automationType "github.com/crusttech/human/server/automation/types"
	composeType "github.com/crusttech/human/server/compose/types"
	discoveryType "github.com/crusttech/human/server/discovery/types"
	federationType "github.com/crusttech/human/server/federation/types"
	actionlogType "github.com/crusttech/human/server/pkg/actionlog"
	flagType "github.com/crusttech/human/server/pkg/flag/types"
	labelsType "github.com/crusttech/human/server/pkg/label/types"
	rbacType "github.com/crusttech/human/server/pkg/rbac"
	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
)

var (
	// actionlogTable represents actionlogs store table
	//
	// This value is auto-generated
	actionlogTable = goqu.T("actionlog")

	// actionlogSelectQuery assembles select query for fetching actionlogs
	//
	// This function is auto-generated
	actionlogSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"ts",
			"actor_ip_addr",
			"actor_id",
			"rel_agent",
			"rel_auth_client",
			"rel_invoker",
			"request_origin",
			"request_id",
			"trace_id",
			"rel_parent_action",
			"resource",
			"rel_tenant",
			"rel_project",
			"rel_root_project",
			"rel_resource_project",
			"rel_resource_revision",
			"action",
			"error",
			"severity",
			"description",
			"meta",
			"delta",
			"old_state",
		).From(actionlogTable)
	}

	// actionlogInsertQuery assembles query inserting actionlogs
	//
	// This function is auto-generated
	actionlogInsertQuery = func(d goqu.DialectWrapper, res *actionlogType.Action) *goqu.InsertDataset {
		return d.Insert(actionlogTable).
			Rows(goqu.Record{
				"id":                    res.ID,
				"ts":                    res.Timestamp,
				"actor_ip_addr":         res.ActorIPAddr,
				"actor_id":              res.ActorID,
				"rel_agent":             res.AgentID,
				"rel_auth_client":       res.AuthClientID,
				"rel_invoker":           res.InvokerID,
				"request_origin":        res.RequestOrigin,
				"request_id":            res.RequestID,
				"trace_id":              res.TraceID,
				"rel_parent_action":     res.ParentActionID,
				"resource":              res.Resource,
				"rel_tenant":            res.TenantID,
				"rel_project":           res.ProjectID,
				"rel_root_project":      res.RootProjectID,
				"rel_resource_project":  res.ResourceProjectID,
				"rel_resource_revision": res.ResourceRevisionID,
				"action":                res.Action,
				"error":                 res.Error,
				"severity":              res.Severity,
				"description":           res.Description,
				"meta":                  res.Meta,
				"delta":                 res.Delta,
				"old_state":             res.OldState,
			})
	}

	// actionlogUpsertQuery assembles (insert+on-conflict) query for replacing actionlogs
	//
	// This function is auto-generated
	actionlogUpsertQuery = func(d goqu.DialectWrapper, res *actionlogType.Action) *goqu.InsertDataset {
		var target = `,id`

		return actionlogInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"ts":                    res.Timestamp,
						"actor_ip_addr":         res.ActorIPAddr,
						"actor_id":              res.ActorID,
						"rel_agent":             res.AgentID,
						"rel_auth_client":       res.AuthClientID,
						"rel_invoker":           res.InvokerID,
						"request_origin":        res.RequestOrigin,
						"request_id":            res.RequestID,
						"trace_id":              res.TraceID,
						"rel_parent_action":     res.ParentActionID,
						"resource":              res.Resource,
						"rel_tenant":            res.TenantID,
						"rel_project":           res.ProjectID,
						"rel_root_project":      res.RootProjectID,
						"rel_resource_project":  res.ResourceProjectID,
						"rel_resource_revision": res.ResourceRevisionID,
						"action":                res.Action,
						"error":                 res.Error,
						"severity":              res.Severity,
						"description":           res.Description,
						"meta":                  res.Meta,
						"delta":                 res.Delta,
						"old_state":             res.OldState,
					},
				),
			)
	}

	// actionlogUpdateQuery assembles query for updating actionlogs
	//
	// This function is auto-generated
	actionlogUpdateQuery = func(d goqu.DialectWrapper, res *actionlogType.Action) *goqu.UpdateDataset {
		return d.Update(actionlogTable).
			Set(goqu.Record{
				"ts":                    res.Timestamp,
				"actor_ip_addr":         res.ActorIPAddr,
				"actor_id":              res.ActorID,
				"rel_agent":             res.AgentID,
				"rel_auth_client":       res.AuthClientID,
				"rel_invoker":           res.InvokerID,
				"request_origin":        res.RequestOrigin,
				"request_id":            res.RequestID,
				"trace_id":              res.TraceID,
				"rel_parent_action":     res.ParentActionID,
				"resource":              res.Resource,
				"rel_tenant":            res.TenantID,
				"rel_project":           res.ProjectID,
				"rel_root_project":      res.RootProjectID,
				"rel_resource_project":  res.ResourceProjectID,
				"rel_resource_revision": res.ResourceRevisionID,
				"action":                res.Action,
				"error":                 res.Error,
				"severity":              res.Severity,
				"description":           res.Description,
				"meta":                  res.Meta,
				"delta":                 res.Delta,
				"old_state":             res.OldState,
			}).
			Where(actionlogPrimaryKeys(res))
	}

	// actionlogDeleteQuery assembles delete query for removing actionlogs
	//
	// This function is auto-generated
	actionlogDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(actionlogTable).Where(ee...)
	}

	// actionlogDeleteQuery assembles delete query for removing actionlogs
	//
	// This function is auto-generated
	actionlogTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(actionlogTable)
	}

	// actionlogPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	actionlogPrimaryKeys = func(res *actionlogType.Action) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// agentTable represents agents store table
	//
	// This value is auto-generated
	agentTable = goqu.T("agents")

	// agentSelectQuery assembles select query for fetching agents
	//
	// This function is auto-generated
	agentSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"status",
			"revision",
			"meta",
			"behavior",
			"execution",
			"access",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(agentTable)
	}

	// agentInsertQuery assembles query inserting agents
	//
	// This function is auto-generated
	agentInsertQuery = func(d goqu.DialectWrapper, res *systemType.Agent) *goqu.InsertDataset {
		return d.Insert(agentTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"status":      res.Status,
				"revision":    res.Revision,
				"meta":        res.Meta,
				"behavior":    res.Behavior,
				"execution":   res.Execution,
				"access":      res.Access,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// agentUpsertQuery assembles (insert+on-conflict) query for replacing agents
	//
	// This function is auto-generated
	agentUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Agent) *goqu.InsertDataset {
		var target = `,id`

		return agentInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"handle":      res.Handle,
						"status":      res.Status,
						"revision":    res.Revision,
						"meta":        res.Meta,
						"behavior":    res.Behavior,
						"execution":   res.Execution,
						"access":      res.Access,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// agentUpdateQuery assembles query for updating agents
	//
	// This function is auto-generated
	agentUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Agent) *goqu.UpdateDataset {
		return d.Update(agentTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"status":      res.Status,
				"revision":    res.Revision,
				"meta":        res.Meta,
				"behavior":    res.Behavior,
				"execution":   res.Execution,
				"access":      res.Access,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(agentPrimaryKeys(res))
	}

	// agentDeleteQuery assembles delete query for removing agents
	//
	// This function is auto-generated
	agentDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(agentTable).Where(ee...)
	}

	// agentDeleteQuery assembles delete query for removing agents
	//
	// This function is auto-generated
	agentTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(agentTable)
	}

	// agentPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	agentPrimaryKeys = func(res *systemType.Agent) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// aiConversationTable represents aiConversations store table
	//
	// This value is auto-generated
	aiConversationTable = goqu.T("ai_conversations")

	// aiConversationSelectQuery assembles select query for fetching aiConversations
	//
	// This function is auto-generated
	aiConversationSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_agent",
			"messages",
			"system_prompt",
			"title",
			"token_count",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(aiConversationTable)
	}

	// aiConversationInsertQuery assembles query inserting aiConversations
	//
	// This function is auto-generated
	aiConversationInsertQuery = func(d goqu.DialectWrapper, res *systemType.AiConversation) *goqu.InsertDataset {
		return d.Insert(aiConversationTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_agent":     res.AgentID,
				"messages":      res.Messages,
				"system_prompt": res.SystemPrompt,
				"title":         res.Title,
				"token_count":   res.TokenCount,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// aiConversationUpsertQuery assembles (insert+on-conflict) query for replacing aiConversations
	//
	// This function is auto-generated
	aiConversationUpsertQuery = func(d goqu.DialectWrapper, res *systemType.AiConversation) *goqu.InsertDataset {
		var target = `,id`

		return aiConversationInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"rel_agent":     res.AgentID,
						"messages":      res.Messages,
						"system_prompt": res.SystemPrompt,
						"title":         res.Title,
						"token_count":   res.TokenCount,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// aiConversationUpdateQuery assembles query for updating aiConversations
	//
	// This function is auto-generated
	aiConversationUpdateQuery = func(d goqu.DialectWrapper, res *systemType.AiConversation) *goqu.UpdateDataset {
		return d.Update(aiConversationTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_agent":     res.AgentID,
				"messages":      res.Messages,
				"system_prompt": res.SystemPrompt,
				"title":         res.Title,
				"token_count":   res.TokenCount,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(aiConversationPrimaryKeys(res))
	}

	// aiConversationDeleteQuery assembles delete query for removing aiConversations
	//
	// This function is auto-generated
	aiConversationDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(aiConversationTable).Where(ee...)
	}

	// aiConversationDeleteQuery assembles delete query for removing aiConversations
	//
	// This function is auto-generated
	aiConversationTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(aiConversationTable)
	}

	// aiConversationPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	aiConversationPrimaryKeys = func(res *systemType.AiConversation) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// apigwFilterTable represents apigwFilters store table
	//
	// This value is auto-generated
	apigwFilterTable = goqu.T("apigw_filters")

	// apigwFilterSelectQuery assembles select query for fetching apigwFilters
	//
	// This function is auto-generated
	apigwFilterSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_route",
			"weight",
			"kind",
			"ref",
			"enabled",
			"params",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(apigwFilterTable)
	}

	// apigwFilterInsertQuery assembles query inserting apigwFilters
	//
	// This function is auto-generated
	apigwFilterInsertQuery = func(d goqu.DialectWrapper, res *systemType.ApigwFilter) *goqu.InsertDataset {
		return d.Insert(apigwFilterTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"rel_route":   res.Route,
				"weight":      res.Weight,
				"kind":        res.Kind,
				"ref":         res.Ref,
				"enabled":     res.Enabled,
				"params":      res.Params,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// apigwFilterUpsertQuery assembles (insert+on-conflict) query for replacing apigwFilters
	//
	// This function is auto-generated
	apigwFilterUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ApigwFilter) *goqu.InsertDataset {
		var target = `,id`

		return apigwFilterInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"rel_route":   res.Route,
						"weight":      res.Weight,
						"kind":        res.Kind,
						"ref":         res.Ref,
						"enabled":     res.Enabled,
						"params":      res.Params,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// apigwFilterUpdateQuery assembles query for updating apigwFilters
	//
	// This function is auto-generated
	apigwFilterUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ApigwFilter) *goqu.UpdateDataset {
		return d.Update(apigwFilterTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"rel_route":   res.Route,
				"weight":      res.Weight,
				"kind":        res.Kind,
				"ref":         res.Ref,
				"enabled":     res.Enabled,
				"params":      res.Params,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(apigwFilterPrimaryKeys(res))
	}

	// apigwFilterDeleteQuery assembles delete query for removing apigwFilters
	//
	// This function is auto-generated
	apigwFilterDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(apigwFilterTable).Where(ee...)
	}

	// apigwFilterDeleteQuery assembles delete query for removing apigwFilters
	//
	// This function is auto-generated
	apigwFilterTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(apigwFilterTable)
	}

	// apigwFilterPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	apigwFilterPrimaryKeys = func(res *systemType.ApigwFilter) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// apigwRouteTable represents apigwRoutes store table
	//
	// This value is auto-generated
	apigwRouteTable = goqu.T("apigw_routes")

	// apigwRouteSelectQuery assembles select query for fetching apigwRoutes
	//
	// This function is auto-generated
	apigwRouteSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"endpoint",
			"method",
			"enabled",
			"meta",
			"rel_group",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(apigwRouteTable)
	}

	// apigwRouteInsertQuery assembles query inserting apigwRoutes
	//
	// This function is auto-generated
	apigwRouteInsertQuery = func(d goqu.DialectWrapper, res *systemType.ApigwRoute) *goqu.InsertDataset {
		return d.Insert(apigwRouteTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"endpoint":    res.Endpoint,
				"method":      res.Method,
				"enabled":     res.Enabled,
				"meta":        res.Meta,
				"rel_group":   res.Group,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// apigwRouteUpsertQuery assembles (insert+on-conflict) query for replacing apigwRoutes
	//
	// This function is auto-generated
	apigwRouteUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ApigwRoute) *goqu.InsertDataset {
		var target = `,id`

		return apigwRouteInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"endpoint":    res.Endpoint,
						"method":      res.Method,
						"enabled":     res.Enabled,
						"meta":        res.Meta,
						"rel_group":   res.Group,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// apigwRouteUpdateQuery assembles query for updating apigwRoutes
	//
	// This function is auto-generated
	apigwRouteUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ApigwRoute) *goqu.UpdateDataset {
		return d.Update(apigwRouteTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"endpoint":    res.Endpoint,
				"method":      res.Method,
				"enabled":     res.Enabled,
				"meta":        res.Meta,
				"rel_group":   res.Group,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(apigwRoutePrimaryKeys(res))
	}

	// apigwRouteDeleteQuery assembles delete query for removing apigwRoutes
	//
	// This function is auto-generated
	apigwRouteDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(apigwRouteTable).Where(ee...)
	}

	// apigwRouteDeleteQuery assembles delete query for removing apigwRoutes
	//
	// This function is auto-generated
	apigwRouteTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(apigwRouteTable)
	}

	// apigwRoutePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	apigwRoutePrimaryKeys = func(res *systemType.ApigwRoute) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// applicationTable represents applications store table
	//
	// This value is auto-generated
	applicationTable = goqu.T("applications")

	// applicationSelectQuery assembles select query for fetching applications
	//
	// This function is auto-generated
	applicationSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"enabled",
			"weight",
			"meta",
			"unify",
			"source",
			"source_meta",
			"public",
			"public_key",
			"rel_owner",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(applicationTable)
	}

	// applicationInsertQuery assembles query inserting applications
	//
	// This function is auto-generated
	applicationInsertQuery = func(d goqu.DialectWrapper, res *systemType.Application) *goqu.InsertDataset {
		return d.Insert(applicationTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"enabled":     res.Enabled,
				"weight":      res.Weight,
				"meta":        jsonOrEmpty(res.Meta),
				"unify":       jsonOrEmpty(res.Unify),
				"source":      res.Source,
				"source_meta": jsonOrEmpty(res.SourceMeta),
				"public":      jsonOrEmpty(res.Public),
				"public_key":  res.PublicKey,
				"rel_owner":   res.OwnerID,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			})
	}

	// applicationUpsertQuery assembles (insert+on-conflict) query for replacing applications
	//
	// This function is auto-generated
	applicationUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Application) *goqu.InsertDataset {
		var target = `,id`

		return applicationInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"name":        res.Name,
						"enabled":     res.Enabled,
						"weight":      res.Weight,
						"meta":        jsonOrEmpty(res.Meta),
						"unify":       jsonOrEmpty(res.Unify),
						"source":      res.Source,
						"source_meta": jsonOrEmpty(res.SourceMeta),
						"public":      jsonOrEmpty(res.Public),
						"public_key":  res.PublicKey,
						"rel_owner":   res.OwnerID,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
					},
				),
			)
	}

	// applicationUpdateQuery assembles query for updating applications
	//
	// This function is auto-generated
	applicationUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Application) *goqu.UpdateDataset {
		return d.Update(applicationTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"enabled":     res.Enabled,
				"weight":      res.Weight,
				"meta":        jsonOrEmpty(res.Meta),
				"unify":       jsonOrEmpty(res.Unify),
				"source":      res.Source,
				"source_meta": jsonOrEmpty(res.SourceMeta),
				"public":      jsonOrEmpty(res.Public),
				"public_key":  res.PublicKey,
				"rel_owner":   res.OwnerID,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			}).
			Where(applicationPrimaryKeys(res))
	}

	// applicationDeleteQuery assembles delete query for removing applications
	//
	// This function is auto-generated
	applicationDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(applicationTable).Where(ee...)
	}

	// applicationDeleteQuery assembles delete query for removing applications
	//
	// This function is auto-generated
	applicationTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(applicationTable)
	}

	// applicationPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	applicationPrimaryKeys = func(res *systemType.Application) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// attachmentTable represents attachments store table
	//
	// This value is auto-generated
	attachmentTable = goqu.T("attachments")

	// attachmentSelectQuery assembles select query for fetching attachments
	//
	// This function is auto-generated
	attachmentSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_owner",
			"kind",
			"url",
			"preview_url",
			"name",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(attachmentTable)
	}

	// attachmentInsertQuery assembles query inserting attachments
	//
	// This function is auto-generated
	attachmentInsertQuery = func(d goqu.DialectWrapper, res *systemType.Attachment) *goqu.InsertDataset {
		return d.Insert(attachmentTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"rel_owner":   res.OwnerID,
				"kind":        res.Kind,
				"url":         res.Url,
				"preview_url": res.PreviewUrl,
				"name":        res.Name,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			})
	}

	// attachmentUpsertQuery assembles (insert+on-conflict) query for replacing attachments
	//
	// This function is auto-generated
	attachmentUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Attachment) *goqu.InsertDataset {
		var target = `,id`

		return attachmentInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"rel_owner":   res.OwnerID,
						"kind":        res.Kind,
						"url":         res.Url,
						"preview_url": res.PreviewUrl,
						"name":        res.Name,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
					},
				),
			)
	}

	// attachmentUpdateQuery assembles query for updating attachments
	//
	// This function is auto-generated
	attachmentUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Attachment) *goqu.UpdateDataset {
		return d.Update(attachmentTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"rel_owner":   res.OwnerID,
				"kind":        res.Kind,
				"url":         res.Url,
				"preview_url": res.PreviewUrl,
				"name":        res.Name,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			}).
			Where(attachmentPrimaryKeys(res))
	}

	// attachmentDeleteQuery assembles delete query for removing attachments
	//
	// This function is auto-generated
	attachmentDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(attachmentTable).Where(ee...)
	}

	// attachmentDeleteQuery assembles delete query for removing attachments
	//
	// This function is auto-generated
	attachmentTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(attachmentTable)
	}

	// attachmentPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	attachmentPrimaryKeys = func(res *systemType.Attachment) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// authClientTable represents authClients store table
	//
	// This value is auto-generated
	authClientTable = goqu.T("auth_clients")

	// authClientSelectQuery assembles select query for fetching authClients
	//
	// This function is auto-generated
	authClientSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"meta",
			"secret",
			"scope",
			"valid_grant",
			"redirect_uri",
			"enabled",
			"trusted",
			"valid_from",
			"expires_at",
			"security",
			"owned_by",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(authClientTable)
	}

	// authClientInsertQuery assembles query inserting authClients
	//
	// This function is auto-generated
	authClientInsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthClient) *goqu.InsertDataset {
		return d.Insert(authClientTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"handle":       res.Handle,
				"meta":         jsonOrEmpty(res.Meta),
				"secret":       res.Secret,
				"scope":        res.Scope,
				"valid_grant":  res.ValidGrant,
				"redirect_uri": res.RedirectURI,
				"enabled":      res.Enabled,
				"trusted":      res.Trusted,
				"valid_from":   res.ValidFrom,
				"expires_at":   res.ExpiresAt,
				"security":     jsonOrEmpty(res.Security),
				"owned_by":     res.OwnedBy,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			})
	}

	// authClientUpsertQuery assembles (insert+on-conflict) query for replacing authClients
	//
	// This function is auto-generated
	authClientUpsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthClient) *goqu.InsertDataset {
		var target = `,id`

		return authClientInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":   res.TenantID,
						"rel_project":  res.ProjectID,
						"handle":       res.Handle,
						"meta":         jsonOrEmpty(res.Meta),
						"secret":       res.Secret,
						"scope":        res.Scope,
						"valid_grant":  res.ValidGrant,
						"redirect_uri": res.RedirectURI,
						"enabled":      res.Enabled,
						"trusted":      res.Trusted,
						"valid_from":   res.ValidFrom,
						"expires_at":   res.ExpiresAt,
						"security":     jsonOrEmpty(res.Security),
						"owned_by":     res.OwnedBy,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
						"created_by":   res.CreatedBy,
						"updated_by":   res.UpdatedBy,
						"deleted_by":   res.DeletedBy,
					},
				),
			)
	}

	// authClientUpdateQuery assembles query for updating authClients
	//
	// This function is auto-generated
	authClientUpdateQuery = func(d goqu.DialectWrapper, res *systemType.AuthClient) *goqu.UpdateDataset {
		return d.Update(authClientTable).
			Set(goqu.Record{
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"handle":       res.Handle,
				"meta":         jsonOrEmpty(res.Meta),
				"secret":       res.Secret,
				"scope":        res.Scope,
				"valid_grant":  res.ValidGrant,
				"redirect_uri": res.RedirectURI,
				"enabled":      res.Enabled,
				"trusted":      res.Trusted,
				"valid_from":   res.ValidFrom,
				"expires_at":   res.ExpiresAt,
				"security":     jsonOrEmpty(res.Security),
				"owned_by":     res.OwnedBy,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			}).
			Where(authClientPrimaryKeys(res))
	}

	// authClientDeleteQuery assembles delete query for removing authClients
	//
	// This function is auto-generated
	authClientDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(authClientTable).Where(ee...)
	}

	// authClientDeleteQuery assembles delete query for removing authClients
	//
	// This function is auto-generated
	authClientTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(authClientTable)
	}

	// authClientPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	authClientPrimaryKeys = func(res *systemType.AuthClient) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// authConfirmedClientTable represents authConfirmedClients store table
	//
	// This value is auto-generated
	authConfirmedClientTable = goqu.T("auth_confirmed_clients")

	// authConfirmedClientSelectQuery assembles select query for fetching authConfirmedClients
	//
	// This function is auto-generated
	authConfirmedClientSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_user",
			"rel_client",
			"confirmed_at",
		).From(authConfirmedClientTable)
	}

	// authConfirmedClientInsertQuery assembles query inserting authConfirmedClients
	//
	// This function is auto-generated
	authConfirmedClientInsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthConfirmedClient) *goqu.InsertDataset {
		return d.Insert(authConfirmedClientTable).
			Rows(goqu.Record{
				"rel_user":     res.UserID,
				"rel_client":   res.ClientID,
				"confirmed_at": res.ConfirmedAt,
			})
	}

	// authConfirmedClientUpsertQuery assembles (insert+on-conflict) query for replacing authConfirmedClients
	//
	// This function is auto-generated
	authConfirmedClientUpsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthConfirmedClient) *goqu.InsertDataset {
		var target = `,rel_user,rel_client`

		return authConfirmedClientInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"confirmed_at": res.ConfirmedAt,
					},
				),
			)
	}

	// authConfirmedClientUpdateQuery assembles query for updating authConfirmedClients
	//
	// This function is auto-generated
	authConfirmedClientUpdateQuery = func(d goqu.DialectWrapper, res *systemType.AuthConfirmedClient) *goqu.UpdateDataset {
		return d.Update(authConfirmedClientTable).
			Set(goqu.Record{
				"confirmed_at": res.ConfirmedAt,
			}).
			Where(authConfirmedClientPrimaryKeys(res))
	}

	// authConfirmedClientDeleteQuery assembles delete query for removing authConfirmedClients
	//
	// This function is auto-generated
	authConfirmedClientDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(authConfirmedClientTable).Where(ee...)
	}

	// authConfirmedClientDeleteQuery assembles delete query for removing authConfirmedClients
	//
	// This function is auto-generated
	authConfirmedClientTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(authConfirmedClientTable)
	}

	// authConfirmedClientPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	authConfirmedClientPrimaryKeys = func(res *systemType.AuthConfirmedClient) goqu.Ex {
		return goqu.Ex{
			"rel_user":   res.UserID,
			"rel_client": res.ClientID,
		}
	}

	// authOa2tokenTable represents authOa2tokens store table
	//
	// This value is auto-generated
	authOa2tokenTable = goqu.T("auth_oa2tokens")

	// authOa2tokenSelectQuery assembles select query for fetching authOa2tokens
	//
	// This function is auto-generated
	authOa2tokenSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"code",
			"access",
			"refresh",
			"data",
			"remote_addr",
			"user_agent",
			"rel_client",
			"rel_user",
			"created_at",
			"expires_at",
		).From(authOa2tokenTable)
	}

	// authOa2tokenInsertQuery assembles query inserting authOa2tokens
	//
	// This function is auto-generated
	authOa2tokenInsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthOa2token) *goqu.InsertDataset {
		return d.Insert(authOa2tokenTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"code":        res.Code,
				"access":      res.Access,
				"refresh":     res.Refresh,
				"data":        res.Data,
				"remote_addr": res.RemoteAddr,
				"user_agent":  res.UserAgent,
				"rel_client":  res.ClientID,
				"rel_user":    res.UserID,
				"created_at":  res.CreatedAt,
				"expires_at":  res.ExpiresAt,
			})
	}

	// authOa2tokenUpsertQuery assembles (insert+on-conflict) query for replacing authOa2tokens
	//
	// This function is auto-generated
	authOa2tokenUpsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthOa2token) *goqu.InsertDataset {
		var target = `,id`

		return authOa2tokenInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"code":        res.Code,
						"access":      res.Access,
						"refresh":     res.Refresh,
						"data":        res.Data,
						"remote_addr": res.RemoteAddr,
						"user_agent":  res.UserAgent,
						"rel_client":  res.ClientID,
						"rel_user":    res.UserID,
						"created_at":  res.CreatedAt,
						"expires_at":  res.ExpiresAt,
					},
				),
			)
	}

	// authOa2tokenUpdateQuery assembles query for updating authOa2tokens
	//
	// This function is auto-generated
	authOa2tokenUpdateQuery = func(d goqu.DialectWrapper, res *systemType.AuthOa2token) *goqu.UpdateDataset {
		return d.Update(authOa2tokenTable).
			Set(goqu.Record{
				"code":        res.Code,
				"access":      res.Access,
				"refresh":     res.Refresh,
				"data":        res.Data,
				"remote_addr": res.RemoteAddr,
				"user_agent":  res.UserAgent,
				"rel_client":  res.ClientID,
				"rel_user":    res.UserID,
				"created_at":  res.CreatedAt,
				"expires_at":  res.ExpiresAt,
			}).
			Where(authOa2tokenPrimaryKeys(res))
	}

	// authOa2tokenDeleteQuery assembles delete query for removing authOa2tokens
	//
	// This function is auto-generated
	authOa2tokenDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(authOa2tokenTable).Where(ee...)
	}

	// authOa2tokenDeleteQuery assembles delete query for removing authOa2tokens
	//
	// This function is auto-generated
	authOa2tokenTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(authOa2tokenTable)
	}

	// authOa2tokenPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	authOa2tokenPrimaryKeys = func(res *systemType.AuthOa2token) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// authSessionTable represents authSessions store table
	//
	// This value is auto-generated
	authSessionTable = goqu.T("auth_sessions")

	// authSessionSelectQuery assembles select query for fetching authSessions
	//
	// This function is auto-generated
	authSessionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"data",
			"rel_user",
			"remote_addr",
			"user_agent",
			"expires_at",
			"created_at",
		).From(authSessionTable)
	}

	// authSessionInsertQuery assembles query inserting authSessions
	//
	// This function is auto-generated
	authSessionInsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthSession) *goqu.InsertDataset {
		return d.Insert(authSessionTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"data":        res.Data,
				"rel_user":    res.UserID,
				"remote_addr": res.RemoteAddr,
				"user_agent":  res.UserAgent,
				"expires_at":  res.ExpiresAt,
				"created_at":  res.CreatedAt,
			})
	}

	// authSessionUpsertQuery assembles (insert+on-conflict) query for replacing authSessions
	//
	// This function is auto-generated
	authSessionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.AuthSession) *goqu.InsertDataset {
		var target = `,id`

		return authSessionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"data":        res.Data,
						"rel_user":    res.UserID,
						"remote_addr": res.RemoteAddr,
						"user_agent":  res.UserAgent,
						"expires_at":  res.ExpiresAt,
						"created_at":  res.CreatedAt,
					},
				),
			)
	}

	// authSessionUpdateQuery assembles query for updating authSessions
	//
	// This function is auto-generated
	authSessionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.AuthSession) *goqu.UpdateDataset {
		return d.Update(authSessionTable).
			Set(goqu.Record{
				"data":        res.Data,
				"rel_user":    res.UserID,
				"remote_addr": res.RemoteAddr,
				"user_agent":  res.UserAgent,
				"expires_at":  res.ExpiresAt,
				"created_at":  res.CreatedAt,
			}).
			Where(authSessionPrimaryKeys(res))
	}

	// authSessionDeleteQuery assembles delete query for removing authSessions
	//
	// This function is auto-generated
	authSessionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(authSessionTable).Where(ee...)
	}

	// authSessionDeleteQuery assembles delete query for removing authSessions
	//
	// This function is auto-generated
	authSessionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(authSessionTable)
	}

	// authSessionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	authSessionPrimaryKeys = func(res *systemType.AuthSession) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// automationNgAutomationTable represents automationNgAutomations store table
	//
	// This value is auto-generated
	automationNgAutomationTable = goqu.T("ng_automations")

	// automationNgAutomationSelectQuery assembles select query for fetching automationNgAutomations
	//
	// This function is auto-generated
	automationNgAutomationSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"meta",
			"enabled",
			"keep_sessions",
			"scope",
			"triggers",
			"steps",
			"paths",
			"issues",
			"run_as",
			"owned_by",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(automationNgAutomationTable)
	}

	// automationNgAutomationInsertQuery assembles query inserting automationNgAutomations
	//
	// This function is auto-generated
	automationNgAutomationInsertQuery = func(d goqu.DialectWrapper, res *automationType.NgAutomation) *goqu.InsertDataset {
		return d.Insert(automationNgAutomationTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"handle":        res.Handle,
				"meta":          jsonOrEmpty(res.Meta),
				"enabled":       res.Enabled,
				"keep_sessions": res.KeepSessions,
				"scope":         jsonOrEmpty(res.Scope),
				"triggers":      res.Triggers,
				"steps":         res.Steps,
				"paths":         res.Paths,
				"issues":        res.Issues,
				"run_as":        res.RunAs,
				"owned_by":      res.OwnedBy,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// automationNgAutomationUpsertQuery assembles (insert+on-conflict) query for replacing automationNgAutomations
	//
	// This function is auto-generated
	automationNgAutomationUpsertQuery = func(d goqu.DialectWrapper, res *automationType.NgAutomation) *goqu.InsertDataset {
		var target = `,id`

		return automationNgAutomationInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"handle":        res.Handle,
						"meta":          jsonOrEmpty(res.Meta),
						"enabled":       res.Enabled,
						"keep_sessions": res.KeepSessions,
						"scope":         jsonOrEmpty(res.Scope),
						"triggers":      res.Triggers,
						"steps":         res.Steps,
						"paths":         res.Paths,
						"issues":        res.Issues,
						"run_as":        res.RunAs,
						"owned_by":      res.OwnedBy,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// automationNgAutomationUpdateQuery assembles query for updating automationNgAutomations
	//
	// This function is auto-generated
	automationNgAutomationUpdateQuery = func(d goqu.DialectWrapper, res *automationType.NgAutomation) *goqu.UpdateDataset {
		return d.Update(automationNgAutomationTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"handle":        res.Handle,
				"meta":          jsonOrEmpty(res.Meta),
				"enabled":       res.Enabled,
				"keep_sessions": res.KeepSessions,
				"scope":         jsonOrEmpty(res.Scope),
				"triggers":      res.Triggers,
				"steps":         res.Steps,
				"paths":         res.Paths,
				"issues":        res.Issues,
				"run_as":        res.RunAs,
				"owned_by":      res.OwnedBy,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(automationNgAutomationPrimaryKeys(res))
	}

	// automationNgAutomationDeleteQuery assembles delete query for removing automationNgAutomations
	//
	// This function is auto-generated
	automationNgAutomationDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(automationNgAutomationTable).Where(ee...)
	}

	// automationNgAutomationDeleteQuery assembles delete query for removing automationNgAutomations
	//
	// This function is auto-generated
	automationNgAutomationTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(automationNgAutomationTable)
	}

	// automationNgAutomationPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	automationNgAutomationPrimaryKeys = func(res *automationType.NgAutomation) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// automationNgExecutionTable represents automationNgExecutions store table
	//
	// This value is auto-generated
	automationNgExecutionTable = goqu.T("automation_ng_executions")

	// automationNgExecutionSelectQuery assembles select query for fetching automationNgExecutions
	//
	// This function is auto-generated
	automationNgExecutionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_automation",
			"revision",
			"status",
			"event_type",
			"resource_type",
			"entry_point",
			"trace_id",
			"stacktrace",
			"created_by",
			"created_at",
			"updated_at",
			"completed_at",
			"purge_at",
			"error",
		).From(automationNgExecutionTable)
	}

	// automationNgExecutionInsertQuery assembles query inserting automationNgExecutions
	//
	// This function is auto-generated
	automationNgExecutionInsertQuery = func(d goqu.DialectWrapper, res *automationType.NgExecution) *goqu.InsertDataset {
		return d.Insert(automationNgExecutionTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_automation": res.AutomationID,
				"revision":       res.Revision,
				"status":         res.Status,
				"event_type":     res.EventType,
				"resource_type":  res.ResourceType,
				"entry_point":    res.EntryPoint,
				"trace_id":       res.TraceID,
				"stacktrace":     res.Stacktrace,
				"created_by":     res.CreatedBy,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"completed_at":   res.CompletedAt,
				"purge_at":       res.PurgeAt,
				"error":          res.Error,
			})
	}

	// automationNgExecutionUpsertQuery assembles (insert+on-conflict) query for replacing automationNgExecutions
	//
	// This function is auto-generated
	automationNgExecutionUpsertQuery = func(d goqu.DialectWrapper, res *automationType.NgExecution) *goqu.InsertDataset {
		var target = `,id`

		return automationNgExecutionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":     res.TenantID,
						"rel_project":    res.ProjectID,
						"rel_automation": res.AutomationID,
						"revision":       res.Revision,
						"status":         res.Status,
						"event_type":     res.EventType,
						"resource_type":  res.ResourceType,
						"entry_point":    res.EntryPoint,
						"trace_id":       res.TraceID,
						"stacktrace":     res.Stacktrace,
						"created_by":     res.CreatedBy,
						"created_at":     res.CreatedAt,
						"updated_at":     res.UpdatedAt,
						"completed_at":   res.CompletedAt,
						"purge_at":       res.PurgeAt,
						"error":          res.Error,
					},
				),
			)
	}

	// automationNgExecutionUpdateQuery assembles query for updating automationNgExecutions
	//
	// This function is auto-generated
	automationNgExecutionUpdateQuery = func(d goqu.DialectWrapper, res *automationType.NgExecution) *goqu.UpdateDataset {
		return d.Update(automationNgExecutionTable).
			Set(goqu.Record{
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_automation": res.AutomationID,
				"revision":       res.Revision,
				"status":         res.Status,
				"event_type":     res.EventType,
				"resource_type":  res.ResourceType,
				"entry_point":    res.EntryPoint,
				"trace_id":       res.TraceID,
				"stacktrace":     res.Stacktrace,
				"created_by":     res.CreatedBy,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"completed_at":   res.CompletedAt,
				"purge_at":       res.PurgeAt,
				"error":          res.Error,
			}).
			Where(automationNgExecutionPrimaryKeys(res))
	}

	// automationNgExecutionDeleteQuery assembles delete query for removing automationNgExecutions
	//
	// This function is auto-generated
	automationNgExecutionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(automationNgExecutionTable).Where(ee...)
	}

	// automationNgExecutionDeleteQuery assembles delete query for removing automationNgExecutions
	//
	// This function is auto-generated
	automationNgExecutionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(automationNgExecutionTable)
	}

	// automationNgExecutionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	automationNgExecutionPrimaryKeys = func(res *automationType.NgExecution) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// automationScriptRunTable represents automationScriptRuns store table
	//
	// This value is auto-generated
	automationScriptRunTable = goqu.T("automation_script_runs")

	// automationScriptRunSelectQuery assembles select query for fetching automationScriptRuns
	//
	// This function is auto-generated
	automationScriptRunSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_project",
			"script",
			"label",
			"kind",
			"status",
			"event_type",
			"resource_type",
			"trace_id",
			"run_as",
			"logs",
			"result",
			"error",
			"stack",
			"created_by",
			"created_at",
			"completed_at",
			"purge_at",
		).From(automationScriptRunTable)
	}

	// automationScriptRunInsertQuery assembles query inserting automationScriptRuns
	//
	// This function is auto-generated
	automationScriptRunInsertQuery = func(d goqu.DialectWrapper, res *automationType.ScriptRun) *goqu.InsertDataset {
		return d.Insert(automationScriptRunTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_project":   res.ProjectID,
				"script":        res.Script,
				"label":         res.Label,
				"kind":          res.Kind,
				"status":        res.Status,
				"event_type":    res.EventType,
				"resource_type": res.ResourceType,
				"trace_id":      res.TraceID,
				"run_as":        res.RunAs,
				"logs":          res.Logs,
				"result":        res.Result,
				"error":         res.Error,
				"stack":         res.Stack,
				"created_by":    res.CreatedBy,
				"created_at":    res.CreatedAt,
				"completed_at":  res.CompletedAt,
				"purge_at":      res.PurgeAt,
			})
	}

	// automationScriptRunUpsertQuery assembles (insert+on-conflict) query for replacing automationScriptRuns
	//
	// This function is auto-generated
	automationScriptRunUpsertQuery = func(d goqu.DialectWrapper, res *automationType.ScriptRun) *goqu.InsertDataset {
		var target = `,id`

		return automationScriptRunInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_project":   res.ProjectID,
						"script":        res.Script,
						"label":         res.Label,
						"kind":          res.Kind,
						"status":        res.Status,
						"event_type":    res.EventType,
						"resource_type": res.ResourceType,
						"trace_id":      res.TraceID,
						"run_as":        res.RunAs,
						"logs":          res.Logs,
						"result":        res.Result,
						"error":         res.Error,
						"stack":         res.Stack,
						"created_by":    res.CreatedBy,
						"created_at":    res.CreatedAt,
						"completed_at":  res.CompletedAt,
						"purge_at":      res.PurgeAt,
					},
				),
			)
	}

	// automationScriptRunUpdateQuery assembles query for updating automationScriptRuns
	//
	// This function is auto-generated
	automationScriptRunUpdateQuery = func(d goqu.DialectWrapper, res *automationType.ScriptRun) *goqu.UpdateDataset {
		return d.Update(automationScriptRunTable).
			Set(goqu.Record{
				"rel_project":   res.ProjectID,
				"script":        res.Script,
				"label":         res.Label,
				"kind":          res.Kind,
				"status":        res.Status,
				"event_type":    res.EventType,
				"resource_type": res.ResourceType,
				"trace_id":      res.TraceID,
				"run_as":        res.RunAs,
				"logs":          res.Logs,
				"result":        res.Result,
				"error":         res.Error,
				"stack":         res.Stack,
				"created_by":    res.CreatedBy,
				"created_at":    res.CreatedAt,
				"completed_at":  res.CompletedAt,
				"purge_at":      res.PurgeAt,
			}).
			Where(automationScriptRunPrimaryKeys(res))
	}

	// automationScriptRunDeleteQuery assembles delete query for removing automationScriptRuns
	//
	// This function is auto-generated
	automationScriptRunDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(automationScriptRunTable).Where(ee...)
	}

	// automationScriptRunDeleteQuery assembles delete query for removing automationScriptRuns
	//
	// This function is auto-generated
	automationScriptRunTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(automationScriptRunTable)
	}

	// automationScriptRunPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	automationScriptRunPrimaryKeys = func(res *automationType.ScriptRun) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// automationSessionTable represents automationSessions store table
	//
	// This value is auto-generated
	automationSessionTable = goqu.T("automation_sessions")

	// automationSessionSelectQuery assembles select query for fetching automationSessions
	//
	// This function is auto-generated
	automationSessionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_workflow",
			"status",
			"event_type",
			"resource_type",
			"trace_id",
			"input",
			"output",
			"stacktrace",
			"created_by",
			"created_at",
			"purge_at",
			"suspended_at",
			"completed_at",
			"error",
		).From(automationSessionTable)
	}

	// automationSessionInsertQuery assembles query inserting automationSessions
	//
	// This function is auto-generated
	automationSessionInsertQuery = func(d goqu.DialectWrapper, res *automationType.Session) *goqu.InsertDataset {
		return d.Insert(automationSessionTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_workflow":  res.WorkflowID,
				"status":        res.Status,
				"event_type":    res.EventType,
				"resource_type": res.ResourceType,
				"trace_id":      res.TraceID,
				"input":         jsonOrEmpty(res.Input),
				"output":        jsonOrEmpty(res.Output),
				"stacktrace":    res.Stacktrace,
				"created_by":    res.CreatedBy,
				"created_at":    res.CreatedAt,
				"purge_at":      res.PurgeAt,
				"suspended_at":  res.SuspendedAt,
				"completed_at":  res.CompletedAt,
				"error":         res.Error,
			})
	}

	// automationSessionUpsertQuery assembles (insert+on-conflict) query for replacing automationSessions
	//
	// This function is auto-generated
	automationSessionUpsertQuery = func(d goqu.DialectWrapper, res *automationType.Session) *goqu.InsertDataset {
		var target = `,id`

		return automationSessionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"rel_workflow":  res.WorkflowID,
						"status":        res.Status,
						"event_type":    res.EventType,
						"resource_type": res.ResourceType,
						"trace_id":      res.TraceID,
						"input":         jsonOrEmpty(res.Input),
						"output":        jsonOrEmpty(res.Output),
						"stacktrace":    res.Stacktrace,
						"created_by":    res.CreatedBy,
						"created_at":    res.CreatedAt,
						"purge_at":      res.PurgeAt,
						"suspended_at":  res.SuspendedAt,
						"completed_at":  res.CompletedAt,
						"error":         res.Error,
					},
				),
			)
	}

	// automationSessionUpdateQuery assembles query for updating automationSessions
	//
	// This function is auto-generated
	automationSessionUpdateQuery = func(d goqu.DialectWrapper, res *automationType.Session) *goqu.UpdateDataset {
		return d.Update(automationSessionTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_workflow":  res.WorkflowID,
				"status":        res.Status,
				"event_type":    res.EventType,
				"resource_type": res.ResourceType,
				"trace_id":      res.TraceID,
				"input":         jsonOrEmpty(res.Input),
				"output":        jsonOrEmpty(res.Output),
				"stacktrace":    res.Stacktrace,
				"created_by":    res.CreatedBy,
				"created_at":    res.CreatedAt,
				"purge_at":      res.PurgeAt,
				"suspended_at":  res.SuspendedAt,
				"completed_at":  res.CompletedAt,
				"error":         res.Error,
			}).
			Where(automationSessionPrimaryKeys(res))
	}

	// automationSessionDeleteQuery assembles delete query for removing automationSessions
	//
	// This function is auto-generated
	automationSessionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(automationSessionTable).Where(ee...)
	}

	// automationSessionDeleteQuery assembles delete query for removing automationSessions
	//
	// This function is auto-generated
	automationSessionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(automationSessionTable)
	}

	// automationSessionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	automationSessionPrimaryKeys = func(res *automationType.Session) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// automationTriggerTable represents automationTriggers store table
	//
	// This value is auto-generated
	automationTriggerTable = goqu.T("automation_triggers")

	// automationTriggerSelectQuery assembles select query for fetching automationTriggers
	//
	// This function is auto-generated
	automationTriggerSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_workflow",
			"rel_step",
			"enabled",
			"meta",
			"resource_type",
			"event_type",
			"constraints",
			"input",
			"owned_by",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(automationTriggerTable)
	}

	// automationTriggerInsertQuery assembles query inserting automationTriggers
	//
	// This function is auto-generated
	automationTriggerInsertQuery = func(d goqu.DialectWrapper, res *automationType.Trigger) *goqu.InsertDataset {
		return d.Insert(automationTriggerTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_workflow":  res.WorkflowID,
				"rel_step":      res.StepID,
				"enabled":       res.Enabled,
				"meta":          jsonOrEmpty(res.Meta),
				"resource_type": res.ResourceType,
				"event_type":    res.EventType,
				"constraints":   res.Constraints,
				"input":         jsonOrEmpty(res.Input),
				"owned_by":      res.OwnedBy,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// automationTriggerUpsertQuery assembles (insert+on-conflict) query for replacing automationTriggers
	//
	// This function is auto-generated
	automationTriggerUpsertQuery = func(d goqu.DialectWrapper, res *automationType.Trigger) *goqu.InsertDataset {
		var target = `,id`

		return automationTriggerInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"rel_workflow":  res.WorkflowID,
						"rel_step":      res.StepID,
						"enabled":       res.Enabled,
						"meta":          jsonOrEmpty(res.Meta),
						"resource_type": res.ResourceType,
						"event_type":    res.EventType,
						"constraints":   res.Constraints,
						"input":         jsonOrEmpty(res.Input),
						"owned_by":      res.OwnedBy,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// automationTriggerUpdateQuery assembles query for updating automationTriggers
	//
	// This function is auto-generated
	automationTriggerUpdateQuery = func(d goqu.DialectWrapper, res *automationType.Trigger) *goqu.UpdateDataset {
		return d.Update(automationTriggerTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_workflow":  res.WorkflowID,
				"rel_step":      res.StepID,
				"enabled":       res.Enabled,
				"meta":          jsonOrEmpty(res.Meta),
				"resource_type": res.ResourceType,
				"event_type":    res.EventType,
				"constraints":   res.Constraints,
				"input":         jsonOrEmpty(res.Input),
				"owned_by":      res.OwnedBy,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(automationTriggerPrimaryKeys(res))
	}

	// automationTriggerDeleteQuery assembles delete query for removing automationTriggers
	//
	// This function is auto-generated
	automationTriggerDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(automationTriggerTable).Where(ee...)
	}

	// automationTriggerDeleteQuery assembles delete query for removing automationTriggers
	//
	// This function is auto-generated
	automationTriggerTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(automationTriggerTable)
	}

	// automationTriggerPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	automationTriggerPrimaryKeys = func(res *automationType.Trigger) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// automationWorkflowTable represents automationWorkflows store table
	//
	// This value is auto-generated
	automationWorkflowTable = goqu.T("automation_workflows")

	// automationWorkflowSelectQuery assembles select query for fetching automationWorkflows
	//
	// This function is auto-generated
	automationWorkflowSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"meta",
			"enabled",
			"keep_sessions",
			"scope",
			"steps",
			"paths",
			"issues",
			"run_as",
			"owned_by",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(automationWorkflowTable)
	}

	// automationWorkflowInsertQuery assembles query inserting automationWorkflows
	//
	// This function is auto-generated
	automationWorkflowInsertQuery = func(d goqu.DialectWrapper, res *automationType.Workflow) *goqu.InsertDataset {
		return d.Insert(automationWorkflowTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"handle":        res.Handle,
				"meta":          jsonOrEmpty(res.Meta),
				"enabled":       res.Enabled,
				"keep_sessions": res.KeepSessions,
				"scope":         jsonOrEmpty(res.Scope),
				"steps":         res.Steps,
				"paths":         res.Paths,
				"issues":        res.Issues,
				"run_as":        res.RunAs,
				"owned_by":      res.OwnedBy,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// automationWorkflowUpsertQuery assembles (insert+on-conflict) query for replacing automationWorkflows
	//
	// This function is auto-generated
	automationWorkflowUpsertQuery = func(d goqu.DialectWrapper, res *automationType.Workflow) *goqu.InsertDataset {
		var target = `,id`

		return automationWorkflowInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"handle":        res.Handle,
						"meta":          jsonOrEmpty(res.Meta),
						"enabled":       res.Enabled,
						"keep_sessions": res.KeepSessions,
						"scope":         jsonOrEmpty(res.Scope),
						"steps":         res.Steps,
						"paths":         res.Paths,
						"issues":        res.Issues,
						"run_as":        res.RunAs,
						"owned_by":      res.OwnedBy,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// automationWorkflowUpdateQuery assembles query for updating automationWorkflows
	//
	// This function is auto-generated
	automationWorkflowUpdateQuery = func(d goqu.DialectWrapper, res *automationType.Workflow) *goqu.UpdateDataset {
		return d.Update(automationWorkflowTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"handle":        res.Handle,
				"meta":          jsonOrEmpty(res.Meta),
				"enabled":       res.Enabled,
				"keep_sessions": res.KeepSessions,
				"scope":         jsonOrEmpty(res.Scope),
				"steps":         res.Steps,
				"paths":         res.Paths,
				"issues":        res.Issues,
				"run_as":        res.RunAs,
				"owned_by":      res.OwnedBy,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(automationWorkflowPrimaryKeys(res))
	}

	// automationWorkflowDeleteQuery assembles delete query for removing automationWorkflows
	//
	// This function is auto-generated
	automationWorkflowDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(automationWorkflowTable).Where(ee...)
	}

	// automationWorkflowDeleteQuery assembles delete query for removing automationWorkflows
	//
	// This function is auto-generated
	automationWorkflowTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(automationWorkflowTable)
	}

	// automationWorkflowPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	automationWorkflowPrimaryKeys = func(res *automationType.Workflow) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// chatMemberTable represents chatMembers store table
	//
	// This value is auto-generated
	chatMemberTable = goqu.T("chat_members")

	// chatMemberSelectQuery assembles select query for fetching chatMembers
	//
	// This function is auto-generated
	chatMemberSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_room",
			"rel_user",
			"role",
			"last_read_seq",
			"created_at",
		).From(chatMemberTable)
	}

	// chatMemberInsertQuery assembles query inserting chatMembers
	//
	// This function is auto-generated
	chatMemberInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatMember) *goqu.InsertDataset {
		return d.Insert(chatMemberTable).
			Rows(goqu.Record{
				"rel_room":      res.RoomID,
				"rel_user":      res.UserID,
				"role":          res.Role,
				"last_read_seq": res.LastReadSeq,
				"created_at":    res.CreatedAt,
			})
	}

	// chatMemberUpsertQuery assembles (insert+on-conflict) query for replacing chatMembers
	//
	// This function is auto-generated
	chatMemberUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatMember) *goqu.InsertDataset {
		var target = `,rel_room,rel_user`

		return chatMemberInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"role":          res.Role,
						"last_read_seq": res.LastReadSeq,
						"created_at":    res.CreatedAt,
					},
				),
			)
	}

	// chatMemberUpdateQuery assembles query for updating chatMembers
	//
	// This function is auto-generated
	chatMemberUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatMember) *goqu.UpdateDataset {
		return d.Update(chatMemberTable).
			Set(goqu.Record{
				"role":          res.Role,
				"last_read_seq": res.LastReadSeq,
				"created_at":    res.CreatedAt,
			}).
			Where(chatMemberPrimaryKeys(res))
	}

	// chatMemberDeleteQuery assembles delete query for removing chatMembers
	//
	// This function is auto-generated
	chatMemberDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatMemberTable).Where(ee...)
	}

	// chatMemberDeleteQuery assembles delete query for removing chatMembers
	//
	// This function is auto-generated
	chatMemberTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatMemberTable)
	}

	// chatMemberPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatMemberPrimaryKeys = func(res *systemType.ChatMember) goqu.Ex {
		return goqu.Ex{
			"rel_room": res.RoomID,
			"rel_user": res.UserID,
		}
	}

	// chatMessageTable represents chatMessages store table
	//
	// This value is auto-generated
	chatMessageTable = goqu.T("chat_messages")

	// chatMessageSelectQuery assembles select query for fetching chatMessages
	//
	// This function is auto-generated
	chatMessageSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_room",
			"seq",
			"body",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
		).From(chatMessageTable)
	}

	// chatMessageInsertQuery assembles query inserting chatMessages
	//
	// This function is auto-generated
	chatMessageInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatMessage) *goqu.InsertDataset {
		return d.Insert(chatMessageTable).
			Rows(goqu.Record{
				"id":         res.ID,
				"rel_tenant": res.TenantID,
				"rel_room":   res.RoomID,
				"seq":        res.Seq,
				"body":       res.Body,
				"meta":       res.Meta,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
				"created_by": res.CreatedBy,
			})
	}

	// chatMessageUpsertQuery assembles (insert+on-conflict) query for replacing chatMessages
	//
	// This function is auto-generated
	chatMessageUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatMessage) *goqu.InsertDataset {
		var target = `,id`

		return chatMessageInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant": res.TenantID,
						"rel_room":   res.RoomID,
						"seq":        res.Seq,
						"body":       res.Body,
						"meta":       res.Meta,
						"created_at": res.CreatedAt,
						"updated_at": res.UpdatedAt,
						"deleted_at": res.DeletedAt,
						"created_by": res.CreatedBy,
					},
				),
			)
	}

	// chatMessageUpdateQuery assembles query for updating chatMessages
	//
	// This function is auto-generated
	chatMessageUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatMessage) *goqu.UpdateDataset {
		return d.Update(chatMessageTable).
			Set(goqu.Record{
				"rel_tenant": res.TenantID,
				"rel_room":   res.RoomID,
				"seq":        res.Seq,
				"body":       res.Body,
				"meta":       res.Meta,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
				"created_by": res.CreatedBy,
			}).
			Where(chatMessagePrimaryKeys(res))
	}

	// chatMessageDeleteQuery assembles delete query for removing chatMessages
	//
	// This function is auto-generated
	chatMessageDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatMessageTable).Where(ee...)
	}

	// chatMessageDeleteQuery assembles delete query for removing chatMessages
	//
	// This function is auto-generated
	chatMessageTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatMessageTable)
	}

	// chatMessagePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatMessagePrimaryKeys = func(res *systemType.ChatMessage) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// chatReactionTable represents chatReactions store table
	//
	// This value is auto-generated
	chatReactionTable = goqu.T("chat_reactions")

	// chatReactionSelectQuery assembles select query for fetching chatReactions
	//
	// This function is auto-generated
	chatReactionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_message",
			"rel_room",
			"rel_user",
			"emoji",
			"created_at",
		).From(chatReactionTable)
	}

	// chatReactionInsertQuery assembles query inserting chatReactions
	//
	// This function is auto-generated
	chatReactionInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatReaction) *goqu.InsertDataset {
		return d.Insert(chatReactionTable).
			Rows(goqu.Record{
				"rel_message": res.MessageID,
				"rel_room":    res.RoomID,
				"rel_user":    res.UserID,
				"emoji":       res.Emoji,
				"created_at":  res.CreatedAt,
			})
	}

	// chatReactionUpsertQuery assembles (insert+on-conflict) query for replacing chatReactions
	//
	// This function is auto-generated
	chatReactionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatReaction) *goqu.InsertDataset {
		var target = `,rel_message,rel_user,emoji`

		return chatReactionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_room":   res.RoomID,
						"created_at": res.CreatedAt,
					},
				),
			)
	}

	// chatReactionUpdateQuery assembles query for updating chatReactions
	//
	// This function is auto-generated
	chatReactionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatReaction) *goqu.UpdateDataset {
		return d.Update(chatReactionTable).
			Set(goqu.Record{
				"rel_room":   res.RoomID,
				"created_at": res.CreatedAt,
			}).
			Where(chatReactionPrimaryKeys(res))
	}

	// chatReactionDeleteQuery assembles delete query for removing chatReactions
	//
	// This function is auto-generated
	chatReactionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatReactionTable).Where(ee...)
	}

	// chatReactionDeleteQuery assembles delete query for removing chatReactions
	//
	// This function is auto-generated
	chatReactionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatReactionTable)
	}

	// chatReactionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatReactionPrimaryKeys = func(res *systemType.ChatReaction) goqu.Ex {
		return goqu.Ex{
			"rel_message": res.MessageID,
			"rel_user":    res.UserID,
			"emoji":       res.Emoji,
		}
	}

	// chatRoomTable represents chatRooms store table
	//
	// This value is auto-generated
	chatRoomTable = goqu.T("chat_rooms")

	// chatRoomSelectQuery assembles select query for fetching chatRooms
	//
	// This function is auto-generated
	chatRoomSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"kind",
			"name",
			"direct_key",
			"last_seq",
			"rel_last_message",
			"last_message_at",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
		).From(chatRoomTable)
	}

	// chatRoomInsertQuery assembles query inserting chatRooms
	//
	// This function is auto-generated
	chatRoomInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatRoom) *goqu.InsertDataset {
		return d.Insert(chatRoomTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"kind":             res.Kind,
				"name":             res.Name,
				"direct_key":       res.DirectKey,
				"last_seq":         res.LastSeq,
				"rel_last_message": res.LastMessageID,
				"last_message_at":  res.LastMessageAt,
				"meta":             res.Meta,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by":       res.CreatedBy,
			})
	}

	// chatRoomUpsertQuery assembles (insert+on-conflict) query for replacing chatRooms
	//
	// This function is auto-generated
	chatRoomUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatRoom) *goqu.InsertDataset {
		var target = `,id`

		return chatRoomInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"kind":             res.Kind,
						"name":             res.Name,
						"direct_key":       res.DirectKey,
						"last_seq":         res.LastSeq,
						"rel_last_message": res.LastMessageID,
						"last_message_at":  res.LastMessageAt,
						"meta":             res.Meta,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by":       res.CreatedBy,
					},
				),
			)
	}

	// chatRoomUpdateQuery assembles query for updating chatRooms
	//
	// This function is auto-generated
	chatRoomUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatRoom) *goqu.UpdateDataset {
		return d.Update(chatRoomTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"kind":             res.Kind,
				"name":             res.Name,
				"direct_key":       res.DirectKey,
				"last_seq":         res.LastSeq,
				"rel_last_message": res.LastMessageID,
				"last_message_at":  res.LastMessageAt,
				"meta":             res.Meta,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by":       res.CreatedBy,
			}).
			Where(chatRoomPrimaryKeys(res))
	}

	// chatRoomDeleteQuery assembles delete query for removing chatRooms
	//
	// This function is auto-generated
	chatRoomDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatRoomTable).Where(ee...)
	}

	// chatRoomDeleteQuery assembles delete query for removing chatRooms
	//
	// This function is auto-generated
	chatRoomTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatRoomTable)
	}

	// chatRoomPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatRoomPrimaryKeys = func(res *systemType.ChatRoom) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// chatbotTable represents chatbots store table
	//
	// This value is auto-generated
	chatbotTable = goqu.T("chatbots")

	// chatbotSelectQuery assembles select query for fetching chatbots
	//
	// This function is auto-generated
	chatbotSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"name",
			"description",
			"icon",
			"color",
			"enabled",
			"widget_key",
			"allowed_origins",
			"session_ttl",
			"handoff",
			"styling",
			"scenarios",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(chatbotTable)
	}

	// chatbotInsertQuery assembles query inserting chatbots
	//
	// This function is auto-generated
	chatbotInsertQuery = func(d goqu.DialectWrapper, res *systemType.Chatbot) *goqu.InsertDataset {
		return d.Insert(chatbotTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"handle":          res.Handle,
				"name":            res.Name,
				"description":     res.Description,
				"icon":            res.Icon,
				"color":           res.Color,
				"enabled":         res.Enabled,
				"widget_key":      res.WidgetKey,
				"allowed_origins": res.AllowedOrigins,
				"session_ttl":     res.SessionTTL,
				"handoff":         res.Handoff,
				"styling":         res.Styling,
				"scenarios":       res.Scenarios,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			})
	}

	// chatbotUpsertQuery assembles (insert+on-conflict) query for replacing chatbots
	//
	// This function is auto-generated
	chatbotUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Chatbot) *goqu.InsertDataset {
		var target = `,id`

		return chatbotInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":      res.TenantID,
						"rel_project":     res.ProjectID,
						"handle":          res.Handle,
						"name":            res.Name,
						"description":     res.Description,
						"icon":            res.Icon,
						"color":           res.Color,
						"enabled":         res.Enabled,
						"widget_key":      res.WidgetKey,
						"allowed_origins": res.AllowedOrigins,
						"session_ttl":     res.SessionTTL,
						"handoff":         res.Handoff,
						"styling":         res.Styling,
						"scenarios":       res.Scenarios,
						"created_at":      res.CreatedAt,
						"updated_at":      res.UpdatedAt,
						"deleted_at":      res.DeletedAt,
						"created_by":      res.CreatedBy,
						"updated_by":      res.UpdatedBy,
						"deleted_by":      res.DeletedBy,
					},
				),
			)
	}

	// chatbotUpdateQuery assembles query for updating chatbots
	//
	// This function is auto-generated
	chatbotUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Chatbot) *goqu.UpdateDataset {
		return d.Update(chatbotTable).
			Set(goqu.Record{
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"handle":          res.Handle,
				"name":            res.Name,
				"description":     res.Description,
				"icon":            res.Icon,
				"color":           res.Color,
				"enabled":         res.Enabled,
				"widget_key":      res.WidgetKey,
				"allowed_origins": res.AllowedOrigins,
				"session_ttl":     res.SessionTTL,
				"handoff":         res.Handoff,
				"styling":         res.Styling,
				"scenarios":       res.Scenarios,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			}).
			Where(chatbotPrimaryKeys(res))
	}

	// chatbotDeleteQuery assembles delete query for removing chatbots
	//
	// This function is auto-generated
	chatbotDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatbotTable).Where(ee...)
	}

	// chatbotDeleteQuery assembles delete query for removing chatbots
	//
	// This function is auto-generated
	chatbotTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatbotTable)
	}

	// chatbotPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatbotPrimaryKeys = func(res *systemType.Chatbot) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// chatbotSessionTable represents chatbotSessions store table
	//
	// This value is auto-generated
	chatbotSessionTable = goqu.T("chatbot_sessions")

	// chatbotSessionSelectQuery assembles select query for fetching chatbotSessions
	//
	// This function is auto-generated
	chatbotSessionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_chatbot",
			"status",
			"current_step",
			"state",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(chatbotSessionTable)
	}

	// chatbotSessionInsertQuery assembles query inserting chatbotSessions
	//
	// This function is auto-generated
	chatbotSessionInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSession) *goqu.InsertDataset {
		return d.Insert(chatbotSessionTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"rel_chatbot":  res.ChatbotID,
				"status":       res.Status,
				"current_step": res.CurrentStep,
				"state":        res.State,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			})
	}

	// chatbotSessionUpsertQuery assembles (insert+on-conflict) query for replacing chatbotSessions
	//
	// This function is auto-generated
	chatbotSessionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSession) *goqu.InsertDataset {
		var target = `,id`

		return chatbotSessionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":   res.TenantID,
						"rel_project":  res.ProjectID,
						"rel_chatbot":  res.ChatbotID,
						"status":       res.Status,
						"current_step": res.CurrentStep,
						"state":        res.State,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
						"created_by":   res.CreatedBy,
						"updated_by":   res.UpdatedBy,
						"deleted_by":   res.DeletedBy,
					},
				),
			)
	}

	// chatbotSessionUpdateQuery assembles query for updating chatbotSessions
	//
	// This function is auto-generated
	chatbotSessionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSession) *goqu.UpdateDataset {
		return d.Update(chatbotSessionTable).
			Set(goqu.Record{
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"rel_chatbot":  res.ChatbotID,
				"status":       res.Status,
				"current_step": res.CurrentStep,
				"state":        res.State,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			}).
			Where(chatbotSessionPrimaryKeys(res))
	}

	// chatbotSessionDeleteQuery assembles delete query for removing chatbotSessions
	//
	// This function is auto-generated
	chatbotSessionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatbotSessionTable).Where(ee...)
	}

	// chatbotSessionDeleteQuery assembles delete query for removing chatbotSessions
	//
	// This function is auto-generated
	chatbotSessionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatbotSessionTable)
	}

	// chatbotSessionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatbotSessionPrimaryKeys = func(res *systemType.ChatbotSession) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// chatbotSessionHandoffTable represents chatbotSessionHandoffs store table
	//
	// This value is auto-generated
	chatbotSessionHandoffTable = goqu.T("chatbot_session_handoffs")

	// chatbotSessionHandoffSelectQuery assembles select query for fetching chatbotSessionHandoffs
	//
	// This function is auto-generated
	chatbotSessionHandoffSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_session",
			"rel_step",
			"status",
			"initiated_at",
			"closed_at",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(chatbotSessionHandoffTable)
	}

	// chatbotSessionHandoffInsertQuery assembles query inserting chatbotSessionHandoffs
	//
	// This function is auto-generated
	chatbotSessionHandoffInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSessionHandoff) *goqu.InsertDataset {
		return d.Insert(chatbotSessionHandoffTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_session":  res.SessionID,
				"rel_step":     res.StepID,
				"status":       res.Status,
				"initiated_at": res.InitiatedAt,
				"closed_at":    res.ClosedAt,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			})
	}

	// chatbotSessionHandoffUpsertQuery assembles (insert+on-conflict) query for replacing chatbotSessionHandoffs
	//
	// This function is auto-generated
	chatbotSessionHandoffUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSessionHandoff) *goqu.InsertDataset {
		var target = `,id`

		return chatbotSessionHandoffInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_session":  res.SessionID,
						"rel_step":     res.StepID,
						"status":       res.Status,
						"initiated_at": res.InitiatedAt,
						"closed_at":    res.ClosedAt,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
						"created_by":   res.CreatedBy,
						"updated_by":   res.UpdatedBy,
						"deleted_by":   res.DeletedBy,
					},
				),
			)
	}

	// chatbotSessionHandoffUpdateQuery assembles query for updating chatbotSessionHandoffs
	//
	// This function is auto-generated
	chatbotSessionHandoffUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSessionHandoff) *goqu.UpdateDataset {
		return d.Update(chatbotSessionHandoffTable).
			Set(goqu.Record{
				"rel_session":  res.SessionID,
				"rel_step":     res.StepID,
				"status":       res.Status,
				"initiated_at": res.InitiatedAt,
				"closed_at":    res.ClosedAt,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			}).
			Where(chatbotSessionHandoffPrimaryKeys(res))
	}

	// chatbotSessionHandoffDeleteQuery assembles delete query for removing chatbotSessionHandoffs
	//
	// This function is auto-generated
	chatbotSessionHandoffDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatbotSessionHandoffTable).Where(ee...)
	}

	// chatbotSessionHandoffDeleteQuery assembles delete query for removing chatbotSessionHandoffs
	//
	// This function is auto-generated
	chatbotSessionHandoffTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatbotSessionHandoffTable)
	}

	// chatbotSessionHandoffPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatbotSessionHandoffPrimaryKeys = func(res *systemType.ChatbotSessionHandoff) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// chatbotSessionStepTable represents chatbotSessionSteps store table
	//
	// This value is auto-generated
	chatbotSessionStepTable = goqu.T("chatbot_session_steps")

	// chatbotSessionStepSelectQuery assembles select query for fetching chatbotSessionSteps
	//
	// This function is auto-generated
	chatbotSessionStepSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_session",
			"scenario_index",
			"rel_conversation",
			"status",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(chatbotSessionStepTable)
	}

	// chatbotSessionStepInsertQuery assembles query inserting chatbotSessionSteps
	//
	// This function is auto-generated
	chatbotSessionStepInsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSessionStep) *goqu.InsertDataset {
		return d.Insert(chatbotSessionStepTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_session":      res.SessionID,
				"scenario_index":   res.ScenarioIndex,
				"rel_conversation": res.ConversationID,
				"status":           res.Status,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by":       res.CreatedBy,
				"updated_by":       res.UpdatedBy,
				"deleted_by":       res.DeletedBy,
			})
	}

	// chatbotSessionStepUpsertQuery assembles (insert+on-conflict) query for replacing chatbotSessionSteps
	//
	// This function is auto-generated
	chatbotSessionStepUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSessionStep) *goqu.InsertDataset {
		var target = `,id`

		return chatbotSessionStepInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_session":      res.SessionID,
						"scenario_index":   res.ScenarioIndex,
						"rel_conversation": res.ConversationID,
						"status":           res.Status,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by":       res.CreatedBy,
						"updated_by":       res.UpdatedBy,
						"deleted_by":       res.DeletedBy,
					},
				),
			)
	}

	// chatbotSessionStepUpdateQuery assembles query for updating chatbotSessionSteps
	//
	// This function is auto-generated
	chatbotSessionStepUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ChatbotSessionStep) *goqu.UpdateDataset {
		return d.Update(chatbotSessionStepTable).
			Set(goqu.Record{
				"rel_session":      res.SessionID,
				"scenario_index":   res.ScenarioIndex,
				"rel_conversation": res.ConversationID,
				"status":           res.Status,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by":       res.CreatedBy,
				"updated_by":       res.UpdatedBy,
				"deleted_by":       res.DeletedBy,
			}).
			Where(chatbotSessionStepPrimaryKeys(res))
	}

	// chatbotSessionStepDeleteQuery assembles delete query for removing chatbotSessionSteps
	//
	// This function is auto-generated
	chatbotSessionStepDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(chatbotSessionStepTable).Where(ee...)
	}

	// chatbotSessionStepDeleteQuery assembles delete query for removing chatbotSessionSteps
	//
	// This function is auto-generated
	chatbotSessionStepTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(chatbotSessionStepTable)
	}

	// chatbotSessionStepPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	chatbotSessionStepPrimaryKeys = func(res *systemType.ChatbotSessionStep) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composeAttachmentTable represents composeAttachments store table
	//
	// This value is auto-generated
	composeAttachmentTable = goqu.T("compose_attachment")

	// composeAttachmentSelectQuery assembles select query for fetching composeAttachments
	//
	// This function is auto-generated
	composeAttachmentSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_namespace",
			"rel_owner",
			"kind",
			"url",
			"preview_url",
			"name",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(composeAttachmentTable)
	}

	// composeAttachmentInsertQuery assembles query inserting composeAttachments
	//
	// This function is auto-generated
	composeAttachmentInsertQuery = func(d goqu.DialectWrapper, res *composeType.Attachment) *goqu.InsertDataset {
		return d.Insert(composeAttachmentTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_namespace": res.NamespaceID,
				"rel_owner":     res.OwnerID,
				"kind":          res.Kind,
				"url":           res.Url,
				"preview_url":   res.PreviewUrl,
				"name":          res.Name,
				"meta":          res.Meta,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
			})
	}

	// composeAttachmentUpsertQuery assembles (insert+on-conflict) query for replacing composeAttachments
	//
	// This function is auto-generated
	composeAttachmentUpsertQuery = func(d goqu.DialectWrapper, res *composeType.Attachment) *goqu.InsertDataset {
		var target = `,id`

		return composeAttachmentInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"rel_namespace": res.NamespaceID,
						"rel_owner":     res.OwnerID,
						"kind":          res.Kind,
						"url":           res.Url,
						"preview_url":   res.PreviewUrl,
						"name":          res.Name,
						"meta":          res.Meta,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
					},
				),
			)
	}

	// composeAttachmentUpdateQuery assembles query for updating composeAttachments
	//
	// This function is auto-generated
	composeAttachmentUpdateQuery = func(d goqu.DialectWrapper, res *composeType.Attachment) *goqu.UpdateDataset {
		return d.Update(composeAttachmentTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_namespace": res.NamespaceID,
				"rel_owner":     res.OwnerID,
				"kind":          res.Kind,
				"url":           res.Url,
				"preview_url":   res.PreviewUrl,
				"name":          res.Name,
				"meta":          res.Meta,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
			}).
			Where(composeAttachmentPrimaryKeys(res))
	}

	// composeAttachmentDeleteQuery assembles delete query for removing composeAttachments
	//
	// This function is auto-generated
	composeAttachmentDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composeAttachmentTable).Where(ee...)
	}

	// composeAttachmentDeleteQuery assembles delete query for removing composeAttachments
	//
	// This function is auto-generated
	composeAttachmentTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composeAttachmentTable)
	}

	// composeAttachmentPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composeAttachmentPrimaryKeys = func(res *composeType.Attachment) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composeChartTable represents composeCharts store table
	//
	// This value is auto-generated
	composeChartTable = goqu.T("compose_chart")

	// composeChartSelectQuery assembles select query for fetching composeCharts
	//
	// This function is auto-generated
	composeChartSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"handle",
			"rel_tenant",
			"rel_project",
			"rel_namespace",
			"name",
			"meta",
			"config",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(composeChartTable)
	}

	// composeChartInsertQuery assembles query inserting composeCharts
	//
	// This function is auto-generated
	composeChartInsertQuery = func(d goqu.DialectWrapper, res *composeType.Chart) *goqu.InsertDataset {
		return d.Insert(composeChartTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"handle":        res.Handle,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_namespace": res.NamespaceID,
				"name":          res.Name,
				"meta":          jsonOrEmpty(res.Meta),
				"config":        res.Config,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
			})
	}

	// composeChartUpsertQuery assembles (insert+on-conflict) query for replacing composeCharts
	//
	// This function is auto-generated
	composeChartUpsertQuery = func(d goqu.DialectWrapper, res *composeType.Chart) *goqu.InsertDataset {
		var target = `,id`

		return composeChartInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"handle":        res.Handle,
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"rel_namespace": res.NamespaceID,
						"name":          res.Name,
						"meta":          jsonOrEmpty(res.Meta),
						"config":        res.Config,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
					},
				),
			)
	}

	// composeChartUpdateQuery assembles query for updating composeCharts
	//
	// This function is auto-generated
	composeChartUpdateQuery = func(d goqu.DialectWrapper, res *composeType.Chart) *goqu.UpdateDataset {
		return d.Update(composeChartTable).
			Set(goqu.Record{
				"handle":        res.Handle,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_namespace": res.NamespaceID,
				"name":          res.Name,
				"meta":          jsonOrEmpty(res.Meta),
				"config":        res.Config,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
			}).
			Where(composeChartPrimaryKeys(res))
	}

	// composeChartDeleteQuery assembles delete query for removing composeCharts
	//
	// This function is auto-generated
	composeChartDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composeChartTable).Where(ee...)
	}

	// composeChartDeleteQuery assembles delete query for removing composeCharts
	//
	// This function is auto-generated
	composeChartTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composeChartTable)
	}

	// composeChartPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composeChartPrimaryKeys = func(res *composeType.Chart) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composeModuleTable represents composeModules store table
	//
	// This value is auto-generated
	composeModuleTable = goqu.T("compose_module")

	// composeModuleSelectQuery assembles select query for fetching composeModules
	//
	// This function is auto-generated
	composeModuleSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_namespace",
			"handle",
			"name",
			"meta",
			"config",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by_agent",
		).From(composeModuleTable)
	}

	// composeModuleInsertQuery assembles query inserting composeModules
	//
	// This function is auto-generated
	composeModuleInsertQuery = func(d goqu.DialectWrapper, res *composeType.Module) *goqu.InsertDataset {
		return d.Insert(composeModuleTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"rel_namespace":    res.NamespaceID,
				"handle":           res.Handle,
				"name":             res.Name,
				"meta":             res.Meta,
				"config":           res.Config,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			})
	}

	// composeModuleUpsertQuery assembles (insert+on-conflict) query for replacing composeModules
	//
	// This function is auto-generated
	composeModuleUpsertQuery = func(d goqu.DialectWrapper, res *composeType.Module) *goqu.InsertDataset {
		var target = `,id`

		return composeModuleInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"rel_project":      res.ProjectID,
						"rel_namespace":    res.NamespaceID,
						"handle":           res.Handle,
						"name":             res.Name,
						"meta":             res.Meta,
						"config":           res.Config,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by_agent": res.CreatedByAgent,
					},
				),
			)
	}

	// composeModuleUpdateQuery assembles query for updating composeModules
	//
	// This function is auto-generated
	composeModuleUpdateQuery = func(d goqu.DialectWrapper, res *composeType.Module) *goqu.UpdateDataset {
		return d.Update(composeModuleTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"rel_namespace":    res.NamespaceID,
				"handle":           res.Handle,
				"name":             res.Name,
				"meta":             res.Meta,
				"config":           res.Config,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			}).
			Where(composeModulePrimaryKeys(res))
	}

	// composeModuleDeleteQuery assembles delete query for removing composeModules
	//
	// This function is auto-generated
	composeModuleDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composeModuleTable).Where(ee...)
	}

	// composeModuleDeleteQuery assembles delete query for removing composeModules
	//
	// This function is auto-generated
	composeModuleTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composeModuleTable)
	}

	// composeModulePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composeModulePrimaryKeys = func(res *composeType.Module) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composeModuleFieldTable represents composeModuleFields store table
	//
	// This value is auto-generated
	composeModuleFieldTable = goqu.T("compose_module_field")

	// composeModuleFieldSelectQuery assembles select query for fetching composeModuleFields
	//
	// This function is auto-generated
	composeModuleFieldSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_module",
			"place",
			"kind",
			"options",
			"name",
			"label",
			"config",
			"is_required",
			"is_multi",
			"default_value",
			"expressions",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by_agent",
		).From(composeModuleFieldTable)
	}

	// composeModuleFieldInsertQuery assembles query inserting composeModuleFields
	//
	// This function is auto-generated
	composeModuleFieldInsertQuery = func(d goqu.DialectWrapper, res *composeType.ModuleField) *goqu.InsertDataset {
		return d.Insert(composeModuleFieldTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"rel_module":       res.ModuleID,
				"place":            res.Place,
				"kind":             res.Kind,
				"options":          res.Options,
				"name":             res.Name,
				"label":            res.Label,
				"config":           res.Config,
				"is_required":      res.Required,
				"is_multi":         res.Multi,
				"default_value":    res.DefaultValue,
				"expressions":      res.Expressions,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			})
	}

	// composeModuleFieldUpsertQuery assembles (insert+on-conflict) query for replacing composeModuleFields
	//
	// This function is auto-generated
	composeModuleFieldUpsertQuery = func(d goqu.DialectWrapper, res *composeType.ModuleField) *goqu.InsertDataset {
		var target = `,id`

		return composeModuleFieldInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"rel_project":      res.ProjectID,
						"rel_module":       res.ModuleID,
						"place":            res.Place,
						"kind":             res.Kind,
						"options":          res.Options,
						"name":             res.Name,
						"label":            res.Label,
						"config":           res.Config,
						"is_required":      res.Required,
						"is_multi":         res.Multi,
						"default_value":    res.DefaultValue,
						"expressions":      res.Expressions,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by_agent": res.CreatedByAgent,
					},
				),
			)
	}

	// composeModuleFieldUpdateQuery assembles query for updating composeModuleFields
	//
	// This function is auto-generated
	composeModuleFieldUpdateQuery = func(d goqu.DialectWrapper, res *composeType.ModuleField) *goqu.UpdateDataset {
		return d.Update(composeModuleFieldTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"rel_module":       res.ModuleID,
				"place":            res.Place,
				"kind":             res.Kind,
				"options":          res.Options,
				"name":             res.Name,
				"label":            res.Label,
				"config":           res.Config,
				"is_required":      res.Required,
				"is_multi":         res.Multi,
				"default_value":    res.DefaultValue,
				"expressions":      res.Expressions,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			}).
			Where(composeModuleFieldPrimaryKeys(res))
	}

	// composeModuleFieldDeleteQuery assembles delete query for removing composeModuleFields
	//
	// This function is auto-generated
	composeModuleFieldDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composeModuleFieldTable).Where(ee...)
	}

	// composeModuleFieldDeleteQuery assembles delete query for removing composeModuleFields
	//
	// This function is auto-generated
	composeModuleFieldTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composeModuleFieldTable)
	}

	// composeModuleFieldPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composeModuleFieldPrimaryKeys = func(res *composeType.ModuleField) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composeNamespaceTable represents composeNamespaces store table
	//
	// This value is auto-generated
	composeNamespaceTable = goqu.T("compose_namespace")

	// composeNamespaceSelectQuery assembles select query for fetching composeNamespaces
	//
	// This function is auto-generated
	composeNamespaceSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"slug",
			"enabled",
			"meta",
			"name",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"created_by_agent",
		).From(composeNamespaceTable)
	}

	// composeNamespaceInsertQuery assembles query inserting composeNamespaces
	//
	// This function is auto-generated
	composeNamespaceInsertQuery = func(d goqu.DialectWrapper, res *composeType.Namespace) *goqu.InsertDataset {
		return d.Insert(composeNamespaceTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"slug":             res.Slug,
				"enabled":          res.Enabled,
				"meta":             res.Meta,
				"name":             res.Name,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by":       res.CreatedBy,
				"created_by_agent": res.CreatedByAgent,
			})
	}

	// composeNamespaceUpsertQuery assembles (insert+on-conflict) query for replacing composeNamespaces
	//
	// This function is auto-generated
	composeNamespaceUpsertQuery = func(d goqu.DialectWrapper, res *composeType.Namespace) *goqu.InsertDataset {
		var target = `,id`

		return composeNamespaceInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"rel_project":      res.ProjectID,
						"slug":             res.Slug,
						"enabled":          res.Enabled,
						"meta":             res.Meta,
						"name":             res.Name,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by":       res.CreatedBy,
						"created_by_agent": res.CreatedByAgent,
					},
				),
			)
	}

	// composeNamespaceUpdateQuery assembles query for updating composeNamespaces
	//
	// This function is auto-generated
	composeNamespaceUpdateQuery = func(d goqu.DialectWrapper, res *composeType.Namespace) *goqu.UpdateDataset {
		return d.Update(composeNamespaceTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"slug":             res.Slug,
				"enabled":          res.Enabled,
				"meta":             res.Meta,
				"name":             res.Name,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by":       res.CreatedBy,
				"created_by_agent": res.CreatedByAgent,
			}).
			Where(composeNamespacePrimaryKeys(res))
	}

	// composeNamespaceDeleteQuery assembles delete query for removing composeNamespaces
	//
	// This function is auto-generated
	composeNamespaceDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composeNamespaceTable).Where(ee...)
	}

	// composeNamespaceDeleteQuery assembles delete query for removing composeNamespaces
	//
	// This function is auto-generated
	composeNamespaceTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composeNamespaceTable)
	}

	// composeNamespacePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composeNamespacePrimaryKeys = func(res *composeType.Namespace) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composePageTable represents composePages store table
	//
	// This value is auto-generated
	composePageTable = goqu.T("compose_page")

	// composePageSelectQuery assembles select query for fetching composePages
	//
	// This function is auto-generated
	composePageSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"title",
			"handle",
			"self_id",
			"rel_module",
			"rel_namespace",
			"meta",
			"config",
			"blocks",
			"visible",
			"weight",
			"description",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by_agent",
		).From(composePageTable)
	}

	// composePageInsertQuery assembles query inserting composePages
	//
	// This function is auto-generated
	composePageInsertQuery = func(d goqu.DialectWrapper, res *composeType.Page) *goqu.InsertDataset {
		return d.Insert(composePageTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"title":            res.Title,
				"handle":           res.Handle,
				"self_id":          res.SelfID,
				"rel_module":       res.ModuleID,
				"rel_namespace":    res.NamespaceID,
				"meta":             res.Meta,
				"config":           res.Config,
				"blocks":           res.Blocks,
				"visible":          res.Visible,
				"weight":           res.Weight,
				"description":      res.Description,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			})
	}

	// composePageUpsertQuery assembles (insert+on-conflict) query for replacing composePages
	//
	// This function is auto-generated
	composePageUpsertQuery = func(d goqu.DialectWrapper, res *composeType.Page) *goqu.InsertDataset {
		var target = `,id`

		return composePageInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"rel_project":      res.ProjectID,
						"title":            res.Title,
						"handle":           res.Handle,
						"self_id":          res.SelfID,
						"rel_module":       res.ModuleID,
						"rel_namespace":    res.NamespaceID,
						"meta":             res.Meta,
						"config":           res.Config,
						"blocks":           res.Blocks,
						"visible":          res.Visible,
						"weight":           res.Weight,
						"description":      res.Description,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by_agent": res.CreatedByAgent,
					},
				),
			)
	}

	// composePageUpdateQuery assembles query for updating composePages
	//
	// This function is auto-generated
	composePageUpdateQuery = func(d goqu.DialectWrapper, res *composeType.Page) *goqu.UpdateDataset {
		return d.Update(composePageTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"title":            res.Title,
				"handle":           res.Handle,
				"self_id":          res.SelfID,
				"rel_module":       res.ModuleID,
				"rel_namespace":    res.NamespaceID,
				"meta":             res.Meta,
				"config":           res.Config,
				"blocks":           res.Blocks,
				"visible":          res.Visible,
				"weight":           res.Weight,
				"description":      res.Description,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			}).
			Where(composePagePrimaryKeys(res))
	}

	// composePageDeleteQuery assembles delete query for removing composePages
	//
	// This function is auto-generated
	composePageDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composePageTable).Where(ee...)
	}

	// composePageDeleteQuery assembles delete query for removing composePages
	//
	// This function is auto-generated
	composePageTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composePageTable)
	}

	// composePagePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composePagePrimaryKeys = func(res *composeType.Page) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// composePageLayoutTable represents composePageLayouts store table
	//
	// This value is auto-generated
	composePageLayoutTable = goqu.T("compose_page_layout")

	// composePageLayoutSelectQuery assembles select query for fetching composePageLayouts
	//
	// This function is auto-generated
	composePageLayoutSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"page_id",
			"parent_id",
			"rel_namespace",
			"weight",
			"meta",
			"config",
			"blocks",
			"owned_by",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by_agent",
		).From(composePageLayoutTable)
	}

	// composePageLayoutInsertQuery assembles query inserting composePageLayouts
	//
	// This function is auto-generated
	composePageLayoutInsertQuery = func(d goqu.DialectWrapper, res *composeType.PageLayout) *goqu.InsertDataset {
		return d.Insert(composePageLayoutTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"handle":           res.Handle,
				"page_id":          res.PageID,
				"parent_id":        res.ParentID,
				"rel_namespace":    res.NamespaceID,
				"weight":           res.Weight,
				"meta":             res.Meta,
				"config":           res.Config,
				"blocks":           res.Blocks,
				"owned_by":         res.OwnedBy,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			})
	}

	// composePageLayoutUpsertQuery assembles (insert+on-conflict) query for replacing composePageLayouts
	//
	// This function is auto-generated
	composePageLayoutUpsertQuery = func(d goqu.DialectWrapper, res *composeType.PageLayout) *goqu.InsertDataset {
		var target = `,id`

		return composePageLayoutInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"rel_project":      res.ProjectID,
						"handle":           res.Handle,
						"page_id":          res.PageID,
						"parent_id":        res.ParentID,
						"rel_namespace":    res.NamespaceID,
						"weight":           res.Weight,
						"meta":             res.Meta,
						"config":           res.Config,
						"blocks":           res.Blocks,
						"owned_by":         res.OwnedBy,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
						"created_by_agent": res.CreatedByAgent,
					},
				),
			)
	}

	// composePageLayoutUpdateQuery assembles query for updating composePageLayouts
	//
	// This function is auto-generated
	composePageLayoutUpdateQuery = func(d goqu.DialectWrapper, res *composeType.PageLayout) *goqu.UpdateDataset {
		return d.Update(composePageLayoutTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"handle":           res.Handle,
				"page_id":          res.PageID,
				"parent_id":        res.ParentID,
				"rel_namespace":    res.NamespaceID,
				"weight":           res.Weight,
				"meta":             res.Meta,
				"config":           res.Config,
				"blocks":           res.Blocks,
				"owned_by":         res.OwnedBy,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
				"created_by_agent": res.CreatedByAgent,
			}).
			Where(composePageLayoutPrimaryKeys(res))
	}

	// composePageLayoutDeleteQuery assembles delete query for removing composePageLayouts
	//
	// This function is auto-generated
	composePageLayoutDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(composePageLayoutTable).Where(ee...)
	}

	// composePageLayoutDeleteQuery assembles delete query for removing composePageLayouts
	//
	// This function is auto-generated
	composePageLayoutTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(composePageLayoutTable)
	}

	// composePageLayoutPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	composePageLayoutPrimaryKeys = func(res *composeType.PageLayout) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// configuredConnectionTable represents configuredConnections store table
	//
	// This value is auto-generated
	configuredConnectionTable = goqu.T("configured_connections")

	// configuredConnectionSelectQuery assembles select query for fetching configuredConnections
	//
	// This function is auto-generated
	configuredConnectionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_connection",
			"name",
			"status",
			"connection",
			"config",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(configuredConnectionTable)
	}

	// configuredConnectionInsertQuery assembles query inserting configuredConnections
	//
	// This function is auto-generated
	configuredConnectionInsertQuery = func(d goqu.DialectWrapper, res *systemType.ConfiguredConnection) *goqu.InsertDataset {
		return d.Insert(configuredConnectionTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_connection": res.ConnectionID,
				"name":           res.Name,
				"status":         res.Status,
				"connection":     res.Connection,
				"config":         res.Config,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
				"created_by":     res.CreatedBy,
				"updated_by":     res.UpdatedBy,
				"deleted_by":     res.DeletedBy,
			})
	}

	// configuredConnectionUpsertQuery assembles (insert+on-conflict) query for replacing configuredConnections
	//
	// This function is auto-generated
	configuredConnectionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ConfiguredConnection) *goqu.InsertDataset {
		var target = `,id`

		return configuredConnectionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":     res.TenantID,
						"rel_project":    res.ProjectID,
						"rel_connection": res.ConnectionID,
						"name":           res.Name,
						"status":         res.Status,
						"connection":     res.Connection,
						"config":         res.Config,
						"created_at":     res.CreatedAt,
						"updated_at":     res.UpdatedAt,
						"deleted_at":     res.DeletedAt,
						"created_by":     res.CreatedBy,
						"updated_by":     res.UpdatedBy,
						"deleted_by":     res.DeletedBy,
					},
				),
			)
	}

	// configuredConnectionUpdateQuery assembles query for updating configuredConnections
	//
	// This function is auto-generated
	configuredConnectionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ConfiguredConnection) *goqu.UpdateDataset {
		return d.Update(configuredConnectionTable).
			Set(goqu.Record{
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_connection": res.ConnectionID,
				"name":           res.Name,
				"status":         res.Status,
				"connection":     res.Connection,
				"config":         res.Config,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
				"created_by":     res.CreatedBy,
				"updated_by":     res.UpdatedBy,
				"deleted_by":     res.DeletedBy,
			}).
			Where(configuredConnectionPrimaryKeys(res))
	}

	// configuredConnectionDeleteQuery assembles delete query for removing configuredConnections
	//
	// This function is auto-generated
	configuredConnectionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(configuredConnectionTable).Where(ee...)
	}

	// configuredConnectionDeleteQuery assembles delete query for removing configuredConnections
	//
	// This function is auto-generated
	configuredConnectionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(configuredConnectionTable)
	}

	// configuredConnectionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	configuredConnectionPrimaryKeys = func(res *systemType.ConfiguredConnection) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// connectionTable represents connections store table
	//
	// This value is auto-generated
	connectionTable = goqu.T("connections")

	// connectionSelectQuery assembles select query for fetching connections
	//
	// This function is auto-generated
	connectionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"handle",
			"revision",
			"status",
			"source",
			"meta",
			"service",
			"resources",
			"operations",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(connectionTable)
	}

	// connectionInsertQuery assembles query inserting connections
	//
	// This function is auto-generated
	connectionInsertQuery = func(d goqu.DialectWrapper, res *systemType.Connection) *goqu.InsertDataset {
		return d.Insert(connectionTable).
			Rows(goqu.Record{
				"id":         res.ID,
				"handle":     res.Handle,
				"revision":   res.Revision,
				"status":     res.Status,
				"source":     res.Source,
				"meta":       res.Meta,
				"service":    res.Service,
				"resources":  res.Resources,
				"operations": res.Operations,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
				"created_by": res.CreatedBy,
				"updated_by": res.UpdatedBy,
				"deleted_by": res.DeletedBy,
			})
	}

	// connectionUpsertQuery assembles (insert+on-conflict) query for replacing connections
	//
	// This function is auto-generated
	connectionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Connection) *goqu.InsertDataset {
		var target = `,id`

		return connectionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"handle":     res.Handle,
						"revision":   res.Revision,
						"status":     res.Status,
						"source":     res.Source,
						"meta":       res.Meta,
						"service":    res.Service,
						"resources":  res.Resources,
						"operations": res.Operations,
						"created_at": res.CreatedAt,
						"updated_at": res.UpdatedAt,
						"deleted_at": res.DeletedAt,
						"created_by": res.CreatedBy,
						"updated_by": res.UpdatedBy,
						"deleted_by": res.DeletedBy,
					},
				),
			)
	}

	// connectionUpdateQuery assembles query for updating connections
	//
	// This function is auto-generated
	connectionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Connection) *goqu.UpdateDataset {
		return d.Update(connectionTable).
			Set(goqu.Record{
				"handle":     res.Handle,
				"revision":   res.Revision,
				"status":     res.Status,
				"source":     res.Source,
				"meta":       res.Meta,
				"service":    res.Service,
				"resources":  res.Resources,
				"operations": res.Operations,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
				"created_by": res.CreatedBy,
				"updated_by": res.UpdatedBy,
				"deleted_by": res.DeletedBy,
			}).
			Where(connectionPrimaryKeys(res))
	}

	// connectionDeleteQuery assembles delete query for removing connections
	//
	// This function is auto-generated
	connectionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(connectionTable).Where(ee...)
	}

	// connectionDeleteQuery assembles delete query for removing connections
	//
	// This function is auto-generated
	connectionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(connectionTable)
	}

	// connectionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	connectionPrimaryKeys = func(res *systemType.Connection) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// credentialTable represents credentials store table
	//
	// This value is auto-generated
	credentialTable = goqu.T("credentials")

	// credentialSelectQuery assembles select query for fetching credentials
	//
	// This function is auto-generated
	credentialSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_owner",
			"label",
			"kind",
			"credentials",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"last_used_at",
			"expires_at",
		).From(credentialTable)
	}

	// credentialInsertQuery assembles query inserting credentials
	//
	// This function is auto-generated
	credentialInsertQuery = func(d goqu.DialectWrapper, res *systemType.Credential) *goqu.InsertDataset {
		return d.Insert(credentialTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_owner":    res.OwnerID,
				"label":        res.Label,
				"kind":         res.Kind,
				"credentials":  res.Credentials,
				"meta":         res.Meta,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"last_used_at": res.LastUsedAt,
				"expires_at":   res.ExpiresAt,
			})
	}

	// credentialUpsertQuery assembles (insert+on-conflict) query for replacing credentials
	//
	// This function is auto-generated
	credentialUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Credential) *goqu.InsertDataset {
		var target = `,id`

		return credentialInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_owner":    res.OwnerID,
						"label":        res.Label,
						"kind":         res.Kind,
						"credentials":  res.Credentials,
						"meta":         res.Meta,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
						"last_used_at": res.LastUsedAt,
						"expires_at":   res.ExpiresAt,
					},
				),
			)
	}

	// credentialUpdateQuery assembles query for updating credentials
	//
	// This function is auto-generated
	credentialUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Credential) *goqu.UpdateDataset {
		return d.Update(credentialTable).
			Set(goqu.Record{
				"rel_owner":    res.OwnerID,
				"label":        res.Label,
				"kind":         res.Kind,
				"credentials":  res.Credentials,
				"meta":         res.Meta,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"last_used_at": res.LastUsedAt,
				"expires_at":   res.ExpiresAt,
			}).
			Where(credentialPrimaryKeys(res))
	}

	// credentialDeleteQuery assembles delete query for removing credentials
	//
	// This function is auto-generated
	credentialDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(credentialTable).Where(ee...)
	}

	// credentialDeleteQuery assembles delete query for removing credentials
	//
	// This function is auto-generated
	credentialTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(credentialTable)
	}

	// credentialPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	credentialPrimaryKeys = func(res *systemType.Credential) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// dalConnectionTable represents dalConnections store table
	//
	// This value is auto-generated
	dalConnectionTable = goqu.T("dal_connections")

	// dalConnectionSelectQuery assembles select query for fetching dalConnections
	//
	// This function is auto-generated
	dalConnectionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"handle",
			"type",
			"config",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(dalConnectionTable)
	}

	// dalConnectionInsertQuery assembles query inserting dalConnections
	//
	// This function is auto-generated
	dalConnectionInsertQuery = func(d goqu.DialectWrapper, res *systemType.DalConnection) *goqu.InsertDataset {
		return d.Insert(dalConnectionTable).
			Rows(goqu.Record{
				"id":         res.ID,
				"handle":     res.Handle,
				"type":       res.Type,
				"config":     res.Config,
				"meta":       res.Meta,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
				"created_by": res.CreatedBy,
				"updated_by": res.UpdatedBy,
				"deleted_by": res.DeletedBy,
			})
	}

	// dalConnectionUpsertQuery assembles (insert+on-conflict) query for replacing dalConnections
	//
	// This function is auto-generated
	dalConnectionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.DalConnection) *goqu.InsertDataset {
		var target = `,id`

		return dalConnectionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"handle":     res.Handle,
						"type":       res.Type,
						"config":     res.Config,
						"meta":       res.Meta,
						"created_at": res.CreatedAt,
						"updated_at": res.UpdatedAt,
						"deleted_at": res.DeletedAt,
						"created_by": res.CreatedBy,
						"updated_by": res.UpdatedBy,
						"deleted_by": res.DeletedBy,
					},
				),
			)
	}

	// dalConnectionUpdateQuery assembles query for updating dalConnections
	//
	// This function is auto-generated
	dalConnectionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.DalConnection) *goqu.UpdateDataset {
		return d.Update(dalConnectionTable).
			Set(goqu.Record{
				"handle":     res.Handle,
				"type":       res.Type,
				"config":     res.Config,
				"meta":       res.Meta,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
				"created_by": res.CreatedBy,
				"updated_by": res.UpdatedBy,
				"deleted_by": res.DeletedBy,
			}).
			Where(dalConnectionPrimaryKeys(res))
	}

	// dalConnectionDeleteQuery assembles delete query for removing dalConnections
	//
	// This function is auto-generated
	dalConnectionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(dalConnectionTable).Where(ee...)
	}

	// dalConnectionDeleteQuery assembles delete query for removing dalConnections
	//
	// This function is auto-generated
	dalConnectionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(dalConnectionTable)
	}

	// dalConnectionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	dalConnectionPrimaryKeys = func(res *systemType.DalConnection) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// dalSchemaAlterationTable represents dalSchemaAlterations store table
	//
	// This value is auto-generated
	dalSchemaAlterationTable = goqu.T("dal_schema_alterations")

	// dalSchemaAlterationSelectQuery assembles select query for fetching dalSchemaAlterations
	//
	// This function is auto-generated
	dalSchemaAlterationSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"batch_id",
			"depends_on",
			"resource",
			"resource_type",
			"connection_id",
			"kind",
			"params",
			"error",
			"created_at",
			"updated_at",
			"deleted_at",
			"completed_at",
			"dismissed_at",
			"created_by",
			"updated_by",
			"deleted_by",
			"completed_by",
			"dismissed_by",
		).From(dalSchemaAlterationTable)
	}

	// dalSchemaAlterationInsertQuery assembles query inserting dalSchemaAlterations
	//
	// This function is auto-generated
	dalSchemaAlterationInsertQuery = func(d goqu.DialectWrapper, res *systemType.DalSchemaAlteration) *goqu.InsertDataset {
		return d.Insert(dalSchemaAlterationTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"batch_id":      res.BatchID,
				"depends_on":    res.DependsOn,
				"resource":      res.Resource,
				"resource_type": res.ResourceType,
				"connection_id": res.ConnectionID,
				"kind":          res.Kind,
				"params":        jsonOrEmpty(res.Params),
				"error":         res.Error,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"completed_at":  res.CompletedAt,
				"dismissed_at":  res.DismissedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
				"completed_by":  res.CompletedBy,
				"dismissed_by":  res.DismissedBy,
			})
	}

	// dalSchemaAlterationUpsertQuery assembles (insert+on-conflict) query for replacing dalSchemaAlterations
	//
	// This function is auto-generated
	dalSchemaAlterationUpsertQuery = func(d goqu.DialectWrapper, res *systemType.DalSchemaAlteration) *goqu.InsertDataset {
		var target = `,id`

		return dalSchemaAlterationInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"batch_id":      res.BatchID,
						"depends_on":    res.DependsOn,
						"resource":      res.Resource,
						"resource_type": res.ResourceType,
						"connection_id": res.ConnectionID,
						"kind":          res.Kind,
						"params":        jsonOrEmpty(res.Params),
						"error":         res.Error,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"completed_at":  res.CompletedAt,
						"dismissed_at":  res.DismissedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
						"completed_by":  res.CompletedBy,
						"dismissed_by":  res.DismissedBy,
					},
				),
			)
	}

	// dalSchemaAlterationUpdateQuery assembles query for updating dalSchemaAlterations
	//
	// This function is auto-generated
	dalSchemaAlterationUpdateQuery = func(d goqu.DialectWrapper, res *systemType.DalSchemaAlteration) *goqu.UpdateDataset {
		return d.Update(dalSchemaAlterationTable).
			Set(goqu.Record{
				"batch_id":      res.BatchID,
				"depends_on":    res.DependsOn,
				"resource":      res.Resource,
				"resource_type": res.ResourceType,
				"connection_id": res.ConnectionID,
				"kind":          res.Kind,
				"params":        jsonOrEmpty(res.Params),
				"error":         res.Error,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"completed_at":  res.CompletedAt,
				"dismissed_at":  res.DismissedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
				"completed_by":  res.CompletedBy,
				"dismissed_by":  res.DismissedBy,
			}).
			Where(dalSchemaAlterationPrimaryKeys(res))
	}

	// dalSchemaAlterationDeleteQuery assembles delete query for removing dalSchemaAlterations
	//
	// This function is auto-generated
	dalSchemaAlterationDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(dalSchemaAlterationTable).Where(ee...)
	}

	// dalSchemaAlterationDeleteQuery assembles delete query for removing dalSchemaAlterations
	//
	// This function is auto-generated
	dalSchemaAlterationTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(dalSchemaAlterationTable)
	}

	// dalSchemaAlterationPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	dalSchemaAlterationPrimaryKeys = func(res *systemType.DalSchemaAlteration) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// dmlConnectionTable represents dmlConnections store table
	//
	// This value is auto-generated
	dmlConnectionTable = goqu.T("dml_connections")

	// dmlConnectionSelectQuery assembles select query for fetching dmlConnections
	//
	// This function is auto-generated
	dmlConnectionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"handle",
			"label",
			"params",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(dmlConnectionTable)
	}

	// dmlConnectionInsertQuery assembles query inserting dmlConnections
	//
	// This function is auto-generated
	dmlConnectionInsertQuery = func(d goqu.DialectWrapper, res *systemType.DmlConnection) *goqu.InsertDataset {
		return d.Insert(dmlConnectionTable).
			Rows(goqu.Record{
				"id":         res.ID,
				"handle":     res.Handle,
				"label":      res.Label,
				"params":     res.Params,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
			})
	}

	// dmlConnectionUpsertQuery assembles (insert+on-conflict) query for replacing dmlConnections
	//
	// This function is auto-generated
	dmlConnectionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.DmlConnection) *goqu.InsertDataset {
		var target = `,id`

		return dmlConnectionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"handle":     res.Handle,
						"label":      res.Label,
						"params":     res.Params,
						"created_at": res.CreatedAt,
						"updated_at": res.UpdatedAt,
						"deleted_at": res.DeletedAt,
					},
				),
			)
	}

	// dmlConnectionUpdateQuery assembles query for updating dmlConnections
	//
	// This function is auto-generated
	dmlConnectionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.DmlConnection) *goqu.UpdateDataset {
		return d.Update(dmlConnectionTable).
			Set(goqu.Record{
				"handle":     res.Handle,
				"label":      res.Label,
				"params":     res.Params,
				"created_at": res.CreatedAt,
				"updated_at": res.UpdatedAt,
				"deleted_at": res.DeletedAt,
			}).
			Where(dmlConnectionPrimaryKeys(res))
	}

	// dmlConnectionDeleteQuery assembles delete query for removing dmlConnections
	//
	// This function is auto-generated
	dmlConnectionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(dmlConnectionTable).Where(ee...)
	}

	// dmlConnectionDeleteQuery assembles delete query for removing dmlConnections
	//
	// This function is auto-generated
	dmlConnectionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(dmlConnectionTable)
	}

	// dmlConnectionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	dmlConnectionPrimaryKeys = func(res *systemType.DmlConnection) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// dmlImportRunTable represents dmlImportRuns store table
	//
	// This value is auto-generated
	dmlImportRunTable = goqu.T("dml_import_runs")

	// dmlImportRunSelectQuery assembles select query for fetching dmlImportRuns
	//
	// This function is auto-generated
	dmlImportRunSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_connection",
			"rel_mapping",
			"method",
			"status",
			"processed",
			"failed",
			"error",
		).From(dmlImportRunTable)
	}

	// dmlImportRunInsertQuery assembles query inserting dmlImportRuns
	//
	// This function is auto-generated
	dmlImportRunInsertQuery = func(d goqu.DialectWrapper, res *systemType.DmlImportRun) *goqu.InsertDataset {
		return d.Insert(dmlImportRunTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_connection": res.ConnectionID,
				"rel_mapping":    res.MappingID,
				"method":         res.Method,
				"status":         res.Status,
				"processed":      res.Processed,
				"failed":         res.Failed,
				"error":          res.Error,
			})
	}

	// dmlImportRunUpsertQuery assembles (insert+on-conflict) query for replacing dmlImportRuns
	//
	// This function is auto-generated
	dmlImportRunUpsertQuery = func(d goqu.DialectWrapper, res *systemType.DmlImportRun) *goqu.InsertDataset {
		var target = `,id`

		return dmlImportRunInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_connection": res.ConnectionID,
						"rel_mapping":    res.MappingID,
						"method":         res.Method,
						"status":         res.Status,
						"processed":      res.Processed,
						"failed":         res.Failed,
						"error":          res.Error,
					},
				),
			)
	}

	// dmlImportRunUpdateQuery assembles query for updating dmlImportRuns
	//
	// This function is auto-generated
	dmlImportRunUpdateQuery = func(d goqu.DialectWrapper, res *systemType.DmlImportRun) *goqu.UpdateDataset {
		return d.Update(dmlImportRunTable).
			Set(goqu.Record{
				"rel_connection": res.ConnectionID,
				"rel_mapping":    res.MappingID,
				"method":         res.Method,
				"status":         res.Status,
				"processed":      res.Processed,
				"failed":         res.Failed,
				"error":          res.Error,
			}).
			Where(dmlImportRunPrimaryKeys(res))
	}

	// dmlImportRunDeleteQuery assembles delete query for removing dmlImportRuns
	//
	// This function is auto-generated
	dmlImportRunDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(dmlImportRunTable).Where(ee...)
	}

	// dmlImportRunDeleteQuery assembles delete query for removing dmlImportRuns
	//
	// This function is auto-generated
	dmlImportRunTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(dmlImportRunTable)
	}

	// dmlImportRunPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	dmlImportRunPrimaryKeys = func(res *systemType.DmlImportRun) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// dmlMappingTable represents dmlMappings store table
	//
	// This value is auto-generated
	dmlMappingTable = goqu.T("dml_mappings")

	// dmlMappingSelectQuery assembles select query for fetching dmlMappings
	//
	// This function is auto-generated
	dmlMappingSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_connection",
			"namespace_handle",
			"source_ident",
			"module_handle",
			"module_name",
			"skip",
			"identifier",
			"columns",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(dmlMappingTable)
	}

	// dmlMappingInsertQuery assembles query inserting dmlMappings
	//
	// This function is auto-generated
	dmlMappingInsertQuery = func(d goqu.DialectWrapper, res *systemType.DmlMapping) *goqu.InsertDataset {
		return d.Insert(dmlMappingTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_connection":   res.ConnectionID,
				"namespace_handle": res.NamespaceHandle,
				"source_ident":     res.SourceIdent,
				"module_handle":    res.ModuleHandle,
				"module_name":      res.ModuleName,
				"skip":             res.Skip,
				"identifier":       res.Identifier,
				"columns":          res.Columns,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
			})
	}

	// dmlMappingUpsertQuery assembles (insert+on-conflict) query for replacing dmlMappings
	//
	// This function is auto-generated
	dmlMappingUpsertQuery = func(d goqu.DialectWrapper, res *systemType.DmlMapping) *goqu.InsertDataset {
		var target = `,id`

		return dmlMappingInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_connection":   res.ConnectionID,
						"namespace_handle": res.NamespaceHandle,
						"source_ident":     res.SourceIdent,
						"module_handle":    res.ModuleHandle,
						"module_name":      res.ModuleName,
						"skip":             res.Skip,
						"identifier":       res.Identifier,
						"columns":          res.Columns,
						"created_at":       res.CreatedAt,
						"updated_at":       res.UpdatedAt,
						"deleted_at":       res.DeletedAt,
					},
				),
			)
	}

	// dmlMappingUpdateQuery assembles query for updating dmlMappings
	//
	// This function is auto-generated
	dmlMappingUpdateQuery = func(d goqu.DialectWrapper, res *systemType.DmlMapping) *goqu.UpdateDataset {
		return d.Update(dmlMappingTable).
			Set(goqu.Record{
				"rel_connection":   res.ConnectionID,
				"namespace_handle": res.NamespaceHandle,
				"source_ident":     res.SourceIdent,
				"module_handle":    res.ModuleHandle,
				"module_name":      res.ModuleName,
				"skip":             res.Skip,
				"identifier":       res.Identifier,
				"columns":          res.Columns,
				"created_at":       res.CreatedAt,
				"updated_at":       res.UpdatedAt,
				"deleted_at":       res.DeletedAt,
			}).
			Where(dmlMappingPrimaryKeys(res))
	}

	// dmlMappingDeleteQuery assembles delete query for removing dmlMappings
	//
	// This function is auto-generated
	dmlMappingDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(dmlMappingTable).Where(ee...)
	}

	// dmlMappingDeleteQuery assembles delete query for removing dmlMappings
	//
	// This function is auto-generated
	dmlMappingTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(dmlMappingTable)
	}

	// dmlMappingPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	dmlMappingPrimaryKeys = func(res *systemType.DmlMapping) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// federationExposedModuleTable represents federationExposedModules store table
	//
	// This value is auto-generated
	federationExposedModuleTable = goqu.T("federation_module_exposed")

	// federationExposedModuleSelectQuery assembles select query for fetching federationExposedModules
	//
	// This function is auto-generated
	federationExposedModuleSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"name",
			"rel_node",
			"rel_compose_module",
			"rel_compose_namespace",
			"fields",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(federationExposedModuleTable)
	}

	// federationExposedModuleInsertQuery assembles query inserting federationExposedModules
	//
	// This function is auto-generated
	federationExposedModuleInsertQuery = func(d goqu.DialectWrapper, res *federationType.ExposedModule) *goqu.InsertDataset {
		return d.Insert(federationExposedModuleTable).
			Rows(goqu.Record{
				"id":                    res.ID,
				"rel_tenant":            res.TenantID,
				"rel_project":           res.ProjectID,
				"handle":                res.Handle,
				"name":                  res.Name,
				"rel_node":              res.NodeID,
				"rel_compose_module":    res.ComposeModuleID,
				"rel_compose_namespace": res.ComposeNamespaceID,
				"fields":                res.Fields,
				"created_at":            res.CreatedAt,
				"updated_at":            res.UpdatedAt,
				"deleted_at":            res.DeletedAt,
				"created_by":            res.CreatedBy,
				"updated_by":            res.UpdatedBy,
				"deleted_by":            res.DeletedBy,
			})
	}

	// federationExposedModuleUpsertQuery assembles (insert+on-conflict) query for replacing federationExposedModules
	//
	// This function is auto-generated
	federationExposedModuleUpsertQuery = func(d goqu.DialectWrapper, res *federationType.ExposedModule) *goqu.InsertDataset {
		var target = `,id`

		return federationExposedModuleInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":            res.TenantID,
						"rel_project":           res.ProjectID,
						"handle":                res.Handle,
						"name":                  res.Name,
						"rel_node":              res.NodeID,
						"rel_compose_module":    res.ComposeModuleID,
						"rel_compose_namespace": res.ComposeNamespaceID,
						"fields":                res.Fields,
						"created_at":            res.CreatedAt,
						"updated_at":            res.UpdatedAt,
						"deleted_at":            res.DeletedAt,
						"created_by":            res.CreatedBy,
						"updated_by":            res.UpdatedBy,
						"deleted_by":            res.DeletedBy,
					},
				),
			)
	}

	// federationExposedModuleUpdateQuery assembles query for updating federationExposedModules
	//
	// This function is auto-generated
	federationExposedModuleUpdateQuery = func(d goqu.DialectWrapper, res *federationType.ExposedModule) *goqu.UpdateDataset {
		return d.Update(federationExposedModuleTable).
			Set(goqu.Record{
				"rel_tenant":            res.TenantID,
				"rel_project":           res.ProjectID,
				"handle":                res.Handle,
				"name":                  res.Name,
				"rel_node":              res.NodeID,
				"rel_compose_module":    res.ComposeModuleID,
				"rel_compose_namespace": res.ComposeNamespaceID,
				"fields":                res.Fields,
				"created_at":            res.CreatedAt,
				"updated_at":            res.UpdatedAt,
				"deleted_at":            res.DeletedAt,
				"created_by":            res.CreatedBy,
				"updated_by":            res.UpdatedBy,
				"deleted_by":            res.DeletedBy,
			}).
			Where(federationExposedModulePrimaryKeys(res))
	}

	// federationExposedModuleDeleteQuery assembles delete query for removing federationExposedModules
	//
	// This function is auto-generated
	federationExposedModuleDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(federationExposedModuleTable).Where(ee...)
	}

	// federationExposedModuleDeleteQuery assembles delete query for removing federationExposedModules
	//
	// This function is auto-generated
	federationExposedModuleTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(federationExposedModuleTable)
	}

	// federationExposedModulePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	federationExposedModulePrimaryKeys = func(res *federationType.ExposedModule) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// federationModuleMappingTable represents federationModuleMappings store table
	//
	// This value is auto-generated
	federationModuleMappingTable = goqu.T("federation_module_mapping")

	// federationModuleMappingSelectQuery assembles select query for fetching federationModuleMappings
	//
	// This function is auto-generated
	federationModuleMappingSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_tenant",
			"rel_project",
			"node_id",
			"rel_federation_module",
			"rel_compose_module",
			"rel_compose_namespace",
			"field_mapping",
		).From(federationModuleMappingTable)
	}

	// federationModuleMappingInsertQuery assembles query inserting federationModuleMappings
	//
	// This function is auto-generated
	federationModuleMappingInsertQuery = func(d goqu.DialectWrapper, res *federationType.ModuleMapping) *goqu.InsertDataset {
		return d.Insert(federationModuleMappingTable).
			Rows(goqu.Record{
				"rel_tenant":            res.TenantID,
				"rel_project":           res.ProjectID,
				"node_id":               res.NodeID,
				"rel_federation_module": res.FederationModuleID,
				"rel_compose_module":    res.ComposeModuleID,
				"rel_compose_namespace": res.ComposeNamespaceID,
				"field_mapping":         res.FieldMapping,
			})
	}

	// federationModuleMappingUpsertQuery assembles (insert+on-conflict) query for replacing federationModuleMappings
	//
	// This function is auto-generated
	federationModuleMappingUpsertQuery = func(d goqu.DialectWrapper, res *federationType.ModuleMapping) *goqu.InsertDataset {
		var target = `,rel_federation_module`

		return federationModuleMappingInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":            res.TenantID,
						"rel_project":           res.ProjectID,
						"node_id":               res.NodeID,
						"rel_compose_module":    res.ComposeModuleID,
						"rel_compose_namespace": res.ComposeNamespaceID,
						"field_mapping":         res.FieldMapping,
					},
				),
			)
	}

	// federationModuleMappingUpdateQuery assembles query for updating federationModuleMappings
	//
	// This function is auto-generated
	federationModuleMappingUpdateQuery = func(d goqu.DialectWrapper, res *federationType.ModuleMapping) *goqu.UpdateDataset {
		return d.Update(federationModuleMappingTable).
			Set(goqu.Record{
				"rel_tenant":            res.TenantID,
				"rel_project":           res.ProjectID,
				"node_id":               res.NodeID,
				"rel_compose_module":    res.ComposeModuleID,
				"rel_compose_namespace": res.ComposeNamespaceID,
				"field_mapping":         res.FieldMapping,
			}).
			Where(federationModuleMappingPrimaryKeys(res))
	}

	// federationModuleMappingDeleteQuery assembles delete query for removing federationModuleMappings
	//
	// This function is auto-generated
	federationModuleMappingDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(federationModuleMappingTable).Where(ee...)
	}

	// federationModuleMappingDeleteQuery assembles delete query for removing federationModuleMappings
	//
	// This function is auto-generated
	federationModuleMappingTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(federationModuleMappingTable)
	}

	// federationModuleMappingPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	federationModuleMappingPrimaryKeys = func(res *federationType.ModuleMapping) goqu.Ex {
		return goqu.Ex{
			"rel_federation_module": res.FederationModuleID,
		}
	}

	// federationNodeTable represents federationNodes store table
	//
	// This value is auto-generated
	federationNodeTable = goqu.T("federation_nodes")

	// federationNodeSelectQuery assembles select query for fetching federationNodes
	//
	// This function is auto-generated
	federationNodeSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"shared_node_id",
			"name",
			"base_url",
			"status",
			"contact",
			"pair_token",
			"auth_token",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(federationNodeTable)
	}

	// federationNodeInsertQuery assembles query inserting federationNodes
	//
	// This function is auto-generated
	federationNodeInsertQuery = func(d goqu.DialectWrapper, res *federationType.Node) *goqu.InsertDataset {
		return d.Insert(federationNodeTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_tenant":     res.TenantID,
				"shared_node_id": res.SharedNodeID,
				"name":           res.Name,
				"base_url":       res.BaseURL,
				"status":         res.Status,
				"contact":        res.Contact,
				"pair_token":     res.PairToken,
				"auth_token":     res.AuthToken,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
				"created_by":     res.CreatedBy,
				"updated_by":     res.UpdatedBy,
				"deleted_by":     res.DeletedBy,
			})
	}

	// federationNodeUpsertQuery assembles (insert+on-conflict) query for replacing federationNodes
	//
	// This function is auto-generated
	federationNodeUpsertQuery = func(d goqu.DialectWrapper, res *federationType.Node) *goqu.InsertDataset {
		var target = `,id`

		return federationNodeInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":     res.TenantID,
						"shared_node_id": res.SharedNodeID,
						"name":           res.Name,
						"base_url":       res.BaseURL,
						"status":         res.Status,
						"contact":        res.Contact,
						"pair_token":     res.PairToken,
						"auth_token":     res.AuthToken,
						"created_at":     res.CreatedAt,
						"updated_at":     res.UpdatedAt,
						"deleted_at":     res.DeletedAt,
						"created_by":     res.CreatedBy,
						"updated_by":     res.UpdatedBy,
						"deleted_by":     res.DeletedBy,
					},
				),
			)
	}

	// federationNodeUpdateQuery assembles query for updating federationNodes
	//
	// This function is auto-generated
	federationNodeUpdateQuery = func(d goqu.DialectWrapper, res *federationType.Node) *goqu.UpdateDataset {
		return d.Update(federationNodeTable).
			Set(goqu.Record{
				"rel_tenant":     res.TenantID,
				"shared_node_id": res.SharedNodeID,
				"name":           res.Name,
				"base_url":       res.BaseURL,
				"status":         res.Status,
				"contact":        res.Contact,
				"pair_token":     res.PairToken,
				"auth_token":     res.AuthToken,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
				"created_by":     res.CreatedBy,
				"updated_by":     res.UpdatedBy,
				"deleted_by":     res.DeletedBy,
			}).
			Where(federationNodePrimaryKeys(res))
	}

	// federationNodeDeleteQuery assembles delete query for removing federationNodes
	//
	// This function is auto-generated
	federationNodeDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(federationNodeTable).Where(ee...)
	}

	// federationNodeDeleteQuery assembles delete query for removing federationNodes
	//
	// This function is auto-generated
	federationNodeTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(federationNodeTable)
	}

	// federationNodePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	federationNodePrimaryKeys = func(res *federationType.Node) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// federationNodeSyncTable represents federationNodeSyncs store table
	//
	// This value is auto-generated
	federationNodeSyncTable = goqu.T("federation_nodes_sync")

	// federationNodeSyncSelectQuery assembles select query for fetching federationNodeSyncs
	//
	// This function is auto-generated
	federationNodeSyncSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_node",
			"rel_compose_module",
			"sync_type",
			"sync_status",
			"time_of_action",
		).From(federationNodeSyncTable)
	}

	// federationNodeSyncInsertQuery assembles query inserting federationNodeSyncs
	//
	// This function is auto-generated
	federationNodeSyncInsertQuery = func(d goqu.DialectWrapper, res *federationType.NodeSync) *goqu.InsertDataset {
		return d.Insert(federationNodeSyncTable).
			Rows(goqu.Record{
				"rel_node":           res.NodeID,
				"rel_compose_module": res.ModuleID,
				"sync_type":          res.SyncType,
				"sync_status":        res.SyncStatus,
				"time_of_action":     res.TimeOfAction,
			})
	}

	// federationNodeSyncUpsertQuery assembles (insert+on-conflict) query for replacing federationNodeSyncs
	//
	// This function is auto-generated
	federationNodeSyncUpsertQuery = func(d goqu.DialectWrapper, res *federationType.NodeSync) *goqu.InsertDataset {
		var target = ``

		return federationNodeSyncInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_node":           res.NodeID,
						"rel_compose_module": res.ModuleID,
						"sync_type":          res.SyncType,
						"sync_status":        res.SyncStatus,
						"time_of_action":     res.TimeOfAction,
					},
				),
			)
	}

	// federationNodeSyncUpdateQuery assembles query for updating federationNodeSyncs
	//
	// This function is auto-generated
	federationNodeSyncUpdateQuery = func(d goqu.DialectWrapper, res *federationType.NodeSync) *goqu.UpdateDataset {
		return d.Update(federationNodeSyncTable).
			Set(goqu.Record{
				"rel_node":           res.NodeID,
				"rel_compose_module": res.ModuleID,
				"sync_type":          res.SyncType,
				"sync_status":        res.SyncStatus,
				"time_of_action":     res.TimeOfAction,
			}).
			Where(federationNodeSyncPrimaryKeys(res))
	}

	// federationNodeSyncDeleteQuery assembles delete query for removing federationNodeSyncs
	//
	// This function is auto-generated
	federationNodeSyncDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(federationNodeSyncTable).Where(ee...)
	}

	// federationNodeSyncDeleteQuery assembles delete query for removing federationNodeSyncs
	//
	// This function is auto-generated
	federationNodeSyncTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(federationNodeSyncTable)
	}

	// federationNodeSyncPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	federationNodeSyncPrimaryKeys = func(res *federationType.NodeSync) goqu.Ex {
		return goqu.Ex{}
	}

	// federationSharedModuleTable represents federationSharedModules store table
	//
	// This value is auto-generated
	federationSharedModuleTable = goqu.T("federation_module_shared")

	// federationSharedModuleSelectQuery assembles select query for fetching federationSharedModules
	//
	// This function is auto-generated
	federationSharedModuleSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"rel_node",
			"name",
			"xref_module",
			"fields",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(federationSharedModuleTable)
	}

	// federationSharedModuleInsertQuery assembles query inserting federationSharedModules
	//
	// This function is auto-generated
	federationSharedModuleInsertQuery = func(d goqu.DialectWrapper, res *federationType.SharedModule) *goqu.InsertDataset {
		return d.Insert(federationSharedModuleTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"rel_node":    res.NodeID,
				"name":        res.Name,
				"xref_module": res.ExternalFederationModuleID,
				"fields":      res.Fields,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// federationSharedModuleUpsertQuery assembles (insert+on-conflict) query for replacing federationSharedModules
	//
	// This function is auto-generated
	federationSharedModuleUpsertQuery = func(d goqu.DialectWrapper, res *federationType.SharedModule) *goqu.InsertDataset {
		var target = `,id`

		return federationSharedModuleInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"handle":      res.Handle,
						"rel_node":    res.NodeID,
						"name":        res.Name,
						"xref_module": res.ExternalFederationModuleID,
						"fields":      res.Fields,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// federationSharedModuleUpdateQuery assembles query for updating federationSharedModules
	//
	// This function is auto-generated
	federationSharedModuleUpdateQuery = func(d goqu.DialectWrapper, res *federationType.SharedModule) *goqu.UpdateDataset {
		return d.Update(federationSharedModuleTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"rel_node":    res.NodeID,
				"name":        res.Name,
				"xref_module": res.ExternalFederationModuleID,
				"fields":      res.Fields,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(federationSharedModulePrimaryKeys(res))
	}

	// federationSharedModuleDeleteQuery assembles delete query for removing federationSharedModules
	//
	// This function is auto-generated
	federationSharedModuleDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(federationSharedModuleTable).Where(ee...)
	}

	// federationSharedModuleDeleteQuery assembles delete query for removing federationSharedModules
	//
	// This function is auto-generated
	federationSharedModuleTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(federationSharedModuleTable)
	}

	// federationSharedModulePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	federationSharedModulePrimaryKeys = func(res *federationType.SharedModule) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// flagTable represents flags store table
	//
	// This value is auto-generated
	flagTable = goqu.T("flags")

	// flagSelectQuery assembles select query for fetching flags
	//
	// This function is auto-generated
	flagSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"kind",
			"rel_resource",
			"owned_by",
			"name",
			"active",
		).From(flagTable)
	}

	// flagInsertQuery assembles query inserting flags
	//
	// This function is auto-generated
	flagInsertQuery = func(d goqu.DialectWrapper, res *flagType.Flag) *goqu.InsertDataset {
		return d.Insert(flagTable).
			Rows(goqu.Record{
				"kind":         res.Kind,
				"rel_resource": res.ResourceID,
				"owned_by":     res.OwnedBy,
				"name":         res.Name,
				"active":       res.Active,
			})
	}

	// flagUpsertQuery assembles (insert+on-conflict) query for replacing flags
	//
	// This function is auto-generated
	flagUpsertQuery = func(d goqu.DialectWrapper, res *flagType.Flag) *goqu.InsertDataset {
		var target = `,kind,rel_resource,owned_by,LOWER(name)`

		return flagInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"active": res.Active,
					},
				),
			)
	}

	// flagUpdateQuery assembles query for updating flags
	//
	// This function is auto-generated
	flagUpdateQuery = func(d goqu.DialectWrapper, res *flagType.Flag) *goqu.UpdateDataset {
		return d.Update(flagTable).
			Set(goqu.Record{
				"active": res.Active,
			}).
			Where(flagPrimaryKeys(res))
	}

	// flagDeleteQuery assembles delete query for removing flags
	//
	// This function is auto-generated
	flagDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(flagTable).Where(ee...)
	}

	// flagDeleteQuery assembles delete query for removing flags
	//
	// This function is auto-generated
	flagTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(flagTable)
	}

	// flagPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	flagPrimaryKeys = func(res *flagType.Flag) goqu.Ex {
		return goqu.Ex{
			"kind":         res.Kind,
			"rel_resource": res.ResourceID,
			"owned_by":     res.OwnedBy,
			"name":         res.Name,
		}
	}

	// knowledgeBaseTable represents knowledgeBases store table
	//
	// This value is auto-generated
	knowledgeBaseTable = goqu.T("knowledge_bases")

	// knowledgeBaseSelectQuery assembles select query for fetching knowledgeBases
	//
	// This function is auto-generated
	knowledgeBaseSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"title",
			"description",
			"context",
			"auto_retrieve",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(knowledgeBaseTable)
	}

	// knowledgeBaseInsertQuery assembles query inserting knowledgeBases
	//
	// This function is auto-generated
	knowledgeBaseInsertQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgeBase) *goqu.InsertDataset {
		return d.Insert(knowledgeBaseTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"handle":        res.Handle,
				"title":         res.Title,
				"description":   res.Description,
				"context":       res.Context,
				"auto_retrieve": res.AutoRetrieve,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// knowledgeBaseUpsertQuery assembles (insert+on-conflict) query for replacing knowledgeBases
	//
	// This function is auto-generated
	knowledgeBaseUpsertQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgeBase) *goqu.InsertDataset {
		var target = `,id`

		return knowledgeBaseInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"handle":        res.Handle,
						"title":         res.Title,
						"description":   res.Description,
						"context":       res.Context,
						"auto_retrieve": res.AutoRetrieve,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// knowledgeBaseUpdateQuery assembles query for updating knowledgeBases
	//
	// This function is auto-generated
	knowledgeBaseUpdateQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgeBase) *goqu.UpdateDataset {
		return d.Update(knowledgeBaseTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"handle":        res.Handle,
				"title":         res.Title,
				"description":   res.Description,
				"context":       res.Context,
				"auto_retrieve": res.AutoRetrieve,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(knowledgeBasePrimaryKeys(res))
	}

	// knowledgeBaseDeleteQuery assembles delete query for removing knowledgeBases
	//
	// This function is auto-generated
	knowledgeBaseDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(knowledgeBaseTable).Where(ee...)
	}

	// knowledgeBaseDeleteQuery assembles delete query for removing knowledgeBases
	//
	// This function is auto-generated
	knowledgeBaseTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(knowledgeBaseTable)
	}

	// knowledgeBasePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	knowledgeBasePrimaryKeys = func(res *systemType.KnowledgeBase) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// knowledgePassageTable represents knowledgePassages store table
	//
	// This value is auto-generated
	knowledgePassageTable = goqu.T("knowledge_passages")

	// knowledgePassageSelectQuery assembles select query for fetching knowledgePassages
	//
	// This function is auto-generated
	knowledgePassageSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_knowledge_base",
			"rel_source",
			"ordinal",
			"ref",
			"heading",
			"text",
		).From(knowledgePassageTable)
	}

	// knowledgePassageInsertQuery assembles query inserting knowledgePassages
	//
	// This function is auto-generated
	knowledgePassageInsertQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgePassage) *goqu.InsertDataset {
		return d.Insert(knowledgePassageTable).
			Rows(goqu.Record{
				"id":                 res.ID,
				"rel_tenant":         res.TenantID,
				"rel_knowledge_base": res.KnowledgeBaseID,
				"rel_source":         res.SourceID,
				"ordinal":            res.Ordinal,
				"ref":                res.Ref,
				"heading":            res.Heading,
				"text":               res.Text,
			})
	}

	// knowledgePassageUpsertQuery assembles (insert+on-conflict) query for replacing knowledgePassages
	//
	// This function is auto-generated
	knowledgePassageUpsertQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgePassage) *goqu.InsertDataset {
		var target = `,id`

		return knowledgePassageInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":         res.TenantID,
						"rel_knowledge_base": res.KnowledgeBaseID,
						"rel_source":         res.SourceID,
						"ordinal":            res.Ordinal,
						"ref":                res.Ref,
						"heading":            res.Heading,
						"text":               res.Text,
					},
				),
			)
	}

	// knowledgePassageUpdateQuery assembles query for updating knowledgePassages
	//
	// This function is auto-generated
	knowledgePassageUpdateQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgePassage) *goqu.UpdateDataset {
		return d.Update(knowledgePassageTable).
			Set(goqu.Record{
				"rel_tenant":         res.TenantID,
				"rel_knowledge_base": res.KnowledgeBaseID,
				"rel_source":         res.SourceID,
				"ordinal":            res.Ordinal,
				"ref":                res.Ref,
				"heading":            res.Heading,
				"text":               res.Text,
			}).
			Where(knowledgePassagePrimaryKeys(res))
	}

	// knowledgePassageDeleteQuery assembles delete query for removing knowledgePassages
	//
	// This function is auto-generated
	knowledgePassageDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(knowledgePassageTable).Where(ee...)
	}

	// knowledgePassageDeleteQuery assembles delete query for removing knowledgePassages
	//
	// This function is auto-generated
	knowledgePassageTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(knowledgePassageTable)
	}

	// knowledgePassagePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	knowledgePassagePrimaryKeys = func(res *systemType.KnowledgePassage) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// knowledgeSourceTable represents knowledgeSources store table
	//
	// This value is auto-generated
	knowledgeSourceTable = goqu.T("knowledge_sources")

	// knowledgeSourceSelectQuery assembles select query for fetching knowledgeSources
	//
	// This function is auto-generated
	knowledgeSourceSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_knowledge_base",
			"kind",
			"title",
			"rel_attachment",
			"url",
			"status",
			"error",
			"passages",
			"content_hash",
			"indexed_at",
			"created_at",
			"updated_at",
			"created_by",
			"updated_by",
		).From(knowledgeSourceTable)
	}

	// knowledgeSourceInsertQuery assembles query inserting knowledgeSources
	//
	// This function is auto-generated
	knowledgeSourceInsertQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgeSource) *goqu.InsertDataset {
		return d.Insert(knowledgeSourceTable).
			Rows(goqu.Record{
				"id":                 res.ID,
				"rel_tenant":         res.TenantID,
				"rel_project":        res.ProjectID,
				"rel_knowledge_base": res.KnowledgeBaseID,
				"kind":               res.Kind,
				"title":              res.Title,
				"rel_attachment":     res.AttachmentID,
				"url":                res.URL,
				"status":             res.Status,
				"error":              res.Error,
				"passages":           res.Passages,
				"content_hash":       res.ContentHash,
				"indexed_at":         res.IndexedAt,
				"created_at":         res.CreatedAt,
				"updated_at":         res.UpdatedAt,
				"created_by":         res.CreatedBy,
				"updated_by":         res.UpdatedBy,
			})
	}

	// knowledgeSourceUpsertQuery assembles (insert+on-conflict) query for replacing knowledgeSources
	//
	// This function is auto-generated
	knowledgeSourceUpsertQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgeSource) *goqu.InsertDataset {
		var target = `,id`

		return knowledgeSourceInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":         res.TenantID,
						"rel_project":        res.ProjectID,
						"rel_knowledge_base": res.KnowledgeBaseID,
						"kind":               res.Kind,
						"title":              res.Title,
						"rel_attachment":     res.AttachmentID,
						"url":                res.URL,
						"status":             res.Status,
						"error":              res.Error,
						"passages":           res.Passages,
						"content_hash":       res.ContentHash,
						"indexed_at":         res.IndexedAt,
						"created_at":         res.CreatedAt,
						"updated_at":         res.UpdatedAt,
						"created_by":         res.CreatedBy,
						"updated_by":         res.UpdatedBy,
					},
				),
			)
	}

	// knowledgeSourceUpdateQuery assembles query for updating knowledgeSources
	//
	// This function is auto-generated
	knowledgeSourceUpdateQuery = func(d goqu.DialectWrapper, res *systemType.KnowledgeSource) *goqu.UpdateDataset {
		return d.Update(knowledgeSourceTable).
			Set(goqu.Record{
				"rel_tenant":         res.TenantID,
				"rel_project":        res.ProjectID,
				"rel_knowledge_base": res.KnowledgeBaseID,
				"kind":               res.Kind,
				"title":              res.Title,
				"rel_attachment":     res.AttachmentID,
				"url":                res.URL,
				"status":             res.Status,
				"error":              res.Error,
				"passages":           res.Passages,
				"content_hash":       res.ContentHash,
				"indexed_at":         res.IndexedAt,
				"created_at":         res.CreatedAt,
				"updated_at":         res.UpdatedAt,
				"created_by":         res.CreatedBy,
				"updated_by":         res.UpdatedBy,
			}).
			Where(knowledgeSourcePrimaryKeys(res))
	}

	// knowledgeSourceDeleteQuery assembles delete query for removing knowledgeSources
	//
	// This function is auto-generated
	knowledgeSourceDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(knowledgeSourceTable).Where(ee...)
	}

	// knowledgeSourceDeleteQuery assembles delete query for removing knowledgeSources
	//
	// This function is auto-generated
	knowledgeSourceTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(knowledgeSourceTable)
	}

	// knowledgeSourcePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	knowledgeSourcePrimaryKeys = func(res *systemType.KnowledgeSource) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// labelTable represents labels store table
	//
	// This value is auto-generated
	labelTable = goqu.T("labels")

	// labelSelectQuery assembles select query for fetching labels
	//
	// This function is auto-generated
	labelSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"kind",
			"rel_resource",
			"name",
			"value",
		).From(labelTable)
	}

	// labelInsertQuery assembles query inserting labels
	//
	// This function is auto-generated
	labelInsertQuery = func(d goqu.DialectWrapper, res *labelsType.Label) *goqu.InsertDataset {
		return d.Insert(labelTable).
			Rows(goqu.Record{
				"kind":         res.Kind,
				"rel_resource": res.ResourceID,
				"name":         res.Name,
				"value":        res.Value,
			})
	}

	// labelUpsertQuery assembles (insert+on-conflict) query for replacing labels
	//
	// This function is auto-generated
	labelUpsertQuery = func(d goqu.DialectWrapper, res *labelsType.Label) *goqu.InsertDataset {
		var target = `,kind,rel_resource,LOWER(name)`

		return labelInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"value": res.Value,
					},
				),
			)
	}

	// labelUpdateQuery assembles query for updating labels
	//
	// This function is auto-generated
	labelUpdateQuery = func(d goqu.DialectWrapper, res *labelsType.Label) *goqu.UpdateDataset {
		return d.Update(labelTable).
			Set(goqu.Record{
				"value": res.Value,
			}).
			Where(labelPrimaryKeys(res))
	}

	// labelDeleteQuery assembles delete query for removing labels
	//
	// This function is auto-generated
	labelDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(labelTable).Where(ee...)
	}

	// labelDeleteQuery assembles delete query for removing labels
	//
	// This function is auto-generated
	labelTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(labelTable)
	}

	// labelPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	labelPrimaryKeys = func(res *labelsType.Label) goqu.Ex {
		return goqu.Ex{
			"kind":         res.Kind,
			"rel_resource": res.ResourceID,
			"name":         res.Name,
		}
	}

	// labelDefinitionTable represents labelDefinitions store table
	//
	// This value is auto-generated
	labelDefinitionTable = goqu.T("label_definitions")

	// labelDefinitionSelectQuery assembles select query for fetching labelDefinitions
	//
	// This function is auto-generated
	labelDefinitionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"key",
			"name",
			"color",
			"icon",
			"description",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(labelDefinitionTable)
	}

	// labelDefinitionInsertQuery assembles query inserting labelDefinitions
	//
	// This function is auto-generated
	labelDefinitionInsertQuery = func(d goqu.DialectWrapper, res *systemType.LabelDefinition) *goqu.InsertDataset {
		return d.Insert(labelDefinitionTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"key":         res.Key,
				"name":        res.Name,
				"color":       res.Color,
				"icon":        res.Icon,
				"description": res.Description,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// labelDefinitionUpsertQuery assembles (insert+on-conflict) query for replacing labelDefinitions
	//
	// This function is auto-generated
	labelDefinitionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.LabelDefinition) *goqu.InsertDataset {
		var target = `,id`

		return labelDefinitionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"key":         res.Key,
						"name":        res.Name,
						"color":       res.Color,
						"icon":        res.Icon,
						"description": res.Description,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// labelDefinitionUpdateQuery assembles query for updating labelDefinitions
	//
	// This function is auto-generated
	labelDefinitionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.LabelDefinition) *goqu.UpdateDataset {
		return d.Update(labelDefinitionTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"key":         res.Key,
				"name":        res.Name,
				"color":       res.Color,
				"icon":        res.Icon,
				"description": res.Description,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(labelDefinitionPrimaryKeys(res))
	}

	// labelDefinitionDeleteQuery assembles delete query for removing labelDefinitions
	//
	// This function is auto-generated
	labelDefinitionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(labelDefinitionTable).Where(ee...)
	}

	// labelDefinitionDeleteQuery assembles delete query for removing labelDefinitions
	//
	// This function is auto-generated
	labelDefinitionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(labelDefinitionTable)
	}

	// labelDefinitionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	labelDefinitionPrimaryKeys = func(res *systemType.LabelDefinition) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// llmProviderTable represents llmProviders store table
	//
	// This value is auto-generated
	llmProviderTable = goqu.T("llm_providers")

	// llmProviderSelectQuery assembles select query for fetching llmProviders
	//
	// This function is auto-generated
	llmProviderSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"status",
			"provider",
			"rel_credential",
			"meta",
			"config",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(llmProviderTable)
	}

	// llmProviderInsertQuery assembles query inserting llmProviders
	//
	// This function is auto-generated
	llmProviderInsertQuery = func(d goqu.DialectWrapper, res *systemType.LlmProvider) *goqu.InsertDataset {
		return d.Insert(llmProviderTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"handle":         res.Handle,
				"status":         res.Status,
				"provider":       res.Provider,
				"rel_credential": res.CredentialID,
				"meta":           res.Meta,
				"config":         res.Config,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
				"created_by":     res.CreatedBy,
				"updated_by":     res.UpdatedBy,
				"deleted_by":     res.DeletedBy,
			})
	}

	// llmProviderUpsertQuery assembles (insert+on-conflict) query for replacing llmProviders
	//
	// This function is auto-generated
	llmProviderUpsertQuery = func(d goqu.DialectWrapper, res *systemType.LlmProvider) *goqu.InsertDataset {
		var target = `,id`

		return llmProviderInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":     res.TenantID,
						"rel_project":    res.ProjectID,
						"handle":         res.Handle,
						"status":         res.Status,
						"provider":       res.Provider,
						"rel_credential": res.CredentialID,
						"meta":           res.Meta,
						"config":         res.Config,
						"created_at":     res.CreatedAt,
						"updated_at":     res.UpdatedAt,
						"deleted_at":     res.DeletedAt,
						"created_by":     res.CreatedBy,
						"updated_by":     res.UpdatedBy,
						"deleted_by":     res.DeletedBy,
					},
				),
			)
	}

	// llmProviderUpdateQuery assembles query for updating llmProviders
	//
	// This function is auto-generated
	llmProviderUpdateQuery = func(d goqu.DialectWrapper, res *systemType.LlmProvider) *goqu.UpdateDataset {
		return d.Update(llmProviderTable).
			Set(goqu.Record{
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"handle":         res.Handle,
				"status":         res.Status,
				"provider":       res.Provider,
				"rel_credential": res.CredentialID,
				"meta":           res.Meta,
				"config":         res.Config,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
				"created_by":     res.CreatedBy,
				"updated_by":     res.UpdatedBy,
				"deleted_by":     res.DeletedBy,
			}).
			Where(llmProviderPrimaryKeys(res))
	}

	// llmProviderDeleteQuery assembles delete query for removing llmProviders
	//
	// This function is auto-generated
	llmProviderDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(llmProviderTable).Where(ee...)
	}

	// llmProviderDeleteQuery assembles delete query for removing llmProviders
	//
	// This function is auto-generated
	llmProviderTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(llmProviderTable)
	}

	// llmProviderPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	llmProviderPrimaryKeys = func(res *systemType.LlmProvider) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// llmUsageTable represents llmUsages store table
	//
	// This value is auto-generated
	llmUsageTable = goqu.T("llm_usages")

	// llmUsageSelectQuery assembles select query for fetching llmUsages
	//
	// This function is auto-generated
	llmUsageSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_agent",
			"rel_conversation",
			"rel_chat_room",
			"rel_llm_provider",
			"model",
			"kind",
			"input_tokens",
			"cache_read_tokens",
			"cache_write_tokens",
			"output_tokens",
			"created_at",
			"created_by",
		).From(llmUsageTable)
	}

	// llmUsageInsertQuery assembles query inserting llmUsages
	//
	// This function is auto-generated
	llmUsageInsertQuery = func(d goqu.DialectWrapper, res *systemType.LlmUsage) *goqu.InsertDataset {
		return d.Insert(llmUsageTable).
			Rows(goqu.Record{
				"id":                 res.ID,
				"rel_tenant":         res.TenantID,
				"rel_project":        res.ProjectID,
				"rel_agent":          res.AgentID,
				"rel_conversation":   res.ConversationID,
				"rel_chat_room":      res.ChatRoomID,
				"rel_llm_provider":   res.LlmProviderID,
				"model":              res.Model,
				"kind":               res.Kind,
				"input_tokens":       res.InputTokens,
				"cache_read_tokens":  res.CacheReadTokens,
				"cache_write_tokens": res.CacheWriteTokens,
				"output_tokens":      res.OutputTokens,
				"created_at":         res.CreatedAt,
				"created_by":         res.CreatedBy,
			})
	}

	// llmUsageUpsertQuery assembles (insert+on-conflict) query for replacing llmUsages
	//
	// This function is auto-generated
	llmUsageUpsertQuery = func(d goqu.DialectWrapper, res *systemType.LlmUsage) *goqu.InsertDataset {
		var target = `,id`

		return llmUsageInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":         res.TenantID,
						"rel_project":        res.ProjectID,
						"rel_agent":          res.AgentID,
						"rel_conversation":   res.ConversationID,
						"rel_chat_room":      res.ChatRoomID,
						"rel_llm_provider":   res.LlmProviderID,
						"model":              res.Model,
						"kind":               res.Kind,
						"input_tokens":       res.InputTokens,
						"cache_read_tokens":  res.CacheReadTokens,
						"cache_write_tokens": res.CacheWriteTokens,
						"output_tokens":      res.OutputTokens,
						"created_at":         res.CreatedAt,
						"created_by":         res.CreatedBy,
					},
				),
			)
	}

	// llmUsageUpdateQuery assembles query for updating llmUsages
	//
	// This function is auto-generated
	llmUsageUpdateQuery = func(d goqu.DialectWrapper, res *systemType.LlmUsage) *goqu.UpdateDataset {
		return d.Update(llmUsageTable).
			Set(goqu.Record{
				"rel_tenant":         res.TenantID,
				"rel_project":        res.ProjectID,
				"rel_agent":          res.AgentID,
				"rel_conversation":   res.ConversationID,
				"rel_chat_room":      res.ChatRoomID,
				"rel_llm_provider":   res.LlmProviderID,
				"model":              res.Model,
				"kind":               res.Kind,
				"input_tokens":       res.InputTokens,
				"cache_read_tokens":  res.CacheReadTokens,
				"cache_write_tokens": res.CacheWriteTokens,
				"output_tokens":      res.OutputTokens,
				"created_at":         res.CreatedAt,
				"created_by":         res.CreatedBy,
			}).
			Where(llmUsagePrimaryKeys(res))
	}

	// llmUsageDeleteQuery assembles delete query for removing llmUsages
	//
	// This function is auto-generated
	llmUsageDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(llmUsageTable).Where(ee...)
	}

	// llmUsageDeleteQuery assembles delete query for removing llmUsages
	//
	// This function is auto-generated
	llmUsageTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(llmUsageTable)
	}

	// llmUsagePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	llmUsagePrimaryKeys = func(res *systemType.LlmUsage) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// mcpSessionTable represents mcpSessions store table
	//
	// This value is auto-generated
	mcpSessionTable = goqu.T("mcp_sessions")

	// mcpSessionSelectQuery assembles select query for fetching mcpSessions
	//
	// This function is auto-generated
	mcpSessionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"transport_session",
			"rel_user",
			"rel_auth_client",
			"client_name",
			"client_version",
			"scopes",
			"transport",
			"server_name",
			"server_version",
			"trace_id",
			"created_at",
			"last_call_at",
		).From(mcpSessionTable)
	}

	// mcpSessionInsertQuery assembles query inserting mcpSessions
	//
	// This function is auto-generated
	mcpSessionInsertQuery = func(d goqu.DialectWrapper, res *systemType.McpSession) *goqu.InsertDataset {
		return d.Insert(mcpSessionTable).
			Rows(goqu.Record{
				"id":                res.ID,
				"transport_session": res.TransportSession,
				"rel_user":          res.UserID,
				"rel_auth_client":   res.AuthClientID,
				"client_name":       res.ClientName,
				"client_version":    res.ClientVersion,
				"scopes":            res.Scopes,
				"transport":         res.Transport,
				"server_name":       res.ServerName,
				"server_version":    res.ServerVersion,
				"trace_id":          res.TraceID,
				"created_at":        res.CreatedAt,
				"last_call_at":      res.LastCallAt,
			})
	}

	// mcpSessionUpsertQuery assembles (insert+on-conflict) query for replacing mcpSessions
	//
	// This function is auto-generated
	mcpSessionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.McpSession) *goqu.InsertDataset {
		var target = `,id`

		return mcpSessionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"transport_session": res.TransportSession,
						"rel_user":          res.UserID,
						"rel_auth_client":   res.AuthClientID,
						"client_name":       res.ClientName,
						"client_version":    res.ClientVersion,
						"scopes":            res.Scopes,
						"transport":         res.Transport,
						"server_name":       res.ServerName,
						"server_version":    res.ServerVersion,
						"trace_id":          res.TraceID,
						"created_at":        res.CreatedAt,
						"last_call_at":      res.LastCallAt,
					},
				),
			)
	}

	// mcpSessionUpdateQuery assembles query for updating mcpSessions
	//
	// This function is auto-generated
	mcpSessionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.McpSession) *goqu.UpdateDataset {
		return d.Update(mcpSessionTable).
			Set(goqu.Record{
				"transport_session": res.TransportSession,
				"rel_user":          res.UserID,
				"rel_auth_client":   res.AuthClientID,
				"client_name":       res.ClientName,
				"client_version":    res.ClientVersion,
				"scopes":            res.Scopes,
				"transport":         res.Transport,
				"server_name":       res.ServerName,
				"server_version":    res.ServerVersion,
				"trace_id":          res.TraceID,
				"created_at":        res.CreatedAt,
				"last_call_at":      res.LastCallAt,
			}).
			Where(mcpSessionPrimaryKeys(res))
	}

	// mcpSessionDeleteQuery assembles delete query for removing mcpSessions
	//
	// This function is auto-generated
	mcpSessionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(mcpSessionTable).Where(ee...)
	}

	// mcpSessionDeleteQuery assembles delete query for removing mcpSessions
	//
	// This function is auto-generated
	mcpSessionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(mcpSessionTable)
	}

	// mcpSessionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	mcpSessionPrimaryKeys = func(res *systemType.McpSession) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// mcpToolCallTable represents mcpToolCalls store table
	//
	// This value is auto-generated
	mcpToolCallTable = goqu.T("mcp_tool_calls")

	// mcpToolCallSelectQuery assembles select query for fetching mcpToolCalls
	//
	// This function is auto-generated
	mcpToolCallSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_session",
			"tool",
			"risk",
			"outcome",
			"error_code",
			"args",
			"result",
			"rel_project",
			"rel_root_project",
			"sections",
			"created_at",
			"duration_ms",
		).From(mcpToolCallTable)
	}

	// mcpToolCallInsertQuery assembles query inserting mcpToolCalls
	//
	// This function is auto-generated
	mcpToolCallInsertQuery = func(d goqu.DialectWrapper, res *systemType.McpToolCall) *goqu.InsertDataset {
		return d.Insert(mcpToolCallTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_session":      res.SessionID,
				"tool":             res.Tool,
				"risk":             res.Risk,
				"outcome":          res.Outcome,
				"error_code":       res.ErrorCode,
				"args":             res.Args,
				"result":           res.Result,
				"rel_project":      res.ProjectID,
				"rel_root_project": res.RootProjectID,
				"sections":         res.Sections,
				"created_at":       res.CreatedAt,
				"duration_ms":      res.DurationMs,
			})
	}

	// mcpToolCallUpsertQuery assembles (insert+on-conflict) query for replacing mcpToolCalls
	//
	// This function is auto-generated
	mcpToolCallUpsertQuery = func(d goqu.DialectWrapper, res *systemType.McpToolCall) *goqu.InsertDataset {
		var target = `,id`

		return mcpToolCallInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_session":      res.SessionID,
						"tool":             res.Tool,
						"risk":             res.Risk,
						"outcome":          res.Outcome,
						"error_code":       res.ErrorCode,
						"args":             res.Args,
						"result":           res.Result,
						"rel_project":      res.ProjectID,
						"rel_root_project": res.RootProjectID,
						"sections":         res.Sections,
						"created_at":       res.CreatedAt,
						"duration_ms":      res.DurationMs,
					},
				),
			)
	}

	// mcpToolCallUpdateQuery assembles query for updating mcpToolCalls
	//
	// This function is auto-generated
	mcpToolCallUpdateQuery = func(d goqu.DialectWrapper, res *systemType.McpToolCall) *goqu.UpdateDataset {
		return d.Update(mcpToolCallTable).
			Set(goqu.Record{
				"rel_session":      res.SessionID,
				"tool":             res.Tool,
				"risk":             res.Risk,
				"outcome":          res.Outcome,
				"error_code":       res.ErrorCode,
				"args":             res.Args,
				"result":           res.Result,
				"rel_project":      res.ProjectID,
				"rel_root_project": res.RootProjectID,
				"sections":         res.Sections,
				"created_at":       res.CreatedAt,
				"duration_ms":      res.DurationMs,
			}).
			Where(mcpToolCallPrimaryKeys(res))
	}

	// mcpToolCallDeleteQuery assembles delete query for removing mcpToolCalls
	//
	// This function is auto-generated
	mcpToolCallDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(mcpToolCallTable).Where(ee...)
	}

	// mcpToolCallDeleteQuery assembles delete query for removing mcpToolCalls
	//
	// This function is auto-generated
	mcpToolCallTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(mcpToolCallTable)
	}

	// mcpToolCallPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	mcpToolCallPrimaryKeys = func(res *systemType.McpToolCall) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// notificationTable represents notifications store table
	//
	// This value is auto-generated
	notificationTable = goqu.T("notifications")

	// notificationSelectQuery assembles select query for fetching notifications
	//
	// This function is auto-generated
	notificationSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"kind",
			"config",
			"recipient",
			"created_by",
			"read_at",
			"email_due_at",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(notificationTable)
	}

	// notificationInsertQuery assembles query inserting notifications
	//
	// This function is auto-generated
	notificationInsertQuery = func(d goqu.DialectWrapper, res *systemType.Notification) *goqu.InsertDataset {
		return d.Insert(notificationTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"kind":         res.Kind,
				"config":       res.Config,
				"recipient":    res.Recipient,
				"created_by":   res.CreatedBy,
				"read_at":      res.ReadAt,
				"email_due_at": res.EmailDueAt,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
			})
	}

	// notificationUpsertQuery assembles (insert+on-conflict) query for replacing notifications
	//
	// This function is auto-generated
	notificationUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Notification) *goqu.InsertDataset {
		var target = `,id`

		return notificationInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":   res.TenantID,
						"rel_project":  res.ProjectID,
						"kind":         res.Kind,
						"config":       res.Config,
						"recipient":    res.Recipient,
						"created_by":   res.CreatedBy,
						"read_at":      res.ReadAt,
						"email_due_at": res.EmailDueAt,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
					},
				),
			)
	}

	// notificationUpdateQuery assembles query for updating notifications
	//
	// This function is auto-generated
	notificationUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Notification) *goqu.UpdateDataset {
		return d.Update(notificationTable).
			Set(goqu.Record{
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"kind":         res.Kind,
				"config":       res.Config,
				"recipient":    res.Recipient,
				"created_by":   res.CreatedBy,
				"read_at":      res.ReadAt,
				"email_due_at": res.EmailDueAt,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
			}).
			Where(notificationPrimaryKeys(res))
	}

	// notificationDeleteQuery assembles delete query for removing notifications
	//
	// This function is auto-generated
	notificationDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(notificationTable).Where(ee...)
	}

	// notificationDeleteQuery assembles delete query for removing notifications
	//
	// This function is auto-generated
	notificationTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(notificationTable)
	}

	// notificationPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	notificationPrimaryKeys = func(res *systemType.Notification) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectTable represents projects store table
	//
	// This value is auto-generated
	projectTable = goqu.T("projects")

	// projectSelectQuery assembles select query for fetching projects
	//
	// This function is auto-generated
	projectSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"handle",
			"status",
			"config",
			"meta",
			"root_project_id",
			"parent_revision_id",
			"revision",
			"archived_at",
			"approvals",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectTable)
	}

	// projectInsertQuery assembles query inserting projects
	//
	// This function is auto-generated
	projectInsertQuery = func(d goqu.DialectWrapper, res *systemType.Project) *goqu.InsertDataset {
		return d.Insert(projectTable).
			Rows(goqu.Record{
				"id":                 res.ID,
				"rel_tenant":         res.TenantID,
				"handle":             res.Handle,
				"status":             res.Status,
				"config":             res.Config,
				"meta":               res.Meta,
				"root_project_id":    res.ProjectID,
				"parent_revision_id": res.ParentRevisionID,
				"revision":           res.Revision,
				"archived_at":        res.ArchivedAt,
				"approvals":          res.Approvals,
				"created_at":         res.CreatedAt,
				"updated_at":         res.UpdatedAt,
				"deleted_at":         res.DeletedAt,
				"created_by":         res.CreatedBy,
				"updated_by":         res.UpdatedBy,
				"deleted_by":         res.DeletedBy,
			})
	}

	// projectUpsertQuery assembles (insert+on-conflict) query for replacing projects
	//
	// This function is auto-generated
	projectUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Project) *goqu.InsertDataset {
		var target = `,id`

		return projectInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":         res.TenantID,
						"handle":             res.Handle,
						"status":             res.Status,
						"config":             res.Config,
						"meta":               res.Meta,
						"root_project_id":    res.ProjectID,
						"parent_revision_id": res.ParentRevisionID,
						"revision":           res.Revision,
						"archived_at":        res.ArchivedAt,
						"approvals":          res.Approvals,
						"created_at":         res.CreatedAt,
						"updated_at":         res.UpdatedAt,
						"deleted_at":         res.DeletedAt,
						"created_by":         res.CreatedBy,
						"updated_by":         res.UpdatedBy,
						"deleted_by":         res.DeletedBy,
					},
				),
			)
	}

	// projectUpdateQuery assembles query for updating projects
	//
	// This function is auto-generated
	projectUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Project) *goqu.UpdateDataset {
		return d.Update(projectTable).
			Set(goqu.Record{
				"rel_tenant":         res.TenantID,
				"handle":             res.Handle,
				"status":             res.Status,
				"config":             res.Config,
				"meta":               res.Meta,
				"root_project_id":    res.ProjectID,
				"parent_revision_id": res.ParentRevisionID,
				"revision":           res.Revision,
				"archived_at":        res.ArchivedAt,
				"approvals":          res.Approvals,
				"created_at":         res.CreatedAt,
				"updated_at":         res.UpdatedAt,
				"deleted_at":         res.DeletedAt,
				"created_by":         res.CreatedBy,
				"updated_by":         res.UpdatedBy,
				"deleted_by":         res.DeletedBy,
			}).
			Where(projectPrimaryKeys(res))
	}

	// projectDeleteQuery assembles delete query for removing projects
	//
	// This function is auto-generated
	projectDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectTable).Where(ee...)
	}

	// projectDeleteQuery assembles delete query for removing projects
	//
	// This function is auto-generated
	projectTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectTable)
	}

	// projectPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectPrimaryKeys = func(res *systemType.Project) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectAiSystemTable represents projectAiSystems store table
	//
	// This value is auto-generated
	projectAiSystemTable = goqu.T("project_ai_systems")

	// projectAiSystemSelectQuery assembles select query for fetching projectAiSystems
	//
	// This function is auto-generated
	projectAiSystemSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"risk_class",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(projectAiSystemTable)
	}

	// projectAiSystemInsertQuery assembles query inserting projectAiSystems
	//
	// This function is auto-generated
	projectAiSystemInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectAiSystem) *goqu.InsertDataset {
		return d.Insert(projectAiSystemTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"risk_class":  res.RiskClass,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			})
	}

	// projectAiSystemUpsertQuery assembles (insert+on-conflict) query for replacing projectAiSystems
	//
	// This function is auto-generated
	projectAiSystemUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectAiSystem) *goqu.InsertDataset {
		var target = `,id`

		return projectAiSystemInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"handle":      res.Handle,
						"risk_class":  res.RiskClass,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
					},
				),
			)
	}

	// projectAiSystemUpdateQuery assembles query for updating projectAiSystems
	//
	// This function is auto-generated
	projectAiSystemUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectAiSystem) *goqu.UpdateDataset {
		return d.Update(projectAiSystemTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"risk_class":  res.RiskClass,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			}).
			Where(projectAiSystemPrimaryKeys(res))
	}

	// projectAiSystemDeleteQuery assembles delete query for removing projectAiSystems
	//
	// This function is auto-generated
	projectAiSystemDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectAiSystemTable).Where(ee...)
	}

	// projectAiSystemDeleteQuery assembles delete query for removing projectAiSystems
	//
	// This function is auto-generated
	projectAiSystemTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectAiSystemTable)
	}

	// projectAiSystemPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectAiSystemPrimaryKeys = func(res *systemType.ProjectAiSystem) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectAiSystemEntryTable represents projectAiSystemEntrys store table
	//
	// This value is auto-generated
	projectAiSystemEntryTable = goqu.T("project_ai_system_entrys")

	// projectAiSystemEntrySelectQuery assembles select query for fetching projectAiSystemEntrys
	//
	// This function is auto-generated
	projectAiSystemEntrySelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_project_ai_system",
			"resource_ref",
			"created_at",
		).From(projectAiSystemEntryTable)
	}

	// projectAiSystemEntryInsertQuery assembles query inserting projectAiSystemEntrys
	//
	// This function is auto-generated
	projectAiSystemEntryInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectAiSystemEntry) *goqu.InsertDataset {
		return d.Insert(projectAiSystemEntryTable).
			Rows(goqu.Record{
				"rel_project_ai_system": res.ProjectAiSystemID,
				"resource_ref":          res.ResourceRef,
				"created_at":            res.CreatedAt,
			})
	}

	// projectAiSystemEntryUpsertQuery assembles (insert+on-conflict) query for replacing projectAiSystemEntrys
	//
	// This function is auto-generated
	projectAiSystemEntryUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectAiSystemEntry) *goqu.InsertDataset {
		var target = `,rel_project_ai_system,resource_ref`

		return projectAiSystemEntryInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"created_at": res.CreatedAt,
					},
				),
			)
	}

	// projectAiSystemEntryUpdateQuery assembles query for updating projectAiSystemEntrys
	//
	// This function is auto-generated
	projectAiSystemEntryUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectAiSystemEntry) *goqu.UpdateDataset {
		return d.Update(projectAiSystemEntryTable).
			Set(goqu.Record{
				"created_at": res.CreatedAt,
			}).
			Where(projectAiSystemEntryPrimaryKeys(res))
	}

	// projectAiSystemEntryDeleteQuery assembles delete query for removing projectAiSystemEntrys
	//
	// This function is auto-generated
	projectAiSystemEntryDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectAiSystemEntryTable).Where(ee...)
	}

	// projectAiSystemEntryDeleteQuery assembles delete query for removing projectAiSystemEntrys
	//
	// This function is auto-generated
	projectAiSystemEntryTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectAiSystemEntryTable)
	}

	// projectAiSystemEntryPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectAiSystemEntryPrimaryKeys = func(res *systemType.ProjectAiSystemEntry) goqu.Ex {
		return goqu.Ex{
			"rel_project_ai_system": res.ProjectAiSystemID,
			"resource_ref":          res.ResourceRef,
		}
	}

	// projectCdnTable represents projectCdns store table
	//
	// This value is auto-generated
	projectCdnTable = goqu.T("project_cdns")

	// projectCdnSelectQuery assembles select query for fetching projectCdns
	//
	// This function is auto-generated
	projectCdnSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"status",
			"rel_ai_system",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectCdnTable)
	}

	// projectCdnInsertQuery assembles query inserting projectCdns
	//
	// This function is auto-generated
	projectCdnInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectCdn) *goqu.InsertDataset {
		return d.Insert(projectCdnTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"name":          res.Name,
				"status":        res.Status,
				"rel_ai_system": res.AiSystemID,
				"meta":          res.Meta,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// projectCdnUpsertQuery assembles (insert+on-conflict) query for replacing projectCdns
	//
	// This function is auto-generated
	projectCdnUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectCdn) *goqu.InsertDataset {
		var target = `,id`

		return projectCdnInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"name":          res.Name,
						"status":        res.Status,
						"rel_ai_system": res.AiSystemID,
						"meta":          res.Meta,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// projectCdnUpdateQuery assembles query for updating projectCdns
	//
	// This function is auto-generated
	projectCdnUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectCdn) *goqu.UpdateDataset {
		return d.Update(projectCdnTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"name":          res.Name,
				"status":        res.Status,
				"rel_ai_system": res.AiSystemID,
				"meta":          res.Meta,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(projectCdnPrimaryKeys(res))
	}

	// projectCdnDeleteQuery assembles delete query for removing projectCdns
	//
	// This function is auto-generated
	projectCdnDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectCdnTable).Where(ee...)
	}

	// projectCdnDeleteQuery assembles delete query for removing projectCdns
	//
	// This function is auto-generated
	projectCdnTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectCdnTable)
	}

	// projectCdnPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectCdnPrimaryKeys = func(res *systemType.ProjectCdn) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectDpiaTable represents projectDpias store table
	//
	// This value is auto-generated
	projectDpiaTable = goqu.T("project_dpias")

	// projectDpiaSelectQuery assembles select query for fetching projectDpias
	//
	// This function is auto-generated
	projectDpiaSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"basis",
			"result",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectDpiaTable)
	}

	// projectDpiaInsertQuery assembles query inserting projectDpias
	//
	// This function is auto-generated
	projectDpiaInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectDpia) *goqu.InsertDataset {
		return d.Insert(projectDpiaTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"basis":       res.Basis,
				"result":      res.Result,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// projectDpiaUpsertQuery assembles (insert+on-conflict) query for replacing projectDpias
	//
	// This function is auto-generated
	projectDpiaUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectDpia) *goqu.InsertDataset {
		var target = `,id`

		return projectDpiaInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"name":        res.Name,
						"basis":       res.Basis,
						"result":      res.Result,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// projectDpiaUpdateQuery assembles query for updating projectDpias
	//
	// This function is auto-generated
	projectDpiaUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectDpia) *goqu.UpdateDataset {
		return d.Update(projectDpiaTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"basis":       res.Basis,
				"result":      res.Result,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(projectDpiaPrimaryKeys(res))
	}

	// projectDpiaDeleteQuery assembles delete query for removing projectDpias
	//
	// This function is auto-generated
	projectDpiaDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectDpiaTable).Where(ee...)
	}

	// projectDpiaDeleteQuery assembles delete query for removing projectDpias
	//
	// This function is auto-generated
	projectDpiaTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectDpiaTable)
	}

	// projectDpiaPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectDpiaPrimaryKeys = func(res *systemType.ProjectDpia) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectEndUserTable represents projectEndUsers store table
	//
	// This value is auto-generated
	projectEndUserTable = goqu.T("project_end_users")

	// projectEndUserSelectQuery assembles select query for fetching projectEndUsers
	//
	// This function is auto-generated
	projectEndUserSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_user",
			"rel_added_by",
			"created_at",
		).From(projectEndUserTable)
	}

	// projectEndUserInsertQuery assembles query inserting projectEndUsers
	//
	// This function is auto-generated
	projectEndUserInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectEndUser) *goqu.InsertDataset {
		return d.Insert(projectEndUserTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"rel_user":     res.UserID,
				"rel_added_by": res.AddedBy,
				"created_at":   res.CreatedAt,
			})
	}

	// projectEndUserUpsertQuery assembles (insert+on-conflict) query for replacing projectEndUsers
	//
	// This function is auto-generated
	projectEndUserUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectEndUser) *goqu.InsertDataset {
		var target = `,id`

		return projectEndUserInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":   res.TenantID,
						"rel_project":  res.ProjectID,
						"rel_user":     res.UserID,
						"rel_added_by": res.AddedBy,
						"created_at":   res.CreatedAt,
					},
				),
			)
	}

	// projectEndUserUpdateQuery assembles query for updating projectEndUsers
	//
	// This function is auto-generated
	projectEndUserUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectEndUser) *goqu.UpdateDataset {
		return d.Update(projectEndUserTable).
			Set(goqu.Record{
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"rel_user":     res.UserID,
				"rel_added_by": res.AddedBy,
				"created_at":   res.CreatedAt,
			}).
			Where(projectEndUserPrimaryKeys(res))
	}

	// projectEndUserDeleteQuery assembles delete query for removing projectEndUsers
	//
	// This function is auto-generated
	projectEndUserDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectEndUserTable).Where(ee...)
	}

	// projectEndUserDeleteQuery assembles delete query for removing projectEndUsers
	//
	// This function is auto-generated
	projectEndUserTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectEndUserTable)
	}

	// projectEndUserPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectEndUserPrimaryKeys = func(res *systemType.ProjectEndUser) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectExternalFormTable represents projectExternalForms store table
	//
	// This value is auto-generated
	projectExternalFormTable = goqu.T("project_external_forms")

	// projectExternalFormSelectQuery assembles select query for fetching projectExternalForms
	//
	// This function is auto-generated
	projectExternalFormSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"url",
			"access",
			"rel_auth_client",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectExternalFormTable)
	}

	// projectExternalFormInsertQuery assembles query inserting projectExternalForms
	//
	// This function is auto-generated
	projectExternalFormInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectExternalForm) *goqu.InsertDataset {
		return d.Insert(projectExternalFormTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"name":            res.Name,
				"url":             res.URL,
				"access":          res.Access,
				"rel_auth_client": res.ClientID,
				"meta":            res.Meta,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			})
	}

	// projectExternalFormUpsertQuery assembles (insert+on-conflict) query for replacing projectExternalForms
	//
	// This function is auto-generated
	projectExternalFormUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectExternalForm) *goqu.InsertDataset {
		var target = `,id`

		return projectExternalFormInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":      res.TenantID,
						"rel_project":     res.ProjectID,
						"name":            res.Name,
						"url":             res.URL,
						"access":          res.Access,
						"rel_auth_client": res.ClientID,
						"meta":            res.Meta,
						"created_at":      res.CreatedAt,
						"updated_at":      res.UpdatedAt,
						"deleted_at":      res.DeletedAt,
						"created_by":      res.CreatedBy,
						"updated_by":      res.UpdatedBy,
						"deleted_by":      res.DeletedBy,
					},
				),
			)
	}

	// projectExternalFormUpdateQuery assembles query for updating projectExternalForms
	//
	// This function is auto-generated
	projectExternalFormUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectExternalForm) *goqu.UpdateDataset {
		return d.Update(projectExternalFormTable).
			Set(goqu.Record{
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"name":            res.Name,
				"url":             res.URL,
				"access":          res.Access,
				"rel_auth_client": res.ClientID,
				"meta":            res.Meta,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			}).
			Where(projectExternalFormPrimaryKeys(res))
	}

	// projectExternalFormDeleteQuery assembles delete query for removing projectExternalForms
	//
	// This function is auto-generated
	projectExternalFormDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectExternalFormTable).Where(ee...)
	}

	// projectExternalFormDeleteQuery assembles delete query for removing projectExternalForms
	//
	// This function is auto-generated
	projectExternalFormTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectExternalFormTable)
	}

	// projectExternalFormPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectExternalFormPrimaryKeys = func(res *systemType.ProjectExternalForm) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectFriaScenarioTable represents projectFriaScenarios store table
	//
	// This value is auto-generated
	projectFriaScenarioTable = goqu.T("project_fria_scenarios")

	// projectFriaScenarioSelectQuery assembles select query for fetching projectFriaScenarios
	//
	// This function is auto-generated
	projectFriaScenarioSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_ai_system",
			"title",
			"severity",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectFriaScenarioTable)
	}

	// projectFriaScenarioInsertQuery assembles query inserting projectFriaScenarios
	//
	// This function is auto-generated
	projectFriaScenarioInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectFriaScenario) *goqu.InsertDataset {
		return d.Insert(projectFriaScenarioTable).
			Rows(goqu.Record{
				"id":            res.ID,
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_ai_system": res.AiSystemID,
				"title":         res.Title,
				"severity":      res.Severity,
				"meta":          res.Meta,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			})
	}

	// projectFriaScenarioUpsertQuery assembles (insert+on-conflict) query for replacing projectFriaScenarios
	//
	// This function is auto-generated
	projectFriaScenarioUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectFriaScenario) *goqu.InsertDataset {
		var target = `,id`

		return projectFriaScenarioInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":    res.TenantID,
						"rel_project":   res.ProjectID,
						"rel_ai_system": res.AiSystemID,
						"title":         res.Title,
						"severity":      res.Severity,
						"meta":          res.Meta,
						"created_at":    res.CreatedAt,
						"updated_at":    res.UpdatedAt,
						"deleted_at":    res.DeletedAt,
						"created_by":    res.CreatedBy,
						"updated_by":    res.UpdatedBy,
						"deleted_by":    res.DeletedBy,
					},
				),
			)
	}

	// projectFriaScenarioUpdateQuery assembles query for updating projectFriaScenarios
	//
	// This function is auto-generated
	projectFriaScenarioUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectFriaScenario) *goqu.UpdateDataset {
		return d.Update(projectFriaScenarioTable).
			Set(goqu.Record{
				"rel_tenant":    res.TenantID,
				"rel_project":   res.ProjectID,
				"rel_ai_system": res.AiSystemID,
				"title":         res.Title,
				"severity":      res.Severity,
				"meta":          res.Meta,
				"created_at":    res.CreatedAt,
				"updated_at":    res.UpdatedAt,
				"deleted_at":    res.DeletedAt,
				"created_by":    res.CreatedBy,
				"updated_by":    res.UpdatedBy,
				"deleted_by":    res.DeletedBy,
			}).
			Where(projectFriaScenarioPrimaryKeys(res))
	}

	// projectFriaScenarioDeleteQuery assembles delete query for removing projectFriaScenarios
	//
	// This function is auto-generated
	projectFriaScenarioDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectFriaScenarioTable).Where(ee...)
	}

	// projectFriaScenarioDeleteQuery assembles delete query for removing projectFriaScenarios
	//
	// This function is auto-generated
	projectFriaScenarioTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectFriaScenarioTable)
	}

	// projectFriaScenarioPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectFriaScenarioPrimaryKeys = func(res *systemType.ProjectFriaScenario) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectKnowledgeRegisterTable represents projectKnowledgeRegisters store table
	//
	// This value is auto-generated
	projectKnowledgeRegisterTable = goqu.T("project_knowledge_registers")

	// projectKnowledgeRegisterSelectQuery assembles select query for fetching projectKnowledgeRegisters
	//
	// This function is auto-generated
	projectKnowledgeRegisterSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"status",
			"intended_use",
			"rel_knowledge_base",
			"rel_owner",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectKnowledgeRegisterTable)
	}

	// projectKnowledgeRegisterInsertQuery assembles query inserting projectKnowledgeRegisters
	//
	// This function is auto-generated
	projectKnowledgeRegisterInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectKnowledgeRegister) *goqu.InsertDataset {
		return d.Insert(projectKnowledgeRegisterTable).
			Rows(goqu.Record{
				"id":                 res.ID,
				"rel_tenant":         res.TenantID,
				"rel_project":        res.ProjectID,
				"name":               res.Name,
				"status":             res.Status,
				"intended_use":       res.IntendedUse,
				"rel_knowledge_base": res.KnowledgeBaseID,
				"rel_owner":          res.OwnerID,
				"meta":               res.Meta,
				"created_at":         res.CreatedAt,
				"updated_at":         res.UpdatedAt,
				"deleted_at":         res.DeletedAt,
				"created_by":         res.CreatedBy,
				"updated_by":         res.UpdatedBy,
				"deleted_by":         res.DeletedBy,
			})
	}

	// projectKnowledgeRegisterUpsertQuery assembles (insert+on-conflict) query for replacing projectKnowledgeRegisters
	//
	// This function is auto-generated
	projectKnowledgeRegisterUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectKnowledgeRegister) *goqu.InsertDataset {
		var target = `,id`

		return projectKnowledgeRegisterInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":         res.TenantID,
						"rel_project":        res.ProjectID,
						"name":               res.Name,
						"status":             res.Status,
						"intended_use":       res.IntendedUse,
						"rel_knowledge_base": res.KnowledgeBaseID,
						"rel_owner":          res.OwnerID,
						"meta":               res.Meta,
						"created_at":         res.CreatedAt,
						"updated_at":         res.UpdatedAt,
						"deleted_at":         res.DeletedAt,
						"created_by":         res.CreatedBy,
						"updated_by":         res.UpdatedBy,
						"deleted_by":         res.DeletedBy,
					},
				),
			)
	}

	// projectKnowledgeRegisterUpdateQuery assembles query for updating projectKnowledgeRegisters
	//
	// This function is auto-generated
	projectKnowledgeRegisterUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectKnowledgeRegister) *goqu.UpdateDataset {
		return d.Update(projectKnowledgeRegisterTable).
			Set(goqu.Record{
				"rel_tenant":         res.TenantID,
				"rel_project":        res.ProjectID,
				"name":               res.Name,
				"status":             res.Status,
				"intended_use":       res.IntendedUse,
				"rel_knowledge_base": res.KnowledgeBaseID,
				"rel_owner":          res.OwnerID,
				"meta":               res.Meta,
				"created_at":         res.CreatedAt,
				"updated_at":         res.UpdatedAt,
				"deleted_at":         res.DeletedAt,
				"created_by":         res.CreatedBy,
				"updated_by":         res.UpdatedBy,
				"deleted_by":         res.DeletedBy,
			}).
			Where(projectKnowledgeRegisterPrimaryKeys(res))
	}

	// projectKnowledgeRegisterDeleteQuery assembles delete query for removing projectKnowledgeRegisters
	//
	// This function is auto-generated
	projectKnowledgeRegisterDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectKnowledgeRegisterTable).Where(ee...)
	}

	// projectKnowledgeRegisterDeleteQuery assembles delete query for removing projectKnowledgeRegisters
	//
	// This function is auto-generated
	projectKnowledgeRegisterTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectKnowledgeRegisterTable)
	}

	// projectKnowledgeRegisterPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectKnowledgeRegisterPrimaryKeys = func(res *systemType.ProjectKnowledgeRegister) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectMemberTable represents projectMembers store table
	//
	// This value is auto-generated
	projectMemberTable = goqu.T("project_members")

	// projectMemberSelectQuery assembles select query for fetching projectMembers
	//
	// This function is auto-generated
	projectMemberSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_user",
			"role",
			"rel_invited_by",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(projectMemberTable)
	}

	// projectMemberInsertQuery assembles query inserting projectMembers
	//
	// This function is auto-generated
	projectMemberInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMember) *goqu.InsertDataset {
		return d.Insert(projectMemberTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_user":       res.UserID,
				"role":           res.Role,
				"rel_invited_by": res.InvitedBy,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
			})
	}

	// projectMemberUpsertQuery assembles (insert+on-conflict) query for replacing projectMembers
	//
	// This function is auto-generated
	projectMemberUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMember) *goqu.InsertDataset {
		var target = `,id`

		return projectMemberInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":     res.TenantID,
						"rel_project":    res.ProjectID,
						"rel_user":       res.UserID,
						"role":           res.Role,
						"rel_invited_by": res.InvitedBy,
						"created_at":     res.CreatedAt,
						"updated_at":     res.UpdatedAt,
						"deleted_at":     res.DeletedAt,
					},
				),
			)
	}

	// projectMemberUpdateQuery assembles query for updating projectMembers
	//
	// This function is auto-generated
	projectMemberUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMember) *goqu.UpdateDataset {
		return d.Update(projectMemberTable).
			Set(goqu.Record{
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_user":       res.UserID,
				"role":           res.Role,
				"rel_invited_by": res.InvitedBy,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
				"deleted_at":     res.DeletedAt,
			}).
			Where(projectMemberPrimaryKeys(res))
	}

	// projectMemberDeleteQuery assembles delete query for removing projectMembers
	//
	// This function is auto-generated
	projectMemberDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectMemberTable).Where(ee...)
	}

	// projectMemberDeleteQuery assembles delete query for removing projectMembers
	//
	// This function is auto-generated
	projectMemberTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectMemberTable)
	}

	// projectMemberPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectMemberPrimaryKeys = func(res *systemType.ProjectMember) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectMonitoringRuleTable represents projectMonitoringRules store table
	//
	// This value is auto-generated
	projectMonitoringRuleTable = goqu.T("project_monitoring_rules")

	// projectMonitoringRuleSelectQuery assembles select query for fetching projectMonitoringRules
	//
	// This function is auto-generated
	projectMonitoringRuleSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"status",
			"pattern",
			"rel_risk_scenario",
			"rel_owner",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectMonitoringRuleTable)
	}

	// projectMonitoringRuleInsertQuery assembles query inserting projectMonitoringRules
	//
	// This function is auto-generated
	projectMonitoringRuleInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRule) *goqu.InsertDataset {
		return d.Insert(projectMonitoringRuleTable).
			Rows(goqu.Record{
				"id":                res.ID,
				"rel_tenant":        res.TenantID,
				"rel_project":       res.ProjectID,
				"name":              res.Name,
				"status":            res.Status,
				"pattern":           res.Pattern,
				"rel_risk_scenario": res.RiskScenarioID,
				"rel_owner":         res.OwnerID,
				"meta":              res.Meta,
				"created_at":        res.CreatedAt,
				"updated_at":        res.UpdatedAt,
				"deleted_at":        res.DeletedAt,
				"created_by":        res.CreatedBy,
				"updated_by":        res.UpdatedBy,
				"deleted_by":        res.DeletedBy,
			})
	}

	// projectMonitoringRuleUpsertQuery assembles (insert+on-conflict) query for replacing projectMonitoringRules
	//
	// This function is auto-generated
	projectMonitoringRuleUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRule) *goqu.InsertDataset {
		var target = `,id`

		return projectMonitoringRuleInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":        res.TenantID,
						"rel_project":       res.ProjectID,
						"name":              res.Name,
						"status":            res.Status,
						"pattern":           res.Pattern,
						"rel_risk_scenario": res.RiskScenarioID,
						"rel_owner":         res.OwnerID,
						"meta":              res.Meta,
						"created_at":        res.CreatedAt,
						"updated_at":        res.UpdatedAt,
						"deleted_at":        res.DeletedAt,
						"created_by":        res.CreatedBy,
						"updated_by":        res.UpdatedBy,
						"deleted_by":        res.DeletedBy,
					},
				),
			)
	}

	// projectMonitoringRuleUpdateQuery assembles query for updating projectMonitoringRules
	//
	// This function is auto-generated
	projectMonitoringRuleUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRule) *goqu.UpdateDataset {
		return d.Update(projectMonitoringRuleTable).
			Set(goqu.Record{
				"rel_tenant":        res.TenantID,
				"rel_project":       res.ProjectID,
				"name":              res.Name,
				"status":            res.Status,
				"pattern":           res.Pattern,
				"rel_risk_scenario": res.RiskScenarioID,
				"rel_owner":         res.OwnerID,
				"meta":              res.Meta,
				"created_at":        res.CreatedAt,
				"updated_at":        res.UpdatedAt,
				"deleted_at":        res.DeletedAt,
				"created_by":        res.CreatedBy,
				"updated_by":        res.UpdatedBy,
				"deleted_by":        res.DeletedBy,
			}).
			Where(projectMonitoringRulePrimaryKeys(res))
	}

	// projectMonitoringRuleDeleteQuery assembles delete query for removing projectMonitoringRules
	//
	// This function is auto-generated
	projectMonitoringRuleDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectMonitoringRuleTable).Where(ee...)
	}

	// projectMonitoringRuleDeleteQuery assembles delete query for removing projectMonitoringRules
	//
	// This function is auto-generated
	projectMonitoringRuleTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectMonitoringRuleTable)
	}

	// projectMonitoringRulePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectMonitoringRulePrimaryKeys = func(res *systemType.ProjectMonitoringRule) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectMonitoringRuleFiringTable represents projectMonitoringRuleFirings store table
	//
	// This value is auto-generated
	projectMonitoringRuleFiringTable = goqu.T("project_monitoring_rule_firings")

	// projectMonitoringRuleFiringSelectQuery assembles select query for fetching projectMonitoringRuleFirings
	//
	// This function is auto-generated
	projectMonitoringRuleFiringSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_rule",
			"fired_at",
			"events",
			"meta",
		).From(projectMonitoringRuleFiringTable)
	}

	// projectMonitoringRuleFiringInsertQuery assembles query inserting projectMonitoringRuleFirings
	//
	// This function is auto-generated
	projectMonitoringRuleFiringInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRuleFiring) *goqu.InsertDataset {
		return d.Insert(projectMonitoringRuleFiringTable).
			Rows(goqu.Record{
				"id":       res.ID,
				"rel_rule": res.RuleID,
				"fired_at": res.FiredAt,
				"events":   res.Events,
				"meta":     res.Meta,
			})
	}

	// projectMonitoringRuleFiringUpsertQuery assembles (insert+on-conflict) query for replacing projectMonitoringRuleFirings
	//
	// This function is auto-generated
	projectMonitoringRuleFiringUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRuleFiring) *goqu.InsertDataset {
		var target = `,id`

		return projectMonitoringRuleFiringInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_rule": res.RuleID,
						"fired_at": res.FiredAt,
						"events":   res.Events,
						"meta":     res.Meta,
					},
				),
			)
	}

	// projectMonitoringRuleFiringUpdateQuery assembles query for updating projectMonitoringRuleFirings
	//
	// This function is auto-generated
	projectMonitoringRuleFiringUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRuleFiring) *goqu.UpdateDataset {
		return d.Update(projectMonitoringRuleFiringTable).
			Set(goqu.Record{
				"rel_rule": res.RuleID,
				"fired_at": res.FiredAt,
				"events":   res.Events,
				"meta":     res.Meta,
			}).
			Where(projectMonitoringRuleFiringPrimaryKeys(res))
	}

	// projectMonitoringRuleFiringDeleteQuery assembles delete query for removing projectMonitoringRuleFirings
	//
	// This function is auto-generated
	projectMonitoringRuleFiringDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectMonitoringRuleFiringTable).Where(ee...)
	}

	// projectMonitoringRuleFiringDeleteQuery assembles delete query for removing projectMonitoringRuleFirings
	//
	// This function is auto-generated
	projectMonitoringRuleFiringTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectMonitoringRuleFiringTable)
	}

	// projectMonitoringRuleFiringPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectMonitoringRuleFiringPrimaryKeys = func(res *systemType.ProjectMonitoringRuleFiring) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectMonitoringRuleMatchTable represents projectMonitoringRuleMatches store table
	//
	// This value is auto-generated
	projectMonitoringRuleMatchTable = goqu.T("project_monitoring_rule_matchs")

	// projectMonitoringRuleMatchSelectQuery assembles select query for fetching projectMonitoringRuleMatches
	//
	// This function is auto-generated
	projectMonitoringRuleMatchSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_rule",
			"step",
			"action_id",
			"occurred_at",
			"snapshot",
		).From(projectMonitoringRuleMatchTable)
	}

	// projectMonitoringRuleMatchInsertQuery assembles query inserting projectMonitoringRuleMatches
	//
	// This function is auto-generated
	projectMonitoringRuleMatchInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRuleMatch) *goqu.InsertDataset {
		return d.Insert(projectMonitoringRuleMatchTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_rule":    res.RuleID,
				"step":        res.Step,
				"action_id":   res.ActionID,
				"occurred_at": res.OccurredAt,
				"snapshot":    res.Snapshot,
			})
	}

	// projectMonitoringRuleMatchUpsertQuery assembles (insert+on-conflict) query for replacing projectMonitoringRuleMatches
	//
	// This function is auto-generated
	projectMonitoringRuleMatchUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRuleMatch) *goqu.InsertDataset {
		var target = `,id`

		return projectMonitoringRuleMatchInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_rule":    res.RuleID,
						"step":        res.Step,
						"action_id":   res.ActionID,
						"occurred_at": res.OccurredAt,
						"snapshot":    res.Snapshot,
					},
				),
			)
	}

	// projectMonitoringRuleMatchUpdateQuery assembles query for updating projectMonitoringRuleMatches
	//
	// This function is auto-generated
	projectMonitoringRuleMatchUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectMonitoringRuleMatch) *goqu.UpdateDataset {
		return d.Update(projectMonitoringRuleMatchTable).
			Set(goqu.Record{
				"rel_rule":    res.RuleID,
				"step":        res.Step,
				"action_id":   res.ActionID,
				"occurred_at": res.OccurredAt,
				"snapshot":    res.Snapshot,
			}).
			Where(projectMonitoringRuleMatchPrimaryKeys(res))
	}

	// projectMonitoringRuleMatchDeleteQuery assembles delete query for removing projectMonitoringRuleMatches
	//
	// This function is auto-generated
	projectMonitoringRuleMatchDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectMonitoringRuleMatchTable).Where(ee...)
	}

	// projectMonitoringRuleMatchDeleteQuery assembles delete query for removing projectMonitoringRuleMatches
	//
	// This function is auto-generated
	projectMonitoringRuleMatchTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectMonitoringRuleMatchTable)
	}

	// projectMonitoringRuleMatchPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectMonitoringRuleMatchPrimaryKeys = func(res *systemType.ProjectMonitoringRuleMatch) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectPolicyTable represents projectPolicys store table
	//
	// This value is auto-generated
	projectPolicyTable = goqu.T("project_policys")

	// projectPolicySelectQuery assembles select query for fetching projectPolicys
	//
	// This function is auto-generated
	projectPolicySelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"title",
			"category",
			"status",
			"kind",
			"rel_owner",
			"version",
			"body",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectPolicyTable)
	}

	// projectPolicyInsertQuery assembles query inserting projectPolicys
	//
	// This function is auto-generated
	projectPolicyInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPolicy) *goqu.InsertDataset {
		return d.Insert(projectPolicyTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"title":       res.Title,
				"category":    res.Category,
				"status":      res.Status,
				"kind":        res.Kind,
				"rel_owner":   res.OwnerID,
				"version":     res.Version,
				"body":        res.Body,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// projectPolicyUpsertQuery assembles (insert+on-conflict) query for replacing projectPolicys
	//
	// This function is auto-generated
	projectPolicyUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPolicy) *goqu.InsertDataset {
		var target = `,id`

		return projectPolicyInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"title":       res.Title,
						"category":    res.Category,
						"status":      res.Status,
						"kind":        res.Kind,
						"rel_owner":   res.OwnerID,
						"version":     res.Version,
						"body":        res.Body,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// projectPolicyUpdateQuery assembles query for updating projectPolicys
	//
	// This function is auto-generated
	projectPolicyUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPolicy) *goqu.UpdateDataset {
		return d.Update(projectPolicyTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"title":       res.Title,
				"category":    res.Category,
				"status":      res.Status,
				"kind":        res.Kind,
				"rel_owner":   res.OwnerID,
				"version":     res.Version,
				"body":        res.Body,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(projectPolicyPrimaryKeys(res))
	}

	// projectPolicyDeleteQuery assembles delete query for removing projectPolicys
	//
	// This function is auto-generated
	projectPolicyDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectPolicyTable).Where(ee...)
	}

	// projectPolicyDeleteQuery assembles delete query for removing projectPolicys
	//
	// This function is auto-generated
	projectPolicyTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectPolicyTable)
	}

	// projectPolicyPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectPolicyPrimaryKeys = func(res *systemType.ProjectPolicy) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectPrivacyNoticeTable represents projectPrivacyNotices store table
	//
	// This value is auto-generated
	projectPrivacyNoticeTable = goqu.T("project_privacy_notices")

	// projectPrivacyNoticeSelectQuery assembles select query for fetching projectPrivacyNotices
	//
	// This function is auto-generated
	projectPrivacyNoticeSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_user",
			"rel_version",
			"accepted_at",
			"rel_recorded_by",
			"method",
			"note",
			"created_at",
			"updated_at",
		).From(projectPrivacyNoticeTable)
	}

	// projectPrivacyNoticeInsertQuery assembles query inserting projectPrivacyNotices
	//
	// This function is auto-generated
	projectPrivacyNoticeInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPrivacyNotice) *goqu.InsertDataset {
		return d.Insert(projectPrivacyNoticeTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"rel_user":        res.UserID,
				"rel_version":     res.VersionID,
				"accepted_at":     res.AcceptedAt,
				"rel_recorded_by": res.RecordedBy,
				"method":          res.Method,
				"note":            res.Note,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
			})
	}

	// projectPrivacyNoticeUpsertQuery assembles (insert+on-conflict) query for replacing projectPrivacyNotices
	//
	// This function is auto-generated
	projectPrivacyNoticeUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPrivacyNotice) *goqu.InsertDataset {
		var target = `,id`

		return projectPrivacyNoticeInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":      res.TenantID,
						"rel_project":     res.ProjectID,
						"rel_user":        res.UserID,
						"rel_version":     res.VersionID,
						"accepted_at":     res.AcceptedAt,
						"rel_recorded_by": res.RecordedBy,
						"method":          res.Method,
						"note":            res.Note,
						"created_at":      res.CreatedAt,
						"updated_at":      res.UpdatedAt,
					},
				),
			)
	}

	// projectPrivacyNoticeUpdateQuery assembles query for updating projectPrivacyNotices
	//
	// This function is auto-generated
	projectPrivacyNoticeUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPrivacyNotice) *goqu.UpdateDataset {
		return d.Update(projectPrivacyNoticeTable).
			Set(goqu.Record{
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"rel_user":        res.UserID,
				"rel_version":     res.VersionID,
				"accepted_at":     res.AcceptedAt,
				"rel_recorded_by": res.RecordedBy,
				"method":          res.Method,
				"note":            res.Note,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
			}).
			Where(projectPrivacyNoticePrimaryKeys(res))
	}

	// projectPrivacyNoticeDeleteQuery assembles delete query for removing projectPrivacyNotices
	//
	// This function is auto-generated
	projectPrivacyNoticeDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectPrivacyNoticeTable).Where(ee...)
	}

	// projectPrivacyNoticeDeleteQuery assembles delete query for removing projectPrivacyNotices
	//
	// This function is auto-generated
	projectPrivacyNoticeTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectPrivacyNoticeTable)
	}

	// projectPrivacyNoticePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectPrivacyNoticePrimaryKeys = func(res *systemType.ProjectPrivacyNotice) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectPrivacyNoticeVersionTable represents projectPrivacyNoticeVersions store table
	//
	// This value is auto-generated
	projectPrivacyNoticeVersionTable = goqu.T("project_privacy_notice_versions")

	// projectPrivacyNoticeVersionSelectQuery assembles select query for fetching projectPrivacyNoticeVersions
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"number",
			"title",
			"body",
			"meta",
			"published_at",
			"rel_published_by",
			"created_at",
			"created_by",
			"updated_at",
			"updated_by",
		).From(projectPrivacyNoticeVersionTable)
	}

	// projectPrivacyNoticeVersionInsertQuery assembles query inserting projectPrivacyNoticeVersions
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPrivacyNoticeVersion) *goqu.InsertDataset {
		return d.Insert(projectPrivacyNoticeVersionTable).
			Rows(goqu.Record{
				"id":               res.ID,
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"number":           res.Number,
				"title":            res.Title,
				"body":             res.Body,
				"meta":             res.Meta,
				"published_at":     res.PublishedAt,
				"rel_published_by": res.PublishedBy,
				"created_at":       res.CreatedAt,
				"created_by":       res.CreatedBy,
				"updated_at":       res.UpdatedAt,
				"updated_by":       res.UpdatedBy,
			})
	}

	// projectPrivacyNoticeVersionUpsertQuery assembles (insert+on-conflict) query for replacing projectPrivacyNoticeVersions
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPrivacyNoticeVersion) *goqu.InsertDataset {
		var target = `,id`

		return projectPrivacyNoticeVersionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":       res.TenantID,
						"rel_project":      res.ProjectID,
						"number":           res.Number,
						"title":            res.Title,
						"body":             res.Body,
						"meta":             res.Meta,
						"published_at":     res.PublishedAt,
						"rel_published_by": res.PublishedBy,
						"created_at":       res.CreatedAt,
						"created_by":       res.CreatedBy,
						"updated_at":       res.UpdatedAt,
						"updated_by":       res.UpdatedBy,
					},
				),
			)
	}

	// projectPrivacyNoticeVersionUpdateQuery assembles query for updating projectPrivacyNoticeVersions
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPrivacyNoticeVersion) *goqu.UpdateDataset {
		return d.Update(projectPrivacyNoticeVersionTable).
			Set(goqu.Record{
				"rel_tenant":       res.TenantID,
				"rel_project":      res.ProjectID,
				"number":           res.Number,
				"title":            res.Title,
				"body":             res.Body,
				"meta":             res.Meta,
				"published_at":     res.PublishedAt,
				"rel_published_by": res.PublishedBy,
				"created_at":       res.CreatedAt,
				"created_by":       res.CreatedBy,
				"updated_at":       res.UpdatedAt,
				"updated_by":       res.UpdatedBy,
			}).
			Where(projectPrivacyNoticeVersionPrimaryKeys(res))
	}

	// projectPrivacyNoticeVersionDeleteQuery assembles delete query for removing projectPrivacyNoticeVersions
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectPrivacyNoticeVersionTable).Where(ee...)
	}

	// projectPrivacyNoticeVersionDeleteQuery assembles delete query for removing projectPrivacyNoticeVersions
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectPrivacyNoticeVersionTable)
	}

	// projectPrivacyNoticeVersionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectPrivacyNoticeVersionPrimaryKeys = func(res *systemType.ProjectPrivacyNoticeVersion) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectPwaTable represents projectPwas store table
	//
	// This value is auto-generated
	projectPwaTable = goqu.T("project_pwas")

	// projectPwaSelectQuery assembles select query for fetching projectPwas
	//
	// This function is auto-generated
	projectPwaSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"url",
			"access",
			"rel_auth_client",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectPwaTable)
	}

	// projectPwaInsertQuery assembles query inserting projectPwas
	//
	// This function is auto-generated
	projectPwaInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPwa) *goqu.InsertDataset {
		return d.Insert(projectPwaTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"name":            res.Name,
				"url":             res.URL,
				"access":          res.Access,
				"rel_auth_client": res.ClientID,
				"meta":            res.Meta,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			})
	}

	// projectPwaUpsertQuery assembles (insert+on-conflict) query for replacing projectPwas
	//
	// This function is auto-generated
	projectPwaUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPwa) *goqu.InsertDataset {
		var target = `,id`

		return projectPwaInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":      res.TenantID,
						"rel_project":     res.ProjectID,
						"name":            res.Name,
						"url":             res.URL,
						"access":          res.Access,
						"rel_auth_client": res.ClientID,
						"meta":            res.Meta,
						"created_at":      res.CreatedAt,
						"updated_at":      res.UpdatedAt,
						"deleted_at":      res.DeletedAt,
						"created_by":      res.CreatedBy,
						"updated_by":      res.UpdatedBy,
						"deleted_by":      res.DeletedBy,
					},
				),
			)
	}

	// projectPwaUpdateQuery assembles query for updating projectPwas
	//
	// This function is auto-generated
	projectPwaUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectPwa) *goqu.UpdateDataset {
		return d.Update(projectPwaTable).
			Set(goqu.Record{
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"name":            res.Name,
				"url":             res.URL,
				"access":          res.Access,
				"rel_auth_client": res.ClientID,
				"meta":            res.Meta,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			}).
			Where(projectPwaPrimaryKeys(res))
	}

	// projectPwaDeleteQuery assembles delete query for removing projectPwas
	//
	// This function is auto-generated
	projectPwaDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectPwaTable).Where(ee...)
	}

	// projectPwaDeleteQuery assembles delete query for removing projectPwas
	//
	// This function is auto-generated
	projectPwaTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectPwaTable)
	}

	// projectPwaPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectPwaPrimaryKeys = func(res *systemType.ProjectPwa) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectRequestTable represents projectRequests store table
	//
	// This value is auto-generated
	projectRequestTable = goqu.T("project_requests")

	// projectRequestSelectQuery assembles select query for fetching projectRequests
	//
	// This function is auto-generated
	projectRequestSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_revision",
			"rel_last_revision",
			"test",
			"untriaged",
			"type",
			"ref_no",
			"title",
			"description",
			"status",
			"priority",
			"queue",
			"source",
			"rel_assignee",
			"rel_risk_scenario",
			"rel_ai_system",
			"rel_rule",
			"rel_firing",
			"rel_parent",
			"due_at",
			"resolved_at",
			"respond_by",
			"resolve_by",
			"responded_at",
			"paused_at",
			"sla_warn_at",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectRequestTable)
	}

	// projectRequestInsertQuery assembles query inserting projectRequests
	//
	// This function is auto-generated
	projectRequestInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequest) *goqu.InsertDataset {
		return d.Insert(projectRequestTable).
			Rows(goqu.Record{
				"id":                res.ID,
				"rel_tenant":        res.TenantID,
				"rel_project":       res.ProjectID,
				"rel_revision":      res.RevisionID,
				"rel_last_revision": res.LastRevisionID,
				"test":              res.Test,
				"untriaged":         res.Untriaged,
				"type":              res.Type,
				"ref_no":            res.RefNo,
				"title":             res.Title,
				"description":       res.Description,
				"status":            res.Status,
				"priority":          res.Priority,
				"queue":             res.Queue,
				"source":            res.Source,
				"rel_assignee":      res.AssigneeID,
				"rel_risk_scenario": res.RiskScenarioID,
				"rel_ai_system":     res.AiSystemID,
				"rel_rule":          res.RuleID,
				"rel_firing":        res.FiringID,
				"rel_parent":        res.ParentID,
				"due_at":            res.DueAt,
				"resolved_at":       res.ResolvedAt,
				"respond_by":        res.RespondBy,
				"resolve_by":        res.ResolveBy,
				"responded_at":      res.RespondedAt,
				"paused_at":         res.PausedAt,
				"sla_warn_at":       res.SlaWarnAt,
				"meta":              res.Meta,
				"created_at":        res.CreatedAt,
				"updated_at":        res.UpdatedAt,
				"deleted_at":        res.DeletedAt,
				"created_by":        res.CreatedBy,
				"updated_by":        res.UpdatedBy,
				"deleted_by":        res.DeletedBy,
			})
	}

	// projectRequestUpsertQuery assembles (insert+on-conflict) query for replacing projectRequests
	//
	// This function is auto-generated
	projectRequestUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequest) *goqu.InsertDataset {
		var target = `,id`

		return projectRequestInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":        res.TenantID,
						"rel_project":       res.ProjectID,
						"rel_revision":      res.RevisionID,
						"rel_last_revision": res.LastRevisionID,
						"test":              res.Test,
						"untriaged":         res.Untriaged,
						"type":              res.Type,
						"ref_no":            res.RefNo,
						"title":             res.Title,
						"description":       res.Description,
						"status":            res.Status,
						"priority":          res.Priority,
						"queue":             res.Queue,
						"source":            res.Source,
						"rel_assignee":      res.AssigneeID,
						"rel_risk_scenario": res.RiskScenarioID,
						"rel_ai_system":     res.AiSystemID,
						"rel_rule":          res.RuleID,
						"rel_firing":        res.FiringID,
						"rel_parent":        res.ParentID,
						"due_at":            res.DueAt,
						"resolved_at":       res.ResolvedAt,
						"respond_by":        res.RespondBy,
						"resolve_by":        res.ResolveBy,
						"responded_at":      res.RespondedAt,
						"paused_at":         res.PausedAt,
						"sla_warn_at":       res.SlaWarnAt,
						"meta":              res.Meta,
						"created_at":        res.CreatedAt,
						"updated_at":        res.UpdatedAt,
						"deleted_at":        res.DeletedAt,
						"created_by":        res.CreatedBy,
						"updated_by":        res.UpdatedBy,
						"deleted_by":        res.DeletedBy,
					},
				),
			)
	}

	// projectRequestUpdateQuery assembles query for updating projectRequests
	//
	// This function is auto-generated
	projectRequestUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequest) *goqu.UpdateDataset {
		return d.Update(projectRequestTable).
			Set(goqu.Record{
				"rel_tenant":        res.TenantID,
				"rel_project":       res.ProjectID,
				"rel_revision":      res.RevisionID,
				"rel_last_revision": res.LastRevisionID,
				"test":              res.Test,
				"untriaged":         res.Untriaged,
				"type":              res.Type,
				"ref_no":            res.RefNo,
				"title":             res.Title,
				"description":       res.Description,
				"status":            res.Status,
				"priority":          res.Priority,
				"queue":             res.Queue,
				"source":            res.Source,
				"rel_assignee":      res.AssigneeID,
				"rel_risk_scenario": res.RiskScenarioID,
				"rel_ai_system":     res.AiSystemID,
				"rel_rule":          res.RuleID,
				"rel_firing":        res.FiringID,
				"rel_parent":        res.ParentID,
				"due_at":            res.DueAt,
				"resolved_at":       res.ResolvedAt,
				"respond_by":        res.RespondBy,
				"resolve_by":        res.ResolveBy,
				"responded_at":      res.RespondedAt,
				"paused_at":         res.PausedAt,
				"sla_warn_at":       res.SlaWarnAt,
				"meta":              res.Meta,
				"created_at":        res.CreatedAt,
				"updated_at":        res.UpdatedAt,
				"deleted_at":        res.DeletedAt,
				"created_by":        res.CreatedBy,
				"updated_by":        res.UpdatedBy,
				"deleted_by":        res.DeletedBy,
			}).
			Where(projectRequestPrimaryKeys(res))
	}

	// projectRequestDeleteQuery assembles delete query for removing projectRequests
	//
	// This function is auto-generated
	projectRequestDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectRequestTable).Where(ee...)
	}

	// projectRequestDeleteQuery assembles delete query for removing projectRequests
	//
	// This function is auto-generated
	projectRequestTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectRequestTable)
	}

	// projectRequestPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectRequestPrimaryKeys = func(res *systemType.ProjectRequest) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectRequestMessageTable represents projectRequestMessages store table
	//
	// This value is auto-generated
	projectRequestMessageTable = goqu.T("project_request_messages")

	// projectRequestMessageSelectQuery assembles select query for fetching projectRequestMessages
	//
	// This function is auto-generated
	projectRequestMessageSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_request",
			"body",
			"meta",
			"created_at",
			"updated_at",
			"created_by",
		).From(projectRequestMessageTable)
	}

	// projectRequestMessageInsertQuery assembles query inserting projectRequestMessages
	//
	// This function is auto-generated
	projectRequestMessageInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequestMessage) *goqu.InsertDataset {
		return d.Insert(projectRequestMessageTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"rel_request": res.RequestID,
				"body":        res.Body,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"created_by":  res.CreatedBy,
			})
	}

	// projectRequestMessageUpsertQuery assembles (insert+on-conflict) query for replacing projectRequestMessages
	//
	// This function is auto-generated
	projectRequestMessageUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequestMessage) *goqu.InsertDataset {
		var target = `,id`

		return projectRequestMessageInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"rel_request": res.RequestID,
						"body":        res.Body,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"created_by":  res.CreatedBy,
					},
				),
			)
	}

	// projectRequestMessageUpdateQuery assembles query for updating projectRequestMessages
	//
	// This function is auto-generated
	projectRequestMessageUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequestMessage) *goqu.UpdateDataset {
		return d.Update(projectRequestMessageTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"rel_request": res.RequestID,
				"body":        res.Body,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"created_by":  res.CreatedBy,
			}).
			Where(projectRequestMessagePrimaryKeys(res))
	}

	// projectRequestMessageDeleteQuery assembles delete query for removing projectRequestMessages
	//
	// This function is auto-generated
	projectRequestMessageDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectRequestMessageTable).Where(ee...)
	}

	// projectRequestMessageDeleteQuery assembles delete query for removing projectRequestMessages
	//
	// This function is auto-generated
	projectRequestMessageTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectRequestMessageTable)
	}

	// projectRequestMessagePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectRequestMessagePrimaryKeys = func(res *systemType.ProjectRequestMessage) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectRequestPersonTable represents projectRequestPersons store table
	//
	// This value is auto-generated
	projectRequestPersonTable = goqu.T("project_request_persons")

	// projectRequestPersonSelectQuery assembles select query for fetching projectRequestPersons
	//
	// This function is auto-generated
	projectRequestPersonSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_request",
			"rel_user",
			"rel_tenant",
			"rel_project",
			"kind",
			"created_at",
			"created_by",
		).From(projectRequestPersonTable)
	}

	// projectRequestPersonInsertQuery assembles query inserting projectRequestPersons
	//
	// This function is auto-generated
	projectRequestPersonInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequestPerson) *goqu.InsertDataset {
		return d.Insert(projectRequestPersonTable).
			Rows(goqu.Record{
				"rel_request": res.RequestID,
				"rel_user":    res.UserID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"kind":        res.Kind,
				"created_at":  res.CreatedAt,
				"created_by":  res.CreatedBy,
			})
	}

	// projectRequestPersonUpsertQuery assembles (insert+on-conflict) query for replacing projectRequestPersons
	//
	// This function is auto-generated
	projectRequestPersonUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequestPerson) *goqu.InsertDataset {
		var target = `,rel_request,rel_user`

		return projectRequestPersonInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"kind":        res.Kind,
						"created_at":  res.CreatedAt,
						"created_by":  res.CreatedBy,
					},
				),
			)
	}

	// projectRequestPersonUpdateQuery assembles query for updating projectRequestPersons
	//
	// This function is auto-generated
	projectRequestPersonUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRequestPerson) *goqu.UpdateDataset {
		return d.Update(projectRequestPersonTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"kind":        res.Kind,
				"created_at":  res.CreatedAt,
				"created_by":  res.CreatedBy,
			}).
			Where(projectRequestPersonPrimaryKeys(res))
	}

	// projectRequestPersonDeleteQuery assembles delete query for removing projectRequestPersons
	//
	// This function is auto-generated
	projectRequestPersonDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectRequestPersonTable).Where(ee...)
	}

	// projectRequestPersonDeleteQuery assembles delete query for removing projectRequestPersons
	//
	// This function is auto-generated
	projectRequestPersonTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectRequestPersonTable)
	}

	// projectRequestPersonPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectRequestPersonPrimaryKeys = func(res *systemType.ProjectRequestPerson) goqu.Ex {
		return goqu.Ex{
			"rel_request": res.RequestID,
			"rel_user":    res.UserID,
		}
	}

	// projectRiskFrameworkTable represents projectRiskFrameworks store table
	//
	// This value is auto-generated
	projectRiskFrameworkTable = goqu.T("project_risk_frameworks")

	// projectRiskFrameworkSelectQuery assembles select query for fetching projectRiskFrameworks
	//
	// This function is auto-generated
	projectRiskFrameworkSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"name",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectRiskFrameworkTable)
	}

	// projectRiskFrameworkInsertQuery assembles query inserting projectRiskFrameworks
	//
	// This function is auto-generated
	projectRiskFrameworkInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRiskFramework) *goqu.InsertDataset {
		return d.Insert(projectRiskFrameworkTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"name":        res.Name,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// projectRiskFrameworkUpsertQuery assembles (insert+on-conflict) query for replacing projectRiskFrameworks
	//
	// This function is auto-generated
	projectRiskFrameworkUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRiskFramework) *goqu.InsertDataset {
		var target = `,id`

		return projectRiskFrameworkInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"handle":      res.Handle,
						"name":        res.Name,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// projectRiskFrameworkUpdateQuery assembles query for updating projectRiskFrameworks
	//
	// This function is auto-generated
	projectRiskFrameworkUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRiskFramework) *goqu.UpdateDataset {
		return d.Update(projectRiskFrameworkTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"name":        res.Name,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(projectRiskFrameworkPrimaryKeys(res))
	}

	// projectRiskFrameworkDeleteQuery assembles delete query for removing projectRiskFrameworks
	//
	// This function is auto-generated
	projectRiskFrameworkDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectRiskFrameworkTable).Where(ee...)
	}

	// projectRiskFrameworkDeleteQuery assembles delete query for removing projectRiskFrameworks
	//
	// This function is auto-generated
	projectRiskFrameworkTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectRiskFrameworkTable)
	}

	// projectRiskFrameworkPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectRiskFrameworkPrimaryKeys = func(res *systemType.ProjectRiskFramework) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectRuntimeEnforcementTable represents projectRuntimeEnforcements store table
	//
	// This value is auto-generated
	projectRuntimeEnforcementTable = goqu.T("project_runtime_enforcements")

	// projectRuntimeEnforcementSelectQuery assembles select query for fetching projectRuntimeEnforcements
	//
	// This function is auto-generated
	projectRuntimeEnforcementSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"title",
			"status",
			"stage",
			"kind",
			"action",
			"matching",
			"rel_ai_system",
			"rel_risk_scenario",
			"resource_ref",
			"rel_owner",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectRuntimeEnforcementTable)
	}

	// projectRuntimeEnforcementInsertQuery assembles query inserting projectRuntimeEnforcements
	//
	// This function is auto-generated
	projectRuntimeEnforcementInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRuntimeEnforcement) *goqu.InsertDataset {
		return d.Insert(projectRuntimeEnforcementTable).
			Rows(goqu.Record{
				"id":                res.ID,
				"rel_tenant":        res.TenantID,
				"rel_project":       res.ProjectID,
				"title":             res.Title,
				"status":            res.Status,
				"stage":             res.Stage,
				"kind":              res.Kind,
				"action":            res.Action,
				"matching":          res.Matching,
				"rel_ai_system":     res.AiSystemID,
				"rel_risk_scenario": res.RiskScenarioID,
				"resource_ref":      res.ResourceRef,
				"rel_owner":         res.OwnerID,
				"meta":              res.Meta,
				"created_at":        res.CreatedAt,
				"updated_at":        res.UpdatedAt,
				"deleted_at":        res.DeletedAt,
				"created_by":        res.CreatedBy,
				"updated_by":        res.UpdatedBy,
				"deleted_by":        res.DeletedBy,
			})
	}

	// projectRuntimeEnforcementUpsertQuery assembles (insert+on-conflict) query for replacing projectRuntimeEnforcements
	//
	// This function is auto-generated
	projectRuntimeEnforcementUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRuntimeEnforcement) *goqu.InsertDataset {
		var target = `,id`

		return projectRuntimeEnforcementInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":        res.TenantID,
						"rel_project":       res.ProjectID,
						"title":             res.Title,
						"status":            res.Status,
						"stage":             res.Stage,
						"kind":              res.Kind,
						"action":            res.Action,
						"matching":          res.Matching,
						"rel_ai_system":     res.AiSystemID,
						"rel_risk_scenario": res.RiskScenarioID,
						"resource_ref":      res.ResourceRef,
						"rel_owner":         res.OwnerID,
						"meta":              res.Meta,
						"created_at":        res.CreatedAt,
						"updated_at":        res.UpdatedAt,
						"deleted_at":        res.DeletedAt,
						"created_by":        res.CreatedBy,
						"updated_by":        res.UpdatedBy,
						"deleted_by":        res.DeletedBy,
					},
				),
			)
	}

	// projectRuntimeEnforcementUpdateQuery assembles query for updating projectRuntimeEnforcements
	//
	// This function is auto-generated
	projectRuntimeEnforcementUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectRuntimeEnforcement) *goqu.UpdateDataset {
		return d.Update(projectRuntimeEnforcementTable).
			Set(goqu.Record{
				"rel_tenant":        res.TenantID,
				"rel_project":       res.ProjectID,
				"title":             res.Title,
				"status":            res.Status,
				"stage":             res.Stage,
				"kind":              res.Kind,
				"action":            res.Action,
				"matching":          res.Matching,
				"rel_ai_system":     res.AiSystemID,
				"rel_risk_scenario": res.RiskScenarioID,
				"resource_ref":      res.ResourceRef,
				"rel_owner":         res.OwnerID,
				"meta":              res.Meta,
				"created_at":        res.CreatedAt,
				"updated_at":        res.UpdatedAt,
				"deleted_at":        res.DeletedAt,
				"created_by":        res.CreatedBy,
				"updated_by":        res.UpdatedBy,
				"deleted_by":        res.DeletedBy,
			}).
			Where(projectRuntimeEnforcementPrimaryKeys(res))
	}

	// projectRuntimeEnforcementDeleteQuery assembles delete query for removing projectRuntimeEnforcements
	//
	// This function is auto-generated
	projectRuntimeEnforcementDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectRuntimeEnforcementTable).Where(ee...)
	}

	// projectRuntimeEnforcementDeleteQuery assembles delete query for removing projectRuntimeEnforcements
	//
	// This function is auto-generated
	projectRuntimeEnforcementTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectRuntimeEnforcementTable)
	}

	// projectRuntimeEnforcementPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectRuntimeEnforcementPrimaryKeys = func(res *systemType.ProjectRuntimeEnforcement) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectSensitiveDataTable represents projectSensitiveDatas store table
	//
	// This value is auto-generated
	projectSensitiveDataTable = goqu.T("project_sensitive_datas")

	// projectSensitiveDataSelectQuery assembles select query for fetching projectSensitiveDatas
	//
	// This function is auto-generated
	projectSensitiveDataSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"category",
			"level",
			"status",
			"rel_owner",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectSensitiveDataTable)
	}

	// projectSensitiveDataInsertQuery assembles query inserting projectSensitiveDatas
	//
	// This function is auto-generated
	projectSensitiveDataInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectSensitiveData) *goqu.InsertDataset {
		return d.Insert(projectSensitiveDataTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"category":    res.Category,
				"level":       res.Level,
				"status":      res.Status,
				"rel_owner":   res.OwnerID,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// projectSensitiveDataUpsertQuery assembles (insert+on-conflict) query for replacing projectSensitiveDatas
	//
	// This function is auto-generated
	projectSensitiveDataUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectSensitiveData) *goqu.InsertDataset {
		var target = `,id`

		return projectSensitiveDataInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"name":        res.Name,
						"category":    res.Category,
						"level":       res.Level,
						"status":      res.Status,
						"rel_owner":   res.OwnerID,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// projectSensitiveDataUpdateQuery assembles query for updating projectSensitiveDatas
	//
	// This function is auto-generated
	projectSensitiveDataUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectSensitiveData) *goqu.UpdateDataset {
		return d.Update(projectSensitiveDataTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"category":    res.Category,
				"level":       res.Level,
				"status":      res.Status,
				"rel_owner":   res.OwnerID,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(projectSensitiveDataPrimaryKeys(res))
	}

	// projectSensitiveDataDeleteQuery assembles delete query for removing projectSensitiveDatas
	//
	// This function is auto-generated
	projectSensitiveDataDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectSensitiveDataTable).Where(ee...)
	}

	// projectSensitiveDataDeleteQuery assembles delete query for removing projectSensitiveDatas
	//
	// This function is auto-generated
	projectSensitiveDataTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectSensitiveDataTable)
	}

	// projectSensitiveDataPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectSensitiveDataPrimaryKeys = func(res *systemType.ProjectSensitiveData) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// projectSubmissionTable represents projectSubmissions store table
	//
	// This value is auto-generated
	projectSubmissionTable = goqu.T("project_submissions")

	// projectSubmissionSelectQuery assembles select query for fetching projectSubmissions
	//
	// This function is auto-generated
	projectSubmissionSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_revision",
			"rel_ai_system",
			"regime",
			"obligation",
			"status",
			"ref_no",
			"rel_request",
			"due_at",
			"submitted_at",
			"acknowledged_at",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(projectSubmissionTable)
	}

	// projectSubmissionInsertQuery assembles query inserting projectSubmissions
	//
	// This function is auto-generated
	projectSubmissionInsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectSubmission) *goqu.InsertDataset {
		return d.Insert(projectSubmissionTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"rel_revision":    res.RevisionID,
				"rel_ai_system":   res.AiSystemID,
				"regime":          res.Regime,
				"obligation":      res.Obligation,
				"status":          res.Status,
				"ref_no":          res.RefNo,
				"rel_request":     res.RequestID,
				"due_at":          res.DueAt,
				"submitted_at":    res.SubmittedAt,
				"acknowledged_at": res.AcknowledgedAt,
				"meta":            res.Meta,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			})
	}

	// projectSubmissionUpsertQuery assembles (insert+on-conflict) query for replacing projectSubmissions
	//
	// This function is auto-generated
	projectSubmissionUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ProjectSubmission) *goqu.InsertDataset {
		var target = `,id`

		return projectSubmissionInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":      res.TenantID,
						"rel_project":     res.ProjectID,
						"rel_revision":    res.RevisionID,
						"rel_ai_system":   res.AiSystemID,
						"regime":          res.Regime,
						"obligation":      res.Obligation,
						"status":          res.Status,
						"ref_no":          res.RefNo,
						"rel_request":     res.RequestID,
						"due_at":          res.DueAt,
						"submitted_at":    res.SubmittedAt,
						"acknowledged_at": res.AcknowledgedAt,
						"meta":            res.Meta,
						"created_at":      res.CreatedAt,
						"updated_at":      res.UpdatedAt,
						"deleted_at":      res.DeletedAt,
						"created_by":      res.CreatedBy,
						"updated_by":      res.UpdatedBy,
						"deleted_by":      res.DeletedBy,
					},
				),
			)
	}

	// projectSubmissionUpdateQuery assembles query for updating projectSubmissions
	//
	// This function is auto-generated
	projectSubmissionUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ProjectSubmission) *goqu.UpdateDataset {
		return d.Update(projectSubmissionTable).
			Set(goqu.Record{
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"rel_revision":    res.RevisionID,
				"rel_ai_system":   res.AiSystemID,
				"regime":          res.Regime,
				"obligation":      res.Obligation,
				"status":          res.Status,
				"ref_no":          res.RefNo,
				"rel_request":     res.RequestID,
				"due_at":          res.DueAt,
				"submitted_at":    res.SubmittedAt,
				"acknowledged_at": res.AcknowledgedAt,
				"meta":            res.Meta,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
				"created_by":      res.CreatedBy,
				"updated_by":      res.UpdatedBy,
				"deleted_by":      res.DeletedBy,
			}).
			Where(projectSubmissionPrimaryKeys(res))
	}

	// projectSubmissionDeleteQuery assembles delete query for removing projectSubmissions
	//
	// This function is auto-generated
	projectSubmissionDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(projectSubmissionTable).Where(ee...)
	}

	// projectSubmissionDeleteQuery assembles delete query for removing projectSubmissions
	//
	// This function is auto-generated
	projectSubmissionTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(projectSubmissionTable)
	}

	// projectSubmissionPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	projectSubmissionPrimaryKeys = func(res *systemType.ProjectSubmission) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// queueTable represents queues store table
	//
	// This value is auto-generated
	queueTable = goqu.T("queue_settings")

	// queueSelectQuery assembles select query for fetching queues
	//
	// This function is auto-generated
	queueSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"consumer",
			"queue",
			"meta",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(queueTable)
	}

	// queueInsertQuery assembles query inserting queues
	//
	// This function is auto-generated
	queueInsertQuery = func(d goqu.DialectWrapper, res *systemType.Queue) *goqu.InsertDataset {
		return d.Insert(queueTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"consumer":    res.Consumer,
				"queue":       res.Queue,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// queueUpsertQuery assembles (insert+on-conflict) query for replacing queues
	//
	// This function is auto-generated
	queueUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Queue) *goqu.InsertDataset {
		var target = `,id`

		return queueInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"consumer":    res.Consumer,
						"queue":       res.Queue,
						"meta":        res.Meta,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// queueUpdateQuery assembles query for updating queues
	//
	// This function is auto-generated
	queueUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Queue) *goqu.UpdateDataset {
		return d.Update(queueTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"consumer":    res.Consumer,
				"queue":       res.Queue,
				"meta":        res.Meta,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(queuePrimaryKeys(res))
	}

	// queueDeleteQuery assembles delete query for removing queues
	//
	// This function is auto-generated
	queueDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(queueTable).Where(ee...)
	}

	// queueDeleteQuery assembles delete query for removing queues
	//
	// This function is auto-generated
	queueTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(queueTable)
	}

	// queuePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	queuePrimaryKeys = func(res *systemType.Queue) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// queueMessageTable represents queueMessages store table
	//
	// This value is auto-generated
	queueMessageTable = goqu.T("queue_messages")

	// queueMessageSelectQuery assembles select query for fetching queueMessages
	//
	// This function is auto-generated
	queueMessageSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"queue",
			"payload",
			"created",
			"processed",
		).From(queueMessageTable)
	}

	// queueMessageInsertQuery assembles query inserting queueMessages
	//
	// This function is auto-generated
	queueMessageInsertQuery = func(d goqu.DialectWrapper, res *systemType.QueueMessage) *goqu.InsertDataset {
		return d.Insert(queueMessageTable).
			Rows(goqu.Record{
				"id":        res.ID,
				"queue":     res.Queue,
				"payload":   res.Payload,
				"created":   res.Created,
				"processed": res.Processed,
			})
	}

	// queueMessageUpsertQuery assembles (insert+on-conflict) query for replacing queueMessages
	//
	// This function is auto-generated
	queueMessageUpsertQuery = func(d goqu.DialectWrapper, res *systemType.QueueMessage) *goqu.InsertDataset {
		var target = `,id`

		return queueMessageInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"queue":     res.Queue,
						"payload":   res.Payload,
						"created":   res.Created,
						"processed": res.Processed,
					},
				),
			)
	}

	// queueMessageUpdateQuery assembles query for updating queueMessages
	//
	// This function is auto-generated
	queueMessageUpdateQuery = func(d goqu.DialectWrapper, res *systemType.QueueMessage) *goqu.UpdateDataset {
		return d.Update(queueMessageTable).
			Set(goqu.Record{
				"queue":     res.Queue,
				"payload":   res.Payload,
				"created":   res.Created,
				"processed": res.Processed,
			}).
			Where(queueMessagePrimaryKeys(res))
	}

	// queueMessageDeleteQuery assembles delete query for removing queueMessages
	//
	// This function is auto-generated
	queueMessageDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(queueMessageTable).Where(ee...)
	}

	// queueMessageDeleteQuery assembles delete query for removing queueMessages
	//
	// This function is auto-generated
	queueMessageTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(queueMessageTable)
	}

	// queueMessagePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	queueMessagePrimaryKeys = func(res *systemType.QueueMessage) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// rbacRuleTable represents rbacRules store table
	//
	// This value is auto-generated
	rbacRuleTable = goqu.T("rbac_rules")

	// rbacRuleSelectQuery assembles select query for fetching rbacRules
	//
	// This function is auto-generated
	rbacRuleSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_role",
			"resource",
			"operation",
			"access",
		).From(rbacRuleTable)
	}

	// rbacRuleInsertQuery assembles query inserting rbacRules
	//
	// This function is auto-generated
	rbacRuleInsertQuery = func(d goqu.DialectWrapper, res *rbacType.Rule) *goqu.InsertDataset {
		return d.Insert(rbacRuleTable).
			Rows(goqu.Record{
				"rel_role":  res.RoleID,
				"resource":  res.Resource,
				"operation": res.Operation,
				"access":    res.Access,
			})
	}

	// rbacRuleUpsertQuery assembles (insert+on-conflict) query for replacing rbacRules
	//
	// This function is auto-generated
	rbacRuleUpsertQuery = func(d goqu.DialectWrapper, res *rbacType.Rule) *goqu.InsertDataset {
		var target = `,rel_role,resource,operation`

		return rbacRuleInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"access": res.Access,
					},
				),
			)
	}

	// rbacRuleUpdateQuery assembles query for updating rbacRules
	//
	// This function is auto-generated
	rbacRuleUpdateQuery = func(d goqu.DialectWrapper, res *rbacType.Rule) *goqu.UpdateDataset {
		return d.Update(rbacRuleTable).
			Set(goqu.Record{
				"access": res.Access,
			}).
			Where(rbacRulePrimaryKeys(res))
	}

	// rbacRuleDeleteQuery assembles delete query for removing rbacRules
	//
	// This function is auto-generated
	rbacRuleDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(rbacRuleTable).Where(ee...)
	}

	// rbacRuleDeleteQuery assembles delete query for removing rbacRules
	//
	// This function is auto-generated
	rbacRuleTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(rbacRuleTable)
	}

	// rbacRulePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	rbacRulePrimaryKeys = func(res *rbacType.Rule) goqu.Ex {
		return goqu.Ex{
			"rel_role":  res.RoleID,
			"resource":  res.Resource,
			"operation": res.Operation,
		}
	}

	// reminderTable represents reminders store table
	//
	// This value is auto-generated
	reminderTable = goqu.T("reminders")

	// reminderSelectQuery assembles select query for fetching reminders
	//
	// This function is auto-generated
	reminderSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"resource",
			"payload",
			"snooze_count",
			"assigned_to",
			"assigned_by",
			"assigned_at",
			"dismissed_by",
			"dismissed_at",
			"remind_at",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(reminderTable)
	}

	// reminderInsertQuery assembles query inserting reminders
	//
	// This function is auto-generated
	reminderInsertQuery = func(d goqu.DialectWrapper, res *systemType.Reminder) *goqu.InsertDataset {
		return d.Insert(reminderTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"resource":     res.Resource,
				"payload":      res.Payload,
				"snooze_count": res.SnoozeCount,
				"assigned_to":  res.AssignedTo,
				"assigned_by":  res.AssignedBy,
				"assigned_at":  res.AssignedAt,
				"dismissed_by": res.DismissedBy,
				"dismissed_at": res.DismissedAt,
				"remind_at":    res.RemindAt,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
			})
	}

	// reminderUpsertQuery assembles (insert+on-conflict) query for replacing reminders
	//
	// This function is auto-generated
	reminderUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Reminder) *goqu.InsertDataset {
		var target = `,id`

		return reminderInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":   res.TenantID,
						"rel_project":  res.ProjectID,
						"resource":     res.Resource,
						"payload":      res.Payload,
						"snooze_count": res.SnoozeCount,
						"assigned_to":  res.AssignedTo,
						"assigned_by":  res.AssignedBy,
						"assigned_at":  res.AssignedAt,
						"dismissed_by": res.DismissedBy,
						"dismissed_at": res.DismissedAt,
						"remind_at":    res.RemindAt,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
					},
				),
			)
	}

	// reminderUpdateQuery assembles query for updating reminders
	//
	// This function is auto-generated
	reminderUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Reminder) *goqu.UpdateDataset {
		return d.Update(reminderTable).
			Set(goqu.Record{
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"resource":     res.Resource,
				"payload":      res.Payload,
				"snooze_count": res.SnoozeCount,
				"assigned_to":  res.AssignedTo,
				"assigned_by":  res.AssignedBy,
				"assigned_at":  res.AssignedAt,
				"dismissed_by": res.DismissedBy,
				"dismissed_at": res.DismissedAt,
				"remind_at":    res.RemindAt,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
			}).
			Where(reminderPrimaryKeys(res))
	}

	// reminderDeleteQuery assembles delete query for removing reminders
	//
	// This function is auto-generated
	reminderDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(reminderTable).Where(ee...)
	}

	// reminderDeleteQuery assembles delete query for removing reminders
	//
	// This function is auto-generated
	reminderTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(reminderTable)
	}

	// reminderPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	reminderPrimaryKeys = func(res *systemType.Reminder) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// reportTable represents reports store table
	//
	// This value is auto-generated
	reportTable = goqu.T("reports")

	// reportSelectQuery assembles select query for fetching reports
	//
	// This function is auto-generated
	reportSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"meta",
			"scenarios",
			"sources",
			"blocks",
			"owned_by",
			"created_at",
			"updated_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(reportTable)
	}

	// reportInsertQuery assembles query inserting reports
	//
	// This function is auto-generated
	reportInsertQuery = func(d goqu.DialectWrapper, res *systemType.Report) *goqu.InsertDataset {
		return d.Insert(reportTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"meta":        jsonOrEmpty(res.Meta),
				"scenarios":   res.Scenarios,
				"sources":     res.Sources,
				"blocks":      res.Blocks,
				"owned_by":    res.OwnedBy,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// reportUpsertQuery assembles (insert+on-conflict) query for replacing reports
	//
	// This function is auto-generated
	reportUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Report) *goqu.InsertDataset {
		var target = `,id`

		return reportInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"handle":      res.Handle,
						"meta":        jsonOrEmpty(res.Meta),
						"scenarios":   res.Scenarios,
						"sources":     res.Sources,
						"blocks":      res.Blocks,
						"owned_by":    res.OwnedBy,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// reportUpdateQuery assembles query for updating reports
	//
	// This function is auto-generated
	reportUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Report) *goqu.UpdateDataset {
		return d.Update(reportTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"meta":        jsonOrEmpty(res.Meta),
				"scenarios":   res.Scenarios,
				"sources":     res.Sources,
				"blocks":      res.Blocks,
				"owned_by":    res.OwnedBy,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(reportPrimaryKeys(res))
	}

	// reportDeleteQuery assembles delete query for removing reports
	//
	// This function is auto-generated
	reportDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(reportTable).Where(ee...)
	}

	// reportDeleteQuery assembles delete query for removing reports
	//
	// This function is auto-generated
	reportTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(reportTable)
	}

	// reportPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	reportPrimaryKeys = func(res *systemType.Report) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// resourceActivityTable represents resourceActivitys store table
	//
	// This value is auto-generated
	resourceActivityTable = goqu.T("resource_activity_log")

	// resourceActivitySelectQuery assembles select query for fetching resourceActivitys
	//
	// This function is auto-generated
	resourceActivitySelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"ts",
			"resource_type",
			"resource_action",
			"rel_resource",
			"meta",
		).From(resourceActivityTable)
	}

	// resourceActivityInsertQuery assembles query inserting resourceActivitys
	//
	// This function is auto-generated
	resourceActivityInsertQuery = func(d goqu.DialectWrapper, res *discoveryType.ResourceActivity) *goqu.InsertDataset {
		return d.Insert(resourceActivityTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"ts":              res.Timestamp,
				"resource_type":   res.ResourceType,
				"resource_action": res.ResourceAction,
				"rel_resource":    res.ResourceID,
				"meta":            res.Meta,
			})
	}

	// resourceActivityUpsertQuery assembles (insert+on-conflict) query for replacing resourceActivitys
	//
	// This function is auto-generated
	resourceActivityUpsertQuery = func(d goqu.DialectWrapper, res *discoveryType.ResourceActivity) *goqu.InsertDataset {
		var target = `,id`

		return resourceActivityInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"ts":              res.Timestamp,
						"resource_type":   res.ResourceType,
						"resource_action": res.ResourceAction,
						"rel_resource":    res.ResourceID,
						"meta":            res.Meta,
					},
				),
			)
	}

	// resourceActivityUpdateQuery assembles query for updating resourceActivitys
	//
	// This function is auto-generated
	resourceActivityUpdateQuery = func(d goqu.DialectWrapper, res *discoveryType.ResourceActivity) *goqu.UpdateDataset {
		return d.Update(resourceActivityTable).
			Set(goqu.Record{
				"ts":              res.Timestamp,
				"resource_type":   res.ResourceType,
				"resource_action": res.ResourceAction,
				"rel_resource":    res.ResourceID,
				"meta":            res.Meta,
			}).
			Where(resourceActivityPrimaryKeys(res))
	}

	// resourceActivityDeleteQuery assembles delete query for removing resourceActivitys
	//
	// This function is auto-generated
	resourceActivityDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(resourceActivityTable).Where(ee...)
	}

	// resourceActivityDeleteQuery assembles delete query for removing resourceActivitys
	//
	// This function is auto-generated
	resourceActivityTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(resourceActivityTable)
	}

	// resourceActivityPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	resourceActivityPrimaryKeys = func(res *discoveryType.ResourceActivity) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// resourceTranslationTable represents resourceTranslations store table
	//
	// This value is auto-generated
	resourceTranslationTable = goqu.T("resource_translations")

	// resourceTranslationSelectQuery assembles select query for fetching resourceTranslations
	//
	// This function is auto-generated
	resourceTranslationSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"lang",
			"resource",
			"k",
			"message",
			"created_at",
			"updated_at",
			"deleted_at",
			"owned_by",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(resourceTranslationTable)
	}

	// resourceTranslationInsertQuery assembles query inserting resourceTranslations
	//
	// This function is auto-generated
	resourceTranslationInsertQuery = func(d goqu.DialectWrapper, res *systemType.ResourceTranslation) *goqu.InsertDataset {
		return d.Insert(resourceTranslationTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"lang":        res.Lang,
				"resource":    res.Resource,
				"k":           res.K,
				"message":     res.Message,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"owned_by":    res.OwnedBy,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			})
	}

	// resourceTranslationUpsertQuery assembles (insert+on-conflict) query for replacing resourceTranslations
	//
	// This function is auto-generated
	resourceTranslationUpsertQuery = func(d goqu.DialectWrapper, res *systemType.ResourceTranslation) *goqu.InsertDataset {
		var target = `,id`

		return resourceTranslationInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"lang":        res.Lang,
						"resource":    res.Resource,
						"k":           res.K,
						"message":     res.Message,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
						"owned_by":    res.OwnedBy,
						"created_by":  res.CreatedBy,
						"updated_by":  res.UpdatedBy,
						"deleted_by":  res.DeletedBy,
					},
				),
			)
	}

	// resourceTranslationUpdateQuery assembles query for updating resourceTranslations
	//
	// This function is auto-generated
	resourceTranslationUpdateQuery = func(d goqu.DialectWrapper, res *systemType.ResourceTranslation) *goqu.UpdateDataset {
		return d.Update(resourceTranslationTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"lang":        res.Lang,
				"resource":    res.Resource,
				"k":           res.K,
				"message":     res.Message,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
				"owned_by":    res.OwnedBy,
				"created_by":  res.CreatedBy,
				"updated_by":  res.UpdatedBy,
				"deleted_by":  res.DeletedBy,
			}).
			Where(resourceTranslationPrimaryKeys(res))
	}

	// resourceTranslationDeleteQuery assembles delete query for removing resourceTranslations
	//
	// This function is auto-generated
	resourceTranslationDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(resourceTranslationTable).Where(ee...)
	}

	// resourceTranslationDeleteQuery assembles delete query for removing resourceTranslations
	//
	// This function is auto-generated
	resourceTranslationTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(resourceTranslationTable)
	}

	// resourceTranslationPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	resourceTranslationPrimaryKeys = func(res *systemType.ResourceTranslation) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// roleTable represents roles store table
	//
	// This value is auto-generated
	roleTable = goqu.T("roles")

	// roleSelectQuery assembles select query for fetching roles
	//
	// This function is auto-generated
	roleSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"name",
			"handle",
			"meta",
			"archived_at",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(roleTable)
	}

	// roleInsertQuery assembles query inserting roles
	//
	// This function is auto-generated
	roleInsertQuery = func(d goqu.DialectWrapper, res *systemType.Role) *goqu.InsertDataset {
		return d.Insert(roleTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"handle":      res.Handle,
				"meta":        jsonOrEmpty(res.Meta),
				"archived_at": res.ArchivedAt,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			})
	}

	// roleUpsertQuery assembles (insert+on-conflict) query for replacing roles
	//
	// This function is auto-generated
	roleUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Role) *goqu.InsertDataset {
		var target = `,id`

		return roleInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"name":        res.Name,
						"handle":      res.Handle,
						"meta":        jsonOrEmpty(res.Meta),
						"archived_at": res.ArchivedAt,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
					},
				),
			)
	}

	// roleUpdateQuery assembles query for updating roles
	//
	// This function is auto-generated
	roleUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Role) *goqu.UpdateDataset {
		return d.Update(roleTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"name":        res.Name,
				"handle":      res.Handle,
				"meta":        jsonOrEmpty(res.Meta),
				"archived_at": res.ArchivedAt,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			}).
			Where(rolePrimaryKeys(res))
	}

	// roleDeleteQuery assembles delete query for removing roles
	//
	// This function is auto-generated
	roleDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(roleTable).Where(ee...)
	}

	// roleDeleteQuery assembles delete query for removing roles
	//
	// This function is auto-generated
	roleTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(roleTable)
	}

	// rolePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	rolePrimaryKeys = func(res *systemType.Role) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// roleMemberTable represents roleMembers store table
	//
	// This value is auto-generated
	roleMemberTable = goqu.T("role_members")

	// roleMemberSelectQuery assembles select query for fetching roleMembers
	//
	// This function is auto-generated
	roleMemberSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_resource",
			"rel_role",
		).From(roleMemberTable)
	}

	// roleMemberInsertQuery assembles query inserting roleMembers
	//
	// This function is auto-generated
	roleMemberInsertQuery = func(d goqu.DialectWrapper, res *systemType.RoleMember) *goqu.InsertDataset {
		return d.Insert(roleMemberTable).
			Rows(goqu.Record{
				"rel_resource": res.Resource,
				"rel_role":     res.RoleID,
			})
	}

	// roleMemberUpsertQuery assembles (insert+on-conflict) query for replacing roleMembers
	//
	// This function is auto-generated
	roleMemberUpsertQuery = func(d goqu.DialectWrapper, res *systemType.RoleMember) *goqu.InsertDataset {
		var target = `,rel_resource,rel_role`

		return roleMemberInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{},
				),
			)
	}

	// roleMemberUpdateQuery assembles query for updating roleMembers
	//
	// This function is auto-generated
	roleMemberUpdateQuery = func(d goqu.DialectWrapper, res *systemType.RoleMember) *goqu.UpdateDataset {
		return d.Update(roleMemberTable).
			Set(goqu.Record{}).
			Where(roleMemberPrimaryKeys(res))
	}

	// roleMemberDeleteQuery assembles delete query for removing roleMembers
	//
	// This function is auto-generated
	roleMemberDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(roleMemberTable).Where(ee...)
	}

	// roleMemberDeleteQuery assembles delete query for removing roleMembers
	//
	// This function is auto-generated
	roleMemberTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(roleMemberTable)
	}

	// roleMemberPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	roleMemberPrimaryKeys = func(res *systemType.RoleMember) goqu.Ex {
		return goqu.Ex{
			"rel_resource": res.Resource,
			"rel_role":     res.RoleID,
		}
	}

	// settingValueTable represents settingValues store table
	//
	// This value is auto-generated
	settingValueTable = goqu.T("settings")

	// settingValueSelectQuery assembles select query for fetching settingValues
	//
	// This function is auto-generated
	settingValueSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"rel_owner",
			"name",
			"value",
			"updated_by",
			"updated_at",
		).From(settingValueTable)
	}

	// settingValueInsertQuery assembles query inserting settingValues
	//
	// This function is auto-generated
	settingValueInsertQuery = func(d goqu.DialectWrapper, res *systemType.SettingValue) *goqu.InsertDataset {
		return d.Insert(settingValueTable).
			Rows(goqu.Record{
				"rel_owner":  res.OwnedBy,
				"name":       res.Name,
				"value":      res.Value,
				"updated_by": res.UpdatedBy,
				"updated_at": res.UpdatedAt,
			})
	}

	// settingValueUpsertQuery assembles (insert+on-conflict) query for replacing settingValues
	//
	// This function is auto-generated
	settingValueUpsertQuery = func(d goqu.DialectWrapper, res *systemType.SettingValue) *goqu.InsertDataset {
		var target = `,rel_owner,name`

		return settingValueInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"value":      res.Value,
						"updated_by": res.UpdatedBy,
						"updated_at": res.UpdatedAt,
					},
				),
			)
	}

	// settingValueUpdateQuery assembles query for updating settingValues
	//
	// This function is auto-generated
	settingValueUpdateQuery = func(d goqu.DialectWrapper, res *systemType.SettingValue) *goqu.UpdateDataset {
		return d.Update(settingValueTable).
			Set(goqu.Record{
				"value":      res.Value,
				"updated_by": res.UpdatedBy,
				"updated_at": res.UpdatedAt,
			}).
			Where(settingValuePrimaryKeys(res))
	}

	// settingValueDeleteQuery assembles delete query for removing settingValues
	//
	// This function is auto-generated
	settingValueDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(settingValueTable).Where(ee...)
	}

	// settingValueDeleteQuery assembles delete query for removing settingValues
	//
	// This function is auto-generated
	settingValueTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(settingValueTable)
	}

	// settingValuePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	settingValuePrimaryKeys = func(res *systemType.SettingValue) goqu.Ex {
		return goqu.Ex{
			"rel_owner": res.OwnedBy,
			"name":      res.Name,
		}
	}

	// templateTable represents templates store table
	//
	// This value is auto-generated
	templateTable = goqu.T("templates")

	// templateSelectQuery assembles select query for fetching templates
	//
	// This function is auto-generated
	templateSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_owner",
			"handle",
			"language",
			"type",
			"partial",
			"meta",
			"template",
			"created_at",
			"updated_at",
			"deleted_at",
			"last_used_at",
		).From(templateTable)
	}

	// templateInsertQuery assembles query inserting templates
	//
	// This function is auto-generated
	templateInsertQuery = func(d goqu.DialectWrapper, res *systemType.Template) *goqu.InsertDataset {
		return d.Insert(templateTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"rel_owner":    res.OwnerID,
				"handle":       res.Handle,
				"language":     res.Language,
				"type":         res.Type,
				"partial":      res.Partial,
				"meta":         res.Meta,
				"template":     res.Template,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"last_used_at": res.LastUsedAt,
			})
	}

	// templateUpsertQuery assembles (insert+on-conflict) query for replacing templates
	//
	// This function is auto-generated
	templateUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Template) *goqu.InsertDataset {
		var target = `,id`

		return templateInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":   res.TenantID,
						"rel_project":  res.ProjectID,
						"rel_owner":    res.OwnerID,
						"handle":       res.Handle,
						"language":     res.Language,
						"type":         res.Type,
						"partial":      res.Partial,
						"meta":         res.Meta,
						"template":     res.Template,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"deleted_at":   res.DeletedAt,
						"last_used_at": res.LastUsedAt,
					},
				),
			)
	}

	// templateUpdateQuery assembles query for updating templates
	//
	// This function is auto-generated
	templateUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Template) *goqu.UpdateDataset {
		return d.Update(templateTable).
			Set(goqu.Record{
				"rel_tenant":   res.TenantID,
				"rel_project":  res.ProjectID,
				"rel_owner":    res.OwnerID,
				"handle":       res.Handle,
				"language":     res.Language,
				"type":         res.Type,
				"partial":      res.Partial,
				"meta":         res.Meta,
				"template":     res.Template,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"deleted_at":   res.DeletedAt,
				"last_used_at": res.LastUsedAt,
			}).
			Where(templatePrimaryKeys(res))
	}

	// templateDeleteQuery assembles delete query for removing templates
	//
	// This function is auto-generated
	templateDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(templateTable).Where(ee...)
	}

	// templateDeleteQuery assembles delete query for removing templates
	//
	// This function is auto-generated
	templateTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(templateTable)
	}

	// templatePrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	templatePrimaryKeys = func(res *systemType.Template) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// tenantTable represents tenants store table
	//
	// This value is auto-generated
	tenantTable = goqu.T("tenants")

	// tenantSelectQuery assembles select query for fetching tenants
	//
	// This function is auto-generated
	tenantSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"handle",
			"status",
			"config",
			"meta",
			"created_at",
			"updated_at",
			"suspended_at",
			"deleted_at",
			"created_by",
			"updated_by",
			"deleted_by",
		).From(tenantTable)
	}

	// tenantInsertQuery assembles query inserting tenants
	//
	// This function is auto-generated
	tenantInsertQuery = func(d goqu.DialectWrapper, res *systemType.Tenant) *goqu.InsertDataset {
		return d.Insert(tenantTable).
			Rows(goqu.Record{
				"id":           res.ID,
				"handle":       res.Handle,
				"status":       res.Status,
				"config":       res.Config,
				"meta":         res.Meta,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"suspended_at": res.SuspendedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			})
	}

	// tenantUpsertQuery assembles (insert+on-conflict) query for replacing tenants
	//
	// This function is auto-generated
	tenantUpsertQuery = func(d goqu.DialectWrapper, res *systemType.Tenant) *goqu.InsertDataset {
		var target = `,id`

		return tenantInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"handle":       res.Handle,
						"status":       res.Status,
						"config":       res.Config,
						"meta":         res.Meta,
						"created_at":   res.CreatedAt,
						"updated_at":   res.UpdatedAt,
						"suspended_at": res.SuspendedAt,
						"deleted_at":   res.DeletedAt,
						"created_by":   res.CreatedBy,
						"updated_by":   res.UpdatedBy,
						"deleted_by":   res.DeletedBy,
					},
				),
			)
	}

	// tenantUpdateQuery assembles query for updating tenants
	//
	// This function is auto-generated
	tenantUpdateQuery = func(d goqu.DialectWrapper, res *systemType.Tenant) *goqu.UpdateDataset {
		return d.Update(tenantTable).
			Set(goqu.Record{
				"handle":       res.Handle,
				"status":       res.Status,
				"config":       res.Config,
				"meta":         res.Meta,
				"created_at":   res.CreatedAt,
				"updated_at":   res.UpdatedAt,
				"suspended_at": res.SuspendedAt,
				"deleted_at":   res.DeletedAt,
				"created_by":   res.CreatedBy,
				"updated_by":   res.UpdatedBy,
				"deleted_by":   res.DeletedBy,
			}).
			Where(tenantPrimaryKeys(res))
	}

	// tenantDeleteQuery assembles delete query for removing tenants
	//
	// This function is auto-generated
	tenantDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(tenantTable).Where(ee...)
	}

	// tenantDeleteQuery assembles delete query for removing tenants
	//
	// This function is auto-generated
	tenantTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(tenantTable)
	}

	// tenantPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	tenantPrimaryKeys = func(res *systemType.Tenant) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// tenantMembershipTable represents tenantMemberships store table
	//
	// This value is auto-generated
	tenantMembershipTable = goqu.T("tenant_memberships")

	// tenantMembershipSelectQuery assembles select query for fetching tenantMemberships
	//
	// This function is auto-generated
	tenantMembershipSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"rel_user",
			"role",
			"status",
			"rel_invited_by",
			"created_at",
			"updated_at",
		).From(tenantMembershipTable)
	}

	// tenantMembershipInsertQuery assembles query inserting tenantMemberships
	//
	// This function is auto-generated
	tenantMembershipInsertQuery = func(d goqu.DialectWrapper, res *systemType.TenantMembership) *goqu.InsertDataset {
		return d.Insert(tenantMembershipTable).
			Rows(goqu.Record{
				"id":             res.ID,
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_user":       res.UserID,
				"role":           res.Role,
				"status":         res.Status,
				"rel_invited_by": res.InvitedBy,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
			})
	}

	// tenantMembershipUpsertQuery assembles (insert+on-conflict) query for replacing tenantMemberships
	//
	// This function is auto-generated
	tenantMembershipUpsertQuery = func(d goqu.DialectWrapper, res *systemType.TenantMembership) *goqu.InsertDataset {
		var target = `,id`

		return tenantMembershipInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":     res.TenantID,
						"rel_project":    res.ProjectID,
						"rel_user":       res.UserID,
						"role":           res.Role,
						"status":         res.Status,
						"rel_invited_by": res.InvitedBy,
						"created_at":     res.CreatedAt,
						"updated_at":     res.UpdatedAt,
					},
				),
			)
	}

	// tenantMembershipUpdateQuery assembles query for updating tenantMemberships
	//
	// This function is auto-generated
	tenantMembershipUpdateQuery = func(d goqu.DialectWrapper, res *systemType.TenantMembership) *goqu.UpdateDataset {
		return d.Update(tenantMembershipTable).
			Set(goqu.Record{
				"rel_tenant":     res.TenantID,
				"rel_project":    res.ProjectID,
				"rel_user":       res.UserID,
				"role":           res.Role,
				"status":         res.Status,
				"rel_invited_by": res.InvitedBy,
				"created_at":     res.CreatedAt,
				"updated_at":     res.UpdatedAt,
			}).
			Where(tenantMembershipPrimaryKeys(res))
	}

	// tenantMembershipDeleteQuery assembles delete query for removing tenantMemberships
	//
	// This function is auto-generated
	tenantMembershipDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(tenantMembershipTable).Where(ee...)
	}

	// tenantMembershipDeleteQuery assembles delete query for removing tenantMemberships
	//
	// This function is auto-generated
	tenantMembershipTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(tenantMembershipTable)
	}

	// tenantMembershipPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	tenantMembershipPrimaryKeys = func(res *systemType.TenantMembership) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// userTable represents users store table
	//
	// This value is auto-generated
	userTable = goqu.T("users")

	// userSelectQuery assembles select query for fetching users
	//
	// This function is auto-generated
	userSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"email",
			"email_confirmed",
			"rel_user_group",
			"username",
			"name",
			"handle",
			"kind",
			"meta",
			"suspended_at",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(userTable)
	}

	// userInsertQuery assembles query inserting users
	//
	// This function is auto-generated
	userInsertQuery = func(d goqu.DialectWrapper, res *systemType.User) *goqu.InsertDataset {
		return d.Insert(userTable).
			Rows(goqu.Record{
				"id":              res.ID,
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"email":           res.Email,
				"email_confirmed": res.EmailConfirmed,
				"rel_user_group":  res.UserGroupID,
				"username":        res.Username,
				"name":            res.Name,
				"handle":          res.Handle,
				"kind":            res.Kind,
				"meta":            jsonOrEmpty(res.Meta),
				"suspended_at":    res.SuspendedAt,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
			})
	}

	// userUpsertQuery assembles (insert+on-conflict) query for replacing users
	//
	// This function is auto-generated
	userUpsertQuery = func(d goqu.DialectWrapper, res *systemType.User) *goqu.InsertDataset {
		var target = `,id`

		return userInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":      res.TenantID,
						"rel_project":     res.ProjectID,
						"email":           res.Email,
						"email_confirmed": res.EmailConfirmed,
						"rel_user_group":  res.UserGroupID,
						"username":        res.Username,
						"name":            res.Name,
						"handle":          res.Handle,
						"kind":            res.Kind,
						"meta":            jsonOrEmpty(res.Meta),
						"suspended_at":    res.SuspendedAt,
						"created_at":      res.CreatedAt,
						"updated_at":      res.UpdatedAt,
						"deleted_at":      res.DeletedAt,
					},
				),
			)
	}

	// userUpdateQuery assembles query for updating users
	//
	// This function is auto-generated
	userUpdateQuery = func(d goqu.DialectWrapper, res *systemType.User) *goqu.UpdateDataset {
		return d.Update(userTable).
			Set(goqu.Record{
				"rel_tenant":      res.TenantID,
				"rel_project":     res.ProjectID,
				"email":           res.Email,
				"email_confirmed": res.EmailConfirmed,
				"rel_user_group":  res.UserGroupID,
				"username":        res.Username,
				"name":            res.Name,
				"handle":          res.Handle,
				"kind":            res.Kind,
				"meta":            jsonOrEmpty(res.Meta),
				"suspended_at":    res.SuspendedAt,
				"created_at":      res.CreatedAt,
				"updated_at":      res.UpdatedAt,
				"deleted_at":      res.DeletedAt,
			}).
			Where(userPrimaryKeys(res))
	}

	// userDeleteQuery assembles delete query for removing users
	//
	// This function is auto-generated
	userDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(userTable).Where(ee...)
	}

	// userDeleteQuery assembles delete query for removing users
	//
	// This function is auto-generated
	userTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(userTable)
	}

	// userPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	userPrimaryKeys = func(res *systemType.User) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}

	// userGroupTable represents userGroups store table
	//
	// This value is auto-generated
	userGroupTable = goqu.T("user_groups")

	// userGroupSelectQuery assembles select query for fetching userGroups
	//
	// This function is auto-generated
	userGroupSelectQuery = func(d goqu.DialectWrapper) *goqu.SelectDataset {
		return d.Select(
			"id",
			"rel_tenant",
			"rel_project",
			"handle",
			"meta",
			"config",
			"archived_at",
			"created_at",
			"updated_at",
			"deleted_at",
		).From(userGroupTable)
	}

	// userGroupInsertQuery assembles query inserting userGroups
	//
	// This function is auto-generated
	userGroupInsertQuery = func(d goqu.DialectWrapper, res *systemType.UserGroup) *goqu.InsertDataset {
		return d.Insert(userGroupTable).
			Rows(goqu.Record{
				"id":          res.ID,
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"meta":        jsonOrEmpty(res.Meta),
				"config":      jsonOrEmpty(res.Config),
				"archived_at": res.ArchivedAt,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			})
	}

	// userGroupUpsertQuery assembles (insert+on-conflict) query for replacing userGroups
	//
	// This function is auto-generated
	userGroupUpsertQuery = func(d goqu.DialectWrapper, res *systemType.UserGroup) *goqu.InsertDataset {
		var target = `,id`

		return userGroupInsertQuery(d, res).
			OnConflict(
				goqu.DoUpdate(target[1:],
					goqu.Record{
						"rel_tenant":  res.TenantID,
						"rel_project": res.ProjectID,
						"handle":      res.Handle,
						"meta":        jsonOrEmpty(res.Meta),
						"config":      jsonOrEmpty(res.Config),
						"archived_at": res.ArchivedAt,
						"created_at":  res.CreatedAt,
						"updated_at":  res.UpdatedAt,
						"deleted_at":  res.DeletedAt,
					},
				),
			)
	}

	// userGroupUpdateQuery assembles query for updating userGroups
	//
	// This function is auto-generated
	userGroupUpdateQuery = func(d goqu.DialectWrapper, res *systemType.UserGroup) *goqu.UpdateDataset {
		return d.Update(userGroupTable).
			Set(goqu.Record{
				"rel_tenant":  res.TenantID,
				"rel_project": res.ProjectID,
				"handle":      res.Handle,
				"meta":        jsonOrEmpty(res.Meta),
				"config":      jsonOrEmpty(res.Config),
				"archived_at": res.ArchivedAt,
				"created_at":  res.CreatedAt,
				"updated_at":  res.UpdatedAt,
				"deleted_at":  res.DeletedAt,
			}).
			Where(userGroupPrimaryKeys(res))
	}

	// userGroupDeleteQuery assembles delete query for removing userGroups
	//
	// This function is auto-generated
	userGroupDeleteQuery = func(d goqu.DialectWrapper, ee ...goqu.Expression) *goqu.DeleteDataset {
		return d.Delete(userGroupTable).Where(ee...)
	}

	// userGroupDeleteQuery assembles delete query for removing userGroups
	//
	// This function is auto-generated
	userGroupTruncateQuery = func(d goqu.DialectWrapper) *goqu.TruncateDataset {
		return d.Truncate(userGroupTable)
	}

	// userGroupPrimaryKeys assembles set of conditions for all primary keys
	//
	// This function is auto-generated
	userGroupPrimaryKeys = func(res *systemType.UserGroup) goqu.Ex {
		return goqu.Ex{
			"id": res.ID,
		}
	}
)
