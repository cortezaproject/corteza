package service

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// deskSettingsStore keeps the values a save writes, as the settings service
// would make them current.
type deskSettingsStore struct {
	current *types.AppSettings
	saved   types.SettingValueSet
}

func (s *deskSettingsStore) BulkSet(_ context.Context, vv types.SettingValueSet) error {
	s.saved = vv
	for _, v := range vv {
		var err error
		switch v.Name {
		case "desk.sla":
			err = json.Unmarshal(v.Value, &s.current.Desk.SLA)
		case "desk.queues":
			err = json.Unmarshal(v.Value, &s.current.Desk.Queues)
		case "desk.advisor":
			err = json.Unmarshal(v.Value, &s.current.Desk.Advisor)
		case "desk.approvals":
			err = json.Unmarshal(v.Value, &s.current.Desk.Approvals)
		case "desk.intake":
			err = json.Unmarshal(v.Value, &s.current.Desk.Intake)
		case "desk.change-log":
			err = json.Unmarshal(v.Value, &s.current.Desk.ChangeLog)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

type deskSettingsAC bool

func (ac deskSettingsAC) CanManageSettings(context.Context) bool { return bool(ac) }

// A save needs the settings permission and a reason; it logs each change
// with who made it and when, new targets apply to requests raised after it,
// and a new warning share moves the warning of every open request.
func TestDeskSettings_Update(t *testing.T) {
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	actor := nextID()
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(actor))

	defer func(cur *types.AppSettings, clock func() *time.Time) { CurrentSettings, now = cur, clock }(CurrentSettings, now)
	CurrentSettings = &types.AppSettings{}
	at := time.Now().Truncate(time.Second)
	now = func() *time.Time { v := at; return &v }

	kept := &deskSettingsStore{current: CurrentSettings}
	desk := &deskSettings{store: s, settings: kept, ac: deskSettingsAC(true), current: func() *types.AppSettings { return CurrentSettings }}
	requests := &projectRequest{store: s, ac: &requestAC{edit: true}}

	before, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "before", Priority: "high", Status: "in_progress"})
	require.NoError(t, err)
	require.Equal(t, at.Add(6*time.Hour), *before.SlaWarnAt, "75% of 8h")

	six := types.DeskSLASettings{Targets: map[string][2]int{"high": {30, 360}}, WarnPct: 50}
	_, err = desk.Update(ctx, DeskSettingsUpdate{SLA: six, Reason: "  "})
	require.Error(t, err, "a save says why")
	_, err = (&deskSettings{store: s, settings: kept, ac: deskSettingsAC(false), current: desk.current}).Update(ctx, DeskSettingsUpdate{SLA: six, Reason: "x"})
	require.Error(t, err, "a save needs the settings permission")
	_, err = desk.Update(ctx, DeskSettingsUpdate{SLA: types.DeskSLASettings{Targets: map[string][2]int{"high": {600, 60}}}, Reason: "x"})
	require.Error(t, err, "a first response is not due after the resolution")

	entry, err := desk.Update(ctx, DeskSettingsUpdate{
		SLA:    six,
		Queues: map[string]types.DeskQueueSettings{"first_line": {OwnerID: "42"}},
		Reason: "Aligned with the supplier contract",
	})
	require.NoError(t, err)
	require.Equal(t, actor, entry.By)
	require.Equal(t, at, entry.At)
	require.Equal(t, []types.DeskSettingChange{
		{Field: "sla.targets.high.resolve", Old: "480", New: "360"},
		{Field: "sla.warnPct", Old: "75", New: "50"},
		{Field: "queues.first_line.ownerID", Old: "", New: "42"},
	}, entry.Changes)
	require.Len(t, CurrentSettings.Desk.ChangeLog, 1)

	_, err = desk.Update(ctx, DeskSettingsUpdate{SLA: six, Queues: map[string]types.DeskQueueSettings{"first_line": {OwnerID: "42"}}, Reason: "again"})
	require.Error(t, err, "a save that changes nothing")

	// As stored: the search for those about to breach reads the column.
	kept1, err := store.LookupProjectRequestByID(ctx, s, before.ID)
	require.NoError(t, err)
	require.Equal(t, at.Add(8*time.Hour), kept1.ResolveBy.UTC().Local(), "an open request keeps its targets")
	require.Equal(t, at.Add(4*time.Hour), kept1.SlaWarnAt.Local(), "and warns at the new 50%")

	after, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "after", Priority: "high", Status: "in_progress"})
	require.NoError(t, err)
	require.Equal(t, 360, after.Meta.ResolveMins)
	require.Equal(t, at.Add(6*time.Hour), *after.ResolveBy)

	off := false
	CurrentSettings.Desk.SLA.PauseCustomer = &off
	waiting, err := requests.Update(ctx, &types.ProjectRequest{ID: after.ID, Title: "after", Status: "waiting_customer", Priority: "high", Source: "portal"})
	require.NoError(t, err)
	require.Nil(t, waiting.PausedAt, "a wait the desk does not pause for runs on")

	// Breaches escalate to a user, and naming one is logged.
	named := CurrentSettings.Desk.SLA
	named.EscalateTo = "424242"
	_, err = desk.Update(ctx, DeskSettingsUpdate{SLA: named, Queues: CurrentSettings.Desk.Queues, Reason: "x"})
	require.Error(t, err, "nobody by that ID")
	u := &types.User{ID: nextID(), Handle: "desk-escalate", Email: "desk-escalate@example.test", CreatedAt: time.Now()}
	require.NoError(t, store.CreateUser(ctx, s, u))
	named.EscalateTo = strconv.FormatUint(u.ID, 10)
	entry, err = desk.Update(ctx, DeskSettingsUpdate{SLA: named, Queues: CurrentSettings.Desk.Queues, Reason: "On call"})
	require.NoError(t, err)
	require.Equal(t, []types.DeskSettingChange{{Field: "sla.escalateTo", Old: "", New: named.EscalateTo}}, entry.Changes)
}

// The impact × urgency table: every cell a priority, each changed cell
// logged, and new requests prioritised by it while open ones keep theirs.
func TestDeskSettings_PriorityTable(t *testing.T) {
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID()))

	defer func(cur *types.AppSettings) { CurrentSettings = cur }(CurrentSettings)
	CurrentSettings = &types.AppSettings{}
	desk := &deskSettings{store: s, settings: &deskSettingsStore{current: CurrentSettings}, ac: deskSettingsAC(true), current: func() *types.AppSettings { return CurrentSettings }}
	requests := &projectRequest{store: s, ac: &requestAC{edit: true}}

	open, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "open", Meta: types.ProjectRequestMeta{Impact: "medium", Urgency: "medium"}})
	require.NoError(t, err)
	require.Equal(t, "medium", open.Priority, "P3 under the default table")

	bad := types.PriorityMatrix{{1, 2, 3}, {2, 5, 4}, {3, 4, 4}}
	_, err = desk.Update(ctx, DeskSettingsUpdate{SLA: types.DeskSLASettings{Matrix: &bad}, Reason: "x"})
	require.ErrorContains(t, err, "a priority from P1 to P4")

	steeper := types.DefaultPriorityMatrix
	steeper[1][1] = 2
	entry, err := desk.Update(ctx, DeskSettingsUpdate{SLA: types.DeskSLASettings{Matrix: &steeper}, Reason: "Medium × medium is urgent for us"})
	require.NoError(t, err)
	require.Equal(t, []types.DeskSettingChange{{Field: "sla.matrix.medium.medium", Old: "3", New: "2"}}, entry.Changes)

	after, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "after", Meta: types.ProjectRequestMeta{Impact: "medium", Urgency: "medium"}})
	require.NoError(t, err)
	require.Equal(t, "high", after.Priority, "a new request takes the new cell")

	upd := *open
	upd.Title = "open, renamed"
	kept, err := requests.Update(ctx, &upd)
	require.NoError(t, err)
	require.Equal(t, "medium", kept.Priority, "an open request keeps its priority")

	upd = *kept
	upd.Meta.Urgency = "high"
	moved, err := requests.Update(ctx, &upd)
	require.NoError(t, err)
	require.Equal(t, "high", moved.Priority, "until it is reclassified")
	require.Equal(t, 30, moved.Meta.RespondMins, "and its targets follow")
}

// The triage advisor is switched on with a reason like any desk change, on
// an active provider or the default; a save that sends no advisor keeps it.
func TestDeskSettings_Advisor(t *testing.T) {
	s := newTestWorkItemStore(t)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID()))
	provider := &types.LlmProvider{ID: nextID(), Provider: "stand-in", Status: "active"}
	require.NoError(t, store.CreateLlmProvider(ctx, s, provider))
	t.Cleanup(func() { _ = store.DeleteLlmProviderByID(ctx, s, provider.ID) })
	pid := strconv.FormatUint(provider.ID, 10)

	defer func(cur *types.AppSettings) { CurrentSettings = cur }(CurrentSettings)
	CurrentSettings = &types.AppSettings{}
	desk := &deskSettings{store: s, settings: &deskSettingsStore{current: CurrentSettings}, ac: deskSettingsAC(true), current: func() *types.AppSettings { return CurrentSettings }}
	save := func(adv *types.DeskAdvisorSettings) (*types.DeskChange, error) {
		return desk.Update(ctx, DeskSettingsUpdate{Advisor: adv, Reason: "Try the advisor"})
	}

	require.False(t, CurrentSettings.Desk.Advisor.On, "off until switched on")

	_, err := save(&types.DeskAdvisorSettings{On: true, ProviderID: strconv.FormatUint(nextID(), 10)})
	require.ErrorContains(t, err, "the triage advisor runs on an active LLM provider")
	_, err = save(&types.DeskAdvisorSettings{On: true, Model: "small"})
	require.ErrorContains(t, err, "pick the provider the advisor's model belongs to")

	entry, err := save(&types.DeskAdvisorSettings{On: true, ProviderID: pid, Model: " small "})
	require.NoError(t, err)
	require.Equal(t, []types.DeskSettingChange{
		{Field: "advisor.on", Old: "false", New: "true"},
		{Field: "advisor.providerID", Old: "", New: pid},
		{Field: "advisor.model", Old: "", New: "small"},
	}, entry.Changes)
	require.Equal(t, types.DeskAdvisorSettings{On: true, ProviderID: pid, Model: "small"}, CurrentSettings.Desk.Advisor)

	_, err = desk.Update(ctx, DeskSettingsUpdate{SLA: types.DeskSLASettings{WarnPct: 80}, Reason: "Warn later"})
	require.NoError(t, err)
	require.True(t, CurrentSettings.Desk.Advisor.On, "kept by a save that sends none")
}

// The approval decision targets are among the choices, kept when a save
// leaves them out, and every change is logged in days or hours.
func TestDeskSettings_Approvals(t *testing.T) {
	s := newTestWorkItemStore(t)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID()))

	defer func(cur *types.AppSettings) { CurrentSettings = cur }(CurrentSettings)
	CurrentSettings = &types.AppSettings{}
	kept := &deskSettingsStore{current: CurrentSettings}
	desk := &deskSettings{store: s, settings: kept, ac: deskSettingsAC(true), current: func() *types.AppSettings { return CurrentSettings }}

	_, err := desk.Update(ctx, DeskSettingsUpdate{Approvals: &types.DeskApprovalSettings{NormalDays: 7}, Reason: "x"})
	require.ErrorContains(t, err, "1, 2, 3, 5 or 10 days")
	_, err = desk.Update(ctx, DeskSettingsUpdate{Approvals: &types.DeskApprovalSettings{EmergencyHours: 3}, Reason: "x"})
	require.ErrorContains(t, err, "1, 2, 4 or 8 hours")
	_, err = desk.Update(ctx, DeskSettingsUpdate{Approvals: &types.DeskApprovalSettings{NormalDays: 3, EmergencyHours: 4}, Reason: "x"})
	require.Error(t, err, "the defaults spelled out change nothing")

	entry, err := desk.Update(ctx, DeskSettingsUpdate{Approvals: &types.DeskApprovalSettings{NormalDays: 5, EmergencyHours: 2}, Reason: "Releases go out weekly"})
	require.NoError(t, err)
	require.Equal(t, []types.DeskSettingChange{
		{Field: "approvals.normalDays", Old: "3", New: "5"},
		{Field: "approvals.emergencyHours", Old: "4", New: "2"},
	}, entry.Changes)
	require.Equal(t, types.DeskApprovalSettings{NormalDays: 5, EmergencyHours: 2}, CurrentSettings.Desk.Approvals)

	_, err = desk.Update(ctx, DeskSettingsUpdate{Queues: map[string]types.DeskQueueSettings{"first_line": {OwnerID: "42"}}, Reason: "owner"})
	require.NoError(t, err)
	require.Equal(t, types.DeskApprovalSettings{NormalDays: 5, EmergencyHours: 2}, CurrentSettings.Desk.Approvals, "a save without targets keeps them")
}
