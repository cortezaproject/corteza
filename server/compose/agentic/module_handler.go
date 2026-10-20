package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/values"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

type moduleHandler struct {
	reg    toolRegistrar
	agents agentService
}

// Declarations for these handlers are in module_tools.go, in the same order.
func ModuleHandler(reg toolRegistrar, agents agentService) *moduleHandler {
	h := &moduleHandler{reg: reg, agents: agents}
	h.register()
	return h
}

// resolveModule resolves the namespace and module refs the single-module tools
// all take. The module ref is required here — the lookup tool, which may omit
// it, resolves the namespace on its own.
func (h *moduleHandler) resolveModule(ctx context.Context, args map[string]any) (*cmpTypes.Module, error) {
	ns, err := lookupNamespaceArg(ctx, args)
	if err != nil {
		return nil, err
	}

	modRef, err := toolkit.ReqStr(args, "module")
	if err != nil {
		return nil, err
	}

	mod, err := resolveModuleRef(ctx, ns, modRef)
	if err != nil {
		return nil, err
	}

	return mod, nil
}

func (h *moduleHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ns, err := lookupNamespaceArg(ctx, args)
	if err != nil {
		return nil, err
	}

	if modRef := toolkit.Str(args, "module"); modRef != "" {
		// The same rule the other module tools resolve by: an unambiguous
		// partial name is the module that was meant.
		mod, err := resolveModuleRef(ctx, ns, modRef)
		if err != nil {
			return nil, err
		}

		if strings.EqualFold(toolkit.Str(args, "detail"), "full") {
			return toolkit.JSONResultWith(mod, moduleLinks(ctx, mod))
		}

		return toolkit.JSONResultWith(moduleSummary(mod), moduleLinks(ctx, mod))
	}

	f := cmpTypes.ModuleFilter{NamespaceID: ns.ID}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := cmpService.DefaultModule.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("module list", err)
	}

	// List mode is a slim projection and carries no fields at all: a module's
	// field list is the heavy part, and it is incidental when the caller is
	// picking one module out of many. Fetch a single module for the definition.
	type modItem struct {
		ID          uint64 `json:"moduleID,string"`
		NamespaceID uint64 `json:"namespaceID,string"`
		Name        string `json:"name"`
		Handle      string `json:"handle"`
	}

	items := make([]modItem, len(set))
	for i, mod := range set {
		items[i] = modItem{ID: mod.ID, NamespaceID: mod.NamespaceID, Name: mod.Name, Handle: mod.Handle}
	}

	return toolkit.JSONResult(map[string]any{
		"modules":        items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *moduleHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	handle, err := toolkit.ReqStr(args, "handle")
	if err != nil {
		return nil, err
	}

	ns, err := lookupNamespaceArg(ctx, args)
	if err != nil {
		return nil, err
	}

	mod := &cmpTypes.Module{
		NamespaceID:    ns.ID,
		Name:           name,
		Handle:         handle,
		CreatedByAgent: a.GetAgentIDFromContext(ctx),
	}

	var selfRefs []string
	if rawFields, ok := args["fields"]; ok && rawFields != nil {
		mod.Fields, err = parseModuleFields(rawFields)
		if err != nil {
			return nil, fmt.Errorf("invalid fields: %w", err)
		}
		if selfRefs, err = resolveRecordTargets(ctx, ns, mod.Fields, handle, name); err != nil {
			return nil, err
		}
	}

	if rawCfg, ok := args["config"]; ok && rawCfg != nil {
		mod.Config, err = parseModuleConfig(rawCfg)
		if err != nil {
			return nil, fmt.Errorf("invalid config: %w", err)
		}
	}

	mod, err = cmpService.DefaultModule.Create(ctx, mod)
	if err != nil {
		return nil, toolkit.Errf("module creation", err)
	}

	// A Record field pointing at the module itself gets its ID once there is one.
	if len(selfRefs) > 0 {
		for _, f := range mod.Fields {
			if slices.Contains(selfRefs, f.Name) {
				f.Options["moduleID"] = strconv.FormatUint(mod.ID, 10)
			}
		}
		if mod, err = cmpService.DefaultModule.Update(ctx, mod); err != nil {
			return nil, toolkit.Errf("module self-reference update", err)
		}
	}
	return moduleWriteResult(ctx, mod, args)
}

// resolveOwnRecordTargets is resolveRecordTargets for fields added to a stored
// module, which a field may name by the module's own handle.
func resolveOwnRecordTargets(ctx context.Context, mod *cmpTypes.Module, fields cmpTypes.ModuleFieldSet) error {
	ns, err := cmpService.DefaultNamespace.FindByID(ctx, mod.NamespaceID)
	if err != nil {
		return toolkit.Errf("namespace lookup", err)
	}
	self, err := resolveRecordTargets(ctx, ns, fields, mod.Handle, mod.Name)
	if err != nil {
		return err
	}
	for _, f := range fields {
		if slices.Contains(self, f.Name) {
			f.Options["moduleID"] = strconv.FormatUint(mod.ID, 10)
		}
	}
	return nil
}

// resolveRecordTargets turns a Record field's options.moduleID given as a
// handle or name into the ID of that module in the namespace. A field naming
// the module being written (selfHandle or selfName) is cleared and returned, to
// be set once the module has its ID.
func resolveRecordTargets(ctx context.Context, ns *cmpTypes.Namespace, fields cmpTypes.ModuleFieldSet, selfHandle, selfName string) (selfRefs []string, err error) {
	for _, f := range fields {
		if f == nil || f.Kind != "Record" || f.Options == nil {
			continue
		}
		raw, ok := f.Options["moduleID"].(string)
		ref := strings.TrimSpace(raw)
		if !ok || ref == "" || ref == "0" {
			continue
		}
		if _, numErr := strconv.ParseUint(ref, 10, 64); numErr == nil {
			continue
		}

		if (selfHandle != "" && strings.EqualFold(ref, selfHandle)) || (selfName != "" && strings.EqualFold(ref, selfName)) {
			delete(f.Options, "moduleID")
			selfRefs = append(selfRefs, f.Name)
			continue
		}

		target, err := resolveModuleRef(ctx, ns, ref)
		if err != nil {
			return nil, toolkit.WithCode(fmt.Errorf(
				"field %q (Record): options.moduleID %q is not a module of this namespace — it takes the target module's ID or handle: %w",
				f.Name, ref, err,
			), toolkit.CodeInvalidArgument, "")
		}
		f.Options["moduleID"] = strconv.FormatUint(target.ID, 10)
	}
	return selfRefs, nil
}

func (h *moduleHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	mod, err := h.resolveModule(ctx, args)
	if err != nil {
		return nil, err
	}

	// Absent leaves the value alone. Name and handle are not clearable — a
	// module without either is invalid — so an empty string is ignored rather
	// than treated as a clear.
	if v := toolkit.Str(args, "name"); v != "" {
		mod.Name = v
	}
	if v := toolkit.Str(args, "handle"); v != "" {
		mod.Handle = v
	}

	// Fields are the documented merge exception: incoming fields are matched by
	// name against the existing set instead of replacing it, and removeFields is
	// the escape hatch that makes deletion expressible.
	if rawFields, ok := args["fields"]; ok && rawFields != nil {
		incoming, err := parseModuleFields(rawFields)
		if err != nil {
			return nil, fmt.Errorf("invalid fields: %w", err)
		}
		withExpr, err := fieldsCarrying(rawFields, "expressions")
		if err != nil {
			return nil, fmt.Errorf("invalid fields: %w", err)
		}
		if err = resolveOwnRecordTargets(ctx, mod, incoming); err != nil {
			return nil, err
		}
		mod.Fields = mergeModuleFields(mod.Fields, incoming, withExpr)
	}

	if rawRemove, ok := args["removeFields"]; ok && rawRemove != nil {
		toRemove, err := parseStringArray(rawRemove)
		if err != nil {
			return nil, fmt.Errorf("invalid removeFields: %w", err)
		}
		mod.Fields = removeModuleFields(mod.Fields, toRemove)
	}

	// Config replaces wholesale: present-and-empty clears it.
	if rawCfg, ok := args["config"]; ok && rawCfg != nil {
		mod.Config, err = parseModuleConfig(rawCfg)
		if err != nil {
			return nil, fmt.Errorf("invalid config: %w", err)
		}
	}

	// Re-assign Place after any merges/removals
	for i, f := range mod.Fields {
		f.Place = i
	}

	if mod.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	mod, err = cmpService.DefaultModule.Update(ctx, mod)
	if err != nil {
		return nil, toolkit.Errf("module update", err)
	}
	return moduleWriteResult(ctx, mod, args)
}

// moduleWriteResult echoes the stored module and, beside it, whatever its field
// expressions cannot do.
//
// The store accepts an expression it will never be able to evaluate, and the
// failure lands on the next compose_record_create — worded as if the record
// were at fault, in a later call and often a later session. Reporting here is
// the same contract automation_taq_create keeps for an invalid graph: the write
// succeeds, and 'issues' says what is wrong.
func moduleWriteResult(ctx context.Context, mod *cmpTypes.Module, args map[string]any) (*mcp.CallToolResult, error) {
	extra := moduleExpressionExtras(ctx, mod)
	for k, v := range moduleLinks(ctx, mod) {
		extra[k] = v
	}

	// Summary by default, the same projection the lookup serves. A caller that
	// has just written a module is confirming what it asked for; the storage
	// configuration it never sent is thousands of tokens of answer to a question
	// nobody asked. detail=full is for the case that needs the field IDs.
	if strings.EqualFold(toolkit.Str(args, "detail"), "full") {
		return toolkit.JSONResultWithAny(mod, extra)
	}

	// The lookup's note explains the omission to a reader; a writer needs to
	// know the write is complete regardless of what it can see here.
	out := moduleSummary(mod)
	out["note"] = "The whole module is stored. Field storage detail (fieldID, timestamps, " +
		"DAL config) is omitted from this response only; pass detail=\"full\" if you need the field IDs."

	return toolkit.JSONResultWithAny(out, extra)
}

// moduleExpressionExtras is empty for a module whose expressions all work —
// absence is the clean result, the same way automation_taq_create reports a
// valid graph.
func moduleExpressionExtras(ctx context.Context, mod *cmpTypes.Module) map[string]any {
	extra := make(map[string]any)

	issues := values.ExpressionIssues(ctx, mod)
	if len(issues) == 0 {
		return extra
	}

	extra["issues"] = issues
	extra["note"] = "The module is stored. Every expression listed under 'issues' with severity " +
		"'error' fails on every record save until it is fixed with compose_module_update. " +
		"A value expression reads the record's fields by their bare names (and 'new'/'old' for " +
		"whole records); a validator reads 'value', 'oldValue' and 'values'. String literals need " +
		"double quotes."

	return extra
}

func (h *moduleHandler) del(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	mod, err := h.resolveModule(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultModule.DeleteByID(ctx, mod.NamespaceID, mod.ID); err != nil {
		return nil, toolkit.Errf("module delete", err)
	}

	if h.agents != nil {
		h.pruneModuleFromAgents(ctx, mod.ID)
	}

	return toolkit.TextResult("module %d deleted", mod.ID), nil
}

func (h *moduleHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsRef, err := toolkit.ReqRef(args, "namespace")
	if err != nil {
		return nil, err
	}

	ns, err := cmpService.DefaultNamespace.FindByAny(ctx, nsRef)
	if err != nil {
		return nil, toolkit.Errf("namespace lookup", err)
	}

	// The module ref is an ID here rather than the name-or-handle every other
	// module tool takes: a deleted module is excluded from every search path, so
	// FindByAny cannot resolve one and there is nothing to resolve against.
	modID, err := toolkit.ReqID(args, "moduleID")
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultModule.UndeleteByID(ctx, ns.ID, modID); err != nil {
		return nil, toolkit.Errf("module undelete", err)
	}

	return toolkit.TextResult("module %d restored", modID), nil
}

func (h *moduleHandler) pruneModuleFromAgents(ctx context.Context, moduleID uint64) {
	svcCtx := a.SetIdentityToContext(ctx, a.ServiceUser())

	agents, _, err := h.agents.Search(svcCtx, sysTypes.AgentFilter{})
	if err != nil {
		return
	}

	for _, ag := range agents {
		changed := false
		for i := range ag.Access.Tools {
			for j, allow := range ag.Access.Tools[i].Allow {
				filtered := ag.Access.Tools[i].Allow[j].ModuleIDs[:0]
				for _, mid := range allow.ModuleIDs {
					if mid != moduleID {
						filtered = append(filtered, mid)
					} else {
						changed = true
					}
				}
				ag.Access.Tools[i].Allow[j].ModuleIDs = filtered
			}
		}
		if changed {
			_, _ = h.agents.Update(svcCtx, ag)
		}
	}
}

// mergeModuleFields merges incoming fields into existing ones by name.
// Existing fields not present in incoming are kept. New fields are appended.
// An existing field keeps its stored expressions unless its incoming entry is
// one of withExpr, the names that carried an "expressions" key.
func mergeModuleFields(existing, incoming cmpTypes.ModuleFieldSet, withExpr map[string]bool) cmpTypes.ModuleFieldSet {
	result := make(cmpTypes.ModuleFieldSet, len(existing))
	copy(result, existing)

	for _, in := range incoming {
		found := false
		for _, ex := range result {
			if ex.Name == in.Name {
				// Preserve IDs and timestamps — update everything else
				in.ID = ex.ID
				in.ModuleID = ex.ModuleID
				in.NamespaceID = ex.NamespaceID
				in.CreatedAt = ex.CreatedAt
				if !withExpr[in.Name] {
					in.Expressions = ex.Expressions
				}
				*ex = *in
				found = true
				break
			}
		}
		if !found {
			result = append(result, in)
		}
	}

	return result
}

// removeModuleFields drops fields whose names are in the remove list.
func removeModuleFields(fields cmpTypes.ModuleFieldSet, names []string) cmpTypes.ModuleFieldSet {
	remove := make(map[string]bool, len(names))
	for _, n := range names {
		remove[n] = true
	}
	out := fields[:0]
	for _, f := range fields {
		if !remove[f.Name] {
			out = append(out, f)
		}
	}
	return out
}

// parseStringArray parses a JSON string or native array into []string.
func parseStringArray(raw interface{}) ([]string, error) {
	var data []byte
	switch v := raw.(type) {
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return nil, err
		}
	}
	var out []string
	return out, json.Unmarshal(data, &out)
}

// parseModuleConfig unmarshals a JSON string or object into ModuleConfig.
func parseModuleConfig(raw interface{}) (cmpTypes.ModuleConfig, error) {
	var data []byte
	switch v := raw.(type) {
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return cmpTypes.ModuleConfig{}, fmt.Errorf("cannot encode config: %w", err)
		}
	}
	var cfg cmpTypes.ModuleConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cmpTypes.ModuleConfig{}, fmt.Errorf("config must be a JSON object: %w", err)
	}
	return cfg, nil
}

// fieldsCarrying names the fields of a JSON string or array of fields whose
// object has the key.
func fieldsCarrying(raw interface{}, key string) (map[string]bool, error) {
	var data []byte
	switch v := raw.(type) {
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return nil, fmt.Errorf("cannot encode fields: %w", err)
		}
	}

	var objs []map[string]json.RawMessage
	if err := json.Unmarshal(data, &objs); err != nil {
		return nil, fmt.Errorf("fields must be a JSON array: %w", err)
	}

	out := make(map[string]bool, len(objs))
	for _, o := range objs {
		if _, ok := o[key]; !ok {
			continue
		}
		var name string
		if err := json.Unmarshal(o["name"], &name); err == nil {
			out[name] = true
		}
	}
	return out, nil
}

// parseModuleFields unmarshals a JSON string or array directly into ModuleFieldSet.
// Place is set from the array index since it has json:"-".
func parseModuleFields(raw interface{}) (cmpTypes.ModuleFieldSet, error) {
	var data []byte
	switch v := raw.(type) {
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return nil, fmt.Errorf("cannot encode fields: %w", err)
		}
	}

	var fields cmpTypes.ModuleFieldSet
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("fields must be a JSON array: %w", err)
	}

	for i, f := range fields {
		if f.Name == "" {
			return nil, toolkit.Requiredf("field[%d]: name is required", i)
		}
		if f.Kind == "" {
			return nil, toolkit.Requiredf("field[%d] %q: kind is required", i, f.Name)
		}
		f.Place = i
		if f.Options == nil {
			f.Options = cmpTypes.ModuleFieldOptions{}
		}
	}

	return fields, nil
}

// moduleSummary is a module as something reading its data needs it.
//
// The stored shape repeats moduleID and namespaceID on every field and carries
// each field's ID, timestamps and DAL storage encoding — about 500 bytes a
// field, so learning a seven-module namespace costs tens of kilobytes of an
// agent's context to say what a tenth of that would. None of it helps decide
// what a field means or how to filter on it. Editing a module does need the
// IDs, which is what detail=full is for.
func moduleSummary(m *cmpTypes.Module) map[string]any {
	fields := make([]map[string]any, 0, len(m.Fields))

	for _, f := range m.Fields {
		out := map[string]any{"name": f.Name, "kind": f.Kind}

		if f.Label != "" && f.Label != f.Name {
			out["label"] = f.Label
		}
		if f.Required {
			out["required"] = true
		}
		if f.Multi {
			out["multi"] = true
		}
		if len(f.Options) > 0 {
			out["options"] = f.Options
		}
		// The value a new record starts with, in the shape a write sends it.
		if len(f.DefaultValue) > 0 {
			dv := make([]map[string]string, 0, len(f.DefaultValue))
			for _, v := range f.DefaultValue {
				dv = append(dv, map[string]string{"value": v.Value})
			}
			out["defaultValue"] = dv
		}
		// A derived field cannot be written to, and a caller that does not know
		// that writes a value the next save overwrites.
		if f.Expressions.ValueExpr != "" {
			out["valueExpression"] = f.Expressions.ValueExpr
		}
		// What a save does to the value: cleaned, then refused when a test
		// holds; and what a read shows of it.
		if len(f.Expressions.Sanitizers) > 0 {
			out["sanitizers"] = f.Expressions.Sanitizers
		}
		if len(f.Expressions.Validators) > 0 {
			vv := make([]map[string]string, 0, len(f.Expressions.Validators))
			for _, v := range f.Expressions.Validators {
				vv = append(vv, map[string]string{"test": v.Test, "error": v.Error})
			}
			out["validators"] = vv
		}
		if len(f.Expressions.Formatters) > 0 {
			out["formatters"] = f.Expressions.Formatters
		}

		fields = append(fields, out)
	}

	out := map[string]any{
		"moduleID":    strconv.FormatUint(m.ID, 10),
		"namespaceID": strconv.FormatUint(m.NamespaceID, 10),
		"handle":      m.Handle,
		"name":        m.Name,
		"fields":      fields,
		"detail":      "summary",
		"note":        "Field storage detail (fieldID, timestamps, DAL config) is omitted; pass detail=\"full\" if you are editing the module rather than reading its data.",
	}
	// The rules that refuse a record repeating another one's values.
	if rr := m.Config.RecordDeDup.Rules; len(rr) > 0 {
		out["recordDeDup"] = map[string]any{"rules": rr}
	}
	// The module's own stamps stay: updatedAt is what an update passes back to
	// be refused if someone saved in between (createdAt stands in until the
	// first update).
	out["createdAt"] = m.CreatedAt
	if m.UpdatedAt != nil {
		out["updatedAt"] = m.UpdatedAt
	}
	return out
}
