package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	Agent struct {
		agent agentService
		ac    agentAccessController

		// chatProviders counts the providers an agent naming none could be
		// given.
		chatProviders func(context.Context) (int, error)

		tokenUsage agentTokenUsage

		// problems says what keeps an agent from running; nil checks nothing.
		problems agentProblems
	}

	agentProblems interface {
		Of(ctx context.Context, a *types.Agent) []service.AgentProblem
	}

	agentTokenUsage interface {
		ForAgent(ctx context.Context, agentID uint64, req service.StatisticsRequest) (*service.TokenUsage, error)
	}

	agentPayload struct {
		*types.Agent

		CanGrant       bool `json:"canGrant"`
		CanRunAgent    bool `json:"canRunAgent"`
		CanUpdateAgent bool `json:"canUpdateAgent"`
		CanDeleteAgent bool `json:"canDeleteAgent"`

		Setup *agentSetup `json:"setup,omitempty"`

		// Problems are what keeps the agent from running.
		Problems []service.AgentProblem `json:"problems,omitempty"`
	}

	// agentSetup is what an agent naming no provider lacks before it can run,
	// coded as a run that fails for it is (streamError).
	agentSetup struct {
		Code   string `json:"code"`
		CanFix bool   `json:"canFix"`
	}

	agentSetPayload struct {
		Filter types.AgentFilter `json:"filter"`
		Set    []*agentPayload   `json:"set"`
	}

	agentService interface {
		FindByID(ctx context.Context, ID uint64) (a *types.Agent, err error)
		Create(ctx context.Context, new *types.Agent) (a *types.Agent, err error)
		Update(ctx context.Context, upd *types.Agent) (a *types.Agent, err error)
		DeleteByID(ctx context.Context, ID uint64) (err error)
		UndeleteByID(ctx context.Context, ID uint64) (err error)
		Search(ctx context.Context, filter types.AgentFilter) (set types.AgentSet, f types.AgentFilter, err error)
		Usage(ctx context.Context, agentID uint64) (*service.AgentUsage, error)
		Safety(ctx context.Context, agentID uint64) (*service.AgentSafety, error)
	}

	agentAccessController interface {
		CanGrant(context.Context) bool

		CanCreateAgent(context.Context) bool
		CanRunAgent(context.Context, *types.Agent) bool
		CanUpdateAgent(context.Context, *types.Agent) bool
		CanDeleteAgent(context.Context, *types.Agent) bool
		CanCreateLlmProvider(context.Context) bool
	}
)

func (Agent) New() *Agent {
	return &Agent{
		agent:      service.DefaultAgent,
		ac:         service.DefaultAccessControl,
		tokenUsage: service.DefaultLlmUsage,
		problems:   service.DefaultAgentProblems,
		chatProviders: func(ctx context.Context) (int, error) {
			set, err := llm.ChatProviders(ctx, service.DefaultStore)
			return len(set), err
		},
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl *Agent) makeFilter(ctx context.Context, r *request.AgentList) (types.AgentFilter, error) {
	var (
		err error
		f   = types.AgentFilter{
			Query:     r.Query,
			ProjectID: r.ProjectID,
			Handle:    r.Handle,
			Status:    r.Status,
			Labels:    r.Labels,
			Deleted:   filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Create controller
// already mapped the plain-value params.
func (ctrl *Agent) beforeCreate(ctx context.Context, res *types.Agent, r *request.AgentCreate) error {
	// Project-scoped: stamp the owning project so the agent is created inside it
	// (the generated controller maps only the simple value params).
	res.ProjectID = r.ProjectID
	res.Meta = r.Meta
	res.Behavior = r.Behavior
	res.Execution = r.Execution
	res.Access = r.Access
	res.Labels = r.Labels
	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params (and ID/UpdatedAt).
func (ctrl *Agent) beforeUpdate(ctx context.Context, res *types.Agent, r *request.AgentUpdate) error {
	res.Meta = r.Meta
	res.Behavior = r.Behavior
	res.Execution = r.Execution
	res.Access = r.Access
	res.Labels = r.Labels
	return nil
}

// Usage lists the roles, chatbots, workflows, TAQs and pages that use the agent.
func (ctrl *Agent) Usage(ctx context.Context, r *request.AgentUsage) (interface{}, error) {
	return ctrl.agent.Usage(ctx, r.AgentID)
}

func (ctrl *Agent) TokenUsage(ctx context.Context, r *request.AgentTokenUsage) (interface{}, error) {
	return ctrl.tokenUsage.ForAgent(ctx, r.AgentID, service.StatisticsRequest{From: r.From, To: r.To, Bucket: r.Bucket})
}

func (ctrl *Agent) Safety(ctx context.Context, r *request.AgentSafety) (interface{}, error) {
	return ctrl.agent.Safety(ctx, r.AgentID)
}

func (ctrl *Agent) Exec(ctx context.Context, r *request.AgentExec) (interface{}, error) {
	if _, err := ctrl.agent.FindByID(ctx, r.AgentID); err != nil {
		return nil, err
	}
	if r.ConversationID != 0 {
		if err := service.DefaultAiConversation.Continuable(ctx, r.ConversationID); err != nil {
			return nil, err
		}
	}

	files, err := agentFiles(ctx, r.AgentID, r.Files)
	if err != nil {
		return nil, err
	}

	return service.DefaultAgenticRuntime.Run(ctx, &runtime.AgentRequest{
		AgentID:        r.AgentID,
		Input:          r.Input,
		Files:          files,
		ConversationID: r.ConversationID,
		ExecContext:    r.Context,
		ApprovedTools:  r.ApprovedTools,
		Webapp:         true,
		Titled:         true,
		OnConversation: claimFiles(ctx, files),
	})
}

func (ctrl *Agent) makePayload(ctx context.Context, a *types.Agent, err error) (*agentPayload, error) {
	return ctrl.payloadOf(ctx, a, ctrl.chatProviders, err)
}

// payloadOf is a's payload; providers counts the chat providers, asked only
// when a names none.
func (ctrl *Agent) payloadOf(ctx context.Context, a *types.Agent, providers func(context.Context) (int, error), err error) (*agentPayload, error) {
	if err != nil || a == nil {
		return nil, err
	}

	p := &agentPayload{
		Agent: a,

		CanGrant: ctrl.ac.CanGrant(ctx),

		CanRunAgent:    ctrl.ac.CanRunAgent(ctx, a),
		CanUpdateAgent: ctrl.ac.CanUpdateAgent(ctx, a),
		CanDeleteAgent: ctrl.ac.CanDeleteAgent(ctx, a),
	}

	if ctrl.problems != nil {
		p.Problems = ctrl.problems.Of(ctx, a)
	}

	if a.Execution.Model.LLMProviderID == 0 && providers != nil {
		n, err := providers(ctx)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			p.Setup = &agentSetup{Code: "no_provider", CanFix: ctrl.ac.CanCreateLlmProvider(ctx)}
		} else {
			p.Setup = &agentSetup{Code: "provider_not_chosen", CanFix: p.CanUpdateAgent}
		}
	}

	return p, nil
}

// onceCount is count, asked at most once.
func onceCount(count func(context.Context) (int, error)) func(context.Context) (int, error) {
	if count == nil {
		return nil
	}
	var (
		asked bool
		n     int
		err   error
	)
	return func(ctx context.Context) (int, error) {
		if !asked {
			n, err = count(ctx)
			asked = true
		}
		return n, err
	}
}

func (ctrl *Agent) makeFilterPayload(ctx context.Context, nn types.AgentSet, f types.AgentFilter, err error) (*agentSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &agentSetPayload{Filter: f, Set: make([]*agentPayload, len(nn))}

	providers := onceCount(ctrl.chatProviders)
	for i := range nn {
		if msp.Set[i], err = ctrl.payloadOf(ctx, nn[i], providers, nil); err != nil {
			return nil, err
		}
	}

	return msp, nil
}
