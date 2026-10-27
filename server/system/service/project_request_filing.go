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
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/weburl"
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
// action does not keep the others from being filed. A rule of a version that
// is not Current files nothing: its firing stays on the rule as evidence.
// What filing logs is of origin monitoring, which no rule watches.
var fileMonitoringActions = func(ctx context.Context, r *types.ProjectMonitoringRule, firingID uint64) {
	if DefaultProjectRequest == nil || len(r.Meta.Actions) == 0 {
		return
	}
	ctx = actionlog.RequestOriginToContext(ctx, actionlog.RequestOrigin_Monitoring)
	if current, err := DefaultProjectRequest.onCurrentVersion(ctx, r.ProjectID); err != nil || !current {
		if err != nil && DefaultLogger != nil {
			DefaultLogger.Error("could not tell whether a monitoring rule's version is current",
				zap.Uint64("ruleID", r.ID), zap.Error(err))
		}
		return
	}
	for _, act := range r.Meta.Actions {
		if _, err := DefaultProjectRequest.FileFromRule(ctx, r, act, firingID); err != nil && DefaultLogger != nil {
			DefaultLogger.Error("could not file a monitoring rule action",
				zap.Uint64("ruleID", r.ID), zap.String("actionID", act.ID), zap.Error(err))
		}
	}
}

// FileFromRule files the request act describes on r's version, which must be
// Current, for the firing firingID names. The scenario is the rule's and the
// AI system the scenario's; the assignee is kept while they are a member, and
// the request filed assigned to them. It carries act's tags and falls due as
// long after filing as act says. It was raised by nobody. The people act names
// are told in-app, by email or both. It answers to no caller's access: a rule
// files on its own authority.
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
		if current, err := svc.onCurrentVersion(ctx, p.ID); err != nil {
			return err
		} else if !current {
			return ProjectRequestErrNotCurrentVersion()
		}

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
		new.Meta.Tags = slices.Clone(act.Tags)
		if due := monitoringActionDue(act); due > 0 {
			at := now().Add(due)
			new.DueAt = &at
		}

		normalizeProjectRequest(new)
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

	if err = svc.recordAction(ctx, aProps, ProjectRequestActionCreate, err); err != nil {
		return nil, err
	}

	if err := svc.notifyFiled(ctx, p, r, act, res); err != nil && svc.log != nil {
		svc.log.Error("could not tell everyone a monitoring rule filed a request",
			zap.Uint64("requestID", res.ID), zap.Error(err))
	}
	return res, nil
}

// onCurrentVersion reports whether versionID names its chain's Current
// version.
func (svc *projectRequest) onCurrentVersion(ctx context.Context, versionID uint64) (bool, error) {
	p, err := loadProject(ctx, svc.store, versionID)
	if err != nil {
		return false, err
	}
	vv, err := loadRequestVersions(ctx, svc.store, p.RootProjectID())
	if err != nil {
		return false, err
	}
	return vv.isCurrent(p.ID), nil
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
	link := weburl.ProjectRequest(req.RevisionID, req.Section(), req.ID)

	// Sent as the project's own, outside whatever request scope set the rule
	// off: the evaluator's carries the project and no capabilities.
	ctx = scope.SetScopeToContext(projectrun.With(ctx, req.ProjectID), scope.Scope{TenantID: scope.GetScopeFromContext(ctx).TenantID})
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
