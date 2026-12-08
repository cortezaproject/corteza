package agentic

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strconv"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in agent_tools.go, in the same order.
type agentHandler struct {
	reg toolRegistrar
}

func AgentHandler(reg toolRegistrar) *agentHandler {
	h := &agentHandler{reg: reg}
	h.register()
	return h
}

// agentItem is the list projection. The five configuration sections are the
// heavy part of an agent and none of them helps pick one out of a list, so a
// listing carries only what identifies it. A single-agent lookup returns the
// service type whole.
type agentItem struct {
	src    toolkit.Resource
	ID     uint64   `json:"agentID,string"`
	Handle string   `json:"handle,omitempty"`
	Short  string   `json:"short,omitempty"`
	Status string   `json:"status,omitempty"`
	Labels []string `json:"labels,omitempty"`
}

// findAgent resolves an agent by ID or handle.
//
// There is no FindByAny for agents, so this is the strategy the brief fixes:
// all-digits is an ID, anything else is a handle. Deliberately not falling back
// to Meta.Short — it is a label, is not unique, and nothing indexes it, so
// resolving by it would pick an arbitrary agent.
func findAgent(ctx context.Context, ref string) (*sysTypes.Agent, error) {
	if ref == "" {
		return nil, toolkit.Requiredf("agent is required")
	}

	if id, err := strconv.ParseUint(ref, 10, 64); err == nil && id > 0 {
		a, err := sysService.DefaultAgent.FindByID(ctx, id)
		if err != nil {
			return nil, toolkit.Errf("agent lookup", err)
		}
		return a, nil
	}

	set, _, err := sysService.DefaultAgent.Search(ctx, sysTypes.AgentFilter{
		Handle: ref,
		Paging: filter.Paging{Limit: 2},
	})
	if err != nil {
		return nil, toolkit.Errf("agent lookup", err)
	}

	switch len(set) {
	case 0:
		return nil, fmt.Errorf("no agent with handle %q — call system_agent_lookup with no arguments to list them", ref)
	case 1:
		return set[0], nil
	default:
		return nil, fmt.Errorf("handle %q matches more than one agent; use the agentID instead", ref)
	}
}

func (h *agentHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// The reference param is never Required (§8.1), so an empty ref lists.
	if ref := toolkit.Str(args, "agent"); ref != "" {
		a, err := findAgent(ctx, ref)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(a, agentLinks(a))
	}

	f := sysTypes.AgentFilter{
		ProjectID: projectlink.From(ctx),
		Query:     toolkit.Str(args, "query"),
		Handle:    toolkit.Str(args, "handle"),
		Status:    toolkit.Str(args, "status"),
	}
	if toolkit.Bool(args, "includeDeleted") {
		f.Deleted = filter.StateInclusive
	}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := sysService.DefaultAgent.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("agent search", err)
	}

	items := make([]agentItem, 0, len(set))
	for _, a := range set {
		items = append(items, agentItem{src: a, ID: a.ID, Handle: a.Handle, Short: a.Meta.Short, Status: a.Status, Labels: labelargs.Keys(a.Labels)})
	}

	return toolkit.JSONResult(map[string]any{
		"agents":         items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *agentHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	a := &sysTypes.Agent{
		ProjectID: projectlink.From(ctx),
		Handle:    toolkit.Str(args, "handle"),
		Status:    toolkit.Str(args, "status"),
	}

	if err = applyAgentSections(a, args); err != nil {
		return nil, err
	}
	if a.Labels, err = labelargs.Apply(ctx, args, a.ProjectID, a); err != nil {
		return nil, err
	}
	if strings.TrimSpace(a.Meta.Short) == "" {
		return nil, toolkit.Requiredf(`missing name: meta.short is the agent's name, e.g. meta {"short":"Booking assistant"}`)
	}

	seeded := seedNamespaceAccess(ctx, a, toolkit.Str(args, "namespace"))

	if err = h.validateAgentAccess(ctx, a); err != nil {
		return nil, err
	}

	a, err = sysService.DefaultAgent.Create(ctx, a)
	if err != nil {
		return nil, toolkit.Errf("agent creation", err)
	}

	return toolkit.JSONResultWith(a, withNote(agentLinks(a), joinNotes(seeded, agentModelNote(ctx, a))))
}

// seedNamespaceAccess confines a new agent to the namespace it is for.
//
// Naming a namespace on create is the common case, and it answers "where does
// this agent work", not "what may it do": tools are still granted by hand, and
// an agent scoped here and granted none reaches nothing.
//
// The namespace is not stored. What is stored is the scope it produced, so
// there is no second place where scope appears to live.
func seedNamespaceAccess(ctx context.Context, a *sysTypes.Agent, ref string) string {
	if ref == "" {
		return ""
	}

	if len(a.Access.Tools) > 0 || len(a.Access.Allow) > 0 {
		return ""
	}

	ns, err := cmpService.DefaultNamespace.FindByAny(ctx, ref)
	if err != nil || ns == nil {
		return fmt.Sprintf(
			"Namespace %q could not be resolved, so the agent was not scoped to it. Set access.allow to confine it.",
			ref,
		)
	}

	// The agent's own scope rather than a tool grant: it holds however its tools
	// are granted later, so it is the one place "this agent is for namespace X"
	// has to be written.
	a.Access.Allow = []sysTypes.AgentAccessAllow{{NamespaceID: ns.ID}}

	return fmt.Sprintf(
		"Scoped this agent to namespace %q (every module, including ones added later), because 'access' said nothing. It has NO tools yet, so it answers from its prompt and reaches nothing — grant some in access.tools, and the platform context comes with the first one.",
		ns.Slug,
	)
}

func (h *agentHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "agent")
	if err != nil {
		return nil, err
	}

	// Loaded first because the service writes the whole record: it has no
	// field-level merge, so anything not carried over here is erased.
	a, err := findAgent(ctx, ref)
	if err != nil {
		return nil, err
	}

	if v, ok := toolkit.OptStr(args, "handle"); ok {
		a.Handle = v
	}
	if v, ok := toolkit.OptStr(args, "status"); ok && v != "" {
		a.Status = v
	}

	if err = applyAgentSections(a, args); err != nil {
		return nil, err
	}
	if a.Labels, err = labelargs.Apply(ctx, args, a.ProjectID, a); err != nil {
		return nil, err
	}

	if err = h.validateAgentAccess(ctx, a); err != nil {
		return nil, err
	}

	if a.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	a, err = sysService.DefaultAgent.Update(ctx, a)
	if err != nil {
		return nil, toolkit.Errf("agent update", err)
	}

	return toolkit.JSONResultWith(a, withNote(agentLinks(a), joinNotes(systemAgentNote(a), agentModelNote(ctx, a))))
}

func (h *agentHandler) del(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "agent")
	if err != nil {
		return nil, err
	}

	a, err := findAgent(ctx, ref)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultAgent.DeleteByID(ctx, a.ID); err != nil {
		return nil, toolkit.Errf("agent delete", err)
	}

	// The ID is in the acknowledgement because it is the only way back: a
	// deleted agent is excluded from the listing, so its handle stops resolving.
	return toolkit.Done("agent %d deleted — restore it with system_agent_undelete agent=%d", a.ID, a.ID), nil
}

func (h *agentHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ReqID(args, "agent")
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultAgent.UndeleteByID(ctx, id); err != nil {
		return nil, toolkit.Errf("agent undelete", err)
	}

	return toolkit.Done("agent %d restored", id), nil
}

// applyAgentSections replaces each configuration section the caller sent and
// leaves the rest alone (§8.2).
//
// Each section decodes into a FRESH zero value which is then assigned, for two
// reasons. Decoding over the existing struct would merge field by field, so
// {"short":"x"} would keep the old description — a merge nothing documents.
// And zeroing the section up front would wipe it whenever the argument turns
// out not to be present after all, which an empty string is.
func applyAgentSections(a *sysTypes.Agent, args map[string]any) error {
	var (
		meta      sysTypes.AgentMeta
		behavior  sysTypes.AgentBehavior
		execution sysTypes.AgentExecution
		access    sysTypes.AgentAccess
	)

	sections := []struct {
		key     string
		subject string
		into    any
		assign  func()
	}{
		{"meta", "agent meta", &meta, func() { a.Meta = meta }},
		{"behavior", "agent behavior", &behavior, func() { a.Behavior = behavior }},
		{"execution", "agent execution", &execution, func() { a.Execution = execution }},
		{"access", "agent access", &access, func() { a.Access = access }},
	}

	for _, s := range sections {
		present, err := jsonSection(args, s.key, s.subject, s.into)
		if err != nil {
			return err
		}
		if present {
			s.assign()
		}
	}

	return iconargs.Check(a.Meta.Icon, a.Meta.Color)
}

// exec runs an agent through the agentic runtime.
//
// It mirrors the REST controller (system/rest/agent.go, Agent.Exec): resolve
// the agent through the access-checked service, then hand the request to the
// runtime. The runtime carries
// the caller's identity, so every tool the agent calls is checked against the
// caller and the agent's allow-list can only narrow that.
//
// One thing the REST path does not have to say: an agent may not call this.
// Nothing in the runtime bounds recursion, and system_agent_exec sits in the
// usage group at write risk, so a group grant would hand an agent the ability
// to start agents — itself included. Chaining agents has a supported route that
// this is not: the construct library's agentPrompt for a TAQ, agentRun for a
// workflow.
func (h *agentHandler) exec(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if invoking := auth.GetAgentIDFromContext(ctx); invoking != 0 {
		return nil, fmt.Errorf("agent execution refused: agent %d is already running this call, and an agent cannot start another agent here. Chain agents with a TAQ step (agentPrompt) or a workflow step (agentRun)", invoking)
	}

	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "agent")
	if err != nil {
		return nil, err
	}

	a, err := findAgent(ctx, ref)
	if err != nil {
		return nil, err
	}

	conversationID, err := toolkit.ID(args, "conversationID")
	if err != nil {
		return nil, err
	}
	if conversationID != 0 {
		if err = sysService.DefaultAiConversation.Continuable(ctx, conversationID); err != nil {
			return nil, err
		}
	}

	execReq := &runtime.AgentRequest{
		AgentID:        a.ID,
		Input:          toolkit.Str(args, "input"),
		ConversationID: conversationID,
		Titled:         true,
	}

	if _, err = toolkit.JSONArg(args, "context", "context", &execReq.ExecContext); err != nil {
		return nil, err
	}
	if _, err = toolkit.JSONArg(args, "approvedTools", "approvedTools", &execReq.ApprovedTools); err != nil {
		return nil, err
	}

	res, err := sysService.DefaultAgenticRuntime.Run(ctx, execReq)
	if err != nil {
		return nil, toolkit.Errf("agent execution", err)
	}
	// The prompt does not change within a conversation; a caller has it from
	// the first turn.
	if conversationID != 0 {
		res.SystemPrompt = ""
	}

	return toolkit.JSONResult(res)
}

// agentModelNote says when the agent cannot run as stored: it names no
// provider, or it names no model and its provider names no default either. The
// run fails then, and only then, so it is said where the agent is written.
func agentModelNote(ctx context.Context, a *sysTypes.Agent) string {
	if a == nil || sysService.DefaultStore == nil {
		return ""
	}

	id := a.Execution.Model.LLMProviderID
	if id == 0 {
		return "This agent cannot run yet: it names no LLM provider, and none was given to it because no provider is the default for new agents (or its project does not permit that one). Set execution.model.llmProviderID; system_llm_provider_lookup lists the providers."
	}
	if a.Execution.Model.Model != "" {
		return ""
	}

	provider, err := store.LookupLlmProviderByID(ctx, sysService.DefaultStore, id)
	if err != nil {
		return ""
	}

	if provider.Config.Model != "" {
		return ""
	}
	if m := llm.RecommendedModel(provider.Provider); m != "" {
		return fmt.Sprintf(
			"This agent names no model and LLM provider %d (%s) has no default, so it runs on %s, the model @Human recommends for that kind of provider. Set execution.model.model to choose another.",
			provider.ID, provider.Provider, m,
		)
	}
	return fmt.Sprintf(
		"This agent cannot run yet: it names no model, and LLM provider %d (%s) has no default model. Set execution.model.model to a model that provider offers.",
		provider.ID, provider.Provider,
	)
}

// systemAgentNote says what an update did to an agent that ships with @Human:
// only what lockedUpdate takes changes, whatever else was sent.
func systemAgentNote(a *sysTypes.Agent) string {
	if a == nil || a.Meta.System == "" {
		return ""
	}
	return "This agent ships with @Human: only its status, labels, meta.offer, meta.hideReasoning, meta.hideToolUsage, meta.hideViews, meta.acceptFiles, meta.readScans, behavior.rules, behavior.knowledgeBases and execution (model and limits) can change. Anything else sent was left as the release has it; create an agent of your own to change what it does."
}

// joinNotes puts several notes into one, skipping the empty ones.
func joinNotes(nn ...string) string {
	var out []string
	for _, n := range nn {
		if n != "" {
			out = append(out, n)
		}
	}
	return strings.Join(out, " ")
}

func (i agentItem) ItemSource() toolkit.Resource { return i.src }
