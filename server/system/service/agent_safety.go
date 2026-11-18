package service

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// AgentSafety is what checks an agent's turns: the platform's own input
	// screening, and the runtime enforcements of its project that name it.
	AgentSafety struct {
		// The built-in prompt-injection screen every input goes through.
		InjectionGuard bool `json:"injectionGuard"`
		// The Llama Guard provider screening every agent's input, if one is
		// set up; empty when none is.
		InputClassifier string `json:"inputClassifier,omitempty"`
		// The project's runtime enforcements that check the agent, whatever
		// their status; none for a global agent.
		Enforcements []AgentSafetyEnforcement `json:"enforcements"`
	}

	AgentSafetyEnforcement struct {
		RuntimeEnforcementID uint64 `json:"runtimeEnforcementID,string"`
		ProjectID            uint64 `json:"projectID,string"`
		Title                string `json:"title"`
		Status               string `json:"status"`
		Stage                string `json:"stage"`
		Kind                 string `json:"kind"`
		Action               string `json:"action"`
	}
)

// Safety lists what checks the agent's turns, each enforcement only where
// the caller may read it.
func (svc *agent) Safety(ctx context.Context, agentID uint64) (*AgentSafety, error) {
	ag, err := svc.FindByID(ctx, agentID)
	if err != nil {
		return nil, err
	}
	return agentSafetyOf(ctx, svc.store, ag, func(ctx context.Context, res rbac.Resource) bool {
		return rbac.Global().Can(rbac.ContextToSession(ctx), "read", res)
	})
}

func agentSafetyOf(ctx context.Context, s store.Storer, ag *types.Agent, canRead usageReadCheck) (*AgentSafety, error) {
	out := &AgentSafety{InjectionGuard: true, Enforcements: []AgentSafetyEnforcement{}}

	providers, _, err := store.SearchLlmProviders(ctx, s, types.LlmProviderFilter{})
	if err != nil {
		return nil, err
	}
	if p, _ := pickGuardProvider(providers); p != nil {
		out.InputClassifier = p.Handle
	}

	if ag.ProjectID == 0 {
		return out, nil
	}
	set, _, err := store.SearchProjectRuntimeEnforcements(ctx, s, types.ProjectRuntimeEnforcementFilter{
		ProjectID:   ag.ProjectID,
		ResourceRef: resourceref.KindAgent + "/" + strconv.FormatUint(ag.ID, 10),
	})
	if err != nil {
		return nil, err
	}
	for _, r := range set {
		if r.DeletedAt != nil || !canRead(ctx, r) {
			continue
		}
		out.Enforcements = append(out.Enforcements, AgentSafetyEnforcement{
			RuntimeEnforcementID: r.ID,
			ProjectID:            r.ProjectID,
			Title:                r.Title,
			Status:               r.Status,
			Stage:                firstNonEmpty(r.Stage, types.RuntimeEnforcementStageOutput),
			Kind:                 firstNonEmpty(r.Kind, types.RuntimeEnforcementKindTerms),
			Action:               r.Action,
		})
	}
	return out, nil
}
