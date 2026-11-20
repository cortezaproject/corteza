package rdbms

import (
	"fmt"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers"
	"github.com/crusttech/human/server/store/adapters/rdbms/ql"

	automationType "github.com/crusttech/human/server/automation/types"
	composeType "github.com/crusttech/human/server/compose/types"
	discoveryType "github.com/crusttech/human/server/discovery/types"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/filter"
	labelsType "github.com/crusttech/human/server/pkg/label/types"
	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

func DefaultFilters() (f *extendedFilters) {
	f = &extendedFilters{}

	f.Actionlog = func(s *Store, f actionlog.Filter) (ee []goqu.Expression, _ actionlog.Filter, err error) {
		// A resource matches itself and everything under it, so a type
		// (corteza::compose:record) matches each record logged as type/IDs.
		resource := strings.TrimSpace(f.Resource)
		f.Resource = ""
		if ee, f, err = ActionlogFilter(s.Dialect, f); err != nil {
			return
		}
		f.Resource = resource

		if resource != "" {
			ee = append(ee, goqu.Or(
				goqu.C("resource").Eq(resource),
				prefixLike(goqu.C("resource"), resource+"/"),
			))
		}

		if f.Severity != nil {
			ee = append(ee, goqu.C("severity").Lte(*f.Severity))
		}

		if search := strings.TrimSpace(f.Search); search != "" {
			match := []exp.Expression{
				queryLike(goqu.C("description"), search),
				queryLike(goqu.C("action"), search),
				queryLike(goqu.C("resource"), search),
				queryLike(goqu.C("error"), search),
			}
			if len(f.SearchActorIDs) > 0 {
				match = append(match, goqu.C("actor_id").In(f.SearchActorIDs))
			}
			ee = append(ee, goqu.Or(match...))
		}

		// default sort when caller has not specified one
		if len(f.Sort) == 0 {
			if f.Sorting, err = filter.NewSorting("id DESC"); err != nil {
				return
			}
		}

		if f.BeforeActionID > 0 {
			ee = append(ee, goqu.C("id").Lt(f.BeforeActionID))
		}

		if f.FromTimestamp != nil {
			ee = append(ee, goqu.C("ts").Gte(f.FromTimestamp))
		}

		if f.ToTimestamp != nil {
			ee = append(ee, goqu.C("ts").Lte(f.ToTimestamp))
		}

		if f.Limit == 0 || f.Limit > MaxLimit {
			f.Limit = MaxLimit
		}

		return ee, f, err
	}

	f.Application = func(s *Store, f systemType.ApplicationFilter) (ee []goqu.Expression, _ systemType.ApplicationFilter, err error) {
		if ee, f, err = ApplicationFilter(s.Dialect, f); err != nil {
			return
		}

		if len(f.FlaggedIDs) > 0 {
			ee = append(ee, goqu.C("id").In(f.FlaggedIDs))
		}

		return ee, f, err
	}

	f.LabelDefinition = func(s *Store, f systemType.LabelDefinitionFilter) (ee []goqu.Expression, _ systemType.LabelDefinitionFilter, err error) {
		if ee, f, err = LabelDefinitionFilter(s.Dialect, f); err != nil {
			return
		}

		switch {
		case f.ProjectID > 0 && f.IncludeGlobal:
			ee = append(ee, goqu.C("rel_project").In(f.ProjectID, 0))
		case f.ProjectID > 0:
			ee = append(ee, goqu.C("rel_project").Eq(f.ProjectID))
		case f.GlobalOnly:
			ee = append(ee, goqu.C("rel_project").Eq(0))
		}

		if len(f.Key) > 0 {
			kk := make([]string, len(f.Key))
			for i, k := range f.Key {
				kk[i] = strings.ToLower(k)
			}
			ee = append(ee, goqu.Func("LOWER", goqu.C("key")).In(kk))
		}

		return ee, f, nil
	}

	f.Notification = func(s *Store, f systemType.NotificationFilter) (ee []goqu.Expression, _ systemType.NotificationFilter, err error) {
		if ee, f, err = NotificationFilter(s.Dialect, f); err != nil {
			return
		}

		if f.EmailDueBy != nil {
			ee = append(ee, goqu.C("email_due_at").IsNotNull(), goqu.C("email_due_at").Lte(*f.EmailDueBy))
		}

		return ee, f, err
	}

	f.ComposeAttachment = func(s *Store, f composeType.AttachmentFilter) (ee []goqu.Expression, _ composeType.AttachmentFilter, err error) {
		if ee, f, err = ComposeAttachmentFilter(s.Dialect, f); err != nil {
			return
		}

		switch f.Kind {
		case composeType.PageAttachment:
			// @todo implement filtering by page
			if f.PageID > 0 {
				err = fmt.Errorf("filtering by pageID not implemented")
				return
			}

		case composeType.IconAttachment:

		case composeType.RecordAttachment:
			panic("@todo pending implementation")
			// query = query.
			//	Join("compose_record_value AS v ON (v.ref = a.id)")
			//
			// if f.ModuleID > 0 {
			//	query = query.
			//		Join("compose_record AS r ON (r.id = v.record_id)").
			//		Where(squirrel.Eq{"r.module_id": f.ModuleID})
			// }
			//
			// if f.RecordID > 0 {
			//	query = query.Where(squirrel.Eq{"v.record_id": f.RecordID})
			// }
			//
			// if f.FieldName != "" {
			//	query = query.Where(squirrel.Eq{"v.name": f.FieldName})
			// }

		default:
			err = fmt.Errorf("unsupported kind value")
			return
		}

		if f.Filter != "" {
			err = fmt.Errorf("filtering by filter not implemented")
			return
		}

		// Add a filter expression for deleted attachments
		if f.Deleted == filter.StateExcluded {
			ee = append(ee, goqu.C("deleted_at").IsNull())
		} else if f.Deleted == filter.StateExclusive {
			ee = append(ee, goqu.C("deleted_at").IsNotNull())
		}

		return ee, f, nil
	}

	f.ComposePage = func(s *Store, f composeType.PageFilter) (ee []goqu.Expression, _ composeType.PageFilter, err error) {
		if ee, f, err = ComposePageFilter(s.Dialect, f); err != nil {
			return
		}

		if f.ParentID > 0 {
			ee = append(ee, goqu.C("self_id").Eq(f.ParentID))
		} else if f.Root {
			ee = append(ee, goqu.C("self_id").Eq(0))
		}

		return ee, f, nil
	}

	f.Label = func(s *Store, f labelsType.LabelFilter) (ee []goqu.Expression, _ labelsType.LabelFilter, err error) {
		if ee, f, err = LabelFilter(s.Dialect, f); err != nil {
			return
		}

		if name := strings.TrimSpace(f.Name); name != "" {
			ee = append(ee, goqu.C("name").Eq(name))
		}

		if len(f.Filter) > 0 {
			keyConditions := make([]goqu.Expression, 0, len(f.Filter))

			for k, v := range f.Filter {
				if len(v) == 0 {
					// Empty values means "has this label with any value"
					keyConditions = append(keyConditions, goqu.C("name").Eq(k))
					continue
				}
				valueCol := goqu.C("value")

				valExpr, err := s.Dialect.JsonExtractUnquote(valueCol, "value")
				if err != nil {
					return ee, f, err
				}
				valuesExpr, err := s.Dialect.JsonExtract(valueCol, "values")
				if err != nil {
					return ee, f, err
				}
				valueOrConditions := make([]goqu.Expression, 0, len(v))

				for _, val := range v {
					singleValueMatch := exp.NewBooleanExpression(exp.EqOp, valExpr, val)
					escapedVal := strings.Replace(val, "'", "''", -1)
					jsonVal := exp.NewLiteralExpression("'" + "\"" + escapedVal + "\"" + "'")
					multiValueMatch, err := s.Dialect.JsonArrayContains(jsonVal, valuesExpr)
					if err != nil {
						return ee, f, err
					}

					valueOrConditions = append(valueOrConditions, goqu.Or(
						singleValueMatch,
						multiValueMatch,
					))
				}
				keyConditions = append(keyConditions, goqu.And(
					goqu.C("name").Eq(k),
					goqu.Or(valueOrConditions...),
				))

			}
			if len(keyConditions) > 0 {
				ee = append(ee, goqu.Or(keyConditions...))
			}
		}

		return ee, f, nil
	}

	// An AI system is shown by meta.short, which the generated filter does not
	// search: Query matches the handle or that name.
	f.ProjectAiSystem = func(s *Store, f systemType.ProjectAiSystemFilter) (ee []goqu.Expression, _ systemType.ProjectAiSystemFilter, err error) {
		q := f.Query
		f.Query = ""
		if ee, f, err = ProjectAiSystemFilter(s.Dialect, f); err != nil {
			return
		}
		f.Query = q

		if q != "" {
			var nameExpr exp.Expression
			nameExpr, err = s.Dialect.JsonExtractUnquote(goqu.C("meta"), "short")
			if err != nil {
				return
			}

			ee = append(ee, goqu.Or(
				queryLike(goqu.C("handle"), q),
				queryLike(nameExpr, q),
			))
		}

		return ee, f, nil
	}

	f.Project = func(s *Store, f systemType.ProjectFilter) (ee []goqu.Expression, _ systemType.ProjectFilter, err error) {
		// Query matching happens here, not in the generated filter: projects
		// carry their human-facing name in the meta JSON key "short" (there
		// is no name column, and the create flow leaves handle empty), so the
		// generated handle-only ILIKE finds nothing users can see. Blank
		// Query around the generated call, then match handle OR meta short.
		q := f.Query
		f.Query = ""
		if ee, f, err = ProjectFilter(s.Dialect, f); err != nil {
			return
		}
		f.Query = q

		if q != "" {
			var nameExpr exp.Expression
			nameExpr, err = s.Dialect.JsonExtractUnquote(goqu.C("meta"), "short")
			if err != nil {
				return
			}

			ee = append(ee, goqu.Or(
				queryLike(goqu.C("handle"), q),
				queryLike(nameExpr, q),
			))
		}

		// Status is a named string type (systemType.ProjectStatus), which the
		// generated filter cannot compare — it emits a "not supported" TODO in
		// place of the predicate. That silence is not academic: CreateRevision's
		// one-draft gate asked for drafts in a chain, got every row in the
		// chain, and refused every branch after the first publish.
		if status := strings.TrimSpace(string(f.Status)); status != "" {
			ee = append(ee, goqu.C("status").Eq(status))
		}

		if f.HeadsOnly {
			// A chain head is the row no other (non-deleted) row points at via
			// parent_revision_id — the revision a user would act on. Excluding
			// deleted referencers matters: deleting a draft revision must let
			// its parent re-surface as the head again, not vanish from the list.
			referenced := projectSelectQuery(s.Dialect.GOQU()).
				Select("parent_revision_id").
				Where(
					goqu.C("parent_revision_id").Gt(0),
					goqu.C("deleted_at").IsNull(),
				)

			ee = append(ee, goqu.C("id").NotIn(referenced))
		}

		if f.LiveOrHead {
			// One row per chain: the live row, or the head of a chain with
			// none. A chain is its root row (root_project_id 0 or NULL) and
			// the rows naming it as their root, so a head is dropped when its
			// root or any row naming the same root is live.
			// Each check is a plain equality, so the partial indexes on
			// root_project_id and parent_revision_id answer it.
			live := goqu.C("status").Eq(string(systemType.ProjectStatusActive))
			outerID := goqu.I("projects.id")
			outerRoot := goqu.I("projects.root_project_id")

			none := func(cond exp.Expression, live bool) exp.Expression {
				where := []exp.Expression{cond, goqu.I("o.deleted_at").IsNull()}
				if live {
					where = append(where, goqu.I("o.status").Eq(string(systemType.ProjectStatusActive)))
				}
				return goqu.L("NOT EXISTS ?", s.Dialect.GOQU().
					From(goqu.T("projects").As("o")).
					Select(goqu.L("1")).
					Where(where...))
			}

			ee = append(ee, goqu.Or(
				live,
				goqu.And(
					none(goqu.I("o.parent_revision_id").Eq(outerID), false),
					none(goqu.I("o.root_project_id").Eq(outerID), true),
					none(goqu.I("o.id").Eq(outerRoot), true),
					goqu.Or(
						goqu.COALESCE(outerRoot, 0).Eq(0),
						none(goqu.I("o.root_project_id").Eq(outerRoot), true),
					),
				),
			))
		}

		return ee, f, nil
	}

	f.ProjectMember = func(s *Store, f systemType.ProjectMemberFilter) (ee []goqu.Expression, _ systemType.ProjectMemberFilter, err error) {
		if ee, f, err = ProjectMemberFilter(s.Dialect, f); err != nil {
			return
		}

		// Role is a named string type, which the generated filter cannot compare.
		if f.Role != "" {
			ee = append(ee, goqu.C("role").Eq(string(f.Role)))
		}

		if len(f.ProjectIDs) > 0 {
			ee = append(ee, goqu.C("rel_project").In(f.ProjectIDs))
		}

		return ee, f, nil
	}

	f.RoleMember = func(s *Store, f systemType.RoleMemberFilter) (ee []goqu.Expression, _ systemType.RoleMemberFilter, err error) {
		if ee, f, err = RoleMemberFilter(s.Dialect, f); err != nil {
			return
		}

		if len(f.RoleIDs) > 0 {
			ee = append(ee, goqu.C("rel_role").In(f.RoleIDs))
		}

		return ee, f, nil
	}

	f.ProjectRequest = func(s *Store, f systemType.ProjectRequestFilter) (ee []goqu.Expression, _ systemType.ProjectRequestFilter, err error) {
		if ee, f, err = ProjectRequestFilter(s.Dialect, f); err != nil {
			return
		}

		switch f.Test {
		case filter.StateExcluded:
			ee = append(ee, goqu.C("test").IsFalse())
		case filter.StateExclusive:
			ee = append(ee, goqu.C("test").IsTrue())
		}

		if f.SLAHot {
			ee = append(ee, goqu.C("sla_warn_at").Lte(time.Now()))
		}

		if f.RefNo > 0 {
			ee = append(ee, goqu.C("ref_no").Eq(f.RefNo))
		}

		if f.Untriaged {
			ee = append(ee, goqu.C("untriaged").IsTrue())
		}

		if f.ResolvedAfter != nil {
			ee = append(ee, goqu.C("resolved_at").Gte(*f.ResolvedAfter))
		}

		return ee, f, nil
	}

	f.AiConversation = func(s *Store, f systemType.AiConversationFilter) (ee []goqu.Expression, _ systemType.AiConversationFilter, err error) {
		if ee, f, err = AiConversationFilter(s.Dialect, f); err != nil {
			return
		}

		if f.CreatedFrom != nil {
			ee = append(ee, goqu.C("created_at").Gte(*f.CreatedFrom))
		}

		return ee, f, nil
	}

	f.Reminder = func(s *Store, f systemType.ReminderFilter) (ee []goqu.Expression, _ systemType.ReminderFilter, err error) {
		if ee, f, err = ReminderFilter(s.Dialect, f); err != nil {
			return
		}

		if f.ExcludeDismissed {
			ee = append(ee, stateNilComparison(s.Dialect, "dismissed_at", filter.StateExcluded))
		}

		if !f.IncludeDeleted {
			ee = append(ee, stateNilComparison(s.Dialect, "deleted_at", filter.StateExcluded))
		}

		if f.ScheduledOnly {
			ee = append(ee, stateNilComparison(s.Dialect, "remind_at", filter.StateExclusive))
		}

		if f.Resource != "" {
			ee = append(ee, prefixLike(goqu.C("resource"), f.Resource))
		}

		if f.ScheduledFrom != nil {
			ee = append(ee, goqu.C("remind_at").Gte(f.ScheduledFrom.Format(time.RFC3339)))
		}
		if f.ScheduledUntil != nil {
			ee = append(ee, goqu.C("remind_at").Lte(f.ScheduledUntil.Format(time.RFC3339)))
		}

		return ee, f, nil
	}

	f.ResourceTranslation = func(s *Store, f systemType.ResourceTranslationFilter) (ee []goqu.Expression, _ systemType.ResourceTranslationFilter, err error) {
		if ee, f, err = ResourceTranslationFilter(s.Dialect, f); err != nil {
			return
		}

		if f.ResourceType != "" {
			ee = append(ee, prefixLike(goqu.C("resource"), f.ResourceType))
		}

		return ee, f, nil
	}

	f.Role = func(s *Store, f systemType.RoleFilter) (ee []goqu.Expression, _ systemType.RoleFilter, err error) {
		if ee, f, err = RoleFilter(s.Dialect, f); err != nil {
			return
		}

		if f.ProjectID > 0 {
			ee = append(ee, goqu.C("rel_project").Eq(f.ProjectID))
		}

		if len(f.Resource) > 0 {
			memberships := roleMemberSelectQuery(s.Dialect.GOQU()).
				Select("rel_role").
				Where(goqu.C("rel_resource").In(f.Resource))

			// Not .In(): goqu wraps the subquery in a second pair of brackets,
			// which SQLite reads as one value, the first row's.
			ee = append(ee, goqu.L("? IN ?", goqu.C("id"), memberships))
		}

		return ee, f, nil
	}

	f.User = func(s *Store, f systemType.UserFilter) (ee []goqu.Expression, _ systemType.UserFilter, err error) {
		if ee, f, err = UserFilter(s.Dialect, f); err != nil {
			return
		}

		if !f.AllKinds {
			ee = append(ee, goqu.C("kind").Eq(f.Kind))
		}

		if len(f.RoleID) > 0 {
			const userResourcePrefix = "corteza::system:user/"
			members := roleMemberSelectQuery(s.Dialect.GOQU()).
				Select("rel_resource").
				Where(
					goqu.C("rel_role").In(f.RoleID),
					goqu.C("rel_resource").Like(userResourcePrefix+"%"),
				)

			id := goqu.Expression(goqu.C("id"))
			if castType := s.Dialect.Nuances().TextCastType; castType != "" {
				id = goqu.Cast(goqu.C("id"), castType)
			}

			// The dialect's own concatenation: SQLite has no concat(). A literal
			// IN for the reason the role filter above gives.
			resource, err := s.Dialect.ExprHandler(&ql.ASTNode{Ref: "concat"}, goqu.L("'"+userResourcePrefix+"'"), id)
			if err != nil {
				return nil, f, err
			}
			ee = append(ee, goqu.L("? IN ?", resource, members))
		}

		if f.UserGroupID > 0 {
			ee = append(ee, goqu.C("rel_user_group").Eq(f.UserGroupID))
		}

		return ee, f, nil
	}

	f.SettingValue = func(s *Store, f systemType.SettingsFilter) (ee []goqu.Expression, _ systemType.SettingsFilter, err error) {
		if ee, f, err = SettingValueFilter(s.Dialect, f); err != nil {
			return
		}

		if len(f.Prefix) > 0 {
			ee = append(ee, prefixLike(goqu.C("name"), f.Prefix))
		}

		return ee, f, nil
	}

	f.FederationExposedModule = func(s *Store, f types.ExposedModuleFilter) (ee []goqu.Expression, _ types.ExposedModuleFilter, err error) {
		if ee, f, err = FederationExposedModuleFilter(s.Dialect, f); err != nil {
			return
		}

		if f.LastSync > 0 {
			t := time.Unix(int64(f.LastSync), 0)

			if !t.IsZero() {
				ts := t.UTC().Format(time.RFC3339)
				ee = append(ee, goqu.Or(
					goqu.C("updated_at").Gte(ts),
					goqu.C("created_at").Gte(ts),
				))
			}
		}

		return ee, f, nil
	}

	f.ResourceActivity = func(s *Store, f discoveryType.ResourceActivityFilter) (ee []goqu.Expression, _ discoveryType.ResourceActivityFilter, err error) {
		if ee, f, err = ResourceActivityFilter(s.Dialect, f); err != nil {
			return
		}

		// Always sort by ID descending
		// query = query.OrderBy("id DESC")

		if f.FromTimestamp != nil {
			ee = append(ee, goqu.C("ts").Gte(f.FromTimestamp))
		}

		if f.ToTimestamp != nil {
			ee = append(ee, goqu.C("ts").Lte(f.ToTimestamp))
		}

		if f.Limit == 0 || f.Limit > MaxLimit {
			f.Limit = MaxLimit
		}

		return ee, f, err
	}

	f.AutomationWorkflow = func(s *Store, f automationType.WorkflowFilter) (ee []goqu.Expression, _ automationType.WorkflowFilter, err error) {
		if ee, f, err = AutomationWorkflowFilter(s.Dialect, f); err != nil {
			return
		}

		if f.SubWorkflow != filter.StateInclusive {
			vattr := &dal.Attribute{Type: &dal.TypeBoolean{}}
			expr, _ := s.Dialect.JsonExtractUnquote(goqu.C("meta"), "subWorkflow")
			expr, _ = s.Dialect.AttributeCast(vattr, expr)

			switch f.SubWorkflow {
			case filter.StateExcluded:
				ee = append(ee, goqu.Or(
					exp.NewBooleanExpression(exp.EqOp, expr, string(s.Dialect.DialectOptions().False)),
					exp.NewLiteralExpression("? IS NULL", expr),
				))
			case filter.StateExclusive:
				ee = append(ee,
					exp.NewBooleanExpression(exp.EqOp, expr, string(s.Dialect.DialectOptions().True)),
				)
			}
		}

		return ee, f, err
	}

	f.ApigwRoute = func(s *Store, f systemType.ApigwRouteFilter) (ee []goqu.Expression, _ systemType.ApigwRouteFilter, err error) {
		if ee, f, err = ApigwRouteFilter(s.Dialect, f); err != nil {
			return
		}

		ee = append(ee, queryLike(goqu.C("endpoint"), f.Endpoint))

		return ee, f, nil
	}

	f.ApigwFilter = func(s *Store, f systemType.ApigwFilterFilter) (ee []goqu.Expression, _ systemType.ApigwFilterFilter, err error) {
		if ee, f, err = ApigwFilterFilter(s.Dialect, f); err != nil {
			return
		}

		if len(f.Ref) > 0 {
			ee = append(ee, goqu.C("ref").Eq(f.Ref))
		}

		if len(f.Kind) > 0 {
			ee = append(ee, goqu.C("kind").Eq(f.Kind))
		}

		return ee, f, nil
	}

	return
}

func Order(dialect drivers.Dialect, sort filter.SortExprSet, sortables map[string]string) (oo []exp.OrderedExpression, err error) {
	return order(dialect, sort, sortables)
}

func order(dialect drivers.Dialect, sort filter.SortExprSet, sortables map[string]string) (oo []exp.OrderedExpression, err error) {
	var (
		sortExpr goqu.Expression
	)

	for _, s := range sort {
		sortExpr, err = generateSorting(dialect, sortables, s)
		if err != nil {
			return
		}

		if s.Descending {
			oo = append(oo, exp.NewOrderedExpression(sortExpr, exp.DescSortDir, exp.NoNullsSortType))
		} else {
			oo = append(oo, exp.NewOrderedExpression(sortExpr, exp.AscDir, exp.NoNullsSortType))
		}
	}

	return
}

func stateNilComparison(d drivers.Dialect, lit string, fs filter.State) goqu.Expression {
	switch fs {
	case filter.StateExclusive:
		// only not-null values
		// @todo the NULL bit might be better of obtained from the dialect
		return exp.NewLiteralExpression(fmt.Sprintf("? IS NOT %s", string(d.DialectOptions().Null)), goqu.Literal(lit))

	case filter.StateInclusive:
		// no filter
		return nil

	default:
		// exclude all non-null values
		// @todo the NULL bit might be better of obtained from the dialect
		return exp.NewLiteralExpression(fmt.Sprintf("? IS %s", string(d.DialectOptions().Null)), goqu.Literal(lit))
	}
}

func stateFalseComparison(d drivers.Dialect, lit string, fs filter.State) goqu.Expression {
	switch fs {
	case filter.StateExcluded:
		// only true
		return goqu.Literal(lit).Eq(string(d.DialectOptions().True))

	case filter.StateExclusive:
		// only false
		return goqu.Literal(lit).Eq(string(d.DialectOptions().False))

	default:
		return nil
	}
}

// @todo: Currently we have for support for MsSQL, MySql, PSQL, SQLite drivers,
//
//	this changes is supported by all DB but we need to move to store.driver
//
// generateSorting verify and converts given sorting to literal if required
//
// Sortable map values may be either a plain DB column name (e.g. "created_at")
// or a JSON sentinel of the form "json:<column>.<key>[.<key>...]"
// (e.g. "json:meta.name") to sort on a value extracted from a JSON column. When
// a sentinel is encountered, the dialect's JsonExtractUnquote is used to build
// the sort expression, wrapped in COALESCE(..., ”) so NULL values sort
// deterministically across backends.
func generateSorting(dialect drivers.Dialect, sortables map[string]string, s *filter.SortExpr) (out goqu.Expression, err error) {
	const COALESCE string = "coalesce"
	var (
		val string
		has bool

		colExpr     goqu.Expression
		literalCols []interface{}

		toLower    = strings.ToLower
		hasSorting = func(column string) (string, bool) {
			v, ok := sortables[toLower(column)]
			return v, ok
		}
	)

	if len(sortables) > 0 && s != nil {
		for _, col := range s.Columns() {
			val, has = hasSorting(col)
			if has {
				colExpr, err = sortColumnExpr(dialect, val)
				if err != nil {
					return nil, err
				}
				if out == nil {
					out = colExpr
				}
				literalCols = append(literalCols, colExpr)
			} else {
				if len(s.Columns()) == 1 {
					err = fmt.Errorf("invalid column name: %s", col)
				} else {
					err = fmt.Errorf("column %q is not sortable in %s sorting", col, s.Columns())
				}
				return nil, err
			}
		}

		if toLower(s.Modifier()) == filter.ISNULL {
			if len(literalCols) != 1 {
				return nil, fmt.Errorf("invalid sorting with %s modifier and columns: %s", s.Modifier(), s.Columns())
			}
			out = goqu.L("CASE WHEN ? IS NULL THEN 0 ELSE 1 END", literalCols[0])
		}

		if toLower(s.Modifier()) == COALESCE {
			if len(literalCols) > 0 {
				out = goqu.COALESCE(literalCols...)
			} else {
				return nil, fmt.Errorf("invalid sorting with %s modifier and columns: %s", s.Modifier(), s.Columns())
			}
		}
	}

	return
}

// sortColumnExpr returns the goqu expression to use for ORDER BY given a
// sortable map value. Handles plain column identifiers and "json:" sentinels
// that decode to a dialect-aware JSON path expression.
func sortColumnExpr(dialect drivers.Dialect, val string) (goqu.Expression, error) {
	const jsonPrefix = "json:"
	if strings.HasPrefix(val, exprSortPrefix) {
		return sortableExpr(dialect, strings.TrimPrefix(val, exprSortPrefix))
	}

	if !strings.HasPrefix(val, jsonPrefix) {
		return goqu.I(val), nil
	}

	return jsonPathExpr(dialect, strings.TrimPrefix(val, jsonPrefix))
}

// queryJSONExpr matches f.Query against a value held inside a JSON column,
// for a `query` field declared as a JSON-backed virtual attribute. Path is
// "<column>.<key>[.<key>...]" — the same shape sortColumnExpr's sentinel
// carries, so a name is searched exactly where it is sorted.
func queryJSONExpr(dialect drivers.Dialect, path, query string) (goqu.Expression, error) {
	expr, err := jsonPathExpr(dialect, path)
	if err != nil {
		return nil, err
	}

	return queryLike(expr, query), nil
}

// what a search pattern escapes its own wildcards with
const likeEscape = "!"

var likeEscaper = strings.NewReplacer(likeEscape, likeEscape+likeEscape, "%", likeEscape+"%", "_", likeEscape+"_")

// prefixLike matches col against text that starts with prefix, as the
// database's own LIKE compares case; a % or _ in prefix is that character.
func prefixLike(col interface{}, prefix string) exp.Expression {
	return goqu.L("? LIKE ? ESCAPE '"+likeEscape+"'", col, likeEscaper.Replace(prefix)+"%")
}

// queryLike matches col against text that holds query anywhere, ignoring
// case; a % or _ in query is that character, not a wildcard.
func queryLike(col interface{}, query string) exp.Expression {
	return goqu.L("LOWER(?) LIKE LOWER(?) ESCAPE '"+likeEscape+"'", col, "%"+likeEscaper.Replace(query)+"%")
}

// jsonPathExpr builds the dialect's extract-and-unquote for "<column>.<key>…",
// coalesced to the empty string. The wrap is what makes NULL behave: sorting
// puts NULL last in postgres and first in mysql, and a NULL ILIKE is neither
// true nor false.
func jsonPathExpr(dialect drivers.Dialect, path string) (exp.SQLFunctionExpression, error) {
	if dialect == nil {
		return nil, fmt.Errorf("cannot address a JSON column without dialect: %s", path)
	}

	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid JSON path: %s (expected <column>.<key>[.<key>...])", path)
	}

	pathArgs := make([]any, len(parts)-1)
	for i, p := range parts[1:] {
		pathArgs[i] = p
	}

	expr, err := dialect.JsonExtractUnquote(goqu.C(parts[0]), pathArgs...)
	if err != nil {
		return nil, err
	}

	return goqu.COALESCE(expr, ""), nil
}
