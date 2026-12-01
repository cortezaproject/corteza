package rest

import (
	"context"
	"github.com/crusttech/human/server/pkg/weblink"
	"net/http"
	"strconv"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/go-chi/chi/v5"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	AiConversation struct {
		svc aiConversationService
		ac  aiConversationAccessController
	}

	aiConversationService interface {
		FindByID(ctx context.Context, ID uint64) (*types.AiConversation, error)
		Create(ctx context.Context, new *types.AiConversation) (*types.AiConversation, error)
		Update(ctx context.Context, upd *types.AiConversation) (*types.AiConversation, error)
		DeleteByID(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error
		Search(ctx context.Context, filter types.AiConversationFilter) (types.AiConversationSet, types.AiConversationFilter, error)
		Starters(ctx context.Context, agentID uint64) ([]uint64, error)
		Links(ctx context.Context, links []string) ([]weblink.Preview, error)
		Continuable(ctx context.Context, ID uint64) error
	}

	aiConversationAccessController interface {
		CanCreateAiConversation(context.Context) bool
		CanSearchAiConversations(context.Context) bool
	}
)

func (AiConversation) New() *AiConversation {
	return &AiConversation{
		svc: service.DefaultAiConversation,
		ac:  service.DefaultAccessControl,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl *AiConversation) makeFilter(ctx context.Context, r *request.AiConversationList) (types.AiConversationFilter, error) {
	var (
		err error
		f   = types.AiConversationFilter{
			AgentID: r.AgentID,
			Deleted: filter.State(r.Deleted),
		}
	)

	// Mine: the conversations the person asking started, whatever else their
	// roles let them search.
	if r.Mine {
		f.CreatedBy = auth.GetIdentityFromContext(ctx).Identity()
		if f.CreatedBy == 0 {
			return f, errors.Unauthorized("listing your own conversations needs a signed-in user")
		}
	}

	if r.StartedBy != "" {
		if r.Mine {
			return f, errors.InvalidData("ask for your own conversations or for one person's, not both")
		}
		if f.CreatedBy, err = starterID(r.StartedBy); err != nil {
			return f, err
		}
	}

	f.CreatedFrom = r.CreatedFrom
	f.Query = r.Query

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	if r.IncTotal {
		f.IncTotal = true
	}

	return f, nil
}

// makePayload wraps a single resource for the generated Read controller.
// The original Read returned the resource (or error) directly, so this is
// a straight passthrough that preserves that behavior.
func (ctrl *AiConversation) makePayload(_ context.Context, m *types.AiConversation, err error) (*types.AiConversation, error) {
	if err != nil {
		return nil, err
	}

	return m, nil
}

func (ctrl *AiConversation) Continue(ctx context.Context, r *request.AiConversationContinue) (interface{}, error) {
	conv, err := ctrl.svc.FindByID(ctx, r.AiConversationID)
	if err != nil {
		return nil, err
	}
	if err = ctrl.svc.Continuable(ctx, conv.ID); err != nil {
		return nil, err
	}

	return service.DefaultAgenticRuntime.Run(ctx, &runtime.AgentRequest{
		AgentID:        conv.AgentID,
		ConversationID: conv.ID,
		Input:          r.Input,
		Webapp:         true,
		Titled:         true,
	})
}

func (ctrl *AiConversation) makeFilterPayload(_ context.Context, nn types.AiConversationSet, f types.AiConversationFilter, err error) (*aiConversationSetPayload, error) {
	if err != nil {
		return nil, err
	}

	return &aiConversationSetPayload{Filter: f, Set: nn, WebsiteUserID: websiteUserID()}, nil
}

// aiConversationSetPayload is a page of conversations; one whose createdBy is
// WebsiteUserID was started by a visitor of the public chat.
type aiConversationSetPayload struct {
	Filter        types.AiConversationFilter `json:"filter"`
	Set           types.AiConversationSet    `json:"set"`
	WebsiteUserID string                     `json:"websiteUserID,omitempty"`
}

// websiteUserID is the user the public chat's conversations are started as.
func websiteUserID() string {
	if u := auth.ServiceUser(); u != nil && u.ID != 0 {
		return strconv.FormatUint(u.ID, 10)
	}
	return ""
}

// Running lists the caller's runs that are still going, so a screen opened
// elsewhere can show and follow them.
func (ctrl *AiConversation) Running(ctx context.Context, _ *request.AiConversationRunning) (interface{}, error) {
	return map[string]any{"set": service.DefaultAgentRuns.Running(auth.GetIdentityFromContext(ctx).Identity())}, nil
}

// Stream follows the caller's run in a conversation as server-sent events, from
// its first event: the same stream exec-stream sends. 404 when no run of
// theirs is going on there.
func (ctrl *AiConversation) Stream(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseUint(chi.URLParam(r, "aiConversationID"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "aiConversation: invalid aiConversationID", http.StatusBadRequest)
		return
	}

	live := service.DefaultAgentRuns.Find(id, auth.GetIdentityFromContext(ctx).Identity())
	if live == nil {
		http.Error(w, "aiConversation: no run is going on in this conversation", http.StatusNotFound)
		return
	}

	out, ok := newEventStream(w)
	if !ok {
		http.Error(w, "aiConversation: streaming unsupported", http.StatusInternalServerError)
		return
	}
	followRun(ctx, out, live)
}

// Stop ends the caller's run in a conversation. What the run did before it is
// kept; the answer it was writing is not.
func (ctrl *AiConversation) Stop(ctx context.Context, r *request.AiConversationStop) (interface{}, error) {
	if !service.DefaultAgentRuns.Stop(r.AiConversationID, auth.GetIdentityFromContext(ctx).Identity()) {
		return nil, errors.NotFound("no run is going on in this conversation")
	}
	return api.OK(), nil
}

// websiteStarter names the public chat's visitors, whose conversations the
// service user starts.
const websiteStarter = "website"

// starterID is the user a startedBy filter names.
func starterID(v string) (uint64, error) {
	if v == websiteStarter {
		if u := auth.ServiceUser(); u != nil && u.ID != 0 {
			return u.ID, nil
		}
		return 0, errors.Internal("the public chat's user is not set up")
	}
	id, err := strconv.ParseUint(v, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.InvalidData("startedBy is a user ID or %q", websiteStarter)
	}
	return id, nil
}

// aiConversationStarters is who started an agent's conversations: user IDs,
// and "website" for the public chat's visitors, whose conversations carry
// WebsiteUserID as their starter.
type aiConversationStarters struct {
	Starters      []string `json:"starters"`
	WebsiteUserID string   `json:"websiteUserID"`
}

// Links names the @Human links an assistant's reply holds.
func (ctrl *AiConversation) Links(ctx context.Context, r *request.AiConversationLinks) (interface{}, error) {
	set, err := ctrl.svc.Links(ctx, r.Links)
	if err != nil {
		return nil, err
	}
	return &chatLinkSetPayload{Set: set}, nil
}

// Starters lists who started the agent's conversations.
func (ctrl *AiConversation) Starters(ctx context.Context, r *request.AiConversationStarters) (interface{}, error) {
	ids, err := ctrl.svc.Starters(ctx, r.AgentID)
	if err != nil {
		return nil, err
	}
	website := websiteUserID()
	out := &aiConversationStarters{Starters: []string{}, WebsiteUserID: website}
	for _, id := range ids {
		if website != "" && strconv.FormatUint(id, 10) == website {
			out.Starters = append(out.Starters, websiteStarter)
			continue
		}
		out.Starters = append(out.Starters, strconv.FormatUint(id, 10))
	}
	return out, nil
}
