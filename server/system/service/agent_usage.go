package service

import (
	"context"
	"strconv"
	"strings"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// AgentUsage is where an agent is put to use: who it is offered to and the
	// chatbots, workflows, TAQs and pages that name it.
	AgentUsage struct {
		Offer     AgentUsageOffer      `json:"offer"`
		Chatbots  []AgentUsageChatbot  `json:"chatbots"`
		Workflows []AgentUsageWorkflow `json:"workflows"`
		TAQs      []AgentUsageTAQ      `json:"taqs"`
		Pages     []AgentUsagePage     `json:"pages"`
	}

	// AgentUsageOffer is who the drawer, the Assistant app and Home offer the
	// agent to, each role and person only where the caller may read them.
	AgentUsageOffer struct {
		Everyone bool             `json:"everyone"`
		Roles    []AgentUsageRole `json:"roles"`
		Users    []AgentUsageUser `json:"users"`
	}

	AgentUsageRole struct {
		RoleID uint64 `json:"roleID,string"`
		Name   string `json:"name"`
	}

	AgentUsageUser struct {
		UserID uint64 `json:"userID,string"`
		Name   string `json:"name"`
	}

	// AgentUsageChatbot names the chatbot's scenarios that hand off to the agent.
	AgentUsageChatbot struct {
		ChatbotID uint64   `json:"chatbotID,string"`
		Name      string   `json:"name"`
		Scenarios []string `json:"scenarios"`
	}

	AgentUsageWorkflow struct {
		WorkflowID uint64 `json:"workflowID,string"`
		Name       string `json:"name"`
	}

	AgentUsageTAQ struct {
		TAQID uint64 `json:"taqID,string"`
		Name  string `json:"name"`
	}

	AgentUsagePage struct {
		PageID      uint64 `json:"pageID,string"`
		NamespaceID uint64 `json:"namespaceID,string"`
		Title       string `json:"title"`
	}

	// usageReadCheck says whether the caller may read a resource.
	usageReadCheck func(context.Context, rbac.Resource) bool
)

// Usage lists what uses the agent, each item only where the caller may read
// it. A project agent is looked for in its project, a global one tenant-wide.
func (svc *agent) Usage(ctx context.Context, agentID uint64) (*AgentUsage, error) {
	ag, err := svc.FindByID(ctx, agentID)
	if err != nil {
		return nil, err
	}

	return agentUsageOf(ctx, svc.store, ag, func(ctx context.Context, res rbac.Resource) bool {
		return rbac.Global().Can(rbac.ContextToSession(ctx), "read", res)
	})
}

func agentUsageOf(ctx context.Context, s store.Storer, ag *types.Agent, canRead usageReadCheck) (*AgentUsage, error) {
	out := &AgentUsage{
		Offer:     AgentUsageOffer{Everyone: ag.Meta.Offer.Everyone, Roles: []AgentUsageRole{}, Users: []AgentUsageUser{}},
		Chatbots:  []AgentUsageChatbot{},
		Workflows: []AgentUsageWorkflow{},
		TAQs:      []AgentUsageTAQ{},
		Pages:     []AgentUsagePage{},
	}
	refers := refersToAgent(ag)

	for _, raw := range ag.Meta.Offer.Roles {
		roleID, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || roleID == 0 {
			continue
		}
		r, err := store.LookupRoleByID(ctx, s, roleID)
		if errors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if r.DeletedAt != nil || !canRead(ctx, r) {
			continue
		}
		out.Offer.Roles = append(out.Offer.Roles, AgentUsageRole{RoleID: r.ID, Name: firstNonEmpty(r.Name, r.Handle)})
	}

	for _, raw := range ag.Meta.Offer.Users {
		userID, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || userID == 0 {
			continue
		}
		u, err := store.LookupUserByID(ctx, s, userID)
		if errors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if u.DeletedAt != nil || !canRead(ctx, u) {
			continue
		}
		out.Offer.Users = append(out.Offer.Users, AgentUsageUser{UserID: u.ID, Name: firstNonEmpty(u.Name, u.Handle, u.Email)})
	}

	cc, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: ag.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, c := range cc {
		if !refers(c.ResourceRefs()) || !canRead(ctx, c) {
			continue
		}
		scenarios := []string{}
		for _, sc := range c.Scenarios {
			if sc.AgentID == ag.ID {
				scenarios = append(scenarios, firstNonEmpty(sc.Name, sc.ID))
			}
		}
		out.Chatbots = append(out.Chatbots, AgentUsageChatbot{ChatbotID: c.ID, Name: firstNonEmpty(c.Name, c.Handle), Scenarios: scenarios})
	}

	ww, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
		ProjectID:   ag.ProjectID,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, w := range ww {
		if !refers(w.ResourceRefs()) || !canRead(ctx, w) {
			continue
		}
		name := w.Handle
		if w.Meta != nil {
			name = firstNonEmpty(w.Meta.Name, w.Handle)
		}
		out.Workflows = append(out.Workflows, AgentUsageWorkflow{WorkflowID: w.ID, Name: name})
	}

	aa, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		ProjectID: ag.ProjectID,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, a := range aa {
		if !refers(a.ResourceRefs()) || !canRead(ctx, a) {
			continue
		}
		name := a.Handle
		if a.Meta != nil {
			name = firstNonEmpty(a.Meta.Short, a.Handle)
		}
		out.TAQs = append(out.TAQs, AgentUsageTAQ{TAQID: a.ID, Name: name})
	}

	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{ProjectID: ag.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, p := range pp {
		if !refers(p.ResourceRefs()) || !canRead(ctx, p) {
			continue
		}
		out.Pages = append(out.Pages, AgentUsagePage{PageID: p.ID, NamespaceID: p.NamespaceID, Title: firstNonEmpty(p.Title, p.Handle)})
	}

	return out, nil
}

// refersToAgent matches a reference to the agent by ID, or by handle where a
// step names the agent by its handle.
func refersToAgent(ag *types.Agent) func([]resourceref.Ref) bool {
	return func(rr []resourceref.Ref) bool {
		for _, r := range rr {
			if r.Kind() != resourceref.KindAgent {
				continue
			}
			if id := r.ID(); id != 0 {
				if id == ag.ID {
					return true
				}
				continue
			}
			if ag.Handle != "" && strings.EqualFold(r.Label, ag.Handle) {
				return true
			}
		}
		return false
	}
}
