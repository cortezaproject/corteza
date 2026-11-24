package agentic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/promotion"
)

type (
	promotionHandler struct {
		reg toolRegistrar
	}

	promotionSession struct {
		SessionID string `json:"sessionID"`
		Name      string `json:"name"`
		// Holds is what the release holds outside projects, by kind;
		// Projects names its projects
		Holds    map[string]int `json:"holds"`
		Projects []string       `json:"projects"`
		Skipped  []string       `json:"skipped,omitempty"`
	}

	// promotionCompare is a plan as a model reads it: every line counted, the
	// ones that need attention listed
	promotionCompare struct {
		SessionID   string                `json:"sessionID"`
		Resources   string                `json:"resources,omitempty"`
		Counts      map[string]int        `json:"counts"`
		Unchanged   int                   `json:"unchanged"`
		Created     []commands.ImportItem `json:"created"`
		Changed     []commands.ImportItem `json:"changed"`
		Refused     []commands.ImportItem `json:"refused"`
		NameMatches []commands.ImportItem `json:"nameMatches"`
		Projects    []commands.ImportItem `json:"projects"`
		Refusals    []string              `json:"refusals"`
		// LeftoversNotCompared says, for a release of chosen resources, what
		// was not compared; Leftovers is nil when nothing was
		Leftovers            []string      `json:"leftovers"`
		LeftoversNotCompared string        `json:"leftoversNotCompared,omitempty"`
		Requires             []bundle.Item `json:"requires,omitempty"`
	}

	promotionApplied struct {
		Resources            string             `json:"resources,omitempty"`
		Counts               map[string]int     `json:"counts"`
		Pruned               bool               `json:"pruned"`
		Installed            []promotionProject `json:"installed"`
		Leftovers            []string           `json:"leftovers"`
		LeftoversNotCompared string             `json:"leftoversNotCompared,omitempty"`
	}

	promotionProject struct {
		ProjectID       string   `json:"projectID"`
		Handle          string   `json:"handle"`
		Name            string   `json:"name"`
		Status          string   `json:"status"`
		RulesNotCarried []string `json:"rulesNotCarried,omitempty"`
	}
)

func PromotionHandler(reg toolRegistrar) *promotionHandler {
	h := &promotionHandler{reg: reg}
	h.register()
	return h
}

func (h *promotionHandler) exportLink(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	var sel, without []string
	if _, err = toolkit.JSONArg(args, "select", "select", &sel); err != nil {
		return nil, err
	}
	if _, err = toolkit.JSONArg(args, "without", "without", &without); err != nil {
		return nil, err
	}

	l, err := promotion.CreateLink(ctx, sel, toolkit.Str(args, "depth"), without)
	if err != nil {
		return nil, toolkit.Errf("export link", err)
	}
	return toolkit.JSONResult(map[string]any{
		"url":       l.URL,
		"name":      l.Name,
		"expiresAt": l.ExpiresAt.Format(time.RFC3339),
		"holds":     manifestHolds(l.Manifest),
		"projects":  manifestProjects(l.Manifest),
		"skipped":   manifestSkipped(l.Manifest),
	})
}

func (h *promotionHandler) importFetch(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	link, err := toolkit.ReqStr(args, "url")
	if err != nil {
		return nil, err
	}

	ses, err := promotion.Fetch(ctx, link)
	if err != nil {
		return nil, toolkit.Errf("import fetch", err)
	}
	return toolkit.JSONResult(promotionSession{
		SessionID: strconv.FormatUint(ses.ID, 10),
		Name:      ses.Name,
		Holds:     manifestHolds(ses.Manifest),
		Projects:  manifestProjects(ses.Manifest),
		Skipped:   manifestSkipped(ses.Manifest),
	})
}

func (h *promotionHandler) importPlan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	ses, c, err := promotionArgs(ctx, req)
	if err != nil {
		return nil, err
	}
	c.Diff = true
	if args, _ := toolkit.Args(req); args != nil {
		if v, ok := toolkit.OptBool(args, "diff"); ok {
			c.Diff = v
		}
	}

	plan, err := ses.Plan(ctx, c)
	if err != nil {
		return nil, toolkit.Errf("import plan", err)
	}
	return toolkit.JSONResult(compareOf(ses.ID, plan))
}

func (h *promotionHandler) importApply(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.apply(ctx, req, false)
}

func (h *promotionHandler) importPrune(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.apply(ctx, req, true)
}

func (h *promotionHandler) importDiscard(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "sessionID")
	if err != nil {
		return nil, err
	}
	ses, err := promotion.SessionOf(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("import discard", err)
	}
	ses.Close()
	return toolkit.Done("import session %d discarded; nothing was imported", id), nil
}

func (h *promotionHandler) apply(ctx context.Context, req mcp.CallToolRequest, prune bool) (*mcp.CallToolResult, error) {
	ses, c, err := promotionArgs(ctx, req)
	if err != nil {
		return nil, err
	}
	c.Prune = prune

	res, err := ses.Apply(ctx, c)
	if err != nil {
		return nil, toolkit.Errf("import apply", err)
	}

	out := promotionApplied{
		Resources: res.Resources,
		Counts:    countActions(res.Items),
		Pruned:    res.Pruned,
		Installed: []promotionProject{},
		Leftovers: res.Leftovers,
	}
	out.Leftovers, out.LeftoversNotCompared = notCompared(res.Leftovers, res.LeftoversCompared, res.LeftoversComparedIn)
	for _, r := range res.Installed {
		if r == nil || r.Project == nil {
			continue
		}
		out.Installed = append(out.Installed, promotionProject{
			ProjectID:       strconv.FormatUint(r.Project.ID, 10),
			Handle:          r.Project.Handle,
			Name:            r.Project.Meta.Short,
			Status:          string(r.Project.Status),
			RulesNotCarried: r.RulesNotCarried,
		})
	}
	return toolkit.JSONResult(out)
}

// promotionArgs are the session and the choices a plan or an apply takes
func promotionArgs(ctx context.Context, req mcp.CallToolRequest) (*promotion.Session, promotion.Choices, error) {
	var c promotion.Choices
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, c, err
	}
	id, err := toolkit.ReqID(args, "sessionID")
	if err != nil {
		return nil, c, err
	}
	if _, err = toolkit.JSONArg(args, "nameMatches", "nameMatches", &c.NameMatches); err != nil {
		return nil, c, err
	}
	if _, err = toolkit.JSONArg(args, "llmProviders", "llmProviders", &c.LLMProviders); err != nil {
		return nil, c, err
	}
	c.OnExisting = toolkit.Str(args, "onExisting")
	c.AllowUnresolved = toolkit.Bool(args, "allowUnresolved")

	ses, err := promotion.SessionOf(ctx, id)
	if err != nil {
		return nil, c, err
	}
	return ses, c, nil
}

// compareOf keeps of a plan what needs a person's attention, and counts the
// rest
func compareOf(sessionID uint64, p *promotion.Plan) promotionCompare {
	out := promotionCompare{
		SessionID:   strconv.FormatUint(sessionID, 10),
		Resources:   p.Resources,
		Counts:      countActions(p.Items),
		Created:     []commands.ImportItem{},
		Changed:     []commands.ImportItem{},
		Refused:     []commands.ImportItem{},
		NameMatches: []commands.ImportItem{},
		Projects:    []commands.ImportItem{},
		Refusals:    p.Refusals,
		Leftovers:   p.Leftovers,
		Requires:    p.Requires,
	}
	out.Leftovers, out.LeftoversNotCompared = notCompared(p.Leftovers, p.LeftoversCompared, p.LeftoversComparedIn)
	for _, it := range p.Items {
		switch {
		case it.Kind == "project":
			out.Projects = append(out.Projects, it)
		case it.MatchedByName:
			out.NameMatches = append(out.NameMatches, it)
		case it.Action == commands.ImportActionRefuse:
			out.Refused = append(out.Refused, it)
		case it.Action == commands.ImportActionCreate || it.Action == commands.ImportActionCopy:
			out.Created = append(out.Created, it)
		case it.Action == commands.ImportActionUpdate && len(it.Changes) > 0:
			out.Changed = append(out.Changed, it)
		case it.Action == commands.ImportActionUpdate:
			out.Unchanged++
		}
	}
	return out
}

// leftoversNotCompared is why a release of chosen resources with no
// namespace chosen whole has no leftovers
const leftoversNotCompared = "not compared: a release of chosen resources leaves what this instance holds beyond it as it is, " +
	"so what is here and not in the release is unknown and nothing can be pruned; only a whole-instance release, or a " +
	"namespace exported whole, is compared for leftovers"

// notCompared is the leftovers as a plan or an apply gives them, and what of
// this instance they were not compared with
func notCompared(leftovers []string, all bool, in []string) ([]string, string) {
	switch {
	case all:
		return leftovers, ""
	case len(in) == 0:
		return nil, leftoversNotCompared
	}
	return leftovers, "compared only in namespace " + strings.Join(in, ", ") + ", exported whole: 'leftovers' lists what " +
		"this instance holds there beyond the release, and only there can it prune; anywhere else, what is here and " +
		"not in the release is unknown"
}

func countActions(items []commands.ImportItem) map[string]int {
	out := map[string]int{}
	for _, it := range items {
		out[it.Action]++
	}
	return out
}

func manifestHolds(m bundle.Manifest) map[string]int {
	out := map[string]int{}
	for _, p := range m.PartsOf(bundle.PartResources) {
		for _, it := range p.Holds {
			out[it.Kind]++
		}
	}
	return out
}

func manifestProjects(m bundle.Manifest) []string {
	out := []string{}
	for _, p := range m.PartsOf(bundle.PartProject) {
		out = append(out, p.Handle)
	}
	return out
}

func manifestSkipped(m bundle.Manifest) (out []string) {
	for _, s := range m.Skipped {
		out = append(out, s.Kind+" "+s.Handle+": "+s.Reason)
	}
	return
}
