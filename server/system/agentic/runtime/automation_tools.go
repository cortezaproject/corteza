package runtime

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
)

// agenticTriggerType is the resource type of a TAQ's onAgentic trigger.
const agenticTriggerType = "automation:trigger:agentic"

// mintedTools are the agent's TAQ and workflow tools, one per "taq_<id>" /
// "workflow_<id>" grant whose TAQ or workflow can be found.
func (r *runtime) mintedTools(ctx context.Context, agent *types.Agent) []Tool {
	var out []Tool
	for _, grant := range agent.Access.Tools {
		m, ok := types.ParseAgentMintedTool(grant.Name)
		if !ok || m.ID == 0 {
			continue
		}

		if m.Workflow {
			if r.workflowService == nil {
				continue
			}
			if wf, err := r.workflowService.FindByID(ctx, m.ID); err == nil && wf != nil {
				out = append(out, workflowTool(grant, wf))
			}
			continue
		}

		if r.taqService == nil {
			continue
		}
		if taq, err := r.taqService.FindByID(ctx, m.ID); err == nil && taq != nil {
			out = append(out, taqTool(grant, taq))
		}
	}
	return out
}

// mintedTitles maps each TAQ and workflow tool to its title.
func mintedTitles(tools []Tool) map[string]string {
	out := map[string]string{}
	for _, t := range tools {
		if _, ok := types.ParseAgentMintedTool(t.Name); ok && t.Title != "" {
			out[t.Name] = t.Title
		}
	}
	return out
}

// taqTool is the tool a "taq_<id>" grant gives the model. Its input is the
// onAgentic trigger's input schema, or the TAQ's scope when it has none.
func taqTool(grant types.AgentAccessTool, taq *autoTypes.NgAutomation) Tool {
	title := grant.Name
	switch {
	case taq.Meta != nil && taq.Meta.Short != "":
		title = taq.Meta.Short
	case taq.Handle != "":
		title = taq.Handle
	}

	var about string
	if taq.Meta != nil {
		about = taq.Meta.Description
	}

	var (
		props      map[string]any
		required   []string
		entryPoint string
	)
	if trigger := agenticTrigger(taq); trigger != nil {
		props, required = triggerProperties(trigger.InputSchema)
		entryPoint = trigger.Handle
	} else {
		props = scopeProperties(taq.Scope)
	}

	return Tool{
		Name:             grant.Name,
		Title:            title,
		Description:      mintedDescription(fmt.Sprintf("Runs the %q TAQ.", title), grant, about),
		InputSchema:      inputSchema(props, required, grant.Context, false),
		mintedEntryPoint: entryPoint,
	}
}

// workflowTool is the tool a "workflow_<id>" grant gives the model. Its input
// is the workflow's scope, with the inputs its meta declares laid over it.
func workflowTool(grant types.AgentAccessTool, wf *autoTypes.Workflow) Tool {
	title := grant.Name
	switch {
	case wf.Meta != nil && wf.Meta.Name != "":
		title = wf.Meta.Name
	case wf.Handle != "":
		title = wf.Handle
	}

	var about string
	props := scopeProperties(wf.Scope)
	var required []string
	if wf.Meta != nil {
		about = wf.Meta.Description
		for _, in := range wf.Meta.Input {
			if in.Name == "" {
				continue
			}
			prop := map[string]any{}
			if len(in.Types) > 0 {
				prop = automationJSONType(in.Types[0])
			}
			if in.Label != "" {
				prop["description"] = in.Label
			}
			props[in.Name] = prop
			if in.Required {
				required = append(required, in.Name)
			}
		}
	}

	return Tool{
		Name:        grant.Name,
		Title:       title,
		Description: mintedDescription(fmt.Sprintf("Runs the %q workflow.", title), grant, about),
		InputSchema: inputSchema(props, required, grant.Context, true),
	}
}

// mintedDescription is what the model chooses a TAQ or workflow tool on: the
// grant's description, else the automation's own, and the inputs the grant
// pins.
func mintedDescription(lead string, grant types.AgentAccessTool, about string) string {
	desc := lead
	switch {
	case grant.Description != "":
		desc += "\n\n" + grant.Description
	case about != "":
		desc += "\n\n" + about
	}

	if len(grant.Context.Overrides) > 0 {
		pinned := make([]string, 0, len(grant.Context.Overrides))
		for k := range grant.Context.Overrides {
			pinned = append(pinned, k)
		}
		sort.Strings(pinned)
		desc += fmt.Sprintf("\n\nPinned: %s (set by the grant, so not inputs).", strings.Join(pinned, ", "))
	}
	return desc
}

// inputSchema is the object schema the model sees: overridden inputs are left
// out, and an input with a default is no longer required.
func inputSchema(props map[string]any, required []string, c types.AgentAccessToolContext, open bool) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	for k := range c.Overrides {
		delete(props, k)
	}

	req := make([]string, 0, len(required))
	for _, name := range required {
		if _, pinned := c.Overrides[name]; pinned {
			continue
		}
		if _, defaulted := c.Defaults[name]; defaulted {
			continue
		}
		req = append(req, name)
	}

	out := map[string]any{"type": "object", "properties": props}
	if len(req) > 0 {
		out["required"] = req
	}
	if open {
		out["additionalProperties"] = true
	}
	return out
}

// agenticTrigger is the TAQ's onAgentic trigger, nil when it has none.
func agenticTrigger(taq *autoTypes.NgAutomation) *autoTypes.NgAutomationTrigger {
	for _, t := range taq.Triggers {
		if t != nil && t.ResourceType == agenticTriggerType {
			return t
		}
	}
	return nil
}

// triggerProperties are a trigger's declared inputs as JSON Schema properties.
func triggerProperties(schema autoTypes.NgAutomationTriggerSchema) (map[string]any, []string) {
	props := make(map[string]any, len(schema))
	var required []string
	for _, p := range schema {
		if p.Name == "" {
			continue
		}
		prop := automationJSONType(p.Type)
		if p.Description != "" {
			prop["description"] = p.Description
		}
		props[p.Name] = prop
		if p.Required {
			required = append(required, p.Name)
		}
	}
	return props, required
}

// scopeProperties are an automation's scope variables as JSON Schema
// properties, typed by the values stored for them.
func scopeProperties(scope *expr.Vars) map[string]any {
	props := map[string]any{}
	if scope == nil {
		return props
	}
	_ = scope.Each(func(k string, v expr.TypedValue) error {
		if v == nil {
			props[k] = map[string]any{}
			return nil
		}
		if v.Type() == "Any" {
			props[k] = goJSONType(v.Get())
			return nil
		}
		props[k] = automationJSONType(v.Type())
		return nil
	})
	return props
}

// goJSONType is the JSON Schema of an untyped stored value.
func goJSONType(v any) map[string]any {
	switch v.(type) {
	case string:
		return map[string]any{"type": "string"}
	case bool:
		return map[string]any{"type": "boolean"}
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return map[string]any{"type": "integer"}
	case float32, float64:
		return map[string]any{"type": "number"}
	case []any:
		return map[string]any{"type": "array"}
	default:
		return map[string]any{"type": "object"}
	}
}

// automationJSONType is the JSON Schema of a value of an automation type; a
// type JSON has no counterpart for is left open.
func automationJSONType(t string) map[string]any {
	if inner, ok := strings.CutSuffix(t, "[]"); ok {
		return map[string]any{"type": "array", "items": automationJSONType(inner)}
	}

	switch t {
	case "String", "Handle", "ID", "DateTime", "Duration", "Url", "Bytes":
		return map[string]any{"type": "string"}
	case "Integer", "UnsignedInteger":
		return map[string]any{"type": "integer"}
	case "Number", "Float":
		return map[string]any{"type": "number"}
	case "Boolean":
		return map[string]any{"type": "boolean"}
	case "Vars", "KV", "KVV", "Any", "Meta":
		return map[string]any{"type": "object"}
	case "Array":
		return map[string]any{"type": "array"}
	case "":
		return map[string]any{}
	default:
		return map[string]any{"description": "A " + t + " value."}
	}
}

// mintedDispatch is the registry call behind a TAQ or workflow tool: the TAQ
// runs through automation_taq_exec from its onAgentic trigger when it has one,
// the workflow through automation_workflow_exec. args are the call's
// arguments with the grant's context already applied.
func mintedDispatch(tool Tool, name string, args map[string]any) (string, map[string]any, bool) {
	m, ok := types.ParseAgentMintedTool(name)
	if !ok || m.ID == 0 {
		return "", nil, false
	}

	id := strconv.FormatUint(m.ID, 10)
	if m.Workflow {
		return "automation_workflow_exec", map[string]any{"workflow": id, "input": args}, true
	}

	out := map[string]any{"taq": id, "input": args}
	if tool.mintedEntryPoint != "" {
		out["entryPoint"] = tool.mintedEntryPoint
	}
	return "automation_taq_exec", out, true
}
