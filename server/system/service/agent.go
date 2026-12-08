package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	automationTypes "github.com/crusttech/human/server/automation/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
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

	if new.Handle != "" {
		var ok bool
		if ok, err = svc.mayActAsRunners(ctx, svc.store, 0, new.Handle); err != nil || !ok {
			return orRefused(err, AgentErrNotAllowedToTakeRunAsHandle())
		}
	}

	if err = ValidateAgentAccess(ctx, agentToolRegistry(), new); err != nil {
		return agentAccessErr(err)
	}

	if err = ValidateAgentKnowledgeBases(ctx, svc.store, new); err != nil {
		return agentAccessErr(err)
	}

	if err = svc.checkKnowledgeBaseReads(ctx, svc.store, new, nil); err != nil {
		return err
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

	readWaitingScans(ctx, new)
	return nil
}

// readWaitingScans has a saved agent's provider read the scans that wait in
// its knowledge bases, once the save has committed.
func readWaitingScans(ctx context.Context, ag *types.Agent) {
	if DefaultKnowledge == nil {
		return
	}
	saved, readCtx := ag.Clone(), context.WithoutCancel(ctx)
	store.AfterCommit(ctx, func() {
		DefaultKnowledge.background(func() { DefaultKnowledge.ReadWaiting(readCtx, saved) })
	})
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
// on, who it is offered to, whether its chat shows thinking and tool usage,
// whether it takes files and reads scans, its labels, the rules added to its
// prompt, its knowledge bases, and the provider, model and limits it runs
// with — an instance with several providers has to name one.
// Everything else is the release's, and is put back as it was.
func lockedUpdate(res, upd *types.Agent) types.Agent {
	out := *res
	out.Meta.Offer = upd.Meta.Offer
	out.Meta.HideReasoning = upd.Meta.HideReasoning
	out.Meta.HideToolUsage = upd.Meta.HideToolUsage
	out.Meta.HideViews = upd.Meta.HideViews
	out.Meta.AcceptFiles = upd.Meta.AcceptFiles
	out.Meta.ReadScans = upd.Meta.ReadScans
	out.Status = upd.Status
	out.Labels = upd.Labels
	out.Behavior.Rules = upd.Behavior.Rules
	out.Behavior.KnowledgeBases = upd.Behavior.KnowledgeBases
	out.Execution = upd.Execution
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
	// ProjectID is set at create and isn't part of the update payload; the
	// existing owning project is kept so an update never unlinks the agent
	// from it, and access is checked against it.
	upd.ProjectID = res.ProjectID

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

	if err := svc.checkRunAs(ctx, s, upd, res); err != nil {
		return err
	}

	if err := ValidateAgentAccess(ctx, agentToolRegistry(), upd); err != nil {
		return agentAccessErr(err)
	}

	if err := ValidateAgentKnowledgeBases(ctx, s, upd); err != nil {
		return agentAccessErr(err)
	}

	if err := svc.checkKnowledgeBaseReads(ctx, s, upd, res); err != nil {
		return err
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

	if err := label.Update(ctx, s, upd); err != nil {
		return err
	}
	readWaitingScans(ctx, upd)
	return nil
}

// checkRunAs refuses a change to what agent res does, its behaviour,
// execution or access, when a chatbot, workflow or TAQ runs it as a user other
// than the caller whom the caller may not impersonate. A new handle is checked
// as if it were already the agent's: workflows and TAQs name an agent by
// handle too, and the first agent holding it is the one they run.
func (svc *agent) checkRunAs(ctx context.Context, s store.Storer, upd, res *types.Agent) error {
	same := func(x, y any) bool {
		bx, errX := json.Marshal(x)
		by, errY := json.Marshal(y)
		return errX == nil && errY == nil && string(bx) == string(by)
	}
	if !same(upd.Behavior, res.Behavior) || !same(upd.Execution, res.Execution) || !same(upd.Access, res.Access) {
		if ok, err := svc.mayActAsRunners(ctx, s, res.ID, res.Handle); err != nil || !ok {
			return orRefused(err, AgentErrNotAllowedToChangeRunAsAgent())
		}
	}
	if upd.Handle != "" && !strings.EqualFold(upd.Handle, res.Handle) {
		if ok, err := svc.mayActAsRunners(ctx, s, 0, upd.Handle); err != nil || !ok {
			return orRefused(err, AgentErrNotAllowedToTakeRunAsHandle())
		}
	}
	return nil
}

// orRefused is err when looking failed, else the refusal.
func orRefused(err, refusal error) error {
	if err != nil {
		return err
	}
	return refusal
}

// mayActAsRunners is false when a chatbot scenario naming agent ID, Messaging
// answering @Human with it, or a workflow or TAQ naming it by ID or by handle,
// runs it as a user other than the caller whom the caller may not impersonate. An ID of 0 looks for the
// handle only.
func (svc *agent) mayActAsRunners(ctx context.Context, s store.Storer, ID uint64, handle string) (bool, error) {
	caller := a.GetIdentityFromContext(ctx).Identity()
	ac, _ := svc.ac.(interface {
		CanImpersonateUser(context.Context, *types.User) bool
	})
	mayActAs := func(userID uint64) bool {
		if userID == 0 || userID == caller {
			return true
		}
		u, err := store.LookupUserByID(ctx, s, userID)
		if err != nil || u == nil {
			u = &types.User{ID: userID}
		}
		return ac != nil && ac.CanImpersonateUser(ctx, u)
	}
	refers := refersToAgent(&types.Agent{ID: ID, Handle: handle})

	if ID != 0 {
		cc, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{})
		if err != nil {
			return false, err
		}
		for _, c := range cc {
			for _, sc := range c.Scenarios {
				if sc.AgentID == ID && !mayActAs(sc.RunAs) {
					return false, nil
				}
			}
		}
	}

	if runAs, err := chatRunsAgentAs(ctx, s, CurrentSettings, ID, handle); err != nil {
		return false, err
	} else if !mayActAs(runAs) {
		return false, nil
	}

	ww, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return false, err
	}
	for _, w := range ww {
		if w.RunAs != 0 && refers(w.ResourceRefs()) && !mayActAs(w.RunAs) {
			return false, nil
		}
	}

	tt, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		Disabled: filter.StateInclusive,
	})
	if err != nil {
		return false, err
	}
	for _, t := range tt {
		if t.RunAs != 0 && refers(t.ResourceRefs()) && !mayActAs(t.RunAs) {
			return false, nil
		}
	}
	return true, nil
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

		var ok bool
		if ok, err = svc.mayActAsRunners(ctx, svc.store, a.ID, a.Handle); err != nil || !ok {
			return orRefused(err, AgentErrNotAllowedToChangeRunAsAgent())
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

// checkKnowledgeBaseReads refuses an agent naming a knowledge base its
// caller cannot read: the agent answers from what it names, so naming one
// would read it. One the stored agent already names (res) is left alone, so
// editing an agent does not take the caller's reads of everything on it
func (svc *agent) checkKnowledgeBaseReads(ctx context.Context, s store.KnowledgeBases, upd, res *types.Agent) error {
	ac, _ := svc.ac.(interface {
		CanReadKnowledgeBase(context.Context, *types.KnowledgeBase) bool
	})

	had := map[uint64]bool{}
	if res != nil {
		for _, id := range res.Behavior.KnowledgeBases {
			had[id] = true
		}
	}

	for _, id := range upd.Behavior.KnowledgeBases {
		if had[id] {
			continue
		}

		kb, err := store.LookupKnowledgeBaseByID(ctx, s, id)
		if err != nil {
			return agentAccessErr(fmt.Errorf("behavior.knowledgeBases: no knowledge base with ID %d", id))
		}

		if ac == nil || !ac.CanReadKnowledgeBase(ctx, kb) {
			return agentAccessErr(fmt.Errorf("behavior.knowledgeBases: you cannot read knowledge base %d, so an agent you set up cannot name it", id))
		}
	}

	return nil
}
