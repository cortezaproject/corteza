package systemagents

import (
	"context"
	"encoding/json"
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
// A missing agent is created, active and offered to everyone signed in, and
// readers are given what running it takes — reading and running it, and
// starting a conversation — where no rule says otherwise. That happens once: after it an
// admin's choices are theirs, a revoked grant stays revoked.
//
// An existing one gets the release's name, prompt, platform rules and tools;
// its status, offer, labels, rules, knowledge bases, provider, model, limits
// and whether it takes files stay as an admin left them. An agent of someone else's
// that happens to carry the handle is left alone, and the error says so.
func Provision(ctx context.Context, s store.Agents, g Granter, readers []uint64) error {
	var needed []access
	for _, def := range Catalogue {
		a, created, err := upsert(ctx, s, def)
		if err != nil {
			return fmt.Errorf("system agent %s: %w", def.Handle, err)
		}
		if created {
			needed = append(needed,
				access{resource: a.RbacResource(), operation: "read"},
				access{resource: a.RbacResource(), operation: "run"},
				access{resource: types.ComponentRbacResource(), operation: "ai-conversation.create"},
			)
		}
	}

	if g == nil || len(needed) == 0 {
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

func upsert(ctx context.Context, s store.Agents, def Definition) (a *types.Agent, created bool, err error) {
	existing, err := store.LookupAgentByProjectIDHandle(ctx, s, 0, def.Handle)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, false, err
	}

	now := time.Now().Round(time.Second)

	if existing == nil {
		a = &types.Agent{
			ID:        id.Next(),
			Handle:    def.Handle,
			Status:    "active",
			Revision:  1,
			CreatedAt: now,
		}
		a.Meta.Offer.Everyone = true
		apply(a, def)
		return a, true, store.CreateAgent(ctx, s, a)
	}

	if existing.Meta.System != def.Handle {
		return nil, false, fmt.Errorf("an agent of someone else's already has the handle %q; rename it so @Human can ship its own", def.Handle)
	}

	before := fingerprint(existing)
	apply(existing, def)
	if existing.DeletedAt == nil && fingerprint(existing) == before {
		// Already as the release has it: no new revision, so an editor open
		// across a restart still saves.
		return existing, false, nil
	}
	existing.DeletedAt = nil
	existing.UpdatedAt = &now
	existing.Revision++
	return existing, false, store.UpdateAgent(ctx, s, existing)
}

// apply writes what the release owns onto an agent: its name, description,
// prompt, platform rules and tools. The rules added to its prompt and its
// knowledge bases are the admin's and stay, as do its status, offer and
// execution. It takes files until an admin says otherwise, and their answer
// stands.
func apply(a *types.Agent, def Definition) {
	if a.Meta.AcceptFiles == nil {
		on := true
		a.Meta.AcceptFiles = &on
	}
	a.Meta.Short = def.Name
	a.Meta.Description = def.Description
	a.Meta.System = def.Handle
	a.Behavior = types.AgentBehavior{
		SystemPrompt:   def.Prompt,
		Rules:          a.Behavior.Rules,
		KnowledgeBases: a.Behavior.KnowledgeBases,
	}
	a.Access = types.AgentAccess{Tools: append([]types.AgentAccessTool(nil), def.Tools...)}
}

// fingerprint is what apply decides, for telling whether it changed anything.
func fingerprint(a *types.Agent) string {
	b, _ := json.Marshal([]any{a.Meta, a.Behavior, a.Access})
	return string(b)
}
