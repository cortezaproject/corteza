package service

import (
	"context"
	"fmt"
	htpl "html/template"
	"slices"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"
)

var (
	// ruleActionMailSend sends the email telling someone a rule filed a request
	ruleActionMailSend = func(m *gomail.Message) error { return mail.Send(m) }

	ruleActionEmailContent = htpl.Must(htpl.New("content").Parse(
		`<div style="font-family: Helvetica Neue, Helvetica, Arial, sans-serif; color: #3a393c; font-size: 14px; line-height: 20px; max-width: 640px; margin: 0 auto; padding: 24px;">` +
			`<h2 style="color: {{ .System.PrimaryColor }}; text-align: center;">{{ .Headline }}</h2>` +
			`<p>{{ .Description }}</p>` +
			`{{ if .URL }}<p style="text-align: center; margin: 28px 0;"><a href="{{ .URL }}" style="background: {{ .System.PrimaryColor }}; color: #FFFFFF; padding: 10px 22px; border-radius: 6px; text-decoration: none; display: inline-block;">Open the request</a></p>{{ end }}` +
			`<p style="font-size: 12px; color: #71717a;">You get this email because a monitoring rule of the project names you, or a role you hold, to be told.</p>` +
			`</div>`))
)

// fileMonitoringActions files what a fired rule's actions describe; a failed
// action does not keep the others from being filed. The live version's rule
// files live requests and the draft's test ones; an archived version's files
// nothing: its firing stays on the rule as evidence. A backlog action is filed
// after the others, under the request its parent action filed or added the
// firing to; one whose parent filed nothing is filed nowhere.
// What filing logs is of origin monitoring, which no rule watches.
var fileMonitoringActions = func(ctx context.Context, r *types.ProjectMonitoringRule, firingID uint64) {
	if DefaultProjectRequest == nil || len(r.Meta.Actions) == 0 {
		return
	}
	ctx = actionlog.RequestOriginToContext(ctx, actionlog.RequestOrigin_Monitoring)
	if _, ok, err := DefaultProjectRequest.filesOn(ctx, r.ProjectID); err != nil || !ok {
		if err != nil && DefaultLogger != nil {
			DefaultLogger.Error("could not tell whether a monitoring rule's version files requests",
				zap.Uint64("ruleID", r.ID), zap.Error(err))
		}
		return
	}
	filed := map[string]*types.ProjectRequest{}
	for _, backlog := range []bool{false, true} {
		for _, act := range r.Meta.Actions {
			if (act.Type == types.ProjectRequestBacklog) != backlog {
				continue
			}
			var parent *types.ProjectRequest
			if backlog {
				if parent = filed[act.ParentActionID]; parent == nil {
					continue
				}
			}
			res, err := DefaultProjectRequest.fileFromRule(ctx, r, act, firingID, parent)
			if err != nil {
				if DefaultLogger != nil {
					DefaultLogger.Error("could not file a monitoring rule action",
						zap.Uint64("ruleID", r.ID), zap.String("actionID", act.ID), zap.Error(err))
				}
				continue
			}
			filed[act.ID] = res
		}
	}
}

// FileFromRule files the request act describes on r's version, which must be
// the live one or the draft, for the firing firingID names; on the draft it is
// a test. The scenario is the rule's and the
// AI system the scenario's; the assignee is kept while they are a member, and
// the request filed assigned to them. It carries act's tags and falls due as
// long after filing as act says. It was raised by nobody. The people act names
// are told in-app, by email or both. It answers to no caller's access: a rule
// files on its own authority.
//
// While a request act filed is open anywhere in the chain, the firing is added
// to that one instead, unless act files on every firing. A test request takes
// only test firings, a live one only live firings.
//
// A backlog action is filed only under a parent; FileFromRule has none to give.
func (svc *projectRequest) FileFromRule(ctx context.Context, r *types.ProjectMonitoringRule, act types.ProjectMonitoringRuleAction, firingID uint64) (*types.ProjectRequest, error) {
	return svc.fileFromRule(ctx, r, act, firingID, nil)
}

// fileFromRule is FileFromRule with the parent a backlog action is filed
// under: the request filed, or added to, by the same firing. The backlog item
// blocks its parent from resolving unless act is optional, and the firing is
// added only to an open one under the same parent.
func (svc *projectRequest) fileFromRule(ctx context.Context, r *types.ProjectMonitoringRule, act types.ProjectMonitoringRuleAction, firingID uint64, parent *types.ProjectRequest) (res *types.ProjectRequest, err error) {
	new := &types.ProjectRequest{
		Type:        act.Type,
		Title:       act.Title,
		Description: act.Description,
		Status:      types.ProjectRequestStatusNew,
		Priority:    act.Priority,
		Source:      "monitoring",
		Untriaged:   true,
		RuleID:      r.ID,
		FiringID:    firingID,
	}
	aProps := &projectRequestActionProps{projectRequest: new, new: new}

	var (
		p      *types.Project
		folded *types.ProjectRequest
	)
	err = func() (err error) {
		if _, ok := types.ProjectRequestTypes[new.Type]; !ok {
			return ProjectRequestErrInvalidValue()
		}
		if (new.Type == types.ProjectRequestBacklog) != (parent != nil) {
			return ProjectRequestErrInvalidValue()
		}
		if parent != nil {
			new.ParentID = parent.ID
			new.Meta.BlocksParent = !act.Optional
		}
		if p, err = loadProject(ctx, svc.store, r.ProjectID); err != nil {
			return err
		}
		new.ProjectID = p.RootProjectID()
		new.RevisionID = p.ID
		test, ok, err := svc.filesOn(ctx, p.ID)
		if err != nil {
			return err
		} else if !ok {
			return ProjectRequestErrNotCurrentVersion()
		}
		new.Test = test
		if !act.EveryFiring {
			if folded, err = svc.openFiledBy(ctx, new.ProjectID, act.ID, new.ParentID, test); err != nil || folded != nil {
				return err
			}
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
		new.Meta.Impact, new.Meta.Urgency = act.Impact, act.Urgency
		new.Meta.Tags = slices.Clone(act.Tags)
		new.Meta.ActionID = act.ID
		if due := monitoringActionDue(act); due > 0 {
			at := now().Add(due)
			new.DueAt = &at
		}

		normalizeProjectRequest(new)
		new.Classify(nil, slaSettings().Table())
		if new.Title == "" {
			new.Title = r.Name
		}
		if err = svc.check(ctx, p, new); err != nil {
			return err
		}
		if err = svc.insert(ctx, p, new); err != nil {
			return err
		}
		res = new
		return nil
	}()

	if err == nil && folded != nil {
		return svc.addFiring(ctx, p, r, folded, firingID)
	}
	if err = svc.recordAction(ctx, aProps, ProjectRequestActionCreate, err); err != nil {
		return nil, err
	}

	if err := svc.notifyFiled(ctx, p, r, act, res); err != nil && svc.log != nil {
		svc.log.Error("could not tell everyone a monitoring rule filed a request",
			zap.Uint64("requestID", res.ID), zap.Error(err))
	}
	svc.adviseFiled(ctx, res)
	return res, nil
}

// openFiledBy is the latest request of the chain root that the rule action
// actionID filed under parentID and that is still open, a test one when test
// is set; nil when there is none.
func (svc *projectRequest) openFiledBy(ctx context.Context, root uint64, actionID string, parentID uint64, test bool) (*types.ProjectRequest, error) {
	if actionID == "" {
		return nil, nil
	}
	f := types.ProjectRequestFilter{
		ProjectID: root,
		Status:    types.ProjectRequestOpenStatuses,
		Test:      filter.StateExcluded,
		Check: func(r *types.ProjectRequest) (bool, error) {
			return r.Source == "monitoring" && r.Meta.ActionID == actionID && r.ParentID == parentID, nil
		},
	}
	if test {
		f.Test = filter.StateExclusive
	}
	set, _, err := store.SearchProjectRequests(ctx, svc.store, f)
	if err != nil {
		return nil, err
	}

	var out *types.ProjectRequest
	for _, r := range set {
		if out == nil || r.ID > out.ID {
			out = r
		}
	}
	return out, nil
}

// addFiring adds a firing of r to req, a request one of its actions filed:
// counted on the request and logged on it, and its assignee, while a member,
// told in-app. Nobody else is told again.
func (svc *projectRequest) addFiring(ctx context.Context, p *types.Project, r *types.ProjectMonitoringRule, req *types.ProjectRequest, firingID uint64) (*types.ProjectRequest, error) {
	aProps := &projectRequestActionProps{projectRequest: req, ruleID: r.ID, ruleVersionID: r.ProjectID, firingID: firingID}
	err := func() error {
		firedAt := now()
		f, err := store.LookupProjectMonitoringRuleFiringByID(ctx, svc.store, firingID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if f != nil {
			aProps.events = f.Events
			firedAt = &f.FiredAt
		}

		req.Meta.Repeats++
		req.Meta.LastFiredAt = firedAt
		return store.UpdateProjectRequest(ctx, svc.store, req)
	}()
	if err = svc.recordAction(ctx, aProps, ProjectRequestActionRefire, err); err != nil {
		return nil, err
	}

	if err := svc.notifyRefired(ctx, p, r, req); err != nil && svc.log != nil {
		svc.log.Error("could not tell the assignee a monitoring rule fired again",
			zap.Uint64("requestID", req.ID), zap.Error(err))
	}
	return req, nil
}

// notifyRefired tells req's assignee, while they are a member, that the rule
// that filed it fired again.
func (svc *projectRequest) notifyRefired(ctx context.Context, p *types.Project, r *types.ProjectMonitoringRule, req *types.ProjectRequest) error {
	if svc.notifications == nil || req.AssigneeID == 0 {
		return nil
	}
	if ok, err := isProjectMember(ctx, svc.store, p, req.AssigneeID); err != nil || !ok {
		return err
	}

	_, err := svc.notifications.Create(asProjectRun(ctx, req), &types.Notification{
		ProjectID: req.ProjectID,
		Kind:      types.NotificationKindSimple,
		Source:    types.NotificationSourceRequest,
		Recipient: req.AssigneeID,
		Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
			Title:       fmt.Sprintf("%s · %s", req.Ref(), req.Title),
			Description: fmt.Sprintf("The monitoring rule “%s” fired again; that is %d times while this request is open.", r.Name, req.Meta.Repeats+1),
			Link:        req.Link(),
		}},
	})
	return err
}

// asProjectRun is ctx as the project req is in, outside whatever request
// scope set the rule off: the evaluator's carries the project and no
// capabilities.
func asProjectRun(ctx context.Context, req *types.ProjectRequest) context.Context {
	return scope.SetScopeToContext(projectrun.With(ctx, req.ProjectID), scope.Scope{TenantID: scope.GetScopeFromContext(ctx).TenantID})
}

// filesOn reports whether the version versionID names files requests, and
// whether they are tests there.
func (svc *projectRequest) filesOn(ctx context.Context, versionID uint64) (test, ok bool, err error) {
	p, err := loadProject(ctx, svc.store, versionID)
	if err != nil {
		return false, false, err
	}
	vv, err := loadRequestVersions(ctx, svc.store, p.RootProjectID())
	if err != nil {
		return false, false, err
	}
	test, ok = vv.raisesOn(p.ID)
	return test, ok, nil
}

// ruleScenario is the rule's scenario and the one AI system it is linked to
// (0 for none or several), each while it is the version's own and not
// deleted.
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
	if scn.SoleAiSystemID() == 0 {
		return scn.ID, 0, nil
	}

	sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, scn.SoleAiSystemID())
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
// who belong to the project; in-app, by email or both, as act says. An email
// that cannot be sent is logged and keeps no one else from being told.
func (svc *projectRequest) notifyFiled(ctx context.Context, p *types.Project, r *types.ProjectMonitoringRule, act types.ProjectMonitoringRuleAction, req *types.ProjectRequest) error {
	inApp := svc.notifications != nil && monitoringActionNotifies(act, monitoringNotifyApp)
	byEmail := monitoringActionNotifies(act, monitoringNotifyEmail)
	if !inApp && !byEmail {
		return nil
	}

	recipients, err := ruleActionRecipients(ctx, svc.store, p, act)
	if err != nil || len(recipients) == 0 {
		return err
	}

	title := fmt.Sprintf("%s · %s", req.Ref(), req.Title)
	description := act.Message
	if description == "" {
		description = fmt.Sprintf("Filed by the monitoring rule “%s”.", r.Name)
	}
	link := req.Link()

	ctx = asProjectRun(ctx, req)
	for _, userID := range recipients {
		if byEmail {
			if err := svc.mailFiled(ctx, userID, title, description, link); err != nil && svc.log != nil {
				svc.log.Error("could not email that a monitoring rule filed a request",
					zap.Uint64("requestID", req.ID), zap.Uint64("userID", userID), zap.Error(err))
			}
		}
		if !inApp {
			continue
		}
		_, err = svc.notifications.Create(ctx, &types.Notification{
			ProjectID: req.ProjectID,
			Kind:      types.NotificationKindSimple,
			Source:    types.NotificationSourceRequest,
			Recipient: userID,
			Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
				Title:       title,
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

// mailFiled emails userID that a rule filed a request, unless they are
// deleted, suspended or have no address.
func (svc *projectRequest) mailFiled(ctx context.Context, userID uint64, title, description, link string) error {
	u, err := store.LookupUserByID(ctx, svc.store, userID)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}
	if u.DeletedAt != nil || u.SuspendedAt != nil || u.Email == "" {
		return nil
	}

	var content strings.Builder
	payload := withSystemVariables(map[string]interface{}{
		"Headline":    title,
		"Description": description,
		"URL":         link,
	}, CurrentSettings)
	if err = ruleActionEmailContent.Execute(&content, payload); err != nil {
		return err
	}

	msg := mail.New()
	msg.SetAddressHeader("To", u.Email, u.Name)
	msg.SetHeader("Subject", title)
	msg.SetBody("text/html", content.String())
	return ruleActionMailSend(msg)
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
