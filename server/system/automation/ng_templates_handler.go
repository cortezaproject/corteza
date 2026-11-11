package automation

import (
	"bytes"
	"context"
	"io"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

type (
	ngTemplatesHandler struct {
		reg    constructSvc
		tReg   typeRegistry
		h      *templatesHandler
		opener attachmentOpener
	}

	// attachmentOpener resolves an uploaded attachment to its content and
	// filename, so a template email can attach files chosen in the builder.
	attachmentOpener interface {
		OpenAttachment(ctx context.Context, id uint64) (io.Reader, string, error)
	}
)

// attachmentOpenerOverride lets a higher layer (compose) swap the opener used by
// the template email step for one that also reads compose attachments.
var attachmentOpenerOverride attachmentOpener

// SetAttachmentOpener overrides the attachment opener the template email step
// uses, so it can resolve attachments from stores this package cannot import.
func SetAttachmentOpener(o attachmentOpener) { attachmentOpenerOverride = o }

func NgTemplatesHandler(reg constructSvc, tReg typeRegistry, tSvc templateService, opener attachmentOpener) *ngTemplatesHandler {
	ngh := &ngTemplatesHandler{
		reg:    reg,
		tReg:   tReg,
		opener: opener,
		h: &templatesHandler{
			tSvc: tSvc,
		},
	}

	ngh.register()
	return ngh
}

func (h ngTemplatesHandler) register() {
	h.reg.AddFunctions(
		h.Lookup(),
		h.Render(),
		h.SendFromTemplate(),
	)
}

func (h ngTemplatesHandler) Lookup() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "templatesLookup",
		Kind:   "function",
		Groups: []string{"Templates"},
		Labels: map[string]string{"templates": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Find Template",
			Description: "Look up a template by ID or handle",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "search"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "Template"}, Required: true},
		},

		Results: []*atypes.Param{
			{ArgumentName: "template", Types: []string{"Template"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "TemplateSelector", Label: "Template", Argument: "lookup"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &templatesLookupArgs{
				hasLookup: in.Has("lookup"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("Template").Type():
					args.lookupRes = aux.Get().(*types.Template)
				}
			}

			var results *templatesLookupResults
			if results, err = h.h.lookup(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, err := h.tReg.Type("Template").Cast(results.Template); err == nil {
				_ = expr.Assign(out, "template", tval)
			}
			return
		},
	}
}

func (h ngTemplatesHandler) Search() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "templatesSearch",
		Kind:   "function",
		Groups: []string{"Templates"},
		Labels: map[string]string{"templates": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Search Templates",
			Description: "Search templates with filters",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "filter"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "handle", Types: []string{"String"}},
			{ArgumentName: "type", Types: []string{"String"}},
			{ArgumentName: "ownerID", Types: []string{"ID"}},
			{ArgumentName: "partial", Types: []string{"Boolean"}},
			{ArgumentName: "labels", Types: []string{"LabelValue"}},
			{ArgumentName: "sort", Types: []string{"String"}},
			{ArgumentName: "limit", Types: []string{"UnsignedInteger"}},
			{ArgumentName: "incTotal", Types: []string{"Boolean"}},
			{ArgumentName: "incPageNavigation", Types: []string{"Boolean"}},
			{ArgumentName: "pageCursor", Types: []string{"String"}},
		},

		Results: []*atypes.Param{
			{ArgumentName: "templates", Types: []string{"Template"}, IsArray: true},
			{ArgumentName: "total", Types: []string{"UnsignedInteger"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Handle", Argument: "handle"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Type", Argument: "type"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Owner ID", Argument: "ownerID"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Partial", Argument: "partial"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Sort", Argument: "sort"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Limit", Argument: "limit"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Include Total", Argument: "incTotal"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Include Page Navigation", Argument: "incPageNavigation"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Page Cursor", Argument: "pageCursor"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &templatesSearchArgs{
				hasHandle:            in.Has("handle"),
				hasType:              in.Has("type"),
				hasOwnerID:           in.Has("ownerID"),
				hasPartial:           in.Has("partial"),
				hasLabels:            in.Has("labels"),
				hasSort:              in.Has("sort"),
				hasLimit:             in.Has("limit"),
				hasIncTotal:          in.Has("incTotal"),
				hasIncPageNavigation: in.Has("incPageNavigation"),
				hasPageCursor:        in.Has("pageCursor"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			var results *templatesSearchResults
			if results, err = h.h.search(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			var tarr = make([]expr.TypedValue, len(results.Templates))
			for i := range results.Templates {
				if tarr[i], err = h.tReg.Type("Template").Cast(results.Templates[i]); err != nil {
					return
				}
			}
			if tval, err := expr.NewArray(tarr); err == nil {
				_ = expr.Assign(out, "templates", tval)
			}

			if tval, err := h.tReg.Type("UnsignedInteger").Cast(results.Total); err == nil {
				_ = expr.Assign(out, "total", tval)
			}
			return
		},
	}
}

func (h ngTemplatesHandler) Create() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "templatesCreate",
		Kind:   "function",
		Groups: []string{"Templates"},
		Labels: map[string]string{"templates": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Create Template",
			Description: "Create a new template",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "file-plus"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "handle", Types: []string{"String"}, Required: true},
			{ArgumentName: "language", Types: []string{"String"}},
			{ArgumentName: "type", Types: []string{"String"}},
			{ArgumentName: "partial", Types: []string{"Boolean"}},
			{ArgumentName: "template", Types: []string{"String"}},
		},

		Results: []*atypes.Param{
			{ArgumentName: "template", Types: []string{"Template"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Handle", Argument: "handle"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Language", Argument: "language"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Type", Argument: "type"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Partial", Argument: "partial"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Template", Argument: "template"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &templatesCreateArgs{
				hasTemplate: true,
				Template:    &types.Template{},
			}

			if in.Has("handle") {
				aux := expr.Must(expr.Select(in, "handle"))
				args.Template.Handle, _ = expr.CastToString(aux.Get())
			}
			if in.Has("language") {
				aux := expr.Must(expr.Select(in, "language"))
				args.Template.Language, _ = expr.CastToString(aux.Get())
			}
			if in.Has("type") {
				aux := expr.Must(expr.Select(in, "type"))
				if typeStr, castErr := expr.CastToString(aux.Get()); castErr == nil {
					args.Template.Type = types.DocumentType(typeStr)
				}
			}
			if in.Has("partial") {
				aux := expr.Must(expr.Select(in, "partial"))
				if pBool, castErr := expr.CastToBoolean(aux.Get()); castErr == nil {
					args.Template.Partial = pBool
				}
			}
			if in.Has("template") {
				aux := expr.Must(expr.Select(in, "template"))
				args.Template.Template, _ = expr.CastToString(aux.Get())
			}

			var results *templatesCreateResults
			if results, err = h.h.create(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, err := h.tReg.Type("Template").Cast(results.Template); err == nil {
				_ = expr.Assign(out, "template", tval)
			}
			return
		},
	}
}

func (h ngTemplatesHandler) Update() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "templatesUpdate",
		Kind:   "function",
		Groups: []string{"Templates"},
		Labels: map[string]string{"templates": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Update Template",
			Description: "Update an existing template",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "pencil"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "template", Types: []string{"Template"}, Required: true},
		},

		Results: []*atypes.Param{
			{ArgumentName: "template", Types: []string{"Template"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Template", Argument: "template"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &templatesUpdateArgs{
				hasTemplate: in.Has("template"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			var results *templatesUpdateResults
			if results, err = h.h.update(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if tval, err := h.tReg.Type("Template").Cast(results.Template); err == nil {
				_ = expr.Assign(out, "template", tval)
			}
			return
		},
	}
}

func (h ngTemplatesHandler) Delete() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "templatesDelete",
		Kind:   "function",
		Groups: []string{"Templates"},
		Labels: map[string]string{"delete": "step", "templates": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Delete Template",
			Description: "Delete a template",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "trash"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "Template"}, Required: true},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Lookup (ID/Handle/Template)", Argument: "lookup"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &templatesDeleteArgs{
				hasLookup: in.Has("lookup"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("Template").Type():
					args.lookupRes = aux.Get().(*types.Template)
				}
			}

			return out, h.h.delete(ctx, args)
		},
	}
}

func (h ngTemplatesHandler) Render() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "templatesRender",
		Kind:   "function",
		Groups: []string{"Templates"},
		Labels: map[string]string{"render": "step", "templates": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Render Template",
			Description: "Render a template with given variables",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "eye"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "lookup", Types: []string{"ID", "Handle", "Template"}, Required: true},
			{ArgumentName: "documentName", Types: []string{"String"}},
			{ArgumentName: "documentType", Types: []string{"String"}},
			{ArgumentName: "variables", Types: []string{"Vars", "Any"}, Aggregate: true},
			{ArgumentName: "options", Types: []string{"RenderOptions", "String", "Any"}, Aggregate: true},
		},

		Results: []*atypes.Param{
			{ArgumentName: "content", Types: []string{"String"}},
			{ArgumentName: "document", Types: []string{"RenderedDocument"}},
			{ArgumentName: "variables", Types: []string{"Vars"}},
			{ArgumentName: "template", Types: []string{"Template"}},
		},

		// Fold the per-variable rows (each targeting a variable name) into a
		// single nested Vars, so `order.total` reaches the template nested.
		ArgsMerger: func(ctx context.Context, args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
			aux := map[string]any{}
			vars := map[string]any{}
			opts := map[string]string{}
			for i, e := range args {
				switch e.ArgumentName {
				case "variables":
					if e.Target != "" {
						assignVarPath(vars, e.Target, raw[i])
					}
				case "options":
					if e.Target != "" {
						if s, cerr := cast.ToStringE(raw[i].Get()); cerr == nil {
							opts[e.Target] = s
						}
					}
				default:
					aux[e.ArgumentName] = raw[i]
				}
			}

			if len(vars) > 0 {
				aux["variables"] = vars
			}
			if len(opts) > 0 {
				aux["options"] = opts
			}

			return expr.NewVars(aux)
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "TemplateSelector", Label: "Template", Argument: "lookup"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Document Name", Argument: "documentName"}},
					{Input: atypes.SectionElementInput{Type: "DocumentType", Label: "Document Type", Argument: "documentType", Hidden: true, Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"templateId": "lookup"}}}},
					{Input: atypes.SectionElementInput{Type: "TemplateVariables", Label: "Variables", Argument: "variables", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"templateId": "lookup"}}}},
					{Input: atypes.SectionElementInput{Type: "RenderOptions", Label: "Options", Argument: "options", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"documentType": "documentType"}, VisibleWhen: map[string]string{"documentType": "application/pdf"}}}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var args = &templatesRenderArgs{
				hasLookup:       in.Has("lookup"),
				hasDocumentName: in.Has("documentName"),
				hasDocumentType: in.Has("documentType"),
				hasVariables:    in.Has("variables"),
				hasOptions:      in.Has("options"),
			}

			if err = in.Decode(args); err != nil {
				return
			}

			if args.hasLookup {
				aux := expr.Must(expr.Select(in, "lookup"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					args.lookupHandle = aux.Get().(string)
				case h.tReg.Type("Template").Type():
					args.lookupRes = aux.Get().(*types.Template)
				}
			}

			var results *templatesRenderResults
			if results, err = h.h.render(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}
			if results.Document != nil {
				// Read the rendered bytes once so they can be exposed as readable
				// text, then re-wrap the document with a fresh reader so a later
				// step can still attach or stream it.
				raw, rerr := io.ReadAll(results.Document.Document)
				if rerr != nil {
					return nil, rerr
				}
				results.Document.Document = bytes.NewReader(raw)

				if tval, cerr := h.tReg.Type("String").Cast(string(raw)); cerr == nil {
					_ = expr.Assign(out, "content", tval)
				}
				if tval, cerr := h.tReg.Type("RenderedDocument").Cast(results.Document); cerr == nil {
					_ = expr.Assign(out, "document", tval)
				}
			}
			// Echo the variables so a following step (Send Email from Template)
			// can reference the same set.
			if in.Has("variables") {
				_ = expr.Assign(out, "variables", expr.Must(expr.Select(in, "variables")))
			}
			// Output the resolved template so a following step can reference it
			// instead of looking it up again.
			if tpl, lerr := lookupTemplate(ctx, h.h.tSvc, args); lerr == nil && tpl != nil {
				if tval, cerr := h.tReg.Type("Template").Cast(tpl); cerr == nil {
					_ = expr.Assign(out, "template", tval)
				}
			}
			return
		},
	}
}

// assignVarPath writes v at a dotted variable name, building nested maps so a
// variable like "order.total" becomes a nested Vars the template reads as
// `{{ .order.total }}`.
func assignVarPath(m map[string]any, path string, v any) {
	keys := strings.Split(path, ".")
	for _, k := range keys[:len(keys)-1] {
		next, ok := m[k].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[k] = next
		}
		m = next
	}
	m[keys[len(keys)-1]] = v
}
