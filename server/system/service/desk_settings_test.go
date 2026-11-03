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
