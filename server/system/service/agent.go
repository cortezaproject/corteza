package service

import (
	"context"
	"encoding/json"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/label"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD skeleton (FindByID, Search, Create, Update, DeleteByID and the
// toLabeledAgents helper) is generated in agent.gen.go from system/agent.cue.
//
// This file owns the constructor, the on<Op> custom bodies the generated FindByID /
// Search / Create / Update delegate to, the hand-written UndeleteByID (the
// generated undelete is disabled because it uses the non-standard
// CanDeleteAgent + AgentErrNotAllowedToDelete pairing), and the
// resource-specific helpers (Get). The loadAgent helper is
// generated in agent.gen.go.

func Agent() *agent {
	return &agent{
		ac:        DefaultAccessControl,
		actionlog: DefaultActionlog,
		store:     DefaultStore,
	}
}

func (svc *agent) Get(ctx context.Context, ID uint64) (*types.Agent, error) {
	return svc.FindByID(ctx, ID)
}

// onLookup is the custom body for the generated FindByID. The generated method
// owns the action-log scaffold + recordAction; the load, read access check and
// label load (which the standard template does not emit) live here.
func (svc *agent) guard(ctx context.Context, res *types.Agent) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

func (svc *agent) onLookup(ctx context.Context, ID uint64, aProps *agentActionProps) (a *types.Agent, err error) {
	if a, err = loadAgent(ctx, svc.store, ID); err != nil {
		return nil, err
	}

	aProps.setAgent(a)

	if !svc.ac.CanReadAgent(ctx, a) {
		return nil, AgentErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, a); err != nil {
		return nil, err
	}

	return a, nil
}

// validateAgentProvider refuses a project agent that names an LLM provider
// the project does not permit (Setup › AI Providers). An agent outside
// projects, or one naming no provider, is not checked.
func validateAgentProvider(ctx context.Context, s store.Projects, ag *types.Agent) error {
	id := ag.Execution.Model.LLMProviderID
	if ag.ProjectID == 0 || id == 0 {
		return nil
	}

	ok, err := aiProviderPermitted(ctx, s, ag.ProjectID, id)
	if err != nil {
		return err
	}
	if !ok {
		return AgentErrProviderNotPermittedInProject()
	}
	return nil
}

// giveDefaultProvider names the default LLM provider on a new agent that names
// none, where its project permits that provider. An agent is given it once,
// here; one left without a provider fails when it runs.
func giveDefaultProvider(ctx context.Context, s store.Storer, ag *types.Agent) error {
	if ag.Execution.Model.LLMProviderID != 0 {
		return nil
	}

	p, err := llm.DefaultProvider(ctx, s)
	if err != nil || p == nil {
		return err
	}

	if ag.ProjectID != 0 {
		ok, err := aiProviderPermitted(ctx, s, ag.ProjectID, p.ID)
		if err != nil || !ok {
			return err
		}
	}

	ag.Execution.Model.LLMProviderID = p.ID
	return nil
}

// onCreate is the custom body for the generated Create. The generated method
// owns the action-log scaffold + recordAction + the CanCreateAgent check; the
// project guard, handle / name / access checks, Revision / Status defaults and
// persistence live here.
func (svc *agent) onCreate(ctx context.Context, new *types.Agent) (err error) {
	if err = svc.guard(ctx, new); err != nil {
		return
	}

	// Only the release makes an agent a shipped one.
	new.Meta.System = ""

	if new.Handle != "" && !handle.IsValid(new.Handle) {
		return AgentErrInvalidHandle()
	}

	if err = validateAgent(new); err != nil {
		return
	}

	if err = ValidateAgentAccess(ctx, agentToolRegistry(), new); err != nil {
		return agentAccessErr(err)
	}

	if err = ValidateAgentKnowledgeBases(ctx, svc.store, new); err != nil {
		return agentAccessErr(err)
	}

	if err = ValidateAgentNamespaces(ctx, svc.store, new); err != nil {
		return agentAccessErr(err)
	}

	if err = ValidateAgentModules(ctx, svc.store, new); err != nil {
		return agentAccessErr(err)
	}

	if err = giveDefaultProvider(ctx, svc.store, new); err != nil {
		return
	}

	if err = validateAgentProvider(ctx, svc.store, new); err != nil {
		return
	}

	new.ID = nextID()
	new.CreatedAt = *now()
	// An agent carries a tool allow-list and reads data on somebody's behalf,
	// so it is the resource where authorship matters most; it was the one
	// resource recording none.
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	new.Revision = 1

	if new.Status == "" {
		new.Status = "active"
	}

	if err = store.CreateAgent(ctx, svc.store, new); err != nil {
		return
	}

	if err = label.Create(ctx, svc.store, new); err != nil {
		return
	}

	return nil
}

// validateAgent refuses an agent with no name, the one field storing it
// requires. Provider and model are left to the editor and to run time.
func validateAgent(res *types.Agent) error {
	if strings.TrimSpace(res.Meta.Short) == "" {
		return AgentErrMissingName()
	}
	return nil
}

// agentAccessErr is an access-reference failure as invalid agent data.
// lockedUpdate is what an update may change on a shipped agent: whether it is
// on, which roles see it, whether its chat shows thinking and tool usage, and
// which provider and model it runs on — an instance with several providers has
// to name one.
// Everything else is the release's, and is put back as it was.
func lockedUpdate(res, upd *types.Agent) types.Agent {
	out := *res
	out.Meta.SidebarRoles = upd.Meta.SidebarRoles
	out.Meta.HideReasoning = upd.Meta.HideReasoning
	out.Meta.HideToolUsage = upd.Meta.HideToolUsage
	out.Status = upd.Status
	out.Execution.Model = upd.Execution.Model
	return out
}

// beforeDelete refuses to delete a shipped agent: the release brings it back on
// the next boot, so the way to be rid of it is to switch it off.
func (svc *agent) beforeDelete(_ context.Context, res *types.Agent) error {
	if res.Meta.System != "" {
		return errors.New(
			errors.KindInvalidData,
			"this agent ships with @Human and cannot be deleted; switch it off instead",
			errors.Meta("type", "systemAgent"),
			errors.Meta("resource", "system:agent"),
		)
	}
	return nil
}

func agentAccessErr(err error) error {
	return errors.New(
		errors.KindInvalidData,
		err.Error(),
		errors.Meta("type", "invalidAccess"),
		errors.Meta("resource", "system:agent"),
	)
}

// onUpdate is the custom body for the generated Update. The generated method
// owns the action-log scaffold + recordAction; the update access check (on the
// incoming resource), the name check, the stale guard, the Revision bump and
// the whole-record persistence live here.
func (svc *agent) onUpdate(ctx context.Context, s store.Storer, upd, res *types.Agent, aProps *agentActionProps, _ func() error, _ func() error) error {
	if !svc.ac.CanUpdateAgent(ctx, upd) {
		return AgentErrNotAllowedToUpdate()
	}

	if res.Meta.System != "" {
		*upd = lockedUpdate(res, upd)
	} else {
		upd.Meta.System = ""
	}

	if err := validateAgent(upd); err != nil {
		return err
	}

	if err := svc.checkChatbotRunAs(ctx, s, upd, res); err != nil {
		return err
	}

	// ProjectID is set at create and isn't part of the update payload; the
	// existing owning project is kept so an update never unlinks the agent
	// from it, and the access references are checked against it.
	upd.ProjectID = res.ProjectID

	if err := ValidateAgentAccess(ctx, agentToolRegistry(), upd); err != nil {
		return agentAccessErr(err)
	}

	if err := ValidateAgentKnowledgeBases(ctx, s, upd); err != nil {
		return agentAccessErr(err)
	}

	if err := ValidateAgentNamespaces(ctx, s, upd); err != nil {
		return agentAccessErr(err)
	}

	if err := ValidateAgentModules(ctx, s, upd); err != nil {
		return agentAccessErr(err)
	}

	if err := validateAgentProvider(ctx, s, upd); err != nil {
		return err
	}

	upd.Revision = res.Revision + 1
	upd.UpdatedAt = now()
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	upd.CreatedAt = res.CreatedAt
	upd.CreatedBy = res.CreatedBy
	upd.DeletedAt = res.DeletedAt

	if err := store.UpdateAgent(ctx, s, upd); err != nil {
		return err
	}

	// copy fields back so the caller (generated Update) returns the updated record
	*res = *upd

	return label.Update(ctx, s, upd)
}

// checkChatbotRunAs refuses a change to what agent res does, its behaviour,
// execution or access, when a chatbot scenario runs it as a user other than
// the caller whom the caller may not impersonate
func (svc *agent) checkChatbotRunAs(ctx context.Context, s store.Storer, upd, res *types.Agent) error {
	same := func(x, y any) bool {
		bx, errX := json.Marshal(x)
		by, errY := json.Marshal(y)
		return errX == nil && errY == nil && string(bx) == string(by)
	}
	if same(upd.Behavior, res.Behavior) && same(upd.Execution, res.Execution) && same(upd.Access, res.Access) {
		return nil
	}

	caller := a.GetIdentityFromContext(ctx).Identity()
	ac, _ := svc.ac.(interface {
		CanImpersonateUser(context.Context, *types.User) bool
	})

	cc, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{})
	if err != nil {
		return err
	}
	for _, c := range cc {
		for _, sc := range c.Scenarios {
			if sc.AgentID != res.ID || sc.RunAs == 0 || sc.RunAs == caller {
				continue
			}
			u, err := store.LookupUserByID(ctx, s, sc.RunAs)
			if err != nil || u == nil {
				u = &types.User{ID: sc.RunAs}
			}
			if ac == nil || !ac.CanImpersonateUser(ctx, u) {
				return AgentErrNotAllowedToChangeRunAsAgent()
			}
		}
	}
	return nil
}

func (svc *agent) UndeleteByID(ctx context.Context, ID uint64) (err error) {
	err = func() (err error) {
		var a *types.Agent
		if a, err = loadAgent(ctx, svc.store, ID); err != nil {
			return
		}

		if !svc.ac.CanDeleteAgent(ctx, a) {
			return AgentErrNotAllowedToDelete()
		}

		a.DeletedAt = nil
		if err = store.UpdateAgent(ctx, svc.store, a); err != nil {
			return
		}

		return nil
	}()

	return err
}

// onSearch is the custom body for the generated Search. The generated method
// owns the action-log scaffold + recordAction + the CanSearchAgents check; the
// Check predicate, label filtering and label load live here.
func (svc *agent) onSearch(ctx context.Context, filter types.AgentFilter, aProps *agentActionProps) (set types.AgentSet, f types.AgentFilter, err error) {
	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.Agent) (bool, error) {
		if !svc.ac.CanReadAgent(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	if len(filter.Labels) > 0 {
		filter.LabeledIDs, err = label.Search(
			ctx,
			svc.store,
			types.Agent{}.LabelResourceKind(),
			filter.Labels,
		)

		if err != nil {
			return set, f, err
		}

		// labels specified but no labeled resources found
		if len(filter.LabeledIDs) == 0 {
			return set, f, nil
		}
	}

	if set, f, err = store.SearchAgents(ctx, svc.store, filter); err != nil {
		return set, f, err
	}

	if err = label.Load(ctx, svc.store, toLabeledAgents(set)...); err != nil {
		return set, f, err
	}

	return set, f, nil
}
