package service

import (
	"context"
	"strings"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A request logged from an intake channel came in at the desk and says who
// asked; a live-contact channel is its first response. An end-user requester
// keeps their details in the end-user register, and who asked stays as it was
// logged when the request is saved again.
func TestProjectRequest_LoggedFromAChannel(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	defer func(cur *types.AppSettings) { CurrentSettings = cur }(CurrentSettings)
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Desk.Intake.Channels = append(types.DefaultDeskChannels(), types.DeskChannel{ID: "fax", Name: "Fax"})

	raise := func(r types.ProjectRequest) (*types.ProjectRequest, error) {
		r.ProjectID, r.Type, r.Title = rev.ID, types.ProjectRequestIncident, "Driver app won't log in"
		return svc.Create(ctx, &r)
	}

	phone, err := raise(types.ProjectRequest{Channel: "phone", RequesterName: " Ana Novak ", RequesterContact: " +386 1 234 5678 "})
	require.NoError(t, err)
	require.Equal(t, "desk", phone.Source, "logged at the desk")
	require.Equal(t, []string{"phone", "Ana Novak", "+386 1 234 5678"}, []string{phone.Channel, phone.RequesterName, phone.RequesterContact})
	require.NotNil(t, phone.RespondedAt, "a phone call is its first response")
	require.Equal(t, phone.CreatedAt, *phone.RespondedAt)

	mail, err := raise(types.ProjectRequest{Channel: "email", RequesterName: "Ana Novak"})
	require.NoError(t, err)
	require.Nil(t, mail.RespondedAt, "an email still waits for its first response")
	require.NotNil(t, mail.RespondBy)

	_, err = raise(types.ProjectRequest{Channel: "pigeon", RequesterName: "Ana"})
	requireErrMessage(t, err, "the channel is not one of the desk's enabled intake channels")
	_, err = raise(types.ProjectRequest{Channel: "fax", RequesterName: "Ana"})
	requireErrMessage(t, err, "the channel is not one of the desk's enabled intake channels")
	_, err = raise(types.ProjectRequest{Channel: "phone", RequesterName: "  "})
	requireErrMessage(t, err, "a request logged from a channel says who asked: an end-user of the project, or a name")

	stranger := nextID()
	_, err = raise(types.ProjectRequest{Channel: "phone", RequesterID: stranger})
	requireErrMessage(t, err, "the requester is not an end-user of this project")

	endUser := nextID()
	require.NoError(t, store.CreateProjectEndUser(ctx, s, &types.ProjectEndUser{ID: nextID(), ProjectID: root.ID, UserID: endUser}))
	linked, err := raise(types.ProjectRequest{Channel: "walk_in", RequesterID: endUser, RequesterName: "typed anyway", RequesterContact: "x@example.com"})
	require.NoError(t, err)
	require.Equal(t, endUser, linked.RequesterID)
	require.Empty(t, linked.RequesterName+linked.RequesterContact, "an end-user's details stay in the end-user register")

	portal, err := raise(types.ProjectRequest{RequesterName: "Ana", RequesterContact: "ana@example.com"})
	require.NoError(t, err)
	require.Equal(t, "portal", portal.Source)
	require.Empty(t, portal.RequesterName+portal.RequesterContact, "who asked goes with a channel")

	again := phone.Clone()
	again.Title, again.RequesterName, again.RequesterContact, again.Channel, again.Source = "Driver app won't log in on Android", "", "", "", "portal"
	saved, err := svc.Update(ctx, again)
	require.NoError(t, err)
	require.Equal(t, []string{"phone", "Ana Novak", "+386 1 234 5678", "desk"}, []string{saved.Channel, saved.RequesterName, saved.RequesterContact, saved.Source})

	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{ProjectID: rev.ID, Channel: "phone"})
	require.NoError(t, err)
	require.Len(t, set, 1, "listed by the channel it came in by")
}

// The triage advisor reads a request without the name and contact of who asked.
func TestProjectRequest_AdviceLeavesOutTheRequester(t *testing.T) {
	svc := &projectRequest{}
	q := svc.adviceQuestion(context.Background(), &types.ProjectRequest{
		Type: types.ProjectRequestIncident, Title: "Login fails", Description: "Since this morning.",
		Source: "desk", Channel: "phone", RequesterName: "Ana Novak", RequesterContact: "ana@example.com",
	}, nil)
	require.Contains(t, q, "Login fails")
	for _, personal := range []string{"Ana Novak", "ana@example.com"} {
		require.False(t, strings.Contains(q, personal), "the advisor reads %q", personal)
	}
}

// Intake channels: each needs a name, no name twice, one at least enabled,
// and one a request came in by can be switched off but not removed; a new one
// gets an ID from its name, and every change is logged.
func TestDeskSettings_Intake(t *testing.T) {
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID()))

	defer func(cur *types.AppSettings, clock func() *time.Time) { CurrentSettings, now = cur, clock }(CurrentSettings, now)
	CurrentSettings = &types.AppSettings{}
	kept := &deskSettingsStore{current: CurrentSettings}
	desk := &deskSettings{store: s, settings: kept, ac: deskSettingsAC(true), current: func() *types.AppSettings { return CurrentSettings }}
	requests := &projectRequest{store: s, ac: &requestAC{edit: true}}

	save := func(cc ...types.DeskChannel) (*types.DeskChange, error) {
		return desk.Update(ctx, DeskSettingsUpdate{SLA: CurrentSettings.Desk.SLA, Intake: &types.DeskIntakeSettings{Channels: cc}, Reason: "intake"})
	}
	ch := func(id, name string, on, live bool) types.DeskChannel {
		return types.DeskChannel{ID: id, Name: name, Enabled: on, LiveContact: live}
	}
	phone, walk, mail, chat := ch("phone", "Phone call", true, true), ch("walk_in", "Walk-in", true, true), ch("email", "Email", true, false), ch("chat", "Chat", true, false)

	_, err := save(ch("phone", "Phone call", false, true), ch("email", "Email", false, false))
	requireErrMessage(t, err, "keep at least one intake channel enabled")
	_, err = save(phone, ch("", "phone CALL", true, false))
	requireErrMessage(t, err, "two intake channels have the same name")
	_, err = save(phone, ch("x", " ", true, false))
	requireErrMessage(t, err, "every intake channel needs a name")

	entry, err := save(phone, walk, mail, chat, ch("", "Microsoft Teams", true, false), ch("", "Letter", true, false))
	require.NoError(t, err)
	require.Equal(t, []types.DeskSettingChange{
		{Field: "intake.microsoft_teams", New: "Microsoft Teams"},
		{Field: "intake.letter", New: "Letter"},
	}, entry.Changes)
	require.Equal(t, "microsoft_teams", CurrentSettings.Desk.Intake.Channels[4].ID)

	_, err = requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Channel: "chat", RequesterName: "Ana"})
	require.NoError(t, err)

	_, err = save(phone, walk, mail, ch("microsoft_teams", "Teams", true, false), ch("letter", "Letter", true, false))
	requireErrMessage(t, err, `the intake channel "Chat" has requests received by it, so it can be disabled but not removed`)

	entry, err = save(phone, walk, mail, ch("chat", "Chat", false, false), ch("microsoft_teams", "Teams", true, true))
	require.NoError(t, err)
	require.Equal(t, []types.DeskSettingChange{
		{Field: "intake.chat.enabled", Old: "on", New: "off"},
		{Field: "intake.microsoft_teams.name", Old: "Microsoft Teams", New: "Teams"},
		{Field: "intake.microsoft_teams.liveContact", Old: "off", New: "on"},
		{Field: "intake.letter", Old: "Letter"},
	}, entry.Changes, "the unused Letter channel is removed")
}
