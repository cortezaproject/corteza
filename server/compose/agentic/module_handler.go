package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"reflect"
	"slices"
	"sort"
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

		res, err := toolkit.JSONResultWith(moduleSummary(mod), moduleLinks(ctx, mod))
		return toolkit.AsItem(res, mod), err
	}

	f := cmpTypes.ModuleFilter{NamespaceID: ns.ID}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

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
	items := make([]modItem, len(set))
	for i, mod := range set {
		items[i] = modItem{src: mod, ID: mod.ID, NamespaceID: mod.NamespaceID, Name: mod.Name, Handle: mod.Handle, Labels: labelargs.Keys(mod.Labels)}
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
	if mod.Labels, err = labelargs.Apply(ctx, args, ns.ProjectID, mod); err != nil {
		return nil, err
	}
	if mod.Meta, err = applyModuleTile(args, mod.Meta); err != nil {
		return nil, err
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
		incoming, err := parseFieldEntries(rawFields)
		if err != nil {
			return nil, fmt.Errorf("invalid fields: %w", err)
		}
		var listed cmpTypes.ModuleFieldSet
		if mod.Fields, listed, err = mergeModuleFields(mod.Fields, incoming); err != nil {
			return nil, fmt.Errorf("invalid fields: %w", err)
		}
		if err = resolveOwnRecordTargets(ctx, mod, listed); err != nil {
			return nil, err
		}
	}

	if rawRemove, ok := args["removeFields"]; ok && rawRemove != nil {
		toRemove, err := parseStringArray(rawRemove)
		if err != nil {
			return nil, fmt.Errorf("invalid removeFields: %w", err)
		}
		mod.Fields = removeModuleFields(mod.Fields, toRemove)
	}

	if err = refuseConsequences(ctx, args, mod, false); err != nil {
		return nil, err
	}
	mod.FixUses = toolkit.Bool(args, confirmConsequencesArg) && toolkit.Bool(args, fixUsesArg)

	if rawCfg, ok := args["config"]; ok && rawCfg != nil {
		mod.Config, err = mergeModuleConfig(mod.Config, rawCfg)
		if err != nil {
			return nil, fmt.Errorf("invalid config: %w", err)
		}
	}

	// Re-assign Place after any merges/removals
	for i, f := range mod.Fields {
		f.Place = i
	}
	if mod.Labels, err = applyLabels(ctx, args, mod.NamespaceID, mod); err != nil {
		return nil, err
	}
	if mod.Meta, err = applyModuleTile(args, mod.Meta); err != nil {
		return nil, err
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

	if err = refuseConsequences(ctx, args, mod, true); err != nil {
		return nil, err
	}

	if err = cmpService.DefaultModule.DeleteByID(ctx, mod.NamespaceID, mod.ID); err != nil {
		return nil, toolkit.Errf("module delete", err)
	}

	if h.agents != nil {
		h.pruneModuleFromAgents(ctx, mod.ID)
	}

	return toolkit.Done("module %d deleted", mod.ID), nil
}

// refuseConsequences refuses saving mod's fields, or deleting it, when that
// would lose data or break what uses the module, naming each cost, unless the
// call confirms them.
func refuseConsequences(ctx context.Context, args map[string]any, mod *cmpTypes.Module, deleting bool) error {
	cc, err := cmpService.DefaultModule.Consequences(ctx, mod.NamespaceID, mod.ID, mod.Fields, deleting)
	if err != nil {
		return toolkit.Errf("module consequences", err)
	}
	if c := cc.Unmoved(); c != nil {
		return fmt.Errorf("nothing was changed: %d records hold the option %q of field %q, which this removes. "+
			"Say where their values go in the field's options.%s, e.g. {%q: %q} to move them to another option "+
			"the field keeps, or {%q: \"\"} to clear them",
			c.Records+c.LiveRecords, c.Option, c.Field, cmpTypes.ModuleFieldOptionMoves, c.Option, "<option>", c.Option)
	}
	if len(cc.Changes) == 0 || toolkit.Bool(args, confirmConsequencesArg) {
		return nil
	}

	lines := make([]string, 0, len(cc.Changes))
	for _, c := range cc.Changes {
		what := "the module"
		switch c.Kind {
		case cmpTypes.ModuleConsequenceFieldDeleted:
			what = fmt.Sprintf("field %q", c.Field)
		case cmpTypes.ModuleConsequenceOptionRemoved:
			what = fmt.Sprintf("option %q of field %q", c.Option, c.Field)
		}
		line := fmt.Sprintf("%s: %d records hold values here, %d in the live version", what, c.Records, c.LiveRecords)
		if len(c.Uses) > 0 {
			uses := make([]string, 0, len(c.Uses))
			for _, u := range c.Uses {
				at := u.Path
				if at == "" {
					at = u.Form
				}
				use := fmt.Sprintf("%s %q (%s)", u.ResourceType, u.Name, at)
				if u.Fixable && !deleting {
					use += " — " + fixUsesArg + " takes it out"
				}
				uses = append(uses, use)
			}
			line += "; used by " + strings.Join(uses, ", ")
		}
		lines = append(lines, line)
	}

	return fmt.Errorf("nothing was changed: this would lose data or break what uses it. %s. "+
		"Fix those uses first, or call again with %s=true to go ahead anyway",
		strings.Join(lines, ". "), confirmConsequencesArg)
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
	modID, err := toolkit.ReqID(args, "module")
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultModule.UndeleteByID(ctx, ns.ID, modID); err != nil {
		return nil, toolkit.Errf("module undelete", err)
	}

	return toolkit.Done("module %d restored", modID), nil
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
// Existing fields not present in incoming are kept and new fields are
// appended. An existing field changes only the keys its entry carries; listed
// is every field an entry named, as merged.
func mergeModuleFields(existing cmpTypes.ModuleFieldSet, incoming []fieldEntry) (result, listed cmpTypes.ModuleFieldSet, err error) {
	result = make(cmpTypes.ModuleFieldSet, len(existing))
	copy(result, existing)

	for _, in := range incoming {
		if ex := result.FindByName(in.field.Name); ex != nil {
			merged := *ex
			for k := range in.keys {
				fieldWritable[k](&merged, in.field)
			}
			if merged.Options == nil {
				merged.Options = cmpTypes.ModuleFieldOptions{}
			}
			*ex = merged
			listed = append(listed, ex)
			continue
		}

		if in.field.Kind == "" {
			return nil, nil, toolkit.Requiredf("field %q is new: kind is required", in.field.Name)
		}
		if err := canonicalKind(in.field); err != nil {
			return nil, nil, err
		}
		result = append(result, in.field)
		listed = append(listed, in.field)
	}

	return result, listed, nil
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

// mergeModuleConfig changes the config sections raw names, each replaced
// whole (sent empty clears it), and keeps the stored ones it leaves out.
func mergeModuleConfig(stored cmpTypes.ModuleConfig, raw interface{}) (cmpTypes.ModuleConfig, error) {
	var data []byte
	switch v := raw.(type) {
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return stored, fmt.Errorf("cannot encode config: %w", err)
		}
	}

	var sent map[string]json.RawMessage
	if err := json.Unmarshal(data, &sent); err != nil {
		return stored, fmt.Errorf("config must be a JSON object: %w", err)
	}

	base, err := json.Marshal(stored)
	if err != nil {
		return stored, err
	}
	var merged map[string]json.RawMessage
	if err = json.Unmarshal(base, &merged); err != nil {
		return stored, err
	}
	for k, v := range sent {
		merged[k] = v
	}

	if data, err = json.Marshal(merged); err != nil {
		return stored, err
	}
	var cfg cmpTypes.ModuleConfig
	if err = json.Unmarshal(data, &cfg); err != nil {
		return stored, fmt.Errorf("config must be a JSON object: %w", err)
	}
	return cfg, nil
}

// canonicalKind writes f's kind as the platform does ("string" is String), or
// names the kinds it may take.
func canonicalKind(f *cmpTypes.ModuleField) error {
	kind, ok := cmpTypes.CanonicalModuleFieldKind(f.Kind)
	if !ok {
		return toolkit.WithCode(fmt.Errorf("field %q: kind %q is not one @Human has; use one of %s",
			f.Name, f.Kind, strings.Join(cmpTypes.ModuleFieldKinds, ", ")), toolkit.CodeInvalidArgument, "")
	}
	f.Kind = kind
	return nil
}

// parseModuleFields reads the fields of a new module: every one needs a kind.
func parseModuleFields(raw interface{}) (cmpTypes.ModuleFieldSet, error) {
	entries, err := parseFieldEntries(raw)
	if err != nil {
		return nil, err
	}
	fields := make(cmpTypes.ModuleFieldSet, 0, len(entries))
	for i, e := range entries {
		if e.field.Kind == "" {
			return nil, toolkit.Requiredf("field[%d] %q: kind is required", i, e.field.Name)
		}
		if err := canonicalKind(e.field); err != nil {
			return nil, err
		}
		fields = append(fields, e.field)
	}
	return fields, nil
}

// parseFieldEntries reads a JSON string or array of field objects. Place is
// set from the array index since it has json:"-".
func parseFieldEntries(raw interface{}) ([]fieldEntry, error) {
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

	out := make([]fieldEntry, 0, len(objs))
	for i, obj := range objs {
		e, err := parseFieldEntry(obj)
		if err != nil {
			return nil, fmt.Errorf("field[%d]: %w", i, err)
		}
		if e.field.Name == "" {
			return nil, toolkit.Requiredf("field[%d]: name is required", i)
		}
		e.field.Place = i
		if e.field.Options == nil {
			e.field.Options = cmpTypes.ModuleFieldOptions{}
		}
		out = append(out, e)
	}

	return out, nil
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
	if ll := labelargs.Keys(m.Labels); len(ll) > 0 {
		out["labels"] = ll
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

// fieldEntry is one field of a fields argument: the field, and the keys its
// object carried.
type fieldEntry struct {
	field *cmpTypes.ModuleField
	keys  map[string]bool
}

// fieldWritable copies each key a field entry may carry onto a stored field.
var fieldWritable = map[string]func(dst, src *cmpTypes.ModuleField){
	"kind":         func(d, s *cmpTypes.ModuleField) { d.Kind = s.Kind },
	"label":        func(d, s *cmpTypes.ModuleField) { d.Label = s.Label },
	"options":      func(d, s *cmpTypes.ModuleField) { d.Options = s.Options },
	"config":       func(d, s *cmpTypes.ModuleField) { d.Config = s.Config },
	"isRequired":   func(d, s *cmpTypes.ModuleField) { d.Required = s.Required },
	"isMulti":      func(d, s *cmpTypes.ModuleField) { d.Multi = s.Multi },
	"defaultValue": func(d, s *cmpTypes.ModuleField) { d.DefaultValue = s.DefaultValue },
	"labels":       func(d, s *cmpTypes.ModuleField) { d.Labels = s.Labels },
	"expressions":  func(d, s *cmpTypes.ModuleField) { d.Expressions = s.Expressions },

	"expressions.value":      func(d, s *cmpTypes.ModuleField) { d.Expressions.ValueExpr = s.Expressions.ValueExpr },
	"expressions.sanitizers": func(d, s *cmpTypes.ModuleField) { d.Expressions.Sanitizers = s.Expressions.Sanitizers },
	"expressions.validators": func(d, s *cmpTypes.ModuleField) { d.Expressions.Validators = s.Expressions.Validators },
	"expressions.formatters": func(d, s *cmpTypes.ModuleField) { d.Expressions.Formatters = s.Expressions.Formatters },
}

// fieldAliases are the keys a module lookup's summary shows a field with,
// each with the write key it stands for.
var fieldAliases = map[string]string{
	"required":        "isRequired",
	"multi":           "isMulti",
	"valueExpression": "expressions.value",
	"sanitizers":      "expressions.sanitizers",
	"validators":      "expressions.validators",
	"formatters":      "expressions.formatters",
}

// fieldReadOnly are the keys of a stored field (detail=full) that a write
// ignores: the server owns them.
var fieldReadOnly = map[string]bool{
	"fieldID": true, "tenantID": true, "projectID": true, "namespaceID": true, "moduleID": true,
	"createdAt": true, "updatedAt": true, "deletedAt": true, "createdByAgent": true,
}

// parseFieldEntry decodes one field object, mapping lookup's summary keys to
// the write keys and refusing a key no field has.
func parseFieldEntry(obj map[string]json.RawMessage) (fieldEntry, error) {
	var (
		e     = fieldEntry{field: &cmpTypes.ModuleField{}, keys: map[string]bool{}}
		write = make(map[string]json.RawMessage, len(obj))
		expr  = map[string]json.RawMessage{}
	)

	for k, v := range obj {
		switch {
		case k == "name":
			write[k] = v
		case fieldReadOnly[k]:
		case fieldWritable[k] != nil && !strings.HasPrefix(k, "expressions."):
			write[k] = v
			e.keys[k] = true
		case fieldAliases[k] != "":
			to := fieldAliases[k]
			if sub, ok := strings.CutPrefix(to, "expressions."); ok {
				if _, both := obj["expressions"]; both {
					return e, fmt.Errorf("%q and \"expressions\" both set the field's expressions; send one of them", k)
				}
				expr[sub] = v
				e.keys[to] = true
				continue
			}
			if other, both := obj[to]; both && !jsonEqual(other, v) {
				return e, fmt.Errorf("%q and %q disagree; send one of them", k, to)
			}
			write[to] = v
			e.keys[to] = true
		default:
			return e, fmt.Errorf("%q is not a field key%s", k, nearestFieldKey(k))
		}
	}

	if len(expr) > 0 {
		raw, err := json.Marshal(expr)
		if err != nil {
			return e, err
		}
		write["expressions"] = raw
	}

	raw, err := json.Marshal(write)
	if err != nil {
		return e, err
	}
	if err = json.Unmarshal(raw, e.field); err != nil {
		return e, err
	}
	return e, nil
}

func jsonEqual(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

// nearestFieldKey suggests the field key k is closest to, when one is close.
func nearestFieldKey(k string) string {
	var (
		best string
		dist = 4
	)
	for _, cand := range fieldKeyNames() {
		if d := editDistance(strings.ToLower(k), strings.ToLower(cand)); d < dist {
			best, dist = cand, d
		}
	}
	if best == "" {
		return "; a field takes " + strings.Join(fieldKeyNames(), ", ")
	}
	return fmt.Sprintf("; did you mean %q?", best)
}

func fieldKeyNames() []string {
	out := []string{"name"}
	for k := range fieldWritable {
		if !strings.HasPrefix(k, "expressions.") {
			out = append(out, k)
		}
	}
	for k := range fieldAliases {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// modItem is a module in list mode.
type modItem struct {
	src         toolkit.Resource
	ID          uint64   `json:"moduleID,string"`
	NamespaceID uint64   `json:"namespaceID,string"`
	Name        string   `json:"name"`
	Handle      string   `json:"handle"`
	Labels      []string `json:"labels,omitempty"`
}

func (i modItem) ItemSource() toolkit.Resource { return i.src }
