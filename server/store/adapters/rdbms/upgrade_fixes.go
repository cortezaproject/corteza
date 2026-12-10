package rdbms

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	automationModel "github.com/crusttech/human/server/automation/model"
	"github.com/crusttech/human/server/compose/model"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	labelsType "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/ddl"
	systemModel "github.com/crusttech/human/server/system/model"
	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

// RDBMS database fixes
//
// Schema changes that can not be automatically applied or complex changes
// that require some logic to be applied are handled here.
//
// Function names should start with "fix" and version.
// This does not have any effect on how fixes are executed, only for organisation purposes.

var (
	// all enabled fix function need to be listed here
	fixesPre = []func(context.Context, *Store) error{
		// Scope columns must exist before any fix below queries a scoped table:
		// the generated queries unconditionally select rel_tenant/rel_project,
		// so e.g. migrateOldComposeRecordValues would fail on a pre-tenancy DB.
		// No-ops on fresh databases (tables don't exist yet; they're created
		// from the models, columns included).
		fix_2026_06_00_addTenancyScopeColumns,
		fix_2026_05_00_addCreatedByAgentToComposeResources,

		fix_2022_09_00_extendComposeModuleForPrivacyAndDAL,
		fix_2022_09_00_extendComposeModuleFieldsForPrivacyAndDAL,
		fix_2022_09_00_dropObsoleteComposeModuleFields,
		fix_2022_09_00_extendDalConnectionsForMeta,
		fix_2022_09_00_renameModuleColOnComposeRecords,
		fix_2022_09_00_addValuesOnComposeRecords,
		fix_2022_09_00_migrateOldComposeRecordValues,
		fix_2022_09_00_addRevisionOnComposeRecords,
		fix_2022_09_00_addMetaOnComposeRecords,
		fix_2022_09_00_addMissingNodeIdOnFederationMapping,
		fix_2023_03_00_migrateComposeModuleConfigForRecordDeDup,
		fix_2022_09_07_changePostgresIdColumnsDatatype,
		fix_2022_09_00_migrateComposeModuleDiscoveryConfigSettings,
		fix_2023_03_00_migrateComposePageMeta,
		fix_2024_09_03_dropFederationNodeSyncPrimaryKey,
		fix_2024_09_03_renameFederationNodeSyncNodeID,
		fix_2024_09_03_renameFederationNodeSyncComposeID,
		fix_2024_09_03_addFederationNodeSyncNodeIDIndex,
		fix_2024_9_7_migrateLabelsValueToJsonb,
		fix_2026_06_29_addDeletedAtOnDmlTables,
		fix_2026_06_29_addSourceIdentOnDmlMappings,
		fix_2026_07_00_addRevisionColumnsOnProjects,
		fix_2026_07_21_dropModeOnProjects,
		fix_2026_10_05_renameFederationNodeSyncModuleColumn,
		fix_2026_09_30_recreateProjectMembers,
		fix_2026_10_05_recreateProjectPrivacyNotices,
		// Before the tables are verified: the model's unique_public_key index
		// is created then, and needs its column.
		fix_2026_10_12_addPublicOnApplications,
		fix_2026_10_12_addPublicKeyOnApplications,
		fix_2026_10_13_addEmailDueAtOnNotifications,
	}

	fixesPost = append([]func(context.Context, *Store) error{
		fix_2024_09_05_addRelResourceRoleMembershipColumn,
		fix_2024_09_05_addUserGroupReferenceToUser,
		fix_2026_04_00_addChatbotColumnToAgents,
		fix_2026_05_00_addSourceOnConnections,
		fix_2026_05_00_addStateOnChatbotSessions,
		fix_2026_06_00_addTenancyScopeColumns,
		fix_2026_07_28_addRelRevisionOnProjectWorkItems,
		fix_2026_07_30_dropGlobalUniqueHandleOnAgents,
		fix_2026_07_30_dropGlobalUniqueHandleOnChatbots,
		fix_2026_07_30_addArchivedAtOnProjects,
		fix_2026_07_30_backfillProjectRefOnComposeResources,
		fix_2026_08_06_addCreatedByOnComposeNamespace,
		fix_2026_08_14_addPrimaryLayoutToLayoutlessPages,
		fix_2026_10_08_disableCortezaOnlyApplications,
		fix_2026_08_24_addMetaOnApplications,
		fix_2026_08_24_addMetaOnComposeCharts,
		fix_2026_09_22_addSourceOnApplications,
		fix_2026_09_22_addSourceMetaOnApplications,
		fix_2026_10_12_widenSourceOnApplicationsForMysql,
		fix_2026_09_25_moveAgentServiceAccountOntoChatbotScenarios,
		fix_2026_09_25_dropInvocationOnAgents,
		fix_2026_10_01_dropGlobalUniqueHandleOnKnowledgeBases,
		fix_2026_10_03_dropUniqueProjectUserOnProjectMembers,
		fix_2026_10_08_addDescriptionOnChatbots,
		fix_2026_10_12_replaceApprovalWithGatesOnProjects,
		fix_2026_10_13_copyRoleMatricesOntoEveryVersion,
		fix_2026_10_14_makeChatbotHandoffClosedAtNullable,
		fix_2026_10_19_addTraceOnAutomationSessions,
		fix_2026_10_19_addKeepSessionsOnNgAutomations,
		fix_2026_10_22_addEntryPointOnNgExecutions,
		fix_2026_10_22_addSnapshotOnProjectMonitoringRuleMatches,
		fix_2026_10_23_addLastRevisionOnProjectRequests,
		fix_2026_10_27_addSystemPromptOnAiConversations,
		fix_2026_10_27_addTestOnProjectRequests,
		fix_2026_10_28_addQueueOnProjectRequests,
		fix_2026_10_29_addParentOnProjectRequests,
		fix_2026_11_03_addServiceLevelOnProjectRequests,
		// Before any fix that reads requests through the model.
		fix_2026_11_06_addUntriagedOnProjectRequests,
		fix_2026_11_20_addRequesterOnProjectRequests,
		fix_2026_11_21_addLastReadAtOnChatMembers,
		fix_2026_11_23_addNotifyOnChatMembers,
		fix_2026_11_23_addMarkedUnreadOnChatMembers,
		fix_2026_12_04_addAnswersUnreadOnChatMembers,
		fix_2026_12_10_addClosedOnChatMembers,
		fix_2026_11_03_addSlaWarnAtOnProjectRequests,
		fix_2026_11_05_addIconAndColorOnChatbots,
		fix_2026_11_06_addTitleOnAiConversations,
		fix_2026_11_06_classifyProjectRequests,
		fix_2026_11_09_restateStatutoryClocksOnProjectRequests,
		fix_2026_11_09_addMetaOnProjectPrivacyNoticeVersions,
		fix_2026_10_27_addStageAndKindOnProjectRuntimeEnforcements,
		fix_2026_11_18_addAutoRetrieveOnKnowledgeBases,
		fix_2026_11_19_addRelChatRoomOnLlmUsages,
		fix_2026_11_20_removeReporter,
		fix_2026_11_26_addSourceOnNotifications,
		fix_2026_11_26_dropRelAiSystemOnProjectFriaScenarios,
		fix_2026_12_08_addScanOnKnowledgeSources,
	}, actionlogFixes...)

	// actionlog-only additive column fixes. Shared here so both the main Upgrade
	// and the standalone UpgradeActionlog (dedicated actionlog DB) apply them.
	actionlogFixes = []func(context.Context, *Store) error{
		fix_2026_06_22_addDeltaOnActionlog,
		fix_2026_06_22_addOldStateOnActionlog,
		fix_2026_07_13_addRelProjectOnActionlog,
		fix_2026_07_14_addRelResourceProjectOnActionlog,
		fix_2026_07_14_addRelTenantOnActionlog,
		fix_2026_07_14_addRelRootProjectOnActionlog,
		fix_2026_07_14_makeActionlogJsonColsNullable,
		fix_2026_07_28_addRelResourceRevisionOnActionlog,
		fix_2026_10_19_addTraceOnActionlog,
		fix_2026_10_19_addActingIdentitiesOnActionlog,
	}
)

// A workflow session keeps the action-log trace it ran under. Existing rows
// have none.
func fix_2026_10_19_addTraceOnAutomationSessions(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, automationModel.Session.Ident,
		&dal.Attribute{
			Ident: "TraceID",
			Type:  &dal.TypeText{Length: 32, HasDefault: true, DefaultValue: ""},
			Store: &dal.CodecAlias{Ident: "trace_id"},
		},
	)
}

// A TAQ keeps its finished runs for keep_sessions seconds; existing TAQs keep
// them for good.
func fix_2026_10_19_addKeepSessionsOnNgAutomations(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, automationModel.NgAutomation.Ident, automationModel.NgAutomation.Attributes.FindByIdent("KeepSessions"))
}

// A TAQ run keeps the handle of the trigger it started from. Existing runs
// have none.
func fix_2026_10_22_addEntryPointOnNgExecutions(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, automationModel.NgExecution.Ident,
		&dal.Attribute{
			Ident: "EntryPoint",
			Type:  &dal.TypeText{Length: 64, HasDefault: true, DefaultValue: ""},
			Store: &dal.CodecAlias{Ident: "entry_point"},
		},
	)
}

func fix_2026_06_22_addDeltaOnActionlog(ctx context.Context, s *Store) error {
	return addColumn(ctx, s,
		"actionlog",
		&dal.Attribute{
			Ident: "Delta",
			Type:  &dal.TypeJSON{Nullable: true},
			Store: &dal.CodecAlias{Ident: "delta"},
		},
	)
}

func fix_2026_06_22_addOldStateOnActionlog(ctx context.Context, s *Store) error {
	return addColumn(ctx, s,
		"actionlog",
		&dal.Attribute{
			Ident: "OldState",
			Type:  &dal.TypeJSON{Nullable: true},
			Store: &dal.CodecAlias{Ident: "old_state"},
		},
	)
}

// Adds the rel_project column (+ index) that scopes action-log events to a
// project. Reuses the generated model attribute so the column type matches the
// canonical ProjectRefField. Additive & idempotent — addColumn/index no-op if
// already present, and skip cleanly when the table doesn't exist yet.
//
// No backfill: a project id is only known from the request scope at write time
// (see actionlog enrich()); it can't be recovered from existing rows, so old
// events stay at project 0.
func fix_2026_07_13_addRelProjectOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	attr := systemModel.Action.Attributes.FindByIdent("ProjectID")
	if attr == nil {
		return fmt.Errorf("actionlog model is missing the ProjectID attribute")
	}
	if err := addColumn(ctx, s, "actionlog", attr); err != nil {
		return err
	}

	const indexName = "actionlog_rel_project"
	idx, err := s.DataDefiner.IndexLookup(ctx, indexName, "actionlog")
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if idx != nil {
		return nil
	}

	return s.DataDefiner.IndexCreate(ctx, "actionlog", &ddl.Index{
		TableIdent: "actionlog",
		Ident:      indexName,
		Type:       "BTREE",
		Fields:     []*ddl.IndexField{{Column: "rel_project"}},
	})
}

func fix_2026_07_14_addRelResourceProjectOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	attr := systemModel.Action.Attributes.FindByIdent("ResourceProjectID")
	if attr == nil {
		return fmt.Errorf("actionlog model is missing the ResourceProjectID attribute")
	}
	if err := addColumn(ctx, s, "actionlog", attr); err != nil {
		return err
	}

	const indexName = "actionlog_rel_resource_project"
	idx, err := s.DataDefiner.IndexLookup(ctx, indexName, "actionlog")
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if idx != nil {
		return nil
	}

	return s.DataDefiner.IndexCreate(ctx, "actionlog", &ddl.Index{
		TableIdent: "actionlog",
		Ident:      indexName,
		Type:       "BTREE",
		Fields:     []*ddl.IndexField{{Column: "rel_resource_project"}},
	})
}

func fix_2026_07_14_addRelTenantOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	attr := systemModel.Action.Attributes.FindByIdent("TenantID")
	if attr == nil {
		return fmt.Errorf("actionlog model is missing the TenantID attribute")
	}
	return addColumn(ctx, s, "actionlog", attr)
}

func fix_2026_07_14_addRelRootProjectOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	attr := systemModel.Action.Attributes.FindByIdent("RootProjectID")
	if attr == nil {
		return fmt.Errorf("actionlog model is missing the RootProjectID attribute")
	}
	if err := addColumn(ctx, s, "actionlog", attr); err != nil {
		return err
	}

	const indexName = "actionlog_rel_root_project"
	idx, err := s.DataDefiner.IndexLookup(ctx, indexName, "actionlog")
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if idx != nil {
		return nil
	}

	return s.DataDefiner.IndexCreate(ctx, "actionlog", &ddl.Index{
		TableIdent: "actionlog",
		Ident:      indexName,
		Type:       "BTREE",
		Fields:     []*ddl.IndexField{{Column: "rel_root_project"}},
	})
}

// Adds the rel_resource_revision column (+ index) that attributes an
// action-log event to the revision owning (or assigned to) the affected
// resource. Reuses the generated model attribute so the column type matches
// the canonical attribute. Additive & idempotent — addColumn/index no-op if
// already present, and skip cleanly when the table doesn't exist yet.
//
// No backfill: the revision is only known from the resource at write time
// (see actionlog enrich() and the per-resource ToAction() implementations);
// it can't be recovered for existing rows, so old events stay unattributed
// (0), same as fix_2026_07_14_addRelResourceProjectOnActionlog.
func fix_2026_07_28_addRelResourceRevisionOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	attr := systemModel.Action.Attributes.FindByIdent("ResourceRevisionID")
	if attr == nil {
		return fmt.Errorf("actionlog model is missing the ResourceRevisionID attribute")
	}
	if err := addColumn(ctx, s, "actionlog", attr); err != nil {
		return err
	}

	const indexName = "actionlog_rel_resource_revision"
	idx, err := s.DataDefiner.IndexLookup(ctx, indexName, "actionlog")
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if idx != nil {
		return nil
	}

	return s.DataDefiner.IndexCreate(ctx, "actionlog", &ddl.Index{
		TableIdent: "actionlog",
		Ident:      indexName,
		Type:       "BTREE",
		Fields:     []*ddl.IndexField{{Column: "rel_resource_revision"}},
	})
}

// Adds trace_id and rel_parent_action (+ an index each), which tie an
// action-log event to the chain it belongs to and to the event it is a
// consequence of. Existing rows stay untraced.
func fix_2026_10_19_addTraceOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	parent := systemModel.Action.Attributes.FindByIdent("ParentActionID")
	if parent == nil {
		return fmt.Errorf("actionlog model is missing the ParentActionID attribute")
	}

	for _, c := range []struct {
		attr  *dal.Attribute
		index string
	}{
		// the default lets the column be added to a table that has rows
		{&dal.Attribute{
			Ident: "TraceID",
			Type:  &dal.TypeText{Length: 256, HasDefault: true, DefaultValue: ""},
			Store: &dal.CodecAlias{Ident: "trace_id"},
		}, "actionlog_trace_id"},
		{parent, "actionlog_rel_parent_action"},
	} {
		if err := addColumn(ctx, s, "actionlog", c.attr); err != nil {
			return err
		}

		idx, err := s.DataDefiner.IndexLookup(ctx, c.index, "actionlog")
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if idx != nil {
			continue
		}

		err = s.DataDefiner.IndexCreate(ctx, "actionlog", &ddl.Index{
			TableIdent: "actionlog",
			Ident:      c.index,
			Type:       "BTREE",
			Fields:     []*ddl.IndexField{{Column: c.attr.StoreIdent()}},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// Adds rel_agent, rel_auth_client and rel_invoker, which say who acted beside
// the actor: the agent, the auth client and who started the work. The agent
// and the client are indexed. Existing rows stay 0.
func fix_2026_10_19_addActingIdentitiesOnActionlog(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "actionlog"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	for _, c := range []struct{ attr, index string }{
		{"AgentID", "actionlog_rel_agent"},
		{"AuthClientID", "actionlog_rel_auth_client"},
		{"InvokerID", ""},
	} {
		attr := systemModel.Action.Attributes.FindByIdent(c.attr)
		if attr == nil {
			return fmt.Errorf("actionlog model is missing the %s attribute", c.attr)
		}
		if err := addColumn(ctx, s, "actionlog", attr); err != nil {
			return err
		}
		if c.index == "" {
			continue
		}

		idx, err := s.DataDefiner.IndexLookup(ctx, c.index, "actionlog")
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if idx != nil {
			continue
		}

		err = s.DataDefiner.IndexCreate(ctx, "actionlog", &ddl.Index{
			TableIdent: "actionlog",
			Ident:      c.index,
			Type:       "BTREE",
			Fields:     []*ddl.IndexField{{Column: attr.StoreIdent()}},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// Drops NOT NULL from delta and old_state on actionlog. When the actionlog
// table is freshly created from the model (UpgradeActionlog on an empty DB),
// those columns are created as NOT NULL before the model gained Nullable:true.
func fix_2026_07_14_makeActionlogJsonColsNullable(ctx context.Context, s *Store) error {
	tbl, err := s.DataDefiner.TableLookup(ctx, "actionlog")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	driver := s.DB.DriverName()
	for _, col := range []string{"delta", "old_state"} {
		c := tbl.ColumnByIdent(col)
		if c == nil || c.Type.Null {
			continue
		}

		var query string
		switch {
		case strings.HasPrefix(driver, "postgres"):
			query = fmt.Sprintf("ALTER TABLE actionlog ALTER COLUMN %s DROP NOT NULL", col)
		case strings.HasPrefix(driver, "mysql"):
			query = fmt.Sprintf("ALTER TABLE actionlog MODIFY COLUMN %s JSON NULL", col)
		default:
			continue
		}

		if _, err = s.DB.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("failed to make actionlog.%s nullable: %w", col, err)
		}
	}

	return nil
}

// Drops NOT NULL from chatbot_session_handoffs.closed_at. Tables created before
// the model made the column nullable keep the constraint, and every handoff
// request then fails: an open handoff has no closed_at.
func fix_2026_10_14_makeChatbotHandoffClosedAtNullable(ctx context.Context, s *Store) error {
	tbl, err := s.DataDefiner.TableLookup(ctx, "chatbot_session_handoffs")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	c := tbl.ColumnByIdent("closed_at")
	if c == nil || c.Type.Null {
		return nil
	}

	var query string
	switch driver := s.DB.DriverName(); {
	case strings.HasPrefix(driver, "postgres"):
		query = "ALTER TABLE chatbot_session_handoffs ALTER COLUMN closed_at DROP NOT NULL"
	case strings.HasPrefix(driver, "mysql"):
		query = "ALTER TABLE chatbot_session_handoffs MODIFY COLUMN closed_at DATETIME NULL"
	default:
		return nil
	}

	if _, err = s.DB.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to make chatbot_session_handoffs.closed_at nullable: %w", err)
	}
	return nil
}

func fix_2026_06_29_addSourceIdentOnDmlMappings(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, "dml_mappings", &dal.Attribute{
		Ident: "SourceIdent",
		Type:  &dal.TypeText{Length: 256},
		Store: &dal.CodecAlias{Ident: "source_ident"},
	})
}

func fix_2026_06_29_addDeletedAtOnDmlTables(ctx context.Context, s *Store) error {
	attr := &dal.Attribute{
		Ident: "DeletedAt",
		Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
		Store: &dal.CodecAlias{Ident: "deleted_at"},
	}
	for _, table := range []string{"dml_connections", "dml_mappings", "dml_import_runs"} {
		if err := addColumn(ctx, s, table, attr); err != nil {
			return err
		}
	}
	return nil
}

// fix_2026_05_00_addStateOnChatbotSessions backfills the JSON `state` column
// introduced alongside the unified chatbot session model. Default is `[]`
// because the underlying Go type (types.ChatbotSessionState) is a slice — a
// `{}` backfill would fail to scan on first read.
func fix_2026_05_00_addStateOnChatbotSessions(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"chatbot_sessions",
		&dal.Attribute{
			Ident: "State",
			Type:  &dal.TypeJSON{DefaultValue: "[]"},
			Store: &dal.CodecAlias{Ident: "state"},
		},
	)
}

func fix_2026_04_00_addChatbotColumnToAgents(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"agents",
		&dal.Attribute{
			Ident: "Chatbot",
			Type:  &dal.TypeJSON{DefaultValue: "{}"},
			Store: &dal.CodecAlias{Ident: "chatbot"},
		},
	)
}

// Applications and charts describe themselves. Both are listed by name alone
// today, so an admin picking between two similarly named ones has nothing to
// go on. Existing rows get an empty meta object.
// fix_2026_10_08_disableCortezaOnlyApplications disables the launcher entries
// of Corteza webapps this webapp does not serve and takes them off the app
// menu. It acts only on a database
// @Human has not booted on, one whose applications table still lacks the meta
// column the next fix adds, so an entry an admin re-enables stays enabled.
// fix_2026_11_20_removeReporter removes the Corteza Reporter from a database
// that still has its reports table: the rules and translations on reports,
// the report operations on the system, the Reporter application with its
// rules and flags, and then the table itself
func fix_2026_11_20_removeReporter(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "reports"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	apps, err := reporterApplications(ctx, s)
	if err != nil {
		return err
	}

	stmts := []reporterDelete{
		{"rbac_rules", "DELETE FROM rbac_rules WHERE resource LIKE ? OR (resource = ? AND operation IN (?, ?))",
			[]any{"corteza::system:report/%", "corteza::system/", "report.create", "reports.search"}},
		{"resource_translations", "DELETE FROM resource_translations WHERE resource LIKE ?",
			[]any{"system:report/%"}},
	}
	for _, id := range apps {
		stmts = append(stmts,
			reporterDelete{"rbac_rules", "DELETE FROM rbac_rules WHERE resource = ?", []any{fmt.Sprintf("corteza::system:application/%d", id)}},
			reporterDelete{"flags", "DELETE FROM flags WHERE kind = ? AND rel_resource = ?", []any{"system:application", id}},
			reporterDelete{"applications", "DELETE FROM applications WHERE id = ?", []any{id}},
		)
	}

	for _, st := range stmts {
		if _, err = s.DataDefiner.TableLookup(ctx, st.table); err != nil {
			if errors.IsNotFound(err) {
				continue
			}
			return err
		}
		if _, err = s.DB.ExecContext(ctx, s.DB.Rebind(st.query), st.args...); err != nil {
			return fmt.Errorf("removing the Reporter from %s: %w", st.table, err)
		}
	}

	s.log(ctx).Info("removed the Corteza Reporter: reports, their rules and translations, and the Reporter application", zap.Int("applications", len(apps)))
	return dropTable(ctx, s, "reports")
}

// reporterDelete is one statement of fix_2026_11_20_removeReporter, skipped
// when its table does not exist
type reporterDelete struct {
	table string
	query string
	args  []any
}

// reporterApplications are the IDs of the applications whose URL is the
// Corteza Reporter's
func reporterApplications(ctx context.Context, s *Store) (out []uint64, err error) {
	if _, err = s.DataDefiner.TableLookup(ctx, "applications"); err != nil {
		if errors.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx, "SELECT id, unify FROM applications")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id    uint64
			raw   []byte
			unify map[string]any
		)
		if err = rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		if len(raw) == 0 || json.Unmarshal(raw, &unify) != nil {
			continue
		}
		if url, _ := unify["url"].(string); strings.Trim(url, "/") == "reporter" {
			out = append(out, id)
		}
	}

	return out, rows.Err()
}

func fix_2026_10_08_disableCortezaOnlyApplications(ctx context.Context, s *Store) error {
	tbl, err := s.DataDefiner.TableLookup(ctx, systemModel.Application.Ident)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}
	if tbl.ColumnByIdent("meta") != nil {
		return nil
	}

	unserved := map[string]bool{"reporter": true, "privacy": true, "bridge/jitsi": true}

	rows, err := s.DB.QueryContext(ctx, "SELECT id, enabled, unify FROM applications")
	if err != nil {
		return err
	}
	defer rows.Close()

	type unservedApp struct {
		id    uint64
		unify []byte
	}

	var apps []unservedApp
	for rows.Next() {
		var (
			id      uint64
			enabled bool
			raw     []byte
			unify   map[string]any
		)
		if err = rows.Scan(&id, &enabled, &raw); err != nil {
			return err
		}
		if !enabled || len(raw) == 0 || json.Unmarshal(raw, &unify) != nil {
			continue
		}
		url, _ := unify["url"].(string)
		if !unserved[strings.Trim(url, "/")] {
			continue
		}

		unify["listed"] = false
		if raw, err = json.Marshal(unify); err != nil {
			return err
		}
		apps = append(apps, unservedApp{id: id, unify: raw})
	}
	if err = rows.Err(); err != nil {
		return err
	}
	rows.Close()

	query := s.DB.Rebind("UPDATE applications SET enabled = ?, unify = ? WHERE id = ?")
	for _, app := range apps {
		s.log(ctx).Info("disabling and unlisting a Corteza application this webapp does not serve", zap.Uint64("id", app.id))
		if _, err = s.DB.ExecContext(ctx, query, false, string(app.unify), app.id); err != nil {
			return err
		}
	}

	return nil
}

func fix_2026_08_24_addMetaOnApplications(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.Application.Ident, systemModel.Application.Attributes.FindByIdent("Meta"))
}

// A chatbot says what it is for. Existing rows get an empty description.
func fix_2026_10_08_addDescriptionOnChatbots(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.Chatbot.Ident,
		&dal.Attribute{Ident: "description", Type: &dal.TypeText{HasDefault: true, DefaultValue: ""}},
	)
}

// A chatbot picks its tile's icon and hue. Existing rows get neither, and have
// no tile.
// A privacy notice version keeps the contents its author ticked as covered.
// Existing versions have none ticked.
// A knowledge base may hand an agent its best passages before every answer.
func fix_2026_11_18_addAutoRetrieveOnKnowledgeBases(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.KnowledgeBase.Ident,
		&dal.Attribute{
			Ident: "AutoRetrieve",
			Type:  &dal.TypeBoolean{HasDefault: true, DefaultValue: false},
			Store: &dal.CodecAlias{Ident: "auto_retrieve"},
		},
	)
}

// A model call names the Messaging conversation it answered in. Existing
// calls name none.
func fix_2026_11_26_addSourceOnNotifications(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.Notification.Ident,
		&dal.Attribute{Ident: "source", Type: &dal.TypeText{Length: 32, HasDefault: true, DefaultValue: ""}},
	)
}

func fix_2026_11_19_addRelChatRoomOnLlmUsages(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.LlmUsage.Ident, systemModel.LlmUsage.Attributes.FindByIdent("ChatRoomID"))
}

func fix_2026_11_09_addMetaOnProjectPrivacyNoticeVersions(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ProjectPrivacyNoticeVersion.Ident, systemModel.ProjectPrivacyNoticeVersion.Attributes.FindByIdent("Meta"))
}

func fix_2026_11_05_addIconAndColorOnChatbots(ctx context.Context, s *Store) error {
	for _, ident := range []string{"icon", "color"} {
		err := addColumn(ctx, s, systemModel.Chatbot.Ident,
			&dal.Attribute{Ident: ident, Type: &dal.TypeText{HasDefault: true, DefaultValue: ""}},
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// A custom application may be opened by its public link: its settings and the
// link's key. Existing rows are not public.
func fix_2026_10_12_addPublicOnApplications(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.Application.Ident, systemModel.Application.Attributes.FindByIdent("Public"))
}

func fix_2026_10_12_addPublicKeyOnApplications(ctx context.Context, s *Store) error {
	// The model's attribute carries no default and the column is NOT NULL.
	return addColumn(ctx, s, systemModel.Application.Ident,
		&dal.Attribute{Ident: "public_key", Type: &dal.TypeText{Length: 128, HasDefault: true, DefaultValue: ""}},
	)
}

func fix_2026_10_13_addEmailDueAtOnNotifications(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.Notification.Ident, systemModel.Notification.Attributes.FindByIdent("EmailDueAt"))
}

// A conversation keeps the prompt it last ran with. Existing rows have none.
func fix_2026_10_27_addSystemPromptOnAiConversations(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.AiConversation.Ident,
		&dal.Attribute{
			Ident: "SystemPrompt",
			Type:  &dal.TypeText{HasDefault: true, DefaultValue: ""},
			Store: &dal.CodecAlias{Ident: "system_prompt"},
		},
	)
}

// A conversation's title; existing conversations have none.
func fix_2026_11_06_addTitleOnAiConversations(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.AiConversation.Ident,
		&dal.Attribute{
			Ident: "title",
			Type:  &dal.TypeText{Length: 200, HasDefault: true, DefaultValue: ""},
		},
	)
}

// A runtime enforcement checks one stage of a turn with one kind of check.
// Existing rows are term lists on the reply.
func fix_2026_10_27_addStageAndKindOnProjectRuntimeEnforcements(ctx context.Context, s *Store) error {
	err := addColumn(ctx, s, systemModel.ProjectRuntimeEnforcement.Ident,
		&dal.Attribute{Ident: "stage", Type: &dal.TypeText{Length: 32, HasDefault: true, DefaultValue: "output"}},
	)
	if err != nil {
		return err
	}
	return addColumn(ctx, s, systemModel.ProjectRuntimeEnforcement.Ident,
		&dal.Attribute{Ident: "kind", Type: &dal.TypeText{Length: 32, HasDefault: true, DefaultValue: "terms"}},
	)
}

// A request is tagged up to the version it was raised on until a publish
// carries it over.
func fix_2026_10_23_addLastRevisionOnProjectRequests(ctx context.Context, s *Store) error {
	err, existed := addColumnExists(ctx, s, systemModel.ProjectRequest.Ident, systemModel.ProjectRequest.Attributes.FindByIdent("LastRevisionID"))
	if err != nil || existed {
		return err
	}
	if _, err = s.DataDefiner.TableLookup(ctx, systemModel.ProjectRequest.Ident); errors.IsNotFound(err) {
		return nil
	}
	_, err = s.DB.ExecContext(ctx, "UPDATE "+systemModel.ProjectRequest.Ident+" SET rel_last_revision = rel_revision WHERE rel_last_revision = 0")
	return err
}

// A request is a test when raised on a chain's draft; the existing ones still
// tagged with a draft become tests.
func fix_2026_10_27_addTestOnProjectRequests(ctx context.Context, s *Store) error {
	err, existed := addColumnExists(ctx, s, systemModel.ProjectRequest.Ident, systemModel.ProjectRequest.Attributes.FindByIdent("Test"))
	if err != nil || existed {
		return err
	}
	if _, err = s.DataDefiner.TableLookup(ctx, systemModel.ProjectRequest.Ident); errors.IsNotFound(err) {
		return nil
	}
	_, err = s.DB.ExecContext(ctx, "UPDATE "+systemModel.ProjectRequest.Ident+" SET test = TRUE"+
		" WHERE rel_last_revision IN (SELECT id FROM "+systemModel.Project.Ident+" WHERE status = 'draft')")
	return err
}

// A request is worked in a Service Desk queue; existing ones take the queue
// their type routes to by default, a rule's incidents AI behaviour.
func fix_2026_10_28_addQueueOnProjectRequests(ctx context.Context, s *Store) error {
	err, existed := addColumnExists(ctx, s, systemModel.ProjectRequest.Ident, &dal.Attribute{
		Ident: "Queue",
		Type:  &dal.TypeText{Length: 32, HasDefault: true, DefaultValue: ""},
		Store: &dal.CodecAlias{Ident: "queue"},
	})
	if err != nil || existed {
		return err
	}
	if _, err = s.DataDefiner.TableLookup(ctx, systemModel.ProjectRequest.Ident); errors.IsNotFound(err) {
		return nil
	}
	_, err = s.DB.ExecContext(ctx, "UPDATE "+systemModel.ProjectRequest.Ident+" SET queue = CASE"+
		" WHEN type = 'incident' AND (rel_rule <> 0 OR source = 'monitoring') THEN 'ai_behaviour'"+
		" WHEN type = 'incident' THEN 'first_line'"+
		" WHEN type = 'feature_request' THEN 'feature_requests'"+
		" WHEN type = 'privacy_request' THEN 'subject_access'"+
		" WHEN type = 'task' THEN 'operational_tasks'"+
		" WHEN type = 'review' THEN 'oversight_reviews'"+
		" WHEN type = 'issue_backlog' THEN 'work_items'"+
		" ELSE '' END")
	return err
}

// A backlog item belongs to the request it was filed under; existing ones
// belong to none.
func fix_2026_10_29_addParentOnProjectRequests(ctx context.Context, s *Store) error {
	err, _ := addColumnExists(ctx, s, systemModel.ProjectRequest.Ident, systemModel.ProjectRequest.Attributes.FindByIdent("ParentID"))
	return err
}

// A request's service level clocks; existing ones are given theirs when read.
func fix_2026_11_03_addServiceLevelOnProjectRequests(ctx context.Context, s *Store) error {
	for _, ident := range []string{"RespondBy", "ResolveBy", "RespondedAt", "PausedAt"} {
		if err, _ := addColumnExists(ctx, s, systemModel.ProjectRequest.Ident, systemModel.ProjectRequest.Attributes.FindByIdent(ident)); err != nil {
			return err
		}
	}
	return nil
}

// A request's running clock warns from sla_warn_at; existing ones are saved
// with the clocks they would have had, so a search for those about to breach
// finds them.
func fix_2026_11_03_addSlaWarnAtOnProjectRequests(ctx context.Context, s *Store) error {
	err, existed := addColumnExists(ctx, s, systemModel.ProjectRequest.Ident, systemModel.ProjectRequest.Attributes.FindByIdent("SlaWarnAt"))
	if err != nil || existed {
		return err
	}
	set, _, err := s.SearchProjectRequests(ctx, systemType.ProjectRequestFilter{Deleted: filter.StateInclusive, Test: filter.StateInclusive})
	if err != nil {
		return err
	}
	for _, r := range set {
		r.FillSLA(systemType.DeskSLASettings{})
		if err = s.UpdateProjectRequest(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// Open privacy requests on a statutory queue run the law's clocks: a calendar
// month, three once extended, and a breach's 72 hours never paused. Those
// timed under earlier rules are restated; the rest are left as they are, so
// the fix changes nothing once they all are.
func fix_2026_11_09_restateStatutoryClocksOnProjectRequests(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, systemModel.ProjectRequest.Ident); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}
	var sla systemType.DeskSLASettings
	if v, err := s.LookupSettingValueByNameOwnedBy(ctx, "desk.sla", 0); err == nil && len(v.Value) > 0 {
		_ = json.Unmarshal(v.Value, &sla)
	} else if err != nil && !errors.IsNotFound(err) {
		return err
	}
	set, _, err := s.SearchProjectRequests(ctx, systemType.ProjectRequestFilter{
		Type:   systemType.ProjectRequestPrivacy,
		Status: systemType.ProjectRequestOpenStatuses,
		Test:   filter.StateInclusive,
	})
	if err != nil {
		return err
	}
	for _, r := range set {
		if !r.RestateStatutory(sla) {
			continue
		}
		if err = s.UpdateProjectRequest(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// A request awaits triage when a rule, an agent, the API or an automation
// filed it; every request there before is left out of Triage.
func fix_2026_11_06_addUntriagedOnProjectRequests(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ProjectRequest.Ident, systemModel.ProjectRequest.Attributes.FindByIdent("Untriaged"))
}

// A room's member keeps when they last read; the members already stored have
// no time.
func fix_2026_11_21_addLastReadAtOnChatMembers(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ChatMember.Ident, systemModel.ChatMember.Attributes.FindByIdent("LastReadAt"))
}

// A room's member keeps how loudly it reaches them and whether it emails
// them; the members already stored take mentions only, emailed.
func fix_2026_11_23_addNotifyOnChatMembers(ctx context.Context, s *Store) error {
	notify := *systemModel.ChatMember.Attributes.FindByIdent("Notify")
	if t, ok := notify.Type.(*dal.TypeText); ok {
		empty := *t
		empty.HasDefault, empty.DefaultValue = true, ""
		notify.Type = &empty
	}
	if err := addColumn(ctx, s, systemModel.ChatMember.Ident, &notify); err != nil {
		return err
	}
	return addColumn(ctx, s, systemModel.ChatMember.Ident, systemModel.ChatMember.Attributes.FindByIdent("EmailOff"))
}

// A room's member keeps whether they marked it unread; the members already
// stored have not.
func fix_2026_11_23_addMarkedUnreadOnChatMembers(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ChatMember.Ident, systemModel.ChatMember.Attributes.FindByIdent("MarkedUnread"))
}

// A room's member keeps how many assistant answers landed on messages they
// had read; the members already stored have none.
func fix_2026_12_04_addAnswersUnreadOnChatMembers(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ChatMember.Ident, systemModel.ChatMember.Attributes.FindByIdent("AnswersUnread"))
}

// A private conversation's member keeps whether they closed it; the members
// already stored have not.
func fix_2026_12_10_addClosedOnChatMembers(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ChatMember.Ident, systemModel.ChatMember.Attributes.FindByIdent("Closed"))
}

// A request logged at the desk keeps the channel it came in by and who asked;
// the text columns start empty on the requests already stored.
func fix_2026_11_20_addRequesterOnProjectRequests(ctx context.Context, s *Store) error {
	for _, ident := range []string{"Channel", "RequesterID", "RequesterName", "RequesterContact"} {
		attr := *systemModel.ProjectRequest.Attributes.FindByIdent(ident)
		if t, ok := attr.Type.(*dal.TypeText); ok {
			empty := *t
			empty.HasDefault, empty.DefaultValue = true, ""
			attr.Type = &empty
		}
		if err := addColumn(ctx, s, systemModel.ProjectRequest.Ident, &attr); err != nil {
			return err
		}
	}
	return nil
}

// A held match keeps the action it matched as it was logged; rows held before
// carry an empty one.
func fix_2026_10_22_addSnapshotOnProjectMonitoringRuleMatches(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.ProjectMonitoringRuleMatch.Ident, systemModel.ProjectMonitoringRuleMatch.Attributes.FindByIdent("Snapshot"))
}

func fix_2026_08_24_addMetaOnComposeCharts(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, model.Chart.Ident, model.Chart.Attributes.FindByIdent("Meta"))
}

// A custom application carries its own HTML and what the app view needs to
// know about it. Existing rows get an empty source and an empty meta object.
func fix_2026_09_22_addSourceOnApplications(ctx context.Context, s *Store) error {
	// The model's Text attribute carries no default, and the column is NOT
	// NULL, so existing rows need one spelled out here.
	return addColumn(ctx, s, systemModel.Application.Ident,
		&dal.Attribute{Ident: "source", Type: &dal.TypeText{HasDefault: true, DefaultValue: ""}},
	)
}

func fix_2026_09_22_addSourceMetaOnApplications(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, systemModel.Application.Ident, systemModel.Application.Attributes.FindByIdent("SourceMeta"))
}

// Widens applications.source to LONGTEXT on MySQL, where the model's unbounded
// Text is a TEXT column holding at most 64 KB — less than a custom
// application's source may be.
func fix_2026_10_12_widenSourceOnApplicationsForMysql(ctx context.Context, s *Store) error {
	if !strings.HasPrefix(s.DB.DriverName(), "mysql") {
		return nil
	}

	tbl, err := s.DataDefiner.TableLookup(ctx, systemModel.Application.Ident)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	col := tbl.ColumnByIdent("source")
	if col == nil || strings.ToLower(col.Type.Name) != "text" {
		return nil
	}

	null := "NOT NULL"
	if col.Type.Null {
		null = "NULL"
	}

	query := fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN source LONGTEXT %s", systemModel.Application.Ident, null)
	if _, err = s.DB.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to widen %s.source: %w", systemModel.Application.Ident, err)
	}

	return nil
}

func fix_2026_05_00_addSourceOnConnections(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"connections",
		&dal.Attribute{Ident: "source", Type: &dal.TypeText{Length: 1024, HasDefault: true, DefaultValue: ""}},
	)
}

// Namespaces record their author so cleanup and auditing can ask who made a
// resource without reading it out of the slug. Existing rows keep 0 — the
// information was never stored, so there is nothing to backfill from.
func fix_2026_08_06_addCreatedByOnComposeNamespace(ctx context.Context, s *Store) error {
	return addColumn(ctx, s, model.Namespace.Ident, model.Namespace.Attributes.FindByIdent("CreatedBy"))
}

func fix_2026_05_00_addCreatedByAgentToComposeResources(ctx context.Context, s *Store) (err error) {
	for _, m := range []*dal.Model{model.Namespace, model.Module, model.ModuleField, model.Record, model.Page, model.PageLayout} {
		if err = addColumn(ctx, s, m.Ident, m.Attributes.FindByIdent("CreatedByAgent")); err != nil {
			return err
		}
	}
	return nil
}

func fix_2022_09_00_migrateComposeModuleDiscoveryConfigSettings(ctx context.Context, s *Store) (err error) {
	type (
		oldS struct {
			Discovery struct {
				Public    interface{} `json:"public"`
				Private   interface{} `json:"private"`
				Protected interface{} `json:"protected"`
			} `json:"discovery"`

			DAL             interface{} `json:"dal"`
			Privacy         interface{} `json:"privacy"`
			RecordRevisions interface{} `json:"recordRevisions"`
			RecordDeDup     interface{} `json:"recordDeDup"`
		}

		updateModule struct {
			ID     uint64 `json:"id"`
			Config []byte `json:"config"`
		}
	)

	var (
		log   = s.log(ctx)
		query string
		auxID uint64
		aux   []byte
		rows  *sql.Rows
		ss    oldS

		uu []updateModule

		driver = s.DB.DriverName()
	)

	const (
		getModuleDiscoverySettings = `
			SELECT id, compose_module.config AS discovery
			FROM compose_module`

		// The document is bound as a parameter rather than inlined into a CAST.
		// sqlite has no JSON type, so CAST(<document> AS JSON) falls through to
		// NUMERIC affinity and stores the integer 0 -- and this fix runs on
		// every boot, so it was wiping the config of every module in the
		// database. The damage is not even self-contained: a module whose
		// config reads back as 0 can no longer be scanned, so the next fix in
		// the list (migrateComposeModuleConfigForRecordDeDup, which loads all
		// modules through the store) fails and takes the whole upgrade with it.
		// The column is JSON on mysql and TEXT on sqlite; both accept the
		// document as a plain string parameter.
		updateModuleDiscoverySettings = `
			UPDATE compose_module
			SET config = ?
			WHERE id = ?`

		// Postgres keeps an explicit cast: jsonb will not take a text
		// parameter without one.
		updatePSQLModuleDiscoverySettings = `
			UPDATE compose_module
			SET config = $1::jsonb
			WHERE id = $2`
	)

	// 1. Check if module has discovery settings
	// 2. If yes, migrate them to new format from json to json slice for multiple lang support
	// 3. Save module

	_, err = s.DataDefiner.TableLookup(ctx, model.Module.Ident)
	if err != nil {
		if errors.IsNotFound(err) {
			log.Debug("skipping module config recordDeDup migration: compose_module table not found")
			return nil
		}
		return err
	}

	_ = s.Tx(ctx, func(ctx context.Context, s store.Storer) (err error) {
		query = fmt.Sprintf(getModuleDiscoverySettings)
		rows, err = s.(*Store).DB.QueryContext(ctx, query)
		if err != nil {
			return
		}

		defer func() {
			// assign error to return value...
			err = rows.Close()
		}()

		for rows.Next() {
			if err = rows.Err(); err != nil {
				return
			}

			err = rows.Scan(&auxID, &aux)
			if err != nil {
				continue
			}

			if aux == nil {
				continue
			}

			ss = oldS{}
			err = json.Unmarshal(aux, &ss)
			if err != nil {
				continue
			}

			// The old format holds one result object per setting, the current
			// one a list of them, one per language; only the old one is
			// rewritten, so a list keeps every language it has
			changed := false
			for _, setting := range []interface{}{ss.Discovery.Public, ss.Discovery.Private, ss.Discovery.Protected} {
				if m, ok := setting.(map[string]interface{}); ok {
					if res, ok := m["result"].(map[string]interface{}); ok {
						m["result"] = []interface{}{res}
						changed = true
					}
				}
			}

			if !changed {
				continue
			}

			bb, err := json.Marshal(ss)
			if err != nil {
				continue
			}

			uu = append(uu, updateModule{
				ID:     auxID,
				Config: bb,
			})
		}

		for _, u := range uu {
			if driver == "postgres" || driver == "postgres+debug" {
				query = updatePSQLModuleDiscoverySettings
			} else {
				query = s.(*Store).DB.Rebind(updateModuleDiscoverySettings)
			}
			log.Debug("saving migrated module.config.discovery settings", logger.Uint64("id", u.ID))
			_, err = s.(*Store).DB.ExecContext(ctx, query, string(u.Config), u.ID)
			if err != nil {
				log.Debug("error saving migrated module.config.discovery settings", logger.Uint64("id", u.ID))
				continue
			}
		}

		return
	})

	return
}

func fix_2023_03_00_migrateComposePageMeta(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"compose_page",
		model.Page.Attributes.FindByIdent("meta"),
	)
}

func fix_2022_09_00_extendComposeModuleForPrivacyAndDAL(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"compose_module",
		&dal.Attribute{Ident: "config", Type: &dal.TypeJSON{DefaultValue: "{}"}},
	)
}

func fix_2022_09_00_extendComposeModuleFieldsForPrivacyAndDAL(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"compose_module_field",
		&dal.Attribute{Ident: "config", Type: &dal.TypeJSON{DefaultValue: "{}"}},
	)
}

func fix_2022_09_00_dropObsoleteComposeModuleFields(ctx context.Context, s *Store) (err error) {
	return dropColumns(ctx, s,
		"compose_module_field",
		"is_private",
		"is_visible",
	)
}

func fix_2022_09_00_extendDalConnectionsForMeta(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"dal_connections",
		&dal.Attribute{Ident: "meta", Type: &dal.TypeJSON{DefaultValue: "{}"}},
	)
}

func fix_2022_09_00_renameModuleColOnComposeRecords(ctx context.Context, s *Store) (err error) {
	return renameColumn(ctx, s, "compose_record", "module_id", "rel_module")
}

func fix_2022_09_00_addValuesOnComposeRecords(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"compose_record",
		model.Record.Attributes.FindByIdent("Values"),
	)
}

func fix_2022_09_00_migrateOldComposeRecordValues(ctx context.Context, s *Store) (err error) {
	var (
		// default value, should be enough for most cases
		// we'll allow users to override this value if they need to
		// with UPGRADE_MIGRATE_OLD_COMPOSE_RECORD_VALUES_BATCH_SIZE env var
		recordSliceSize = 1000

		log = s.log(ctx)
	)

	_, err = s.DataDefiner.TableLookup(ctx, model.Record.Ident)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err

	}

	// parse UPGRADE_MIGRATE_OLD_COMPOSE_RECORD_VALUES_BATCH_SIZE and set value to recordSliceSize if valid
	if aux, set := os.LookupEnv("UPGRADE_MIGRATE_OLD_COMPOSE_RECORD_VALUES_BATCH_SIZE"); set {
		if auxInt := cast.ToInt(aux); auxInt > 0 {
			recordSliceSize = auxInt
		}
	}

	const (
		crvTableIdent = "compose_record_value"

		recordsPerModule = `
	SELECT id
	  FROM compose_record
	 WHERE rel_namespace = %d AND rel_module = %d AND id > %d AND deleted_at IS NULL ORDER BY id LIMIT %d
`

		// used with sprintf and 2 queries because of some limitation in pg driver & percona
		//
		// using subquery does not work:
		// This version of MySQL doesn't yet support 'LIMIT & IN/ALL/ANY/SOME subquery'
		recValuesPerModule = `
	SELECT record_id, name, value, ref, place
	  FROM compose_record_value
	 WHERE record_id IN (%s)
	   AND deleted_at IS NULL
	 ORDER BY record_id, name, place`
	)

	// check if old record-value table exists
	_, err = s.DataDefiner.TableLookup(ctx, crvTableIdent)
	if err != nil {
		if errors.IsNotFound(err) {
			log.Debug("skipping record value migration: compose_record_values table not found, " +
				"all record values migrated from 2022.3 format (compose_record_values table) " +
				"to 2022.9 format (values column on compose_record table)")
			return nil
		}
		return err
	}

	var (
		query     string
		recordIDs []string

		modules types.ModuleSet
		fields  types.ModuleFieldSet
		field   *types.ModuleField
		rows    *sql.Rows

		sliceLastRecordID uint64

		recordID, ref uint64
		place         uint
		value, name   string

		values map[uint64]map[string][]any
		intVal any

		totalRecords = count(ctx, s, model.Record.Ident)
		countRecords = 0
	)

	// parse UPGRADE_MIGRATE_OLD_COMPOSE_RECORD_VALUES_BATCH_SIZE and set value
	// to recordSliceSize if valid
	if aux, set := os.LookupEnv("UPGRADE_MIGRATE_OLD_COMPOSE_RECORD_VALUES_BATCH_SIZE"); set {
		if auxInt := cast.ToInt(aux); auxInt > 0 {
			recordSliceSize = auxInt
		}
	}

	modules, _, err = s.SearchComposeModules(ctx, types.ModuleFilter{Deleted: filter.StateInclusive})
	if err != nil {
		return
	}

	log.Info(
		"preparing to migrate record values",
		zap.Int("modules", len(modules)),
		zap.Int("records", totalRecords),
		zap.Int("batch-size", recordSliceSize),
	)

	// iterate through modules
	for _, mod := range modules {
		fields, _, err = s.SearchComposeModuleFields(ctx, types.ModuleFieldFilter{ModuleID: []uint64{mod.ID}})
		if err != nil {
			return
		}

		perModLog := log.With(
			zap.String("handle", mod.Handle),
			logger.Uint64("id", mod.ID),
		)

		err = func() (err error) {
			sliceLastRecordID = 0

			for {
				bmStart := time.Now()
				values = make(map[uint64]map[string][]any, recordSliceSize)
				recordIDs = make([]string, 0, recordSliceSize)

				err = func() (err error) {
					query = fmt.Sprintf(recordsPerModule, mod.NamespaceID, mod.ID, sliceLastRecordID, recordSliceSize)
					// println(query)
					rows, err = s.DB.QueryContext(ctx, query)
					if err != nil {
						return
					}

					defer func() {
						// assign error to return value...
						err = rows.Close()
					}()

					for rows.Next() {
						if err = rows.Err(); err != nil {
							return
						}

						err = rows.Scan(&value)
						if err != nil {
							return
						}

						recordIDs = append(recordIDs, value)
					}

					if len(recordIDs) == 0 {
						return nil
					}

					query = fmt.Sprintf(recValuesPerModule, strings.Join(recordIDs, ","))
					// println(query)
					rows, err = s.DB.QueryContext(ctx, query)
					if err != nil {
						return
					}

					defer func() {
						// assign error to return value...
						err = rows.Close()
					}()

					for rows.Next() {
						if err = rows.Err(); err != nil {
							return
						}

						err = rows.Scan(&recordID, &name, &value, &ref, &place)
						if err != nil {
							return
						}

						sliceLastRecordID = recordID
						if values[recordID] == nil {
							values[recordID] = make(map[string][]any)
						}

						// mimicking behaviour of
						// SimpleJsonDocColumn.Encode function
						field = fields.FindByName(name)
						if field == nil {
							continue
						}

						if !field.Multi && len(values[recordID][name]) > 0 {
							// constraint single-value fields
							continue
						}

						switch {
						case field.IsBoolean():
							intVal = cast.ToBool(value)
						default:
							intVal = value
						}

						values[recordID][name] = append(values[recordID][name], intVal)
						sliceLastRecordID = recordID
					}

					return
				}()

				if err != nil {
					return
				}

				// Update records with collected values
				var encoded []byte
				for ID, kv := range values {
					if len(values) == 0 {
						return nil
					}

					encoded, err = json.Marshal(kv)
					if err != nil {
						return err
					}

					upd := s.Dialect.GOQU().
						Update(model.Record.Ident).
						// postgresql gets a bit confused
						Prepared(false).
						Where(exp.Ex{"id": ID}).
						Set(exp.Record{"values": encoded})

					sql, aa, err := upd.ToSQL()
					if err != nil {
						return err
					}

					_, err = s.DB.ExecContext(ctx, sql, aa...)
					_ = aa
					_ = sql
					_ = upd

					if err != nil {
						return err
					}
				}

				countRecords += len(values)

				perModLog.Debug("migrating record values",
					zap.Int("records", len(values)),
					zap.Duration("dur", time.Now().Sub(bmStart).Round(time.Millisecond)),
					zap.Float64("%", float64(countRecords)/float64(totalRecords)*100),
				)

				if len(values) < recordSliceSize {
					break
				}
			}

			return nil
		}()

		if err != nil {
			return
		}
	}

	err = dropTable(ctx, s, "compose_record_value")
	if err != nil {
		return err
	}

	log.Debug("compose_record_value table removed")
	return nil
}

func fix_2022_09_00_addRevisionOnComposeRecords(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"compose_record",
		model.Record.Attributes.FindByIdent("Revision"),
	)
}

func fix_2022_09_00_addMetaOnComposeRecords(ctx context.Context, s *Store) (err error) {
	var (
		log = s.log(ctx)

		groupedMeta = make(map[uint64]map[string]any)
		packed      []byte
	)

	_, err = s.DataDefiner.TableLookup(ctx, "labels")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	err = addColumn(ctx, s,
		"compose_record",
		model.Record.Attributes.FindByIdent("Meta"),
	)

	if err != nil {
		return
	}

	return s.Tx(ctx, func(ctx context.Context, s store.Storer) (err error) {
		log.Info("collecting record labels")
		ll, _, err := store.SearchLabels(ctx, s, labelsType.LabelFilter{Kind: "compose:record"})
		if err != nil {
			return
		}

		log.Info("grouping labels", zap.Int("count", len(ll)))
		for _, l := range ll {
			if _, has := groupedMeta[l.ResourceID]; !has {
				groupedMeta[l.ResourceID] = make(map[string]any)
			}

			groupedMeta[l.ResourceID][l.Name] = l.Value
			if err = store.DeleteLabel(ctx, s, l); err != nil {
				return
			}
		}

		log.Info("updating records with meta", zap.Int("count", len(ll)))
		for recordID, labels := range groupedMeta {
			packed, err = json.Marshal(labels)
			_, err = s.(*Store).DB.ExecContext(ctx, "UPDATE compose_record SET meta = $1 WHERE id = $2", packed, recordID)
			if err != nil {
				return
			}
		}

		return

	})
}

func fix_2022_09_00_addMissingNodeIdOnFederationMapping(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"federation_module_mapping",
		&dal.Attribute{Ident: "node_id", Type: &dal.TypeID{}},
	)
}

func fix_2022_09_07_changePostgresIdColumnsDatatype(ctx context.Context, s *Store) (err error) {
	var tableName string
	if !strings.HasPrefix(s.DB.DriverName(), "postgres") {
		return
	}

	log := s.log(ctx)
	log.Info("changing postgres ID columns")

	tnames := tableNames()
	tnamesQry := `SELECT table_name FROM INFORMATION_SCHEMA.COLUMNS  WHERE column_name = 'id' AND
                table_name IN('` + strings.Join(tnames, "', '") + `') AND table_name NOT LIKE 'auth_sessions' AND is_updatable = 'YES'`

	rows, err := s.DB.QueryContext(ctx, tnamesQry)
	if err != nil {
		return err
	}

	for rows.Next() {
		// Get the table name
		err = rows.Scan(&tableName)
		if err != nil {
			return err
		}

		query := fmt.Sprintf("ALTER TABLE %s ALTER COLUMN id TYPE NUMERIC USING CAST(id AS NUMERIC)", tableName)
		_, err = s.DB.ExecContext(ctx, query)
		if err != nil {
			return err
		}
	}

	return nil
}

func fix_2023_03_00_migrateComposeModuleConfigForRecordDeDup(ctx context.Context, s *Store) (err error) {
	// @note skipping this for SQL server since it was introduced with 2023.3.0 so there.
	// There are issues with the implementation which won't work on mssql.
	// Since there is no way this would do anything on mssql, we can skip it.
	if s.DB.DriverName() == "sqlserver" {
		return
	}

	type (
		oldRule struct {
			Name       string   `json:"name"`
			Strict     bool     `json:"strict"`
			Attributes []string `json:"attributes"`
		}
		rules struct {
			Rules []oldRule `json:"rules"`
		}
	)

	var (
		log     = s.log(ctx)
		query   string
		aux     []byte
		rr      rules
		rows    *sql.Rows
		modules types.ModuleSet
	)

	_, err = s.DataDefiner.TableLookup(ctx, model.Module.Ident)
	if err != nil {
		if errors.IsNotFound(err) {
			log.Debug("skipping module config recordDeDup migration: compose_module table not found")
			return nil
		}
		return err
	}

	const (
		moduleConfigRecordDeDup = `
			SELECT compose_module.config -> 'recordDeDup' AS recordDeDup
			FROM compose_module
			WHERE compose_module.id = %d`
	)

	modules, _, err = s.SearchComposeModules(ctx, types.ModuleFilter{})
	if err != nil {
		return
	}

	// 1. Check if module has recordDeDup rules
	// 2. If yes, migrate them to new format
	// 3. Save module
	for _, m := range modules {
		var (
			migratedRules types.DeDupRuleSet
		)

		if err = s.Tx(ctx, func(ctx context.Context, s store.Storer) (err error) {
			log.Debug("collecting module.config.recordDeDup for module", logger.Uint64("id", m.ID))

			query = fmt.Sprintf(moduleConfigRecordDeDup, m.ID)
			rows, err = s.(*Store).DB.QueryContext(ctx, query)
			if err != nil {
				return
			}

			defer func() {
				// assign error to return value...
				err = rows.Close()
			}()

			for rows.Next() {
				if err = rows.Err(); err != nil {
					log.Info("failed to scan rows to migrated module.config.recordDeDup for module",
						logger.Uint64("id", m.ID))
					return
				}

				err = rows.Scan(&aux)
				if err != nil {
					continue
				}

				err = json.Unmarshal(aux, &rr)
				if err != nil {
					continue
				}
			}

			for _, r := range rr.Rules {
				if len(r.Attributes) == 0 {
					continue
				}

				var rcc types.DeDupRuleConstraintSet
				for _, atr := range r.Attributes {
					if len(atr) == 0 {
						continue
					}

					rcc = append(rcc, &types.DeDupRuleConstraint{
						Attribute:  atr,
						Modifier:   "ignore-case",
						MultiValue: "equal",
					})
				}

				migratedRules = append(migratedRules, &types.DeDupRule{
					Strict:        r.Strict,
					ConstraintSet: rcc,
				})
			}

			if len(migratedRules) > 0 {
				m.Config.RecordDeDup.Rules = migratedRules

				log.Debug("saving migrated module.config.recordDeDup for module", logger.Uint64("id", m.ID))
				if err = s.UpdateComposeModule(ctx, m); err != nil {
					log.Debug("error saving migrated module.config.recordDeDup for module", logger.Uint64("id", m.ID))
					return
				}
			}

			return
		}); err != nil {
			continue
		}
	}

	return
}

func fix_2024_09_03_dropFederationNodeSyncPrimaryKey(ctx context.Context, s *Store) (err error) {
	// confirm that the table exists first
	_, err = s.DataDefiner.TableLookup(ctx, "federation_nodes_sync")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	var (
		alterQry   string
		rows       *sql.Rows
		tableName  = "federation_nodes_sync"
		driverName = s.DB.DriverName()
	)

	switch {
	case strings.HasPrefix(driverName, "sqlite"):
		// SQLite cannot drop a primary key: the table is rebuilt without one,
		// declaring each column with its type, which CREATE TABLE AS SELECT
		// would drop
		var (
			cols    []string
			hasPK   bool
			colRows *sql.Rows
		)

		if colRows, err = s.DB.QueryContext(ctx, fmt.Sprintf("SELECT name, type, pk FROM pragma_table_info('%s')", tableName)); err != nil {
			return err
		}
		defer colRows.Close()

		for colRows.Next() {
			var (
				name, typ string
				pk        int
			)
			if err = colRows.Scan(&name, &typ, &pk); err != nil {
				return err
			}
			hasPK = hasPK || pk > 0
			cols = append(cols, fmt.Sprintf("%q %s", name, typ))
		}
		if err = colRows.Err(); err != nil {
			return err
		}

		if !hasPK {
			return nil
		}

		tempTable := tableName + "_temp"
		sqlStatements := []string{
			fmt.Sprintf("CREATE TABLE %s (%s)", tempTable, strings.Join(cols, ", ")),
			fmt.Sprintf("INSERT INTO %s SELECT * FROM %s", tempTable, tableName),
			fmt.Sprintf("DROP TABLE %s", tableName),
			fmt.Sprintf("ALTER TABLE %s RENAME TO %s", tempTable, tableName),
		}

		if err = s.Tx(ctx, func(ctx context.Context, s store.Storer) (err error) {
			for _, sql := range sqlStatements {
				if _, err = s.(*Store).DB.ExecContext(ctx, sql); err != nil {
					return err
				}
			}

			return
		}); err != nil {
			return err
		}

		return nil
	case strings.HasPrefix(driverName, "mysql"):
		// check if the primary key exists
		pkExistsQry := `SELECT COUNT(*) as pk_exists FROM information_schema.table_constraints
        WHERE table_name = 'federation_nodes_sync' AND constraint_type = 'PRIMARY KEY'`
		rows, err = s.DB.QueryContext(ctx, pkExistsQry)
		if err != nil {
			return err
		}
		defer rows.Close()
		var pkCount int
		if rows.Next() {
			err := rows.Scan(&pkCount)
			if err != nil {
				return err
			}
		}
		// if the primary key doesn't exists, we skip the drop
		if pkCount == 0 {
			return nil
		}
		alterQry = `ALTER TABLE federation_nodes_sync DROP PRIMARY KEY`

	case strings.HasPrefix(driverName, "sqlserver"):
		pkQry := `SELECT CONSTRAINT_NAME AS primary_key FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS
		    WHERE CONSTRAINT_TYPE='PRIMARY KEY' AND TABLE_NAME='federation_nodes_sync'`

		rows, err = s.DB.QueryContext(ctx, pkQry)
		if err != nil {
			return err
		}
		defer rows.Close()

		var pkName string
		if rows.Next() {
			err := rows.Scan(&pkName)
			if err != nil {
				return err
			}
		}

		if pkName == "" {
			return nil
		}
		alterQry = fmt.Sprintf("ALTER TABLE federation_nodes_sync DROP CONSTRAINT %s", pkName)

	case strings.HasPrefix(driverName, "postgres"):
		alterQry = `ALTER TABLE federation_nodes_sync DROP CONSTRAINT IF EXISTS federation_nodes_sync_pkey`
	}

	if _, err = s.DB.ExecContext(ctx, alterQry); err != nil {
		return fmt.Errorf("failed to drop primary key constraint on federation_nodes_sync: %w", err)
	}

	return nil
}

func fix_2024_09_03_renameFederationNodeSyncNodeID(ctx context.Context, s *Store) (err error) {
	return renameColumn(ctx, s, "federation_nodes_sync", "node_id", "rel_node")
}

func fix_2024_09_03_renameFederationNodeSyncComposeID(ctx context.Context, s *Store) (err error) {
	return renameColumn(ctx, s, "federation_nodes_sync", "module_id", "rel_module")
}

// fix_2026_10_05_renameFederationNodeSyncModuleColumn moves the module column
// to the name the model reads and writes
func fix_2026_10_05_renameFederationNodeSyncModuleColumn(ctx context.Context, s *Store) (err error) {
	return renameColumn(ctx, s, "federation_nodes_sync", "rel_module", "rel_compose_module")
}

func fix_2024_09_05_addUserGroupReferenceToUser(ctx context.Context, s *Store) (err error) {
	return addColumn(ctx, s,
		"users",
		&dal.Attribute{
			Ident: "UserGroupID",
			Type: &dal.TypeRef{Nullable: true, HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user-group",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_user_group"},
		},
	)
}

func fix_2024_09_05_addRelResourceRoleMembershipColumn(ctx context.Context, s *Store) (err error) {
	err, exists := addColumnExists(ctx, s,
		"role_members",
		&dal.Attribute{
			Ident: "rel_resource",
			Type:  &dal.TypeText{Nullable: true, HasDefault: false},
			Store: &dal.CodecAlias{Ident: "rel_resource"},
		},
	)
	if err != nil {
		return
	}

	if exists {
		return
	}

	db := s.DB.(goqu.SQLDatabase)
	sql, params, err := s.Dialect.
		GOQU().
		DB(db).
		Update("role_members").
		Set(goqu.Record{
			"rel_resource": goqu.Func("concat",
				goqu.L("'corteza::system:user/'"),
				goqu.C("rel_user"),
			),
		}).
		ToSQL()

	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, sql, params...)
	if err != nil {
		return err
	}

	return
}

func fix_2024_09_03_addFederationNodeSyncNodeIDIndex(ctx context.Context, s *Store) (err error) {
	var (
		tableName  = "federation_nodes_sync"
		indexName  = "federation_nodes_sync_idxRelNode"
		driverName = s.DB.DriverName()
	)

	// confirm that the table exists
	_, err = s.DataDefiner.TableLookup(ctx, tableName)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	if strings.HasPrefix(driverName, "mysql") || strings.HasPrefix(driverName, "sqlserver") {
		indx, err := s.DataDefiner.IndexLookup(ctx, indexName, tableName)
		if err != nil {
			return err
		}

		// if the index already exists, skip the creation
		if indx != nil {
			return nil
		}
	}

	nodeIDIndx := ddl.Index{
		TableIdent: tableName,
		Ident:      indexName,
		Type:       "BTREE",

		Fields: []*ddl.IndexField{
			{
				Column: "rel_node",
			},
		},
	}

	return s.DataDefiner.IndexCreate(ctx, "federation_nodes_sync", &nodeIDIndx)
}
func fix_2024_9_7_migrateLabelsValueToJsonbPostgres(ctx context.Context, s *Store) (err error) {
	var (
		log        = s.log(ctx)
		columnType string
		rows       *sql.Rows
	)
	checkQuery := `
  			SELECT data_type
  			FROM information_schema.columns
  			WHERE table_name = 'labels' AND column_name = 'value'`

	exists, err := func() (bool, error) {
		rows, err = s.DB.QueryContext(ctx, checkQuery)
		if err != nil {
			return false, err
		}
		defer rows.Close()

		if rows.Next() {
			if err = rows.Scan(&columnType); err != nil {
				return false, err
			}
		}

		if len(columnType) == 0 {
			log.Debug("labels table not found, skipping migration")
			return true, nil
		}

		if columnType == "jsonb" {
			log.Debug("labels.value column already jsonb, skipping migration")
			return true, nil
		}

		return false, nil
	}()

	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	log.Info("migrating labels.value column from text to jsonb")

	updateQuery := `
  			UPDATE labels
  			SET value = jsonb_build_object('value', value::text)
  			WHERE value IS NOT NULL
  			  AND value::text NOT LIKE '{%'`

	if _, err = s.DB.ExecContext(ctx, updateQuery); err != nil {
		return err
	}

	alterQuery := `ALTER TABLE labels ALTER COLUMN value TYPE jsonb USING value::jsonb`
	if _, err = s.DB.ExecContext(ctx, alterQuery); err != nil {
		return err
	}

	log.Info("successfully migrated labels.value column to jsonb")
	return nil

}
func fix_2024_9_7_migrateLabelsValueToJsonbMySql(ctx context.Context, s *Store) (err error) {
	var (
		log        = s.log(ctx)
		columnType string
		rows       *sql.Rows
	)
	checkQuery := `
  			SELECT data_type
  			FROM information_schema.columns
  			WHERE table_name = 'labels' AND column_name = 'value'`

	exists, err := func() (bool, error) {
		rows, err = s.DB.QueryContext(ctx, checkQuery)
		if err != nil {
			return false, err
		}
		defer rows.Close()

		if rows.Next() {
			if err = rows.Scan(&columnType); err != nil {
				return false, err
			}
		}

		if len(columnType) == 0 {
			log.Debug("labels table not found, skipping migration")
			return true, nil
		}

		if columnType == "json" {
			log.Debug("labels.value column already json, skipping migration")
			return true, nil
		}

		return false, nil
	}()

	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	log.Info("migrating labels.value column from text to json")

	updateQuery := `
  			UPDATE labels
  			SET value = JSON_OBJECT('value', value)
  			WHERE value IS NOT NULL
  			  AND value NOT LIKE '{%'`

	if _, err = s.DB.ExecContext(ctx, updateQuery); err != nil {
		return err
	}

	alterQuery := `ALTER TABLE labels MODIFY COLUMN value JSON`
	if _, err = s.DB.ExecContext(ctx, alterQuery); err != nil {
		return err
	}

	log.Info("successfully migrated labels.value column to json")
	return nil
}
func fix_2024_9_7_migrateLabelsValueToJsonbSqlite(ctx context.Context, s *Store) (err error) {
	var (
		log        = s.log(ctx)
		columnType string
		rows       *sql.Rows
	)

	checkQuery := `
  			SELECT type
  			FROM pragma_table_info('labels')
  			WHERE name = 'value'`

	exists, err := func() (bool, error) {
		rows, err = s.DB.QueryContext(ctx, checkQuery)
		if err != nil {
			return false, err
		}
		defer rows.Close()

		if rows.Next() {
			if err = rows.Scan(&columnType); err != nil {
				return false, err
			}
		}

		if len(columnType) == 0 {
			log.Debug("labels table not found, skipping migration")
			return true, nil
		}

		if strings.ToUpper(columnType) == "JSON" {
			log.Debug("labels.value column already json, skipping migration")
			return true, nil
		}

		return false, nil
	}()

	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	log.Info("migrating labels.value data format for sqlite")

	updateQuery := `
  			UPDATE labels
  			SET value = json_object('value', value)
  			WHERE value IS NOT NULL
  			  AND value NOT LIKE '{%'`

	if _, err = s.DB.ExecContext(ctx, updateQuery); err != nil {
		return err
	}

	tempTable := "labels_temp"
	sqlStatements := []string{
		fmt.Sprintf("CREATE TABLE %s (kind TEXT, rel_resource NUMERIC, name TEXT, value JSON, PRIMARY KEY (kind, rel_resource, name))", tempTable),
		fmt.Sprintf("INSERT INTO %s SELECT * FROM labels", tempTable),
		"DROP TABLE labels",
		fmt.Sprintf("ALTER TABLE %s RENAME TO labels", tempTable),
	}

	if err = s.Tx(ctx, func(ctx context.Context, s store.Storer) (err error) {
		for _, sql := range sqlStatements {
			if _, err = s.(*Store).DB.ExecContext(ctx, sql); err != nil {
				return err
			}
		}
		return
	}); err != nil {
		return err
	}

	log.Info("successfully migrated labels.value data format")
	return nil
}
func fix_2024_9_7_migrateLabelsValueToJsonbSqlserver(ctx context.Context, s *Store) (err error) {
	var (
		log        = s.log(ctx)
		columnType string
		rows       *sql.Rows
	)
	checkQuery := `
  			SELECT DATA_TYPE
  			FROM INFORMATION_SCHEMA.COLUMNS
  			WHERE TABLE_NAME = 'labels' AND COLUMN_NAME = 'value'`

	exists, err := func() (bool, error) {
		rows, err = s.DB.QueryContext(ctx, checkQuery)
		if err != nil {
			return false, err
		}
		defer rows.Close()

		if rows.Next() {
			if err = rows.Scan(&columnType); err != nil {
				return false, err
			}
		}

		if len(columnType) == 0 {
			log.Debug("labels table not found, skipping migration")
			return true, nil
		}

		if columnType == "nvarchar" {
			log.Debug("labels.value column already nvarchar, skipping migration")
			return true, nil
		}

		return false, nil
	}()

	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	// Wraps plain text values as JSON; values that already are JSON are left
	// alone, so this is a no-op on a fresh database. STRING_ESCAPE, not
	// JSON_OBJECT, which SQL Server before 2022 does not know.
	//
	// The column stays VARCHAR: label values are written as JSON bytes, and
	// SQL Server reads bytes stored in an NVARCHAR column as UTF-16.
	updateQuery := `
  			UPDATE labels
  			SET value = '{"value":"' + STRING_ESCAPE(value, 'json') + '"}'
  			WHERE value IS NOT NULL
  			  AND value NOT LIKE '{%'`

	res, err := s.DB.ExecContext(ctx, updateQuery)
	if err != nil {
		return err
	}

	if n, _ := res.RowsAffected(); n > 0 {
		log.Info("migrated labels.value data format for sqlserver", zap.Int64("rows", n))
	}

	return nil
}
func fix_2024_9_7_migrateLabelsValueToJsonb(ctx context.Context, s *Store) (err error) {
	var driverName = s.DB.DriverName()

	switch {
	case strings.HasPrefix(driverName, "postgres"):
		return fix_2024_9_7_migrateLabelsValueToJsonbPostgres(ctx, s)

	case strings.HasPrefix(driverName, "mysql"):
		return fix_2024_9_7_migrateLabelsValueToJsonbMySql(ctx, s)

	case strings.HasPrefix(driverName, "sqlite"):
		return fix_2024_9_7_migrateLabelsValueToJsonbSqlite(ctx, s)

	case strings.HasPrefix(driverName, "sqlserver"):
		return fix_2024_9_7_migrateLabelsValueToJsonbSqlserver(ctx, s)
	}
	return nil

}
func fix_2026_07_00_addRevisionColumnsOnProjects(ctx context.Context, s *Store) error {
	if err := addColumn(ctx, s, "projects", &dal.Attribute{
		Ident: "ProjectID",
		Type:  &dal.TypeID{HasDefault: true, DefaultValue: 0},
		Store: &dal.CodecAlias{Ident: "root_project_id"},
	}); err != nil {
		return err
	}
	if err := addColumn(ctx, s, "projects", &dal.Attribute{
		Ident: "ParentRevisionID",
		Type:  &dal.TypeID{HasDefault: true, DefaultValue: 0},
		Store: &dal.CodecAlias{Ident: "parent_revision_id"},
	}); err != nil {
		return err
	}
	return addColumn(ctx, s, "projects", &dal.Attribute{
		Ident: "Revision",
		Type:  &dal.TypeNumber{HasDefault: true, DefaultValue: 0, Precision: 0},
		Store: &dal.CodecAlias{Ident: "revision"},
	})
}

// fix_2026_07_21_dropModeOnProjects removes the projects.mode column. Build
// modes (free/gated) were dropped from the product — all projects now behave
// identically and go through the same publish-approval flow — so the column is
// obsolete. dropColumns no-ops when the column is already absent (fresh DBs,
// where the model never defined it).
func fix_2026_07_21_dropModeOnProjects(ctx context.Context, s *Store) error {
	return dropColumns(ctx, s, "projects", "mode")
}

// fix_2026_07_28_addRelRevisionOnProjectWorkItems adds the rel_revision column
// (+ BTREE index) to the six project work-item tables: project backlog items
// and the five category tables (incident/feature/task/privacy/review). Work
// items always file against the chain root project (rel_project) and
// optionally point at the revision they're assigned to via rel_revision, so a
// revision reads like a GitHub milestone over one shared item pool. Existing
// rows are left unassigned (null/0) by design — no backfill.
func fix_2026_07_28_addRelRevisionOnProjectWorkItems(ctx context.Context, s *Store) error {
	workItemTables := []string{
		"project_backlog_items",
		"project_incidents",
		"project_features",
		"project_privacys",
		"project_reviews",
		"project_tasks",
	}

	attr := &dal.Attribute{
		Ident: "RevisionID", Sortable: true,
		Type:  &dal.TypeID{HasDefault: true, DefaultValue: 0},
		Store: &dal.CodecAlias{Ident: "rel_revision"},
	}

	for _, table := range workItemTables {
		if _, err := s.DataDefiner.TableLookup(ctx, table); err != nil {
			if errors.IsNotFound(err) {
				continue
			}
			return err
		}

		if err := addColumn(ctx, s, table, attr); err != nil {
			return err
		}

		indexName := table + "_rel_revision"
		idx, err := s.DataDefiner.IndexLookup(ctx, indexName, table)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if idx != nil {
			continue
		}

		if err := s.DataDefiner.IndexCreate(ctx, table, &ddl.Index{
			TableIdent: table,
			Ident:      indexName,
			Type:       "BTREE",
			Fields:     []*ddl.IndexField{{Column: "rel_revision"}},
		}); err != nil {
			return err
		}
	}

	return nil
}

// fix_2026_07_30_dropGlobalUniqueHandleOnAgents drops the agents_uniqueHandle
// index, superseded by agents_uniqueHandlePerProject (see system/agent.cue).
//
// A project revision branch copies the parent's agents into the draft (see
// system/service/project_revision_clone.go), so both revisions necessarily hold
// an agent with the same handle at once -- impossible while the handle is
// globally unique. Carrying the handle over is not cosmetic: the publish diff
// identifies resources across revisions by kind + handle (diffSources), so a
// renamed copy would read as a removal plus an addition.
//
// This fix is required because the upgrade only ever ADDS indexes the model
// declares; it never drops ones the model dropped. Without it an already
// -migrated database keeps enforcing the stale global index and every branch
// fails with "not unique", while a fresh database works -- the nastiest kind of
// environment-dependent bug.
func fix_2026_07_30_dropGlobalUniqueHandleOnAgents(ctx context.Context, s *Store) error {
	return dropIndexes(ctx, s, "agents", "agents_uniqueHandle")
}

// fix_2026_07_30_dropGlobalUniqueHandleOnChatbots is the agent fix above,
// applied to chatbots for the same reason: the revision branch now copies a
// project's chatbots too (see system/service/project_revision_clone.go), so
// parent and draft hold a same-handled chatbot at once.
//
// The handle has to be carried over rather than suffixed because the publish
// diff matches resources across revisions on kind + handle; a renamed copy
// would read as "chatbot removed, chatbot added" on a branch that changed
// nothing. chatbots_uniqueHandlePerProject (system/chatbot.cue) replaces it.
//
// Separate from the model change because the upgrade only ever ADDS indexes the
// model declares — it never drops the ones the model dropped. Without this, a
// database migrated before today keeps enforcing the stale global index and
// every branch of a project with a chatbot fails with "not unique", while a
// freshly created one works.
func fix_2026_07_30_dropGlobalUniqueHandleOnChatbots(ctx context.Context, s *Store) error {
	return dropIndexes(ctx, s, "chatbots", "chatbots_uniqueHandle")
}

// fix_2026_07_30_addArchivedAtOnProjects splits archiving out of the project
// status. Archiving is the one lifecycle change a user makes directly, and
// while it shared a column with the publish machinery's status, the generic
// update had to accept a status from the client -- which is how a live project
// could be flipped back to "draft" and then have its schema edited underneath
// its own records.
//
// Rows archived under the old scheme are carried over: without that they would
// come back off the shelf on upgrade -- every listing filters on archived_at
// now -- while still carrying a status the project resolver refuses, so they
// would be visible and un-openable at the same time.
//
// The status they had BEFORE being archived is not recoverable; it was
// overwritten when they were archived, which is the flaw that motivated the
// split. They come back as drafts, which is the safe reading: a draft is
// editable and not live, and re-publishing is a deliberate act.
func fix_2026_07_30_addArchivedAtOnProjects(ctx context.Context, s *Store) error {
	if err := addColumn(ctx, s, "projects", &dal.Attribute{
		Ident: "ArchivedAt",
		Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
		Store: &dal.CodecAlias{Ident: "archived_at"},
	}); err != nil {
		return err
	}

	if _, err := s.DataDefiner.TableLookup(ctx, "projects"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	_, err := s.DB.ExecContext(ctx, `
		UPDATE projects
		   SET archived_at = COALESCE(updated_at, created_at),
		       status = 'draft'
		 WHERE status = 'archived' AND archived_at IS NULL`)

	return err
}

// fix_2026_07_30_backfillProjectRefOnComposeResources aligns every compose
// resource with the project its namespace belongs to.
//
// Only charts derived rel_project from their namespace; modules and pages took
// it from the request payload, so anything created by a client that did not
// send one -- every module and page made through the API directly, and every
// resource an envoy clone copied -- carries 0. Nothing that enumerates a
// project by rel_project could see them: the resource graph showed a project
// with modules as having none and reported every reference into them as
// dangling, and the deployment plan built on that graph could not report a
// page as added or removed at all.
//
// The namespace is the authority: a compose resource is addressed through it,
// so its project is the namespace's project, full stop.
func fix_2026_07_30_backfillProjectRefOnComposeResources(ctx context.Context, s *Store) error {
	// Most of these carry rel_namespace and can read the project straight off
	// it; module fields hold only rel_module, so they take the same route one
	// hop later. Either way the project comes from the namespace, never from
	// a sibling row that might itself still be an orphan.
	sources := map[string]string{
		"compose_module":      "SELECT ns.rel_project FROM compose_namespace AS ns WHERE ns.id = compose_module.rel_namespace",
		"compose_page":        "SELECT ns.rel_project FROM compose_namespace AS ns WHERE ns.id = compose_page.rel_namespace",
		"compose_page_layout": "SELECT ns.rel_project FROM compose_namespace AS ns WHERE ns.id = compose_page_layout.rel_namespace",
		"compose_chart":       "SELECT ns.rel_project FROM compose_namespace AS ns WHERE ns.id = compose_chart.rel_namespace",
		"compose_module_field": "SELECT ns.rel_project FROM compose_namespace AS ns" +
			" JOIN compose_module AS m ON m.rel_namespace = ns.id" +
			" WHERE m.id = compose_module_field.rel_module",
	}

	// The WHERE clause is what makes this both complete and idempotent, and an
	// earlier version got both wrong. "rel_project = 0" missed the rows that
	// matter most -- a resource copied by an envoy clone carries the PARENT
	// project's id, not 0, so every revision branched before the repoint
	// existed stayed mis-attributed -- while also matching every legitimately
	// project-less resource on a classic install and writing 0 back over 0 on
	// every single boot.
	//
	// So: adopt where the namespace says a project and the row disagrees, and
	// only there. A namespace with no project leaves its resources alone.
	predicates := map[string]string{
		"compose_module":      "compose_module.rel_namespace",
		"compose_page":        "compose_page.rel_namespace",
		"compose_page_layout": "compose_page_layout.rel_namespace",
		"compose_chart":       "compose_chart.rel_namespace",
	}

	// Map iteration is unordered and this writes to the database; fix an order
	// so a failure reports the same table every time.
	tables := make([]string, 0, len(sources))
	for table := range sources {
		tables = append(tables, table)
	}
	sort.Strings(tables)

	for _, table := range tables {
		if _, err := s.DataDefiner.TableLookup(ctx, table); err != nil {
			if errors.IsNotFound(err) {
				continue
			}
			return err
		}

		var owner string
		if nsCol, ok := predicates[table]; ok {
			owner = fmt.Sprintf(
				"SELECT 1 FROM compose_namespace AS ns WHERE ns.id = %s"+
					" AND ns.rel_project > 0 AND ns.rel_project <> %s.rel_project",
				nsCol, table,
			)
		} else {
			owner = "SELECT 1 FROM compose_namespace AS ns" +
				" JOIN compose_module AS m ON m.rel_namespace = ns.id" +
				" WHERE m.id = compose_module_field.rel_module" +
				" AND ns.rel_project > 0 AND ns.rel_project <> compose_module_field.rel_project"
		}

		q := fmt.Sprintf(
			"UPDATE %s SET rel_project = (%s) WHERE EXISTS (%s)",
			table, sources[table], owner,
		)

		if _, err := s.DB.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("backfill rel_project on %s: %w", table, err)
		}
	}

	return nil
}

func count(ctx context.Context, s *Store, table string, ee ...goqu.Expression) (count int) {
	db := s.DB.(goqu.SQLDatabase)

	_, err := s.Dialect.
		GOQU().
		DB(db).
		Select(goqu.COUNT(goqu.Star())).
		From(table).
		Where(ee...).
		ScanValContext(ctx, &count)

	if err != nil {
		panic(err)
	}

	return
}

// fix_2026_08_14_addPrimaryLayoutToLayoutlessPages gives every page that has
// blocks but no layout the primary layout that positions them.
//
// A compose page holds what its blocks ARE -- kind, options, title. A page
// LAYOUT holds where they go, as {blockID, xywh}, and the builder draws the
// layout: a page without one opens on an empty canvas reading "This page has no
// layout yet", however many blocks it carries, and Add layout starts empty too,
// so every block has to be placed again by hand.
//
// Creating that layout used to be a webapp convention, done at four separate
// call sites, which meant every other writer produced a page nobody could edit.
// Three cohorts exist in the wild for exactly that reason: pages made before
// the layout model landed, pages brought in by an envoy import, and pages built
// through the compose MCP tools. The page service now creates the layout inside
// the transaction that creates the page, so no new ones can appear -- this is
// the one-off pass over the ones that already do.
//
// Idempotent by construction: it only touches pages with no layout row at all,
// so a second run selects nothing. Pages with no blocks are skipped as well --
// an empty page gains nothing from an empty layout, and the page service will
// give it one the moment it is recreated.
func fix_2026_08_14_addPrimaryLayoutToLayoutlessPages(ctx context.Context, s *Store) error {
	for _, table := range []string{"compose_page", "compose_page_layout"} {
		if _, err := s.DataDefiner.TableLookup(ctx, table); err != nil {
			if errors.IsNotFound(err) {
				return nil
			}
			return err
		}
	}

	rows, err := s.DB.QueryContext(ctx, `
		SELECT p.id, p.rel_namespace, p.rel_project, p.rel_tenant, p.title, p.blocks
		  FROM compose_page AS p
		 WHERE NOT EXISTS (
		       SELECT 1 FROM compose_page_layout AS l WHERE l.page_id = p.id
		 )`)
	if err != nil {
		return err
	}

	type layoutless struct {
		pageID, namespaceID, projectID, tenantID uint64
		title                                    string
		blocks                                   types.PageBlocks
	}

	var pending []layoutless
	for rows.Next() {
		var (
			l      layoutless
			blocks []byte
		)

		if err = rows.Scan(&l.pageID, &l.namespaceID, &l.projectID, &l.tenantID, &l.title, &blocks); err != nil {
			rows.Close()
			return err
		}

		// A page whose blocks will not decode is left alone: a layout built from
		// a guess at its contents would be worse than the empty canvas.
		if len(blocks) == 0 || json.Unmarshal(blocks, &l.blocks) != nil || len(l.blocks) == 0 {
			continue
		}

		pending = append(pending, l)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	// Every button on, matching what the page service writes for a new page.
	// A zero-value config disables the whole record toolbar.
	on := types.PageLayoutButton{Enabled: true}
	config := types.PageLayoutConfig{Buttons: types.PageLayoutButtonConfig{
		New: on, Edit: on, Submit: on, Delete: on, Clone: on, Back: on,
	}}

	for _, l := range pending {
		layout := &types.PageLayout{
			ID:          id.Next(),
			Handle:      "primary",
			PageID:      l.pageID,
			NamespaceID: l.namespaceID,
			ProjectID:   l.projectID,
			TenantID:    l.tenantID,
			Meta:        types.PageLayoutMeta{Title: l.title},
			Config:      config,
			Blocks:      make(types.PageLayoutBlocks, 0, len(l.blocks)),
			CreatedAt:   time.Now(),
		}

		for _, b := range l.blocks {
			layout.Blocks = append(layout.Blocks, types.PageLayoutBlock{
				BlockID: b.BlockID,
				XYWH:    b.XYWH,
			})
		}

		if err = store.CreateComposePageLayout(ctx, s, layout); err != nil {
			return fmt.Errorf("cannot add primary layout to page %d: %w", l.pageID, err)
		}
	}

	return nil
}

// fix_2026_09_25_moveAgentServiceAccountOntoChatbotScenarios copies the
// service account an agent used to carry onto every conversation scenario that
// runs it, as the scenario's runAs; the column it is read from is dropped by
// the fix that follows.
func fix_2026_09_25_moveAgentServiceAccountOntoChatbotScenarios(ctx context.Context, s *Store) (err error) {
	tbl, err := s.DataDefiner.TableLookup(ctx, "agents")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}
	if tbl.ColumnByIdent("invocation") == nil {
		return nil
	}

	log := s.log(ctx)

	accounts := map[string]string{}
	{
		rows, err := s.DB.QueryContext(ctx, "SELECT id, invocation FROM agents")
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var (
				id  uint64
				raw []byte
				inv struct {
					System struct {
						ServiceAccount string `json:"serviceAccount"`
					} `json:"system"`
				}
			)
			if err = rows.Scan(&id, &raw); err != nil {
				return err
			}
			if len(raw) == 0 || json.Unmarshal(raw, &inv) != nil {
				continue
			}
			if inv.System.ServiceAccount != "" && inv.System.ServiceAccount != "0" {
				accounts[strconv.FormatUint(id, 10)] = inv.System.ServiceAccount
			}
		}
	}
	if len(accounts) == 0 {
		return nil
	}

	type update struct {
		id        uint64
		scenarios []byte
	}
	var uu []update
	{
		rows, err := s.DB.QueryContext(ctx, "SELECT id, scenarios FROM chatbots")
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var (
				id  uint64
				raw []byte
				ss  []map[string]any
			)
			if err = rows.Scan(&id, &raw); err != nil {
				return err
			}
			if len(raw) == 0 || json.Unmarshal(raw, &ss) != nil {
				continue
			}

			changed := false
			for _, sc := range ss {
				if sc["type"] != "conversation" {
					continue
				}
				if runAs, _ := sc["runAs"].(string); runAs != "" && runAs != "0" {
					continue
				}
				agentID, _ := sc["agentID"].(string)
				if acct, ok := accounts[agentID]; ok {
					sc["runAs"] = acct
					changed = true
				}
			}
			if !changed {
				continue
			}

			packed, err := json.Marshal(ss)
			if err != nil {
				return err
			}
			uu = append(uu, update{id: id, scenarios: packed})
		}
	}

	query := s.DB.Rebind("UPDATE chatbots SET scenarios = ? WHERE id = ?")
	if strings.HasPrefix(s.DB.DriverName(), "postgres") {
		query = "UPDATE chatbots SET scenarios = $1::jsonb WHERE id = $2"
	}
	for _, u := range uu {
		log.Info("moving agent service account onto chatbot scenarios", logger.Uint64("chatbotID", u.id))
		if _, err = s.DB.ExecContext(ctx, query, string(u.scenarios), u.id); err != nil {
			return err
		}
	}

	return nil
}

// fix_2026_09_25_dropInvocationOnAgents removes the invocation switches; an
// agent no longer says who may run it.
func fix_2026_09_25_dropInvocationOnAgents(ctx context.Context, s *Store) error {
	return dropColumns(ctx, s, "agents", "invocation")
}

// fix_2026_10_01_dropGlobalUniqueHandleOnKnowledgeBases drops the global
// knowledge_bases_uniqueHandle index, superseded by
// knowledge_bases_uniqueHandlePerProject (system/knowledge_base.cue). The
// upgrade only adds declared indexes, never drops stale ones.
func fix_2026_10_01_dropGlobalUniqueHandleOnKnowledgeBases(ctx context.Context, s *Store) error {
	return dropIndexes(ctx, s, "knowledge_bases", "knowledge_bases_uniqueHandle")
}

// fix_2026_10_03_dropUniqueProjectUserOnProjectMembers drops the
// project_members_uniqueProjectUser index, which allows a user one row per
// project and so refuses a second role. The upgrade only adds declared
// indexes; project_members_uniqueProjectUserRole (system/project_member.cue)
// is the one that holds.
func fix_2026_10_03_dropUniqueProjectUserOnProjectMembers(ctx context.Context, s *Store) error {
	return dropIndexes(ctx, s, "project_members", "project_members_uniqueProjectUser")
}

// fix_2026_10_05_recreateProjectPrivacyNotices drops a project_privacy_notices
// table with one acceptance per user and no notice version; the upgrade
// recreates it with one row per user per version accepted.
func fix_2026_10_05_recreateProjectPrivacyNotices(ctx context.Context, s *Store) error {
	tbl, err := s.DataDefiner.TableLookup(ctx, "project_privacy_notices")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	if tbl.ColumnByIdent("rel_version") != nil {
		return nil
	}

	s.log(ctx).Info("dropping project_privacy_notices table without notice versions")
	return dropTable(ctx, s, "project_privacy_notices")
}

// fix_2026_09_30_recreateProjectMembers drops a project_members table that
// still has one row per user (role_preset); the upgrade recreates it with one
// row per user per role.
func fix_2026_09_30_recreateProjectMembers(ctx context.Context, s *Store) error {
	tbl, err := s.DataDefiner.TableLookup(ctx, "project_members")
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	if tbl.ColumnByIdent("role_preset") == nil {
		return nil
	}

	s.log(ctx).Info("dropping project_members table with per-user role presets")
	return dropTable(ctx, s, "project_members")
}

// fix_2026_10_12_replaceApprovalWithGatesOnProjects swaps the single publish
// approval for gate sign-off requests: the approval_* columns go, and the
// approvals column holding a version's requests comes in. Old approvals are
// not carried over; every draft starts with its gates unsigned.
func fix_2026_10_12_replaceApprovalWithGatesOnProjects(ctx context.Context, s *Store) error {
	if err := dropColumns(ctx, s, "projects",
		"approval_status", "approval_plan", "approval_note",
		"approval_submitted_by", "approval_submitted_at",
		"approval_decided_by", "approval_decided_at",
	); err != nil {
		return err
	}

	return addColumn(ctx, s, "projects", &dal.Attribute{
		Ident: "Approvals",
		Type:  &dal.TypeJSON{DefaultValue: "{}"},
		Store: &dal.CodecAlias{Ident: "approvals"},
	})
}

// fix_2026_10_13_copyRoleMatricesOntoEveryVersion gives every project version
// its own role matrices: those its chain root held for the whole chain, onto
// each version not yet marked as holding its own. Marking them keeps the copy
// from running again over matrices changed since.
func fix_2026_10_13_copyRoleMatricesOntoEveryVersion(ctx context.Context, s *Store) error {
	if _, err := s.DataDefiner.TableLookup(ctx, "projects"); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	rows, err := s.DB.QueryContext(ctx, "SELECT id, root_project_id, config FROM projects")
	if err != nil {
		return err
	}

	var vv []*roleVersion
	for rows.Next() {
		var (
			v    = &roleVersion{config: map[string]any{}}
			root sql.NullInt64
			raw  sql.NullString
		)
		if err = rows.Scan(&v.id, &root, &raw); err != nil {
			rows.Close()
			return err
		}
		v.root = uint64(root.Int64)
		if raw.Valid && raw.String != "" {
			_ = json.Unmarshal([]byte(raw.String), &v.config)
		}
		vv = append(vv, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}

	query := s.DB.Rebind("UPDATE projects SET config = ? WHERE id = ?")
	if strings.HasPrefix(s.DB.DriverName(), "postgres") {
		query = "UPDATE projects SET config = $1::jsonb WHERE id = $2"
	}

	for _, v := range rolesOnEveryVersion(vv) {
		packed, err := json.Marshal(v.config)
		if err != nil {
			return err
		}
		if _, err = s.DB.ExecContext(ctx, query, string(packed), v.id); err != nil {
			return err
		}
	}

	return nil
}

// roleVersion is a project version as the role-matrix fix reads it: its ID,
// its chain root (0 on the root itself) and its config, decoded.
type roleVersion struct {
	id, root uint64
	config   map[string]any
}

// rolesOnEveryVersion copies each chain root's roles and rolesChangedAt onto
// every version of its chain not marked rolesPerVersion, marks them, and
// answers those it changed.
func rolesOnEveryVersion(vv []*roleVersion) []*roleVersion {
	byID := make(map[uint64]*roleVersion, len(vv))
	for _, v := range vv {
		byID[v.id] = v
	}

	var changed []*roleVersion
	for _, v := range vv {
		if own, _ := v.config["rolesPerVersion"].(bool); own {
			continue
		}
		root := v
		if r := byID[v.root]; v.root != 0 && r != nil {
			root = r
		}
		v.config["roles"] = root.config["roles"]
		v.config["rolesChangedAt"] = root.config["rolesChangedAt"]
		v.config["rolesPerVersion"] = true
		changed = append(changed, v)
	}
	return changed
}

// fix_2026_11_06_classifyProjectRequests gives every request, and every
// monitoring rule action, its impact and urgency: an incident's own impact
// and urgency fields, which leave its fields, or the pair its priority stands
// for. Priorities stay as they are. Rows already classified are left alone.
func fix_2026_11_06_classifyProjectRequests(ctx context.Context, s *Store) error {
	for _, t := range []struct {
		table    string
		cols     string
		classify func(meta map[string]any, priority string) bool
	}{
		{"project_requests", "id, meta, priority", classifyMeta},
		{"project_monitoring_rules", "id, meta, ''", classifyRuleMeta},
	} {
		if _, err := s.DataDefiner.TableLookup(ctx, t.table); err != nil {
			if errors.IsNotFound(err) {
				continue
			}
			return err
		}

		rows, err := s.DB.QueryContext(ctx, "SELECT "+t.cols+" FROM "+t.table)
		if err != nil {
			return err
		}
		changed := map[uint64]map[string]any{}
		for rows.Next() {
			var (
				id            uint64
				raw, priority sql.NullString
				meta          = map[string]any{}
			)
			if err = rows.Scan(&id, &raw, &priority); err != nil {
				rows.Close()
				return err
			}
			if raw.Valid && raw.String != "" {
				_ = json.Unmarshal([]byte(raw.String), &meta)
			}
			if t.classify(meta, priority.String) {
				changed[id] = meta
			}
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}

		query := s.DB.Rebind("UPDATE " + t.table + " SET meta = ? WHERE id = ?")
		if strings.HasPrefix(s.DB.DriverName(), "postgres") {
			query = "UPDATE " + t.table + " SET meta = $1::jsonb WHERE id = $2"
		}
		for id, meta := range changed {
			packed, err := json.Marshal(meta)
			if err != nil {
				return err
			}
			if _, err = s.DB.ExecContext(ctx, query, string(packed), id); err != nil {
				return err
			}
		}
	}
	return nil
}

// classifyRuleMeta classifies each action of a rule's meta that has no impact
// and urgency, from its own fields and priority; false when none changed.
func classifyRuleMeta(meta map[string]any, _ string) bool {
	actions, _ := meta["actions"].([]any)
	changed := false
	for _, a := range actions {
		if act, ok := a.(map[string]any); ok {
			p, _ := act["priority"].(string)
			changed = classifyMeta(act, p) || changed
		}
	}
	return changed
}

// classifyMeta gives a request's meta, or a rule action, an impact and
// urgency from its fields and priority when it has none, moving them out of
// its fields; false when it already had them.
func classifyMeta(m map[string]any, priority string) bool {
	if imp, _ := m["impact"].(string); imp != "" {
		return false
	}
	fields := map[string]string{}
	raw, _ := m["fields"].(map[string]any)
	for k, v := range raw {
		if str, ok := v.(string); ok {
			fields[k] = str
		}
	}
	m["impact"], m["urgency"] = systemType.LegacyClass(fields, priority)
	if raw != nil {
		delete(raw, "impact")
		delete(raw, "urgency")
	}
	return true
}

// fix_2026_11_26_dropRelAiSystemOnProjectFriaScenarios removes the single AI
// system column of risk scenarios; a scenario's systems are a list in its meta.
func fix_2026_11_26_dropRelAiSystemOnProjectFriaScenarios(ctx context.Context, s *Store) error {
	return dropColumns(ctx, s, "project_fria_scenarios", "rel_ai_system")
}

func fix_2026_12_08_addScanOnKnowledgeSources(ctx context.Context, s *Store) error {
	return addColumn(ctx, s,
		"knowledge_sources",
		&dal.Attribute{
			Ident: "Scan",
			Type:  &dal.TypeJSON{Nullable: true},
			Store: &dal.CodecAlias{Ident: "scan"},
		},
	)
}
