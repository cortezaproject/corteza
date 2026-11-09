package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/store"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
)

// adviceTimeout bounds the triage advisor's one model call.
const adviceTimeout = 60 * time.Second

// adviceText is how much of a request's description the advisor reads.
const adviceText = 4000

const advicePrompt = "You triage requests for a service desk. Read the request and answer with one JSON object and nothing else:\n" +
	`{"queue": "<one of the queues listed>", "impact": "high|medium|low", "urgency": "high|medium|low", ` +
	`"assignee": "<the ID of one person listed, or empty for none>", "why": "<one or two sentences>"}` + "\n" +
	"Impact is how many people, or how much of the service, the request affects. Urgency is how soon it must be dealt with. " +
	"The desk works out the priority from the two, so give none. Pick the person best placed to work it, or none when nobody is. " +
	"Write why for the desk member who decides: what the request affects and how soon it matters. " +
	"Use only the queues and people listed."

// adviceOutputTokens caps the advisor's answer, with room for a model that
// reasons before it answers.
const adviceOutputTokens = 2000

// adviceChat sends the advisor's model call.
var adviceChat = func(ctx context.Context, req agenticRuntime.ChatRequest) (*agenticRuntime.LLMResponse, error) {
	if DefaultLlmService == nil {
		return nil, fmt.Errorf("no LLM service")
	}
	return DefaultLlmService.Chat(ctx, req)
}

// goAdvise runs the advisor after a request is filed, without holding up
// whoever filed it.
var goAdvise = func(f func()) { go f() }

// adviseFiled asks the advisor about a request just filed awaiting triage,
// when the advisor is on.
func (svc *projectRequest) adviseFiled(ctx context.Context, r *types.ProjectRequest) {
	if r == nil || !r.Untriaged || !advisorSettings().On {
		return
	}
	ctx = context.WithoutCancel(ctx)
	id := r.ID
	goAdvise(func() {
		if _, err := svc.advise(ctx, id); err != nil {
			logger.Default().Warn("triage advice not stored", zap.Uint64("requestID", id), zap.Error(err))
		}
	})
}

// Advise asks the advisor again about a request awaiting triage, for a
// caller who may change it, and returns the request with what it said.
func (svc *projectRequest) Advise(ctx context.Context, ID uint64) (*types.ProjectRequest, error) {
	r, err := loadProjectRequest(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanUpdateProjectRequest(ctx, r) {
		return nil, ProjectRequestErrNotAllowedToUpdate()
	}
	if !r.Untriaged {
		return nil, ProjectRequestErrNotAwaitingTriage()
	}
	if !advisorSettings().On {
		return nil, ProjectRequestErrAdvisorOff()
	}
	return svc.advise(ctx, ID)
}

// advise asks the model about a request still awaiting triage and stores
// what it recommends, or why it could not, on the request. The call is
// recorded against the request's project.
func (svc *projectRequest) advise(ctx context.Context, ID uint64) (*types.ProjectRequest, error) {
	r, err := loadProjectRequest(ctx, svc.store, ID)
	if err != nil || !r.Untriaged {
		return r, err
	}

	advice := svc.recommend(ctx, r)
	advice.At = time.Now().Round(time.Second)

	// What a person did meanwhile stands: a request triaged while the model
	// answered keeps no advice.
	cur, err := loadProjectRequest(ctx, svc.store, ID)
	if err != nil || !cur.Untriaged {
		return cur, err
	}
	old := cur.Clone()
	cur.Meta.Advice = advice
	if err = store.UpdateProjectRequest(ctx, svc.store, cur); err != nil {
		return nil, err
	}
	_ = svc.recordAction(ctx, &projectRequestActionProps{projectRequest: cur, update: cur}, ProjectRequestActionUpdate, nil, old, cur)
	return cur, nil
}

// recommend is the advice for r: what the model recommends, or why there is
// none.
func (svc *projectRequest) recommend(ctx context.Context, r *types.ProjectRequest) *types.ProjectRequestAdvice {
	settings := advisorSettings()
	if r.Type == types.ProjectRequestPrivacy && !settings.Privacy {
		return &types.ProjectRequestAdvice{Error: types.ProjectRequestAdvicePrivacyOff}
	}
	provider, err := advisorProvider(ctx, svc.store, settings)
	if err != nil || provider == nil {
		return &types.ProjectRequestAdvice{Error: types.ProjectRequestAdviceNoProvider}
	}
	out := &types.ProjectRequestAdvice{ProviderID: provider.ID}
	if ok, err := aiProviderPermitted(ctx, svc.store, r.LastVersion(), provider.ID); err != nil || !ok {
		out.Error = types.ProjectRequestAdviceNotPermitted
		return out
	}

	people, err := svc.advisablePeople(ctx, r)
	if err != nil {
		out.Error = types.ProjectRequestAdviceFailed
		return out
	}

	cctx, cancel := context.WithTimeout(ctx, adviceTimeout)
	defer cancel()
	resp, err := adviceChat(cctx, agenticRuntime.ChatRequest{
		System:  advicePrompt,
		History: []types.AiConversationMessage{{Role: "user", Content: svc.adviceQuestion(ctx, r, people)}},
		Config:  agenticRuntime.LLMConfig{ProviderID: provider.ID, Model: settings.Model, OutputTokens: adviceOutputTokens, Effort: "quick"},
	})
	if err != nil {
		logger.Default().Warn("triage advisor call failed", zap.Uint64("requestID", r.ID), zap.Error(err))
		out.Error = types.ProjectRequestAdviceFailed
		return out
	}
	svc.recordAdviceCall(ctx, r, resp)
	out.Model = resp.Model

	if !readAdvice(resp.Text, r.Type, people, out) {
		sum := sha256.Sum256([]byte(resp.Text))
		logger.Default().Warn("triage advisor answer unusable", zap.Uint64("requestID", r.ID),
			zap.Int("answerLength", len(resp.Text)), zap.String("answerSha256", hex.EncodeToString(sum[:])[:12]))
		*out = types.ProjectRequestAdvice{ProviderID: out.ProviderID, Model: out.Model, Error: types.ProjectRequestAdviceUnusable}
		return out
	}
	out.Priority = slaSettings().Table().Priority(out.Impact, out.Urgency)
	return out
}

// advisorSettings are the desk's triage advisor settings.
func advisorSettings() types.DeskAdvisorSettings {
	if CurrentSettings == nil {
		return types.DeskAdvisorSettings{}
	}
	return CurrentSettings.Desk.Advisor
}

// advisorProvider is the provider the advisor runs on: the one its settings
// name, or the default; nil when that is not an active provider.
func advisorProvider(ctx context.Context, s store.Storer, settings types.DeskAdvisorSettings) (*types.LlmProvider, error) {
	set, err := llm.ChatProviders(ctx, s)
	if err != nil {
		return nil, err
	}
	if settings.ProviderID != "" {
		id, err := strconv.ParseUint(settings.ProviderID, 10, 64)
		if err != nil {
			return nil, nil
		}
		return set.FindByID(id), nil
	}
	for _, p := range set {
		if p.Config.Default {
			return p, nil
		}
	}
	return nil, nil
}

// advisablePerson is a member the advisor may recommend, as it reads them.
type advisablePerson struct {
	ID   uint64
	Name string
	Role string
}

// advisablePeople are the members of r's project, who may be given it.
func (svc *projectRequest) advisablePeople(ctx context.Context, r *types.ProjectRequest) ([]advisablePerson, error) {
	set, _, err := store.SearchProjectMembers(ctx, svc.store, types.ProjectMemberFilter{ProjectID: r.ProjectID})
	if err != nil {
		return nil, err
	}
	out := make([]advisablePerson, 0, len(set))
	seen := map[uint64]bool{}
	for _, m := range set {
		if seen[m.UserID] {
			continue
		}
		seen[m.UserID] = true
		u, err := store.LookupUserByID(ctx, svc.store, m.UserID)
		if err != nil || u.DeletedAt != nil || u.SuspendedAt != nil {
			continue
		}
		out = append(out, advisablePerson{ID: u.ID, Name: firstNonEmpty(u.Name, u.Handle, "person "+strconv.Itoa(len(out)+1)), Role: string(m.Role)})
	}
	return out, nil
}

// adviceWithheld are the fields the advisor is never sent: who a privacy
// request is about and how to reach them.
var adviceWithheld = []string{"data_subject_name", "contact_method"}

// adviceQuestion is the request as the advisor reads it.
func (svc *projectRequest) adviceQuestion(ctx context.Context, r *types.ProjectRequest, people []advisablePerson) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Type: %s\nTitle: %s\n", strings.ReplaceAll(r.Type, "_", " "), r.Title)
	if d := strings.TrimSpace(r.Description); d != "" {
		fmt.Fprintf(&b, "Description:\n%s\n", clipText(d, adviceText))
	}
	if r.RuleID != 0 {
		if rule, err := store.LookupProjectMonitoringRuleByID(ctx, svc.store, r.RuleID); err == nil {
			fmt.Fprintf(&b, "Filed by the monitoring rule %q\n", rule.Name)
		}
	} else if r.Source != "" {
		fmt.Fprintf(&b, "Came in through: %s\n", r.Source)
	}
	keys := make([]string, 0, len(r.Meta.Fields))
	for k := range r.Meta.Fields {
		if !slices.Contains(adviceWithheld, k) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %s\n", strings.ReplaceAll(k, "_", " "), r.Meta.Fields[k])
	}
	fmt.Fprintf(&b, "\nQueues: %s\n", strings.Join(types.ProjectRequestQueues[r.Type], ", "))
	b.WriteString("People:\n")
	if len(people) == 0 {
		b.WriteString("(none)\n")
	}
	for _, p := range people {
		fmt.Fprintf(&b, "- %d: %s (%s)\n", p.ID, p.Name, strings.ReplaceAll(p.Role, "-", " "))
	}
	return b.String()
}

// readAdvice fills out from the model's answer, and reports whether it named
// a queue of the request's type, two levels and, if anyone, a person listed.
func readAdvice(text, requestType string, people []advisablePerson, out *types.ProjectRequestAdvice) bool {
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return false
	}
	var raw map[string]any
	if json.Unmarshal([]byte(text[start:end+1]), &raw) != nil {
		return false
	}
	str := func(k string) string {
		switch v := raw[k].(type) {
		case string:
			return strings.TrimSpace(v)
		case float64:
			return strconv.FormatFloat(v, 'f', 0, 64)
		}
		return ""
	}

	out.Queue = strings.ToLower(str("queue"))
	out.Impact, out.Urgency = strings.ToLower(str("impact")), strings.ToLower(str("urgency"))
	out.Why = clipText(str("why"), 1000)
	if !slices.Contains(types.ProjectRequestQueues[requestType], out.Queue) || !types.IsLevel(out.Impact) || !types.IsLevel(out.Urgency) {
		return false
	}
	if who := str("assignee"); who != "" {
		id, err := strconv.ParseUint(who, 10, 64)
		if err != nil || !slices.ContainsFunc(people, func(p advisablePerson) bool { return p.ID == id }) {
			return false
		}
		out.AssigneeID = id
	}
	return true
}

// recordAdviceCall stores what the advisor's call used, against the
// request's project.
func (svc *projectRequest) recordAdviceCall(ctx context.Context, r *types.ProjectRequest, resp *agenticRuntime.LLMResponse) {
	if resp == nil || DefaultLlmUsage == nil {
		return
	}
	fresh := max(resp.Usage.InputTokens-resp.Usage.CacheReadTokens-resp.Usage.CacheWriteTokens, 0)
	err := DefaultLlmUsage.Record(ctx, &types.LlmUsage{
		TenantID:         r.TenantID,
		ProjectID:        r.ProjectID,
		LlmProviderID:    resp.ProviderID,
		Model:            resp.Model,
		Kind:             types.LlmUsageKindTriage,
		InputTokens:      fresh,
		CacheReadTokens:  resp.Usage.CacheReadTokens,
		CacheWriteTokens: resp.Usage.CacheWriteTokens,
		OutputTokens:     resp.Usage.OutputTokens,
		CreatedBy:        a.GetIdentityFromContext(ctx).Identity(),
	})
	if err != nil {
		logger.Default().Warn("triage advice call not recorded", zap.Uint64("requestID", r.ID), zap.Error(err))
	}
}

// applyAdvice gives r what adv recommends, the priority through the desk's
// table and a New one with an assignee Assigned; false when adv is no
// recommendation.
func applyAdvice(r *types.ProjectRequest, adv types.ProjectRequestAdvice) bool {
	if !adv.Valid() {
		return false
	}
	r.Queue, r.Meta.Impact, r.Meta.Urgency = adv.Queue, adv.Impact, adv.Urgency
	r.Priority = slaSettings().Table().Priority(adv.Impact, adv.Urgency)
	if adv.AssigneeID != 0 {
		r.AssigneeID = adv.AssigneeID
		if r.Status == types.ProjectRequestStatusNew {
			r.Status = types.ProjectRequestStatusAssigned
		}
	}
	return true
}

// clipText is s cut to at most n runes.
func clipText(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
