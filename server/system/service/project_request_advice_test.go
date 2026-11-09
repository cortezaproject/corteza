package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/store"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// adviceFixture is a project chain with one member, an LLM provider its
// version permits, the advisor switched on and a stand-in for the model that
// answers what the test sets and keeps what it was asked.
type adviceFixture struct {
	svc      *projectRequest
	s        store.Storer
	as       context.Context
	rev      *types.Project
	member   *types.User
	provider *types.LlmProvider
	answer   string
	fail     error
	asked    []agenticRuntime.ChatRequest
}

func newAdviceFixture(t *testing.T) *adviceFixture {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	f := &adviceFixture{s: s, rev: rev}

	f.provider = &types.LlmProvider{ID: nextID(), Provider: "stand-in", Status: "active"}
	require.NoError(t, store.CreateLlmProvider(ctx, s, f.provider))
	t.Cleanup(func() { _ = store.DeleteLlmProviderByID(ctx, s, f.provider.ID) })
	rev.Config.ResourceManagement.AI = &types.ProjectAIProviders{Providers: []string{strconv.FormatUint(f.provider.ID, 10)}}
	require.NoError(t, store.UpdateProject(ctx, s, rev))

	f.member = &types.User{ID: nextID(), Name: "Kai Tan", CreatedAt: time.Now()}
	f.member.Handle = "advice-" + strconv.FormatUint(f.member.ID, 10)
	f.member.Email = f.member.Handle + "@example.test"
	require.NoError(t, store.CreateUser(ctx, s, f.member))
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: f.member.ID, Role: types.ProjectMemberRoleBuilder, CreatedAt: time.Now()}))

	defer func(cur *types.AppSettings) { t.Cleanup(func() { CurrentSettings = cur }) }(CurrentSettings)
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Desk.Advisor = types.DeskAdvisorSettings{On: true, ProviderID: strconv.FormatUint(f.provider.ID, 10), Model: "small"}

	chat, async, usage := adviceChat, goAdvise, DefaultLlmUsage
	t.Cleanup(func() { adviceChat, goAdvise, DefaultLlmUsage = chat, async, usage })
	DefaultLlmUsage = &llmUsage{store: s, now: time.Now}
	goAdvise = func(run func()) { run() }
	adviceChat = func(_ context.Context, req agenticRuntime.ChatRequest) (*agenticRuntime.LLMResponse, error) {
		f.asked = append(f.asked, req)
		if f.fail != nil {
			return nil, f.fail
		}
		return &agenticRuntime.LLMResponse{Text: f.answer, Model: "small-2", ProviderID: f.provider.ID, Usage: agenticRuntime.Usage{InputTokens: 120, OutputTokens: 40}}, nil
	}

	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	f.svc = &projectRequest{store: s, ac: &requestAC{edit: true}, actionlog: log}
	f.as = a.SetIdentityToContext(ctx, a.Authenticated(f.member.ID))
	return f
}

func (f *adviceFixture) raise(t *testing.T, untriaged bool) *types.ProjectRequest {
	r, err := f.svc.Create(f.as, &types.ProjectRequest{
		ProjectID: f.rev.ID, Type: types.ProjectRequestIncident, Title: "Uploads fail in every region",
		Description: "Every document upload returns 502.", Untriaged: untriaged,
		Meta: types.ProjectRequestMeta{Fields: map[string]string{"environment": "production"}},
	})
	require.NoError(t, err)
	stored, err := store.LookupProjectRequestByID(context.Background(), f.s, r.ID)
	require.NoError(t, err)
	return stored
}

// A request filed awaiting triage is read to the model with its type's queues
// and the project's people, and gets what the model recommends, the priority
// through the desk's table; the call is recorded against its project.
func TestProjectRequest_Advice(t *testing.T) {
	f := newAdviceFixture(t)
	f.answer = "Here you go:\n```json\n" + `{"queue":"first_line","impact":"High","urgency":"high","assignee":"` +
		strconv.FormatUint(f.member.ID, 10) + `","why":"Every upload fails, so onboarding has stopped."}` + "\n```"

	r := f.raise(t, true)
	require.Len(t, f.asked, 1)
	q := f.asked[0]
	require.Equal(t, f.provider.ID, q.Config.ProviderID)
	require.Equal(t, "small", q.Config.Model, "the model the desk picked")
	asked := q.History[0].Content
	for _, want := range []string{"Uploads fail in every region", "Every document upload returns 502.", "environment: production",
		"Queues: first_line, ai_behaviour, problems", strconv.FormatUint(f.member.ID, 10) + ": Kai Tan (builder)"} {
		require.Contains(t, asked, want)
	}

	adv := r.Meta.Advice
	require.NotNil(t, adv)
	require.Equal(t, []string{"first_line", "high", "high", "critical", "small-2", ""}, []string{adv.Queue, adv.Impact, adv.Urgency, adv.Priority, adv.Model, adv.Error})
	require.Equal(t, f.member.ID, adv.AssigneeID)
	require.Equal(t, "Every upload fails, so onboarding has stopped.", adv.Why)
	require.True(t, r.Untriaged, "nothing is applied before a person accepts it")
	require.Equal(t, "medium", r.Priority)

	usage, _, err := store.SearchLlmUsages(context.Background(), f.s, types.LlmUsageFilter{LlmProviderID: f.provider.ID})
	require.NoError(t, err)
	require.Len(t, usage, 1)
	require.Equal(t, r.ProjectID, usage[0].ProjectID)
	require.Equal(t, []any{types.LlmUsageKindTriage, 120, 40}, []any{usage[0].Kind, usage[0].InputTokens, usage[0].OutputTokens})

	// Accepted in bulk, it is worked as recommended.
	set, err := f.svc.Triage(f.as, f.rev.ID, []uint64{r.ID}, true)
	require.NoError(t, err)
	got := set[0]
	require.Equal(t, []string{"first_line", "high", "high", "critical", "assigned"}, []string{got.Queue, got.Meta.Impact, got.Meta.Urgency, got.Priority, got.Status})
	require.Equal(t, f.member.ID, got.AssigneeID)
	require.False(t, got.Untriaged)

	// A save keeps the advice, and the reason a person gives.
	got.Meta.TriageReason = "  Only one region is affected after all.  "
	got.Meta.Advice = nil
	saved, err := f.svc.Update(f.as, got)
	require.NoError(t, err)
	require.NotNil(t, saved.Meta.Advice)
	require.Equal(t, "Only one region is affected after all.", saved.Meta.TriageReason)
	saved.Meta.TriageReason = ""
	saved, err = f.svc.Update(f.as, saved)
	require.NoError(t, err)
	require.Equal(t, "Only one region is affected after all.", saved.Meta.TriageReason, "kept when none is sent")
}

// The advisor asks nothing while it is off, nor about a request raised on the
// desk; without a provider it may use it says why, and an answer naming what
// is not on offer counts as none.
func TestProjectRequest_AdviceRefused(t *testing.T) {
	f := newAdviceFixture(t)
	f.answer = `{"queue":"first_line","impact":"low","urgency":"low","assignee":"","why":"One person."}`

	CurrentSettings.Desk.Advisor.On = false
	require.Nil(t, f.raise(t, true).Meta.Advice)
	CurrentSettings.Desk.Advisor.On = true
	require.Nil(t, f.raise(t, false).Meta.Advice, "classified as raised")
	require.Empty(t, f.asked)

	f.rev.Config.ResourceManagement.AI = nil
	require.NoError(t, store.UpdateProject(context.Background(), f.s, f.rev))
	r := f.raise(t, true)
	require.Equal(t, types.ProjectRequestAdviceNotPermitted, r.Meta.Advice.Error)
	require.Empty(t, f.asked, "nothing is sent to a provider the project does not permit")

	CurrentSettings.Desk.Advisor.ProviderID = strconv.FormatUint(nextID(), 10)
	require.Equal(t, types.ProjectRequestAdviceNoProvider, f.raise(t, true).Meta.Advice.Error)

	f.rev.Config.ResourceManagement.AI = &types.ProjectAIProviders{Providers: []string{strconv.FormatUint(f.provider.ID, 10)}}
	require.NoError(t, store.UpdateProject(context.Background(), f.s, f.rev))
	CurrentSettings.Desk.Advisor.ProviderID = strconv.FormatUint(f.provider.ID, 10)
	for name, answer := range map[string]string{
		"no JSON":             "Probably the first line.",
		"a queue of no kind":  `{"queue":"features","impact":"low","urgency":"low"}`,
		"a level of none":     `{"queue":"first_line","impact":"huge","urgency":"low"}`,
		"a person not listed": `{"queue":"first_line","impact":"low","urgency":"low","assignee":"42"}`,
	} {
		f.answer = answer
		adv := f.raise(t, true).Meta.Advice
		require.Equal(t, types.ProjectRequestAdviceUnusable, adv.Error, name)
		require.Empty(t, adv.Queue, name)
	}

	f.fail = errors.New("timed out")
	r = f.raise(t, true)
	require.Equal(t, types.ProjectRequestAdviceFailed, r.Meta.Advice.Error)

	// Asked again, it recommends; once triaged, it is not asked.
	f.fail, f.answer = nil, `{"queue":"problems","impact":"medium","urgency":"low","why":"Recurring."}`
	again, err := f.svc.Advise(f.as, r.ID)
	require.NoError(t, err)
	require.Equal(t, "problems", again.Meta.Advice.Queue)
	_, err = f.svc.Triage(f.as, f.rev.ID, []uint64{r.ID}, false)
	require.NoError(t, err)
	_, err = f.svc.Advise(f.as, r.ID)
	requireErrMessage(t, err, "this request is not awaiting triage")
	CurrentSettings.Desk.Advisor.On = false
	_, err = f.svc.Advise(f.as, f.raise(t, true).ID)
	requireErrMessage(t, err, "the triage advisor is switched off in the desk settings")
}

// The advisor runs on the default provider when the desk names none.
func TestProjectRequest_AdviceOnTheDefaultProvider(t *testing.T) {
	f := newAdviceFixture(t)
	f.answer = `{"queue":"first_line","impact":"low","urgency":"low"}`
	f.provider.Config.Default = true
	require.NoError(t, store.UpdateLlmProvider(context.Background(), f.s, f.provider))
	CurrentSettings.Desk.Advisor = types.DeskAdvisorSettings{On: true}

	adv := f.raise(t, true).Meta.Advice
	require.Empty(t, adv.Error)
	require.Equal(t, f.provider.ID, f.asked[0].Config.ProviderID)
	require.Empty(t, f.asked[0].Config.Model, "the provider's own model")
}

// A privacy request goes to the model only when the desk lets the advisor
// read privacy requests, and then without who it is about or how to reach
// them; a member is named to the model by name or handle, never by email.
func TestProjectRequest_AdvicePrivacy(t *testing.T) {
	f := newAdviceFixture(t)
	f.answer = `{"queue":"subject_access","impact":"low","urgency":"medium","why":"One person's access request."}`
	f.svc.ac = &requestAC{edit: true, areas: []string{"manage.privacy"}}
	raise := func() *types.ProjectRequest {
		r, err := f.svc.Create(f.as, &types.ProjectRequest{
			ProjectID: f.rev.ID, Type: types.ProjectRequestPrivacy, Title: "Copy of my data", Untriaged: true,
			Meta: types.ProjectRequestMeta{Fields: map[string]string{
				"privacy_request_type": "access", "legal_regime": "gdpr",
				"data_subject_name": "Ana Novak", "contact_method": "ana.novak@example.test",
			}},
		})
		require.NoError(t, err)
		stored, err := store.LookupProjectRequestByID(context.Background(), f.s, r.ID)
		require.NoError(t, err)
		return stored
	}

	require.Equal(t, types.ProjectRequestAdvicePrivacyOff, raise().Meta.Advice.Error)
	require.Empty(t, f.asked, "nothing is sent while the desk keeps privacy requests from the advisor")

	f.member.Name, f.member.Handle = "", ""
	require.NoError(t, store.UpdateUser(context.Background(), f.s, f.member))
	CurrentSettings.Desk.Advisor.Privacy = true
	require.Equal(t, "subject_access", raise().Meta.Advice.Queue)
	require.Len(t, f.asked, 1)
	asked := f.asked[0].History[0].Content
	require.Contains(t, asked, "privacy request type: access")
	require.Contains(t, asked, strconv.FormatUint(f.member.ID, 10)+": person 1 (builder)")
	for _, never := range []string{"Ana Novak", "ana.novak", "data subject name", "contact method", f.member.Email} {
		require.NotContains(t, asked, never)
	}
}

// An answer the advisor cannot use is logged by its length and a hash, never
// its text, which may repeat what the request said.
func TestProjectRequest_AdviceUnusableLog(t *testing.T) {
	f := newAdviceFixture(t)
	f.answer = "The caller, Ana Novak, wants first line."
	core, logs := observer.New(zap.WarnLevel)
	defer func(l *zap.Logger) { logger.SetDefault(l) }(logger.Default())
	logger.SetDefault(zap.New(core))

	require.Equal(t, types.ProjectRequestAdviceUnusable, f.raise(t, true).Meta.Advice.Error)
	got := logs.FilterMessage("triage advisor answer unusable").All()
	require.Len(t, got, 1)
	fields := got[0].ContextMap()
	require.NotContains(t, fields, "answer")
	require.Equal(t, int64(len(f.answer)), fields["answerLength"])
	require.Len(t, fields["answerSha256"], 12)
	for _, v := range fields {
		require.NotContains(t, fmt.Sprint(v), "Ana Novak")
	}
}
