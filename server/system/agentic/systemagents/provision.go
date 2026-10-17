package systemagents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Granter reads and writes access rules.
type Granter interface {
	Grant(ctx context.Context, rules ...*rbac.Rule) error
	FindRulesByRoleID(roleID uint64) rbac.RuleSet
}

// Provision brings the instance's shipped agents in line with the catalogue.
//
// A missing agent is created, active and visible to everyone signed in. An
// existing one gets the release's name, prompt and tools; its status and its
// roles stay as an admin left them, since switching an agent off and choosing
// who sees it are the two things an admin may change.
//
// readers are given what running a shipped agent takes — reading it, and
// starting a conversation — wherever no rule says otherwise: a rule an admin
// set, allow or deny, is theirs and stays.
func Provision(ctx context.Context, s store.Agents, g Granter, readers []uint64) error {
	var needed []access
	for _, def := range Catalogue {
		a, err := upsert(ctx, s, def)
		if err != nil {
			return fmt.Errorf("system agent %s: %w", def.Handle, err)
		}
		needed = append(needed, access{resource: a.RbacResource(), operation: "read"})
	}
	needed = append(needed, access{resource: types.ComponentRbacResource(), operation: "ai-conversation.create"})

	if g == nil {
		return nil
	}

	var rules []*rbac.Rule
	for _, roleID := range readers {
		have := g.FindRulesByRoleID(roleID)
		for _, n := range needed {
			if !hasRule(have, n) {
				rules = append(rules, rbac.AllowRule(roleID, n.resource, n.operation))
			}
		}
	}
	if len(rules) == 0 {
		return nil
	}
	if err := g.Grant(ctx, rules...); err != nil {
		return fmt.Errorf("granting what system agents need: %w", err)
	}
	return nil
}

type access struct{ resource, operation string }

func hasRule(rr rbac.RuleSet, a access) bool {
	for _, r := range rr {
		if r.Resource == a.resource && r.Operation == a.operation {
			return true
		}
	}
	return false
}

func upsert(ctx context.Context, s store.Agents, def Definition) (*types.Agent, error) {
	existing, err := store.LookupAgentByProjectIDHandle(ctx, s, 0, def.Handle)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	now := time.Now().Round(time.Second)

	if existing == nil {
		a := &types.Agent{
			ID:        id.Next(),
			Handle:    def.Handle,
			Status:    "active",
			Revision:  1,
			CreatedAt: now,
		}
		apply(a, def)
		return a, store.CreateAgent(ctx, s, a)
	}

	apply(existing, def)
	existing.DeletedAt = nil
	existing.UpdatedAt = &now
	existing.Revision++
	return existing, store.UpdateAgent(ctx, s, existing)
}

// apply writes what the release owns onto an agent, leaving its status and
// sidebar roles alone.
func apply(a *types.Agent, def Definition) {
	a.Meta.Short = def.Name
	a.Meta.Description = def.Description
	a.Meta.System = def.Handle
	a.Behavior = types.AgentBehavior{SystemPrompt: def.Prompt}
	a.Execution.Model = types.AgentExecutionModel{}
	a.Access = types.AgentAccess{Tools: append([]types.AgentAccessTool(nil), def.Tools...)}
}
