package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// requestNotes keeps the notifications a request service sends, with the
// project the run was on; like the notification service, it refuses one sent
// in a project scope without the capability to write.
type requestNotes struct {
	sent []*types.Notification
	runs []uint64
}

func (n *requestNotes) Create(ctx context.Context, x *types.Notification) (*types.Notification, error) {
	if err := scope.RequireCapability(ctx, scope.CapWrite); err != nil {
		return nil, err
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
	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, AiSystemID: sys.ID, Title: "Unfair refusals", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))

	id := func(v uint64) string { return strconv.FormatUint(v, 10) }
	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: rev.ID, Name: "Bulk ticket deletion", RiskScenarioID: scn.ID,
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{{
			ID: "a1", Type: types.ProjectRequestIncident, Title: "Tickets deleted in bulk", Priority: "high",
			Fields:        map[string]string{"impact": "multiple_users", "product_area": "dropped"},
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
	require.Equal(t, []uint64{scn.ID, sys.ID}, []uint64{first.RiskScenarioID, first.AiSystemID}, "the rule's scenario and its system")
	require.Equal(t, map[string]string{"impact": "multiple_users"}, first.Meta.Fields, "a field the type lost is dropped")
	require.Equal(t, ana, first.AssigneeID)
	require.Zero(t, first.CreatedBy, "nobody raised it")

	require.Equal(t, []uint64{ana, ben, cid}, notes.to(), "members named and holding the roles, once each, and nobody else")
	n := notes.sent[0]
	require.Equal(t, types.NotificationKindSimple, n.Kind)
	require.Equal(t, "INC-0001 · Tickets deleted in bulk", n.Config.Simple.Title)
	require.Equal(t, "Check who deleted them.", n.Config.Simple.Description)
	require.Contains(t, n.Config.Simple.Link, "/projects/"+id(rev.ID)+"/manage/incidents?panel="+id(first.ID))
	require.Equal(t, []uint64{root.ID, root.ID, root.ID}, notes.runs, "sent as the project's own")

	// The next firing files another; once the assignee leaves it is filed
	// unassigned, and only those still holding the roles are told.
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

	// Filed by hand: no firing, and only by whoever may raise one.
	filer := nextID()
	ctx = a.SetIdentityToContext(ctx, a.Authenticated(filer))
	_, err = svc.FileRuleAction(ctx, rev.ID, rule.ID, "a1")
	requireErrMessage(t, err, "monitoring rule not found")
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))
	_, err = svc.FileRuleAction(ctx, rev.ID, rule.ID, "a1")
	requireErrMessage(t, err, "not allowed to raise this request")
	svc.ac = &requestAC{edit: true}
	_, err = svc.FileRuleAction(ctx, rev.ID, rule.ID, "nope")
	requireErrMessage(t, err, "monitoring rule action not found")
	_, err = svc.FileRuleAction(ctx, root.ID, rule.ID, "a1")
	requireErrMessage(t, err, "monitoring rule not found")
	byHand, err := svc.FileRuleAction(ctx, rev.ID, rule.ID, "a1")
	require.NoError(t, err)
	require.Equal(t, "INC-0003", byHand.Ref())
	require.Zero(t, byHand.FiringID)
	require.Equal(t, filer, byHand.CreatedBy, "raised by whoever filed it")
}

// A rule that fires files what its actions describe each time; one that
// cannot be filed leaves the others filed.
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
	require.Len(t, set, 4, "two actions filed on each of two firings")
	byFiring := map[uint64][]string{}
	for _, r := range set {
		byFiring[r.FiringID] = append(byFiring[r.FiringID], r.Title)
	}
	for _, f := range firings {
		require.ElementsMatch(t, []string{"Tickets deleted", "Bulk ticket deletion"}, byFiring[f.ID],
			"filed for the firing, an untitled action under the rule's name")
	}
}

func mustMemberRow(t *testing.T, s store.Storer, rootID, userID uint64) uint64 {
	t.Helper()
	rows, err := projectMemberRows(context.Background(), s, rootID, userID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	return rows[0].ID
}
