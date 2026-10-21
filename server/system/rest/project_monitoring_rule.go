package rest

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectMonitoringRule struct {
		projectMonitoringRule projectMonitoringRuleService
		ac                    projectMonitoringRuleAccessController
	}

	projectMonitoringRulePayload struct {
		*types.ProjectMonitoringRule

		// Fires is how many firings the action log holds for it.
		Fires int `json:"fires"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectMonitoringRuleSetPayload struct {
		Filter types.ProjectMonitoringRuleFilter `json:"filter"`
		Set    []*projectMonitoringRulePayload   `json:"set"`
	}

	projectMonitoringRuleService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectMonitoringRule, error)
		Search(ctx context.Context, f types.ProjectMonitoringRuleFilter) (types.ProjectMonitoringRuleSet, types.ProjectMonitoringRuleFilter, error)
		Create(ctx context.Context, s *types.ProjectMonitoringRule) (*types.ProjectMonitoringRule, error)
		Update(ctx context.Context, s *types.ProjectMonitoringRule) (*types.ProjectMonitoringRule, error)
		DeleteByID(ctx context.Context, id uint64) error
		Fires(ctx context.Context, projectID uint64) (map[uint64]int, error)
	}

	projectMonitoringRuleAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool
		CanDeleteProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool
	}
)

func (ProjectMonitoringRule) New() *ProjectMonitoringRule {
	return &ProjectMonitoringRule{
		projectMonitoringRule: service.DefaultProjectMonitoringRule,
		ac:                    service.DefaultAccessControl,
	}
}

func (ctrl *ProjectMonitoringRule) makeFilter(ctx context.Context, r *request.ProjectMonitoringRuleList) (types.ProjectMonitoringRuleFilter, error) {
	var (
		err error
		f   = types.ProjectMonitoringRuleFilter{
			Query:          r.Query,
			ProjectID:      r.ProjectID,
			Status:         r.Status,
			Pattern:        r.Pattern,
			RiskScenarioID: r.RiskScenarioID,
			OwnerID:        r.OwnerID,
			Deleted:        filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate maps the genHook params onto res.Meta and restores projectID,
// a scope id the endpoint drops under compound:false.
func (ctrl *ProjectMonitoringRule) beforeCreate(ctx context.Context, res *types.ProjectMonitoringRule, r *request.ProjectMonitoringRuleCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectMonitoringRuleMeta{
		WindowN: r.WindowN, WindowUnit: r.WindowUnit, Count: r.Count, Steps: r.Steps, Notes: r.Notes,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectMonitoringRule) beforeUpdate(ctx context.Context, res *types.ProjectMonitoringRule, r *request.ProjectMonitoringRuleUpdate) error {
	res.Meta = types.ProjectMonitoringRuleMeta{
		WindowN: r.WindowN, WindowUnit: r.WindowUnit, Count: r.Count, Steps: r.Steps, Notes: r.Notes,
	}
	return nil
}

// Events lists every logged event a step may name: all but a monitoring
// rule's own and federation's, which no project's events are.
func (ctrl *ProjectMonitoringRule) Events(ctx context.Context, r *request.ProjectMonitoringRuleEvents) (interface{}, error) {
	out := make([]actionlog.CatalogueEntry, 0, len(actionlog.Catalogue))
	for _, e := range actionlog.Catalogue {
		if e.Component != "federation" && !strings.HasPrefix(e.Event, "system:project-monitoring-rule.") {
			out = append(out, e)
		}
	}
	return out, nil
}

func (ctrl *ProjectMonitoringRule) makePayload(ctx context.Context, s *types.ProjectMonitoringRule, err error) (*projectMonitoringRulePayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	fires, _ := ctrl.projectMonitoringRule.Fires(ctx, s.ProjectID)
	return ctrl.payload(ctx, s, fires), nil
}

func (ctrl *ProjectMonitoringRule) payload(ctx context.Context, s *types.ProjectMonitoringRule, fires map[uint64]int) *projectMonitoringRulePayload {
	return &projectMonitoringRulePayload{
		ProjectMonitoringRule: s,
		Fires:                 fires[s.ID],
		CanUpdate:             ctrl.ac.CanUpdateProjectMonitoringRule(ctx, s),
		CanDelete:             ctrl.ac.CanDeleteProjectMonitoringRule(ctx, s),
	}
}

func (ctrl *ProjectMonitoringRule) makeFilterPayload(ctx context.Context, nn types.ProjectMonitoringRuleSet, f types.ProjectMonitoringRuleFilter, err error) (*projectMonitoringRuleSetPayload, error) {
	if err != nil {
		return nil, err
	}

	fires := map[uint64]int{}
	if f.ProjectID != 0 {
		fires, _ = ctrl.projectMonitoringRule.Fires(ctx, f.ProjectID)
	}

	msp := &projectMonitoringRuleSetPayload{Filter: f, Set: make([]*projectMonitoringRulePayload, len(nn))}
	for i := range nn {
		msp.Set[i] = ctrl.payload(ctx, nn[i], fires)
	}

	return msp, nil
}
