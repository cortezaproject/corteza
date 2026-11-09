package agentic

import (
	"context"
	"fmt"
	"strings"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in skill_tools.go, in the same order.
type skillHandler struct {
	reg toolRegistrar
	lib skills.Registry
}

// SkillHandler exposes the skill library the agentic runtime already reads.
//
// The runtime injects a skill AFTER a tool has run, which corrects the next
// call and not the one that was wrong. Over HTTP nothing injected anything at
// all, so a client outside @Human — the case this tool exists for — had no way
// to reach the library. A tool is the way in that works on both surfaces,
// because it is only text in a result.
func SkillHandler(reg toolRegistrar, lib skills.Registry) *skillHandler {
	h := &skillHandler{reg: reg, lib: lib}
	h.register()
	h.announce()
	return h
}

// instructionAdder is a registrar that also carries initialize instructions.
type instructionAdder interface {
	AddInstructions(text string)
}

// announce puts each skill that must be read before its tools are called into
// the text a client gets at initialize. A skill found only through its trigger
// tools arrives after the work it governs is already done — a custom app is
// written long before system_application_source_set is called.
func (h *skillHandler) announce() {
	adder, ok := h.reg.(instructionAdder)
	if !ok || h.lib == nil {
		return
	}

	for _, s := range h.lib.All() {
		if s.Announce == "" {
			continue
		}
		adder.AddInstructions(fmt.Sprintf(
			"%s Read it first with system_skill_lookup {\"skill\": %q}.", s.Announce, s.Name,
		))
	}
}

type skillItem struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Tools       []string        `json:"tools,omitempty"`
	Body        string          `json:"body,omitempty"`
	References  []referenceItem `json:"references,omitempty"`
}

// referenceItem names one of a skill's references; File, the reference's own
// text, is read with 'file'.
type referenceItem struct {
	File  string `json:"file"`
	Title string `json:"title,omitempty"`
}

type referenceBody struct {
	Skill string `json:"skill"`
	File  string `json:"file"`
	Body  string `json:"body"`
}

func (h *skillHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	if h.lib == nil {
		return nil, fmt.Errorf("skill library is not loaded on this instance")
	}

	tool := strings.TrimSpace(toolkit.Str(args, "tool"))
	render := renderFor(ctx, tool)

	file := strings.TrimSuffix(strings.TrimSpace(toolkit.Str(args, "file")), ".md")

	if name := strings.TrimSpace(toolkit.Str(args, "skill")); name != "" {
		for _, s := range h.lib.All() {
			if s.Name != name {
				continue
			}
			if file == "" {
				return toolkit.JSONResult(render(s))
			}
			return reference(ctx, s, file)
		}
		// A tool name passed as 'skill' is read as 'tool'.
		if len(h.lib.ForTool(name)) > 0 || h.isTool(name) {
			return h.forTool(name, renderFor(ctx, name))
		}
		return nil, fmt.Errorf("no such skill or tool %q — call this tool with no arguments to list the skills", name)
	}

	if tool != "" {
		return h.forTool(tool, render)
	}

	all := h.lib.All()
	out := make([]skillItem, 0, len(all))
	for _, s := range all {
		out = append(out, skillItem{Name: s.Name, Description: s.Description, Tools: s.Triggers})
	}

	return toolkit.JSONResult(map[string]any{"skills": out})
}

// reference returns one of a skill's references, in a project session with
// its tools named as the project tools.
func reference(ctx context.Context, s *skills.Skill, file string) (*mcp.CallToolResult, error) {
	ref := s.Reference(file)
	if ref == nil {
		names := make([]string, 0, len(s.References))
		for _, r := range s.References {
			names = append(names, r.Name)
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("skill %q has no references; read it with 'skill' alone", s.Name)
		}
		return nil, fmt.Errorf("skill %q has no reference %q — its references are %s", s.Name, file, strings.Join(names, ", "))
	}

	body := ref.Body
	if hmcp.ScopeFromContext(ctx).Group == hmcp.GroupProject {
		body = projectToolNames().Replace(body)
	}
	return toolkit.JSONResult(referenceBody{Skill: s.Name, File: ref.Name, Body: body})
}

// forTool returns every skill one tool triggers, with its own text: the caller
// is about to make that call, so a name and a summary would only cost it a
// second round trip. A skill's references are named, read with 'file'.
func (h *skillHandler) forTool(tool string, render func(*skills.Skill) skillItem) (*mcp.CallToolResult, error) {
	hits := h.lib.ForTool(tool)
	out := make([]skillItem, 0, len(hits))
	for _, s := range hits {
		out = append(out, render(s))
	}
	return toolkit.JSONResult(map[string]any{"tool": tool, "skills": out})
}

// toolChecker is a registrar that can say whether a tool is registered.
type toolChecker interface {
	HasTool(name string) bool
}

func (h *skillHandler) isTool(name string) bool {
	tc, ok := h.reg.(toolChecker)
	return ok && tc.HasTool(name)
}

// renderFor is how a skill reads to a caller: with project tool names in a
// project session or when asked for a project tool, as written otherwise.
func renderFor(ctx context.Context, tool string) func(*skills.Skill) skillItem {
	if hmcp.ScopeFromContext(ctx).Group == hmcp.GroupProject || strings.HasPrefix(tool, "system_project_") {
		return projectSkill
	}
	return whole
}

// whole is a skill's own text and the references it names.
func whole(s *skills.Skill) skillItem {
	it := skillItem{Name: s.Name, Description: s.Description, Tools: s.Triggers, Body: s.Body}
	for _, r := range s.References {
		it.References = append(it.References, referenceItem{File: r.Name, Title: r.Title})
	}
	return it
}

// projectSkillNote heads a skill read in a project session.
const projectSkillNote = "In a project session every tool this skill names is written as the project tool that does " +
	"its job (system_project_<kind>_<verb>): it takes projectID where the generic tool takes a namespace, " +
	"and keeps what it builds inside the project."

// projectSkill is a skill as a project session reads it: the generic tools it
// names are the project tools that session can call.
func projectSkill(s *skills.Skill) skillItem {
	r := projectToolNames()
	it := whole(s)
	if body := r.Replace(it.Body); body != it.Body {
		it.Body = projectSkillNote + "\n\n" + body
	}

	seen := map[string]bool{}
	tools := make([]string, 0, len(it.Tools))
	for _, t := range it.Tools {
		t = r.Replace(t)
		if !seen[t] {
			seen[t] = true
			tools = append(tools, t)
		}
	}
	it.Tools = tools
	return it
}
