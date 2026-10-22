package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// fileMonitoringActions files what a fired rule's actions describe; a failed
// action does not keep the others from being filed.
var fileMonitoringActions = func(ctx context.Context, r *types.ProjectMonitoringRule, firingID uint64) {
	if DefaultProjectRequest == nil {
		return
	}
	for _, act := range r.Meta.Actions {
		if _, err := DefaultProjectRequest.FileFromRule(ctx, r, act, firingID); err != nil && DefaultLogger != nil {
			DefaultLogger.Error("could not file a monitoring rule action",
				zap.Uint64("ruleID", r.ID), zap.String("actionID", act.ID), zap.Error(err))
		}
	}
}

// FileRuleAction files one action of a rule of the version projectID names,
// by hand: no firing is behind it. Whoever may raise a request of the
// action's type files it.
func (svc *projectRequest) FileRuleAction(ctx context.Context, projectID, ruleID uint64, actionID string) (*types.ProjectRequest, error) {
	if err := svc.checkScope(ctx, scope.CapWrite); err != nil {
		return nil, err
	}

	r, err := store.LookupProjectMonitoringRuleByID(ctx, svc.store, ruleID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if r == nil || r.DeletedAt != nil || r.ProjectID != projectID {
		return nil, ProjectMonitoringRuleErrNotFound()
	}

	i := slices.IndexFunc(r.Meta.Actions, func(a types.ProjectMonitoringRuleAction) bool { return a.ID == actionID })
	if i < 0 {
		return nil, ProjectMonitoringRuleErrActionNotFound()
	}
	act := r.Meta.Actions[i]

	section := types.ProjectRequestTypes[act.Type].Section
	if !svc.ac.CanCreateProjectRequest(ctx) && !svc.ac.CanEditChainSection(ctx, svc.RootOf(ctx, projectID), section) {
		return nil, ProjectRequestErrNotAllowedToCreate()
	}

	return svc.FileFromRule(ctx, r, act, 0)
}

// FileFromRule files the request act describes on r's version, for the
// firing firingID names, or by hand when it is 0. The scenario is the rule's
// and the AI system the scenario's; the assignee is kept while they are a
// member, and the request filed assigned to them. A firing's request was
// raised by nobody; one filed by hand, by whoever filed it. The people act
// names are told in-app. It answers to no caller's access: a rule files on its
// own authority.
func (svc *projectRequest) FileFromRule(ctx context.Context, r *types.ProjectMonitoringRule, act types.ProjectMonitoringRuleAction, firingID uint64) (res *types.ProjectRequest, err error) {
	new := &types.ProjectRequest{
		Type:        act.Type,
		Title:       act.Title,
		Description: act.Description,
		Status:      types.ProjectRequestStatusNew,
		Priority:    act.Priority,
		Source:      "monitoring",
		RuleID:      r.ID,
		FiringID:    firingID,
	}
	aProps := &projectRequestActionProps{projectRequest: new, new: new}

	var p *types.Project
	err = func() (err error) {
		if _, ok := types.ProjectRequestTypes[new.Type]; !ok {
			return ProjectRequestErrInvalidValue()
		}
		if p, err = loadProject(ctx, svc.store, r.ProjectID); err != nil {
			return err
		}
		new.ProjectID = p.RootProjectID()
		new.RevisionID = p.ID

		if new.Priority == "" {
			new.Priority = "medium"
		}
		if new.RiskScenarioID, new.AiSystemID, err = svc.ruleScenario(ctx, p, r.RiskScenarioID); err != nil {
			return err
		}
		if id := parseRuleActionID(act.AssigneeID); id != 0 {
			ok, err := isProjectMember(ctx, svc.store, p, id)
			if err != nil {
				return err
			}
			if ok {
				new.AssigneeID = id
				new.Status = types.ProjectRequestStatusAssigned
			}
		}

		allowed := types.ProjectRequestFields[new.Type]
		new.Meta.Fields = map[string]string{}
		for k, v := range act.Fields {
			if opts, ok := allowed[k]; ok && (opts == nil || slices.Contains(opts, v)) {
				new.Meta.Fields[k] = v
			}
		}

		normalizeProjectRequest(new)
		if new.Title == "" {
			new.Title = r.Name
		}
		if err = svc.check(ctx, p, new); err != nil {
			return err
		}
		if firingID == 0 {
			new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
		}
		if err = svc.insert(ctx, p, new); err != nil {
			return err
		}
		res = new
		return nil
	}()

	if err = svc.recordAction(ctx, aProps, ProjectRequestActionCreate, err); err != nil {
		return nil, err
	}

	if err := svc.notifyFiled(ctx, p, r, act, res); err != nil && svc.log != nil {
		svc.log.Error("could not tell everyone a monitoring rule filed a request",
			zap.Uint64("requestID", res.ID), zap.Error(err))
	}
	return res, nil
}

// ruleScenario is the rule's scenario and the AI system it names, each while
// it is the version's own and not deleted.
func (svc *projectRequest) ruleScenario(ctx context.Context, p *types.Project, scenarioID uint64) (uint64, uint64, error) {
	if scenarioID == 0 {
		return 0, 0, nil
	}
	scn, err := store.LookupProjectFriaScenarioByID(ctx, svc.store, scenarioID)
	if err != nil && !errors.IsNotFound(err) {
		return 0, 0, err
	}
	if scn == nil || scn.DeletedAt != nil || scn.ProjectID != p.ID {
		return 0, 0, nil
	}
	if scn.AiSystemID == 0 {
		return scn.ID, 0, nil
	}

	sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, scn.AiSystemID)
	if err != nil && !errors.IsNotFound(err) {
		return 0, 0, err
	}
	if sys == nil || sys.DeletedAt != nil || sys.ProjectID != p.ID {
		return scn.ID, 0, nil
	}
	return scn.ID, sys.ID, nil
}

// notifyFiled tells the members act names, and the members of the roles it
// names, that the request was filed: once each, linking to it, and only those
// who belong to the project.
func (svc *projectRequest) notifyFiled(ctx context.Context, p *types.Project, r *types.ProjectMonitoringRule, act types.ProjectMonitoringRuleAction, req *types.ProjectRequest) error {
	if svc.notifications == nil {
		return nil
	}

	recipients, err := ruleActionRecipients(ctx, svc.store, p, act)
	if err != nil || len(recipients) == 0 {
		return err
	}

	description := act.Message
	if description == "" {
		description = fmt.Sprintf("Filed by the monitoring rule “%s”.", r.Name)
	}
	link := weburl.ProjectRequest(req.RevisionID, req.Section(), req.ID)

	// Sent as the project's own, outside whatever request scope set the rule
	// off: the evaluator's carries the project and no capabilities.
	ctx = scope.SetScopeToContext(projectrun.With(ctx, req.ProjectID), scope.Scope{TenantID: scope.GetScopeFromContext(ctx).TenantID})
	for _, userID := range recipients {
		_, err = svc.notifications.Create(ctx, &types.Notification{
			ProjectID: req.ProjectID,
			Kind:      types.NotificationKindSimple,
			Recipient: userID,
			Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
				Title:       fmt.Sprintf("%s · %s", req.Ref(), req.Title),
				Description: description,
				Link:        link,
			}},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// ruleActionRecipients are the members act notifies, and the holders of the
// project roles it notifies, in that order and once each.
func ruleActionRecipients(ctx context.Context, s store.Storer, p *types.Project, act types.ProjectMonitoringRuleAction) ([]uint64, error) {
	var out []uint64
	add := func(userID uint64) error {
		if userID == 0 || slices.Contains(out, userID) {
			return nil
		}
		ok, err := isProjectMember(ctx, s, p, userID)
		if ok {
			out = append(out, userID)
		}
		return err
	}

	for _, id := range act.NotifyUserIDs {
		if err := add(parseRuleActionID(id)); err != nil {
			return nil, err
		}
	}

	for _, role := range act.NotifyRoles {
		if !monitoringActionRole(role) {
			continue
		}
		held, _, err := store.SearchProjectMembers(ctx, s, types.ProjectMemberFilter{
			ProjectID: p.RootProjectID(),
			Role:      types.ProjectMemberRole(role),
		})
		if err != nil {
			return nil, err
		}
		for _, m := range held {
			if err = add(m.UserID); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// parseRuleActionID reads an ID an action keeps as a string; 0 when it is not
// one.
func parseRuleActionID(s string) uint64 {
	id, _ := strconv.ParseUint(s, 10, 64)
	return id
}
