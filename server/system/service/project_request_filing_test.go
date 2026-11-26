package service

import (
	"context"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"
)

// requestNotes keeps the notifications a request service sends, with the
// project the run was on; like the notification service, it refuses one sent
// in a project scope without the capability to write.
type requestNotes struct {
	sent []*types.Notification
	runs []uint64
	// refuse is a recipient the bell refuses.
	refuse uint64
}

func (n *requestNotes) Create(ctx context.Context, x *types.Notification) (*types.Notification, error) {
	if err := scope.RequireCapability(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	if n.refuse != 0 && x.Recipient == n.refuse {
		return nil, fmt.Errorf("not allowed to notify %d", x.Recipient)
	}
	n.sent = append(n.sent, x)
	n.runs = append(n.runs, projectrun.From(ctx))
	return x, nil
}

func (n *requestNotes) to() []uint64 {
	out := make([]uint64, len(n.sent))
	for i, x := range n.sent {
		out[i] = x.Recipient
	}
	return out
}

// Each firing of a rule files one request per action on the rule's version:
// the rule's scenario and its AI system, the template's fields, and the
// assignee while they are a member. The members it names and the members of
// its roles are told once each, with a link to the request.
func TestProjectRequest_FiledByARule(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	member := func(role types.ProjectMemberRole) uint64 {
		id := nextID()
		require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: id, Role: role, CreatedAt: time.Now()}))
		return id
	}
	ana := member(types.ProjectMemberRoleGovernanceOwner)
	ben, cid := member(types.ProjectMemberRoleBuilder), member(types.ProjectMemberRoleBuilder)
	member(types.ProjectMemberRoleExecutiveAuthority)
	stranger := nextID()

	sys := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, sys))
	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Unfair refusals", Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{sys.ID}}, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))

	id := func(v uint64) string { return strconv.FormatUint(v, 10) }
	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Bulk ticket deletion", RiskScenarioID: scn.ID,
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{{
			ID: "a1", Type: types.ProjectRequestIncident, Title: "Tickets deleted in bulk", Impact: "medium", Urgency: "high",
			Fields:        map[string]string{"severity": "major", "product_area": "dropped"},
			AssigneeID:    id(ana),
			NotifyUserIDs: []string{id(ana), id(stranger)},
			NotifyRoles:   []string{"builder", "governance-owner", "organisation-owner"},
			Message:       "Check who deleted them.",
		}}},
	}

	notes := &requestNotes{}
	svc := &projectRequest{store: s, ac: &requestAC{}, notifications: notes}
	act := rule.Meta.Actions[0]

	// The evaluator fires as the service user, in the version's scope, with
	// no capabilities.
	evaluator := scope.SetScopeToContext(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), scope.Scope{ProjectID: rev.ID})

	firing := nextID()
	first, err := svc.FileFromRule(evaluator, rule, act, firing)
	require.NoError(t, err)
	require.Equal(t, "INC-0001", first.Ref())
	require.Equal(t, root.ID, first.ProjectID)
	require.Equal(t, rev.ID, first.RevisionID, "filed on the rule's version")
	require.Equal(t, []uint64{rule.ID, firing}, []uint64{first.RuleID, first.FiringID})
	require.Equal(t, []string{"Tickets deleted in bulk", "assigned", "high", "monitoring"},
		[]string{first.Title, first.Status, first.Priority, first.Source})
	require.Equal(t, "ai_behaviour", first.Queue, "routed to AI behaviour")
	require.True(t, first.Untriaged, "it waits in Triage")
	require.Equal(t, []uint64{scn.ID, sys.ID}, []uint64{first.RiskScenarioID, first.AiSystemID}, "the rule's scenario and its system")
	require.Equal(t, []string{"medium", "high"}, []string{first.Meta.Impact, first.Meta.Urgency})
	require.Equal(t, map[string]string{"severity": "major"}, first.Meta.Fields, "a field the type lost is dropped")
	require.Equal(t, ana, first.AssigneeID)
	require.Zero(t, first.CreatedBy, "nobody raised it")

	require.Equal(t, []uint64{ana, ben, cid}, notes.to(), "members named and holding the roles, once each, and nobody else")
	n := notes.sent[0]
	require.Equal(t, types.NotificationKindSimple, n.Kind)
	require.Equal(t, types.NotificationSourceRequest, n.Source)
	require.Equal(t, "INC-0001 · Tickets deleted in bulk", n.Config.Simple.Title)
	require.Equal(t, "Check who deleted them.", n.Config.Simple.Description)
	require.Contains(t, n.Config.Simple.Link, "/desk/incidents?project="+id(root.ID)+"&panel="+id(first.ID), "a live request opens in the Service Desk")
	require.Equal(t, []uint64{root.ID, root.ID, root.ID}, notes.runs, "sent as the project's own")

	// Once it is closed the next firing files another; with the assignee
	// gone it is filed unassigned, and only those still holding the roles are
	// told.
	first.Status = types.ProjectRequestStatusClosed
	require.NoError(t, store.UpdateProjectRequest(ctx, s, first))
	for _, u := range []uint64{ana, ben} {
		require.NoError(t, store.DeleteProjectMember(ctx, s, &types.ProjectMember{ID: mustMemberRow(t, s, root.ID, u)}))
	}
	notes.sent, notes.runs = nil, nil

	second, err := svc.FileFromRule(evaluator, rule, act, nextID())
	require.NoError(t, err)
	require.Equal(t, "INC-0002", second.Ref())
	require.Zero(t, second.AssigneeID, "an assignee who left")
	require.Equal(t, types.ProjectRequestStatusNew, second.Status)
	require.Equal(t, []uint64{cid}, notes.to(), "those who left are not told")
}

// A rule's action files its request with the action's tags and a due date
// counted from filing, and tells its people by email, in-app or both; a
// suspended member is told in-app but gets no email.
func TestProjectRequest_FiledByARuleWithTagsDueAndEmail(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	member := func(email string, suspended bool) uint64 {
		u := &types.User{ID: nextID(), Email: email, Name: email, CreatedAt: time.Now()}
		if suspended {
			u.SuspendedAt = &u.CreatedAt
		}
		require.NoError(t, store.CreateUser(ctx, s, u))
		require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: u.ID, Role: types.ProjectMemberRoleBuilder, CreatedAt: time.Now()}))
		return u.ID
	}
	ana := member("ana@local.dev", false)
	ben := member("ben@local.dev", true)

	var mails []*gomail.Message
	defer func(send func(*gomail.Message) error, clock func() *time.Time) {
		ruleActionMailSend, now = send, clock
	}(ruleActionMailSend, now)
	ruleActionMailSend = func(m *gomail.Message) error { mails = append(mails, m); return nil }
	at := time.Date(2026, 10, 27, 9, 0, 0, 0, time.UTC)
	now = func() *time.Time { return &at }

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Bulk ticket deletion",
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{{
			ID: "a1", Type: types.ProjectRequestIncident, Title: "Tickets deleted in bulk",
			Tags: []string{"ai-behaviour", "tickets"}, DueN: 3, DueUnit: "days",
			NotifyRoles: []string{"builder"}, NotifyBy: []string{"email"},
			Message: "Check who deleted them.",
		}}},
	}

	notes := &requestNotes{}
	svc := &projectRequest{store: s, ac: &requestAC{}, notifications: notes}
	evaluator := scope.SetScopeToContext(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), scope.Scope{ProjectID: rev.ID})

	req, err := svc.FileFromRule(evaluator, rule, rule.Meta.Actions[0], nextID())
	require.NoError(t, err)
	require.Equal(t, []string{"ai-behaviour", "tickets"}, req.Meta.Tags)
	require.NotNil(t, req.DueAt)
	require.Equal(t, at.Add(72*time.Hour), *req.DueAt, "due three days after it was filed")

	require.Empty(t, notes.sent, "email only: nobody is told in-app")
	require.Len(t, mails, 1, "the suspended member gets no email")
	require.Contains(t, mails[0].GetHeader("To")[0], "<ana@local.dev>")
	subject, err := new(mime.WordDecoder).DecodeHeader(mails[0].GetHeader("Subject")[0])
	require.NoError(t, err)
	require.Equal(t, "INC-0001 · Tickets deleted in bulk", subject)
	var raw strings.Builder
	_, err = mails[0].WriteTo(&raw)
	require.NoError(t, err)
	_, encoded, _ := strings.Cut(raw.String(), "\r\n\r\n")
	body, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(encoded)))
	require.NoError(t, err)
	require.Contains(t, string(body), "Check who deleted them.")
	require.Contains(t, string(body), "/desk/incidents?project=")
	require.Contains(t, string(body), "panel="+strconv.FormatUint(req.ID, 10))

	// Both channels: told in-app and by email; no channel named: in-app only.
	mails = nil
	act := rule.Meta.Actions[0]
	act.NotifyBy, act.DueN, act.DueUnit, act.EveryFiring = []string{"app", "email"}, 0, "", true
	second, err := svc.FileFromRule(evaluator, rule, act, nextID())
	require.NoError(t, err)
	require.Nil(t, second.DueAt, "no due date")
	require.Equal(t, []uint64{ana, ben}, notes.to(), "in-app reaches a suspended member too")
	require.Len(t, mails, 1)

	mails, notes.sent = nil, nil
	act.NotifyBy = nil
	_, err = svc.FileFromRule(evaluator, rule, act, nextID())
	require.NoError(t, err)
	require.Equal(t, []uint64{ana, ben}, notes.to())
	require.Empty(t, mails)
}

// A rule's backlog action is filed under the request its parent action filed
// by the same firing, wherever it stands among the actions, and blocks that
// parent unless it is optional; one with no parent is filed nowhere. A firing
// while the backlog item is open is added to it only under the same parent.
func TestMonitoringFiring_FilesBacklogUnderItsParent(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Bulk ticket deletion", Status: "active", Pattern: "single", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{
			{ID: "b1", Type: types.ProjectRequestBacklog, Title: "Guard bulk deletes", ParentActionID: "a1"},
			{ID: "a1", Type: types.ProjectRequestIncident, Title: "Tickets deleted"},
			{ID: "b2", Type: types.ProjectRequestBacklog, Title: "Orphan"},
			{ID: "b3", Type: types.ProjectRequestBacklog, Title: "Review the logs", ParentActionID: "a1", Optional: true},
		}},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))

	was := DefaultProjectRequest
	DefaultProjectRequest = &projectRequest{store: s, ac: &requestAC{}}
	t.Cleanup(func() { DefaultProjectRequest = was })

	rules := &projectMonitoringRule{store: s, ac: &mrReadAC{read: true}, actionlog: &mrLog{}}
	fire := func() {
		rules.fired(ctx, rule, []types.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: nextID(), At: time.Now()}})
	}
	filed := func() map[string]*types.ProjectRequest {
		set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{RuleID: rule.ID})
		require.NoError(t, err)
		out := map[string]*types.ProjectRequest{}
		for _, r := range set {
			out[r.Ref()] = r
		}
		return out
	}

	fire()
	got := filed()
	require.Len(t, got, 3, "the orphan is filed nowhere")
	inc, guard, review := got["INC-0001"], got["BLG-0001"], got["BLG-0002"]
	require.NotNil(t, inc)
	require.Equal(t, []string{"Guard bulk deletes", "Review the logs"}, []string{guard.Title, review.Title})
	require.Equal(t, []uint64{inc.ID, inc.ID}, []uint64{guard.ParentID, review.ParentID}, "under the incident the firing filed")
	require.Equal(t, []bool{true, false}, []bool{guard.Meta.BlocksParent, review.Meta.BlocksParent}, "required unless optional")
	require.Zero(t, inc.ParentID)

	fire()
	got = filed()
	require.Len(t, got, 3, "a second firing is added to all three")
	for _, r := range got {
		require.Equal(t, 1, r.Meta.Repeats, r.Ref())
	}

	// Once the incident and its required item are closed, the next firing
	// files a new incident; the optional item still open belongs to the
	// closed one, so both items are filed again under the new incident.
	for _, r := range []*types.ProjectRequest{inc, got["BLG-0001"]} {
		r = got[r.Ref()]
		r.Status = types.ProjectRequestStatusClosed
		require.NoError(t, store.UpdateProjectRequest(ctx, s, r))
	}
	fire()
	got = filed()
	require.Len(t, got, 6)
	next := got["INC-0002"]
	require.NotNil(t, next)
	require.Equal(t, []uint64{next.ID, next.ID}, []uint64{got["BLG-0003"].ParentID, got["BLG-0004"].ParentID})
	require.Equal(t, 1, got["BLG-0002"].Meta.Repeats, "the closed incident's item takes no more firings")
}

// A rule that fires files what its actions describe; one that cannot be
// filed leaves the others filed, and a firing while they are open is added to
// them.
func TestMonitoringFiring_FilesItsActions(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Bulk ticket deletion", Status: "active", Pattern: "single", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{
			{ID: "a1", Type: types.ProjectRequestIncident, Title: "Tickets deleted"},
			{ID: "a2", Type: "bug", Title: "never filed"},
			{ID: "a3", Type: types.ProjectRequestIncident},
		}},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))

	was := DefaultProjectRequest
	DefaultProjectRequest = &projectRequest{store: s, ac: &requestAC{}}
	t.Cleanup(func() { DefaultProjectRequest = was })

	rules := &projectMonitoringRule{store: s, ac: &mrReadAC{read: true}, actionlog: &mrLog{}}
	at := time.Now()
	for range 2 {
		rules.fired(ctx, rule, []types.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: nextID(), At: at}})
	}

	firings, err := rules.Firings(ctx, rule.ID, 0)
	require.NoError(t, err)
	require.Len(t, firings, 2)

	set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{RuleID: rule.ID})
	require.NoError(t, err)
	require.Len(t, set, 2, "two actions filed once")
	first := firings[len(firings)-1]
	var titles []string
	for _, r := range set {
		titles = append(titles, r.Title)
		require.Equal(t, first.ID, r.FiringID, "filed for the first firing")
		require.Equal(t, 1, r.Meta.Repeats, "the second firing is added to it")
	}
	require.ElementsMatch(t, []string{"Tickets deleted", "Bulk ticket deletion"}, titles, "an untitled action under the rule's name")
}

// While a request a rule action filed is open, the rule firing again adds to
// it rather than filing another: the firing is counted and logged on it, a
// save keeps the count, and only its assignee is told, while it has one. A
// rule of another version with the same action adds to it too. Once it is
// closed the next firing files a new one, and an action that files on every
// firing always does.
func TestProjectRequest_RepeatFiringsFold(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	member := func(role types.ProjectMemberRole) uint64 {
		u := &types.User{ID: nextID(), Handle: "u" + strconv.FormatUint(nextID(), 10), CreatedAt: time.Now()}
		require.NoError(t, store.CreateUser(ctx, s, u))
		require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: u.ID, Role: role, CreatedAt: time.Now()}))
		return u.ID
	}
	ana, ben := member(types.ProjectMemberRoleGovernanceOwner), member(types.ProjectMemberRoleBuilder)

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Bulk ticket deletion",
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{{
			ID: strconv.FormatUint(nextID(), 10), Type: types.ProjectRequestIncident, Title: "Tickets deleted in bulk",
			AssigneeID: strconv.FormatUint(ana, 10), NotifyRoles: []string{"builder"},
		}}},
	}
	act := rule.Meta.Actions[0]

	notes := &requestNotes{}
	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}, notifications: notes, actionlog: log}
	evaluator := scope.SetScopeToContext(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), scope.Scope{ProjectID: rev.ID})

	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	firing := func(r *types.ProjectMonitoringRule, events int) uint64 {
		at = at.Add(time.Minute)
		f := &types.ProjectMonitoringRuleFiring{ID: nextID(), RuleID: r.ID, FiredAt: at, Events: events}
		require.NoError(t, store.CreateProjectMonitoringRuleFiring(ctx, s, f))
		return f.ID
	}
	filed := func() []*types.ProjectRequest {
		set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{ProjectID: root.ID})
		require.NoError(t, err)
		return set
	}

	first, err := svc.FileFromRule(evaluator, rule, act, firing(rule, 1))
	require.NoError(t, err)
	require.Equal(t, act.ID, first.Meta.ActionID)
	require.Equal(t, []uint64{ben}, notes.to(), "the role it names")

	notes.sent = nil
	again := firing(rule, 3)
	got, err := svc.FileFromRule(evaluator, rule, act, again)
	require.NoError(t, err)
	require.Equal(t, first.ID, got.ID, "added to the open request")
	require.Len(t, filed(), 1, "nothing new filed")
	stored, err := store.LookupProjectRequestByID(ctx, s, first.ID)
	require.NoError(t, err)
	require.Equal(t, 1, stored.Meta.Repeats)
	require.True(t, at.Equal(*stored.Meta.LastFiredAt), "last fired when the firing was")
	require.Equal(t, []uint64{ana}, notes.to(), "only the assignee is told again")
	require.Contains(t, notes.sent[0].Config.Simple.Description, "fired again")
	require.Equal(t, types.NotificationSourceRequest, notes.sent[0].Source)

	tl, err := svc.Timeline(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, "refired", tl.Entries[0].Event)
	require.Equal(t, []string{strconv.FormatUint(rule.ID, 10), strconv.FormatUint(rev.ID, 10), strconv.FormatUint(again, 10)},
		[]string{tl.Entries[0].RuleID, tl.Entries[0].RuleVersionID, tl.Entries[0].FiringID})
	require.Equal(t, 3, tl.Entries[0].Events)

	// A save, which sends no rule fields, keeps them.
	stored.Meta.ActionID, stored.Meta.Repeats, stored.Meta.LastFiredAt = "", 0, nil
	stored.AssigneeID, stored.Status = 0, types.ProjectRequestStatusNew
	_, err = svc.Update(a.SetIdentityToContext(ctx, a.Authenticated(ana)), stored)
	require.NoError(t, err)

	// The same action on another version's rule; unassigned, nobody is told.
	notes.sent = nil
	copied := &types.ProjectMonitoringRule{ID: nextID(), ProjectID: rev.ID, Name: rule.Name, Meta: rule.Meta}
	_, err = svc.FileFromRule(evaluator, copied, act, firing(copied, 1))
	require.NoError(t, err)
	stored, err = store.LookupProjectRequestByID(ctx, s, first.ID)
	require.NoError(t, err)
	require.Equal(t, []any{act.ID, 2}, []any{stored.Meta.ActionID, stored.Meta.Repeats}, "kept through the save and added to")
	require.Empty(t, notes.sent)

	stored.Status = types.ProjectRequestStatusClosed
	require.NoError(t, store.UpdateProjectRequest(ctx, s, stored))
	next, err := svc.FileFromRule(evaluator, rule, act, firing(rule, 1))
	require.NoError(t, err)
	require.Equal(t, "INC-0002", next.Ref(), "a closed request is not added to")

	act.EveryFiring = true
	third, err := svc.FileFromRule(evaluator, rule, act, firing(rule, 1))
	require.NoError(t, err)
	require.Equal(t, "INC-0003", third.Ref(), "filed on every firing")
	require.Len(t, filed(), 3)
}

func mustMemberRow(t *testing.T, s store.Storer, rootID, userID uint64) uint64 {
	t.Helper()
	rows, err := projectMemberRows(context.Background(), s, rootID, userID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	return rows[0].ID
}

// originLog keeps the origin each logged action was recorded under, the way
// the action log service stamps it.
type originLog struct {
	mrLog
	origins []string
}

func (l *originLog) Record(ctx context.Context, a *actionlog.Action) {
	l.origins = append(l.origins, actionlog.RequestOriginFromContext(ctx))
	l.mrLog.Record(ctx, a)
}

// What a fired rule files is logged as of origin monitoring, and no rule is
// set off by it: a rule watching requests filed does not feed itself.
func TestMonitoringFiring_SetsOffNoRule(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)

	created := "system:project-request.create"
	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Requests raised", Status: "active", Pattern: "single", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{
			Steps:   []types.ProjectMonitoringRuleStep{{Event: created}},
			Actions: []types.ProjectMonitoringRuleAction{{ID: "a1", Type: types.ProjectRequestTask, Title: "Look at it"}},
		},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))

	log := &originLog{}
	was := DefaultProjectRequest
	DefaultProjectRequest = &projectRequest{store: s, ac: &requestAC{}, actionlog: log}
	t.Cleanup(func() { DefaultProjectRequest = was })

	rules := &projectMonitoringRule{store: s, ac: &mrReadAC{read: true}, actionlog: &mrLog{}}
	rules.fired(ctx, rule, []types.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: nextID(), At: time.Now()}})
	require.Equal(t, []string{actionlog.RequestOrigin_Monitoring}, log.origins, "the filing is logged as the rule's")

	e := &monitoringEvaluator{store: s, log: zap.NewNop(), now: time.Now, queue: make(chan *actionlog.Action, 8)}
	require.NoError(t, e.reload(ctx))
	raised := func(origin string) *actionlog.Action {
		return &actionlog.Action{
			ID: nextID(), Timestamp: time.Now(), Event: created, Action: "create", RequestOrigin: origin,
			ResourceRevisionID: rev.ID, Severity: actionlog.Notice,
		}
	}
	e.Listen(raised(actionlog.RequestOrigin_Monitoring))
	require.Empty(t, e.queue, "what a rule filed sets off no rule")
	e.Listen(raised(actionlog.RequestOrigin_API_REST))
	require.Len(t, e.queue, 1, "a request raised by hand does")
}
