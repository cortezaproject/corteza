package rest

import (
	"context"
	"time"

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

		// Fires is how many firings are stored for it.
		Fires int `json:"fires"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectMonitoringRuleFiringPayload struct {
		FiringID uint64    `json:"firingID,string"`
		FiredAt  time.Time `json:"firedAt"`
		Events   int       `json:"events"`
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
		Firings(ctx context.Context, ruleID uint64, limit uint) (types.ProjectMonitoringRuleFiringSet, error)
		Evidence(ctx context.Context, ruleID, firingID uint64, around uint) (*service.MonitoringEvidence, error)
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
		Actions: r.Actions,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectMonitoringRule) beforeUpdate(ctx context.Context, res *types.ProjectMonitoringRule, r *request.ProjectMonitoringRuleUpdate) error {
	res.Meta = types.ProjectMonitoringRuleMeta{
		WindowN: r.WindowN, WindowUnit: r.WindowUnit, Count: r.Count, Steps: r.Steps, Notes: r.Notes,
		Actions: r.Actions,
	}
	return nil
}

// Events lists every logged event a step may name.
func (ctrl *ProjectMonitoringRule) Events(ctx context.Context, r *request.ProjectMonitoringRuleEvents) (interface{}, error) {
	return service.MonitoringEvents(), nil
}

// Firings lists the rule's firings, newest first, without their events.
func (ctrl *ProjectMonitoringRule) Firings(ctx context.Context, r *request.ProjectMonitoringRuleFirings) (interface{}, error) {
	set, err := ctrl.projectMonitoringRule.Firings(ctx, r.ProjectMonitoringRuleID, r.Limit)
	if err != nil {
		return nil, err
	}

	out := make([]*projectMonitoringRuleFiringPayload, len(set))
	for i, f := range set {
		out[i] = &projectMonitoringRuleFiringPayload{FiringID: f.ID, FiredAt: f.FiredAt, Events: f.Events}
	}
	return out, nil
}

// Evidence is one firing with the events behind it.
func (ctrl *ProjectMonitoringRule) Evidence(ctx context.Context, r *request.ProjectMonitoringRuleEvidence) (interface{}, error) {
	return ctrl.projectMonitoringRule.Evidence(ctx, r.ProjectMonitoringRuleID, r.FiringID, r.Around)
}

// FileAction files the request one of the rule's actions describes, by hand.
func (ctrl *ProjectMonitoringRule) FileAction(ctx context.Context, r *request.ProjectMonitoringRuleFileAction) (interface{}, error) {
	res, err := service.DefaultProjectRequest.FileRuleAction(ctx, r.ProjectID, r.ProjectMonitoringRuleID, r.ActionID)
	if err != nil {
		return nil, err
	}
	return ProjectRequest{}.New().payload(ctx, res), nil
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
