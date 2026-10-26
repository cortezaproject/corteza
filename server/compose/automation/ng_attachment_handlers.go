package automation

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/spf13/cast"
)

type (
	ngAttachmentHandler struct {
		reg     constructSvc
		tReg    typeRegistry
		h       *attachmentHandler
		creator attachmentCreator
		rec     recordService
	}

	// attachmentCreator makes a standalone (not record-bound) compose attachment
	// so Create can turn an earlier step's output or an upload into an attachment
	// usable downstream.
	attachmentCreator interface {
		CreateAutomation(ctx context.Context, name string, size int64, fh io.ReadSeeker) (uint64, error)
		AdoptUpload(ctx context.Context, systemAttachmentID uint64) (uint64, error)
	}
)

func NgAttachmentHandler(reg constructSvc, tReg typeRegistry, svc attachmentService, creator attachmentCreator, rec recordService) *ngAttachmentHandler {
	ngh := &ngAttachmentHandler{
		reg:     reg,
		tReg:    tReg,
		creator: creator,
		rec:     rec,
		h:       &attachmentHandler{svc: svc}, // note: we don't pass registry so it doesn't have it, but internal methods only use svc
	}

	ngh.register()
	return ngh
}

func (h ngAttachmentHandler) register() {
	h.reg.AddFunctions(
		h.Lookup(),
		h.Create(),
		h.CreateFromStep(),
	)
}

func (h ngAttachmentHandler) Lookup() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "attachmentLookup",
		Kind:   "function",
		Groups: []string{"Attachments"},
		Labels: map[string]string{"attachment": "step,workflow"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Find Attachment",
			Description: "Find the attachment on a record's file field",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "namespace", Types: []string{"ID", "ComposeNamespace"}, Required: true},
			{ArgumentName: "module", Types: []string{"ID", "ComposeModule"}, Required: true},
			{ArgumentName: "record", Types: []string{"ID", "ComposeRecord"}, Required: true},
			{ArgumentName: "field", Types: []string{"String"}, Required: true},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "attachment",
				Name:         "",
				Types:        []string{"Attachment"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{Type: "NamespaceSelector", Label: "Namespace", Argument: "namespace"},
				}, {
					Input: atypes.SectionElementInput{Type: "ModuleSelector", Label: "Module", Argument: "module", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"namespaceID": "namespace"}}},
				}, {
					Input: atypes.SectionElementInput{Type: "RecordSelector", Label: "Record", Argument: "record", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"namespaceID": "namespace", "moduleID": "module"}}},
				}, {
					Input: atypes.SectionElementInput{Type: "FileFieldSelector", Label: "Field", Argument: "field", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"moduleID": "module"}}},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var nsID, modID, recID uint64

			if in.Has("namespace") {
				switch v := expr.Must(expr.Select(in, "namespace")).Get().(type) {
				case uint64:
					nsID = v
				case *types.Namespace:
					nsID = v.ID
				}
			}
			if in.Has("module") {
				switch v := expr.Must(expr.Select(in, "module")).Get().(type) {
				case uint64:
					modID = v
				case *types.Module:
					modID = v.ID
				}
			}
			// A record handed down from an earlier step carries its own namespace
			// and module.
			if in.Has("record") {
				switch v := expr.Must(expr.Select(in, "record")).Get().(type) {
				case uint64:
					recID = v
				case *types.Record:
					recID = v.ID
					if v.NamespaceID > 0 {
						nsID = v.NamespaceID
					}
					if v.ModuleID > 0 {
						modID = v.ModuleID
					}
				}
			}

			var field string
			if in.Has("field") {
				field, _ = expr.CastToString(expr.Must(expr.Select(in, "field")).Get())
			}
			if modID == 0 || recID == 0 || field == "" {
				return nil, fmt.Errorf("module, record and field are required")
			}

			// A record's file field stores its attachment IDs in the value's Ref,
			// so read the record and resolve the attachment by that ID — the
			// attachment store has no record-scoped search.
			rec, _, rerr := h.rec.FindByID(ctx, nsID, modID, recID)
			if rerr != nil {
				return nil, rerr
			}

			var attID uint64
			for _, rv := range rec.Values {
				if rv.Name == field && rv.Ref > 0 {
					attID = rv.Ref
					break
				}
			}
			if attID == 0 {
				return &expr.Vars{}, nil
			}

			att, aerr := h.h.svc.FindByID(ctx, rec.NamespaceID, attID)
			if aerr != nil {
				return nil, aerr
			}

			return h.outputAttachment(att)
		},
	}
}

// outputAttachment returns an attachment as the function's `attachment` object
// output, shared by Find and the two Create functions.
func (h ngAttachmentHandler) outputAttachment(att *types.Attachment) (*expr.Vars, error) {
	out := &expr.Vars{}

	tval, err := h.tReg.Type("Attachment").Cast(att)
	if err != nil {
		return nil, err
	}
	if err = expr.Assign(out, "attachment", tval); err != nil {
		return nil, err
	}

	return out, nil
}

// resolveAndOutput looks an attachment up by ID and outputs it.
func (h ngAttachmentHandler) resolveAndOutput(ctx context.Context, id uint64) (*expr.Vars, error) {
	results, err := h.h.lookup(ctx, &attachmentLookupArgs{hasAttachment: true, Attachment: id})
	if err != nil {
		return nil, err
	}
	return h.outputAttachment(results.Attachment)
}

func (h ngAttachmentHandler) Create() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "attachmentCreate",
		Kind:   "function",
		Groups: []string{"Attachments"},
		Labels: map[string]string{"attachment": "step,workflow", "create": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Create Attachment from Upload",
			Description: "Upload a file and output it as an attachment",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "file", Types: []string{"String"}, Required: true},
		},

		Results: []*atypes.Param{
			{ArgumentName: "attachment", Types: []string{"Attachment"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{Type: "AttachmentUploadSingle", Label: "File", Argument: "file"},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			if h.creator == nil {
				return nil, fmt.Errorf("attachment creation is not configured")
			}

			// The browse widget uploaded the file through the system endpoint and
			// hands back a comma-separated list of IDs; take the first.
			raw, _ := expr.CastToString(expr.Must(expr.Select(in, "file")).Get())

			var uploadID uint64
			for _, part := range strings.Split(raw, ",") {
				if v := cast.ToUint64(strings.TrimSpace(part)); v > 0 {
					uploadID = v
					break
				}
			}
			if uploadID == 0 {
				return nil, fmt.Errorf("no file uploaded")
			}

			// Copy the upload into the compose store so the step outputs a compose
			// attachment, usable by both email and record steps.
			id, aerr := h.creator.AdoptUpload(ctx, uploadID)
			if aerr != nil {
				return nil, aerr
			}

			return h.resolveAndOutput(ctx, id)
		},
	}
}

func (h ngAttachmentHandler) CreateFromStep() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "attachmentCreateFromStep",
		Kind:   "function",
		Groups: []string{"Attachments"},
		Labels: map[string]string{"attachment": "step,workflow", "create": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Create Attachment from Step",
			Description: "Turn an earlier step's content into an attachment",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "content", Types: []string{"String", "Reader", "Bytes"}, Required: true},
			{ArgumentName: "name", Types: []string{"String"}},
		},

		Results: []*atypes.Param{
			{ArgumentName: "attachment", Types: []string{"Attachment"}},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{Type: "Expression", Label: "Content", Argument: "content"},
				}, {
					Input: atypes.SectionElementInput{Type: "Expression", Label: "Name", Argument: "name"},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			if !in.Has("content") {
				return nil, fmt.Errorf("content is required")
			}
			if h.creator == nil {
				return nil, fmt.Errorf("attachment creation is not configured")
			}

			var name string
			if in.Has("name") {
				name, _ = expr.CastToString(expr.Must(expr.Select(in, "name")).Get())
			}
			if name == "" {
				name = "attachment"
			}

			var (
				fh   io.ReadSeeker
				size int64
			)
			switch v := expr.Must(expr.Select(in, "content")).Get().(type) {
			case string:
				fh, size = strings.NewReader(v), int64(len(v))
			case []byte:
				fh, size = bytes.NewReader(v), int64(len(v))
			case io.Reader:
				var b []byte
				if b, err = io.ReadAll(v); err != nil {
					return
				}
				fh, size = bytes.NewReader(b), int64(len(b))
			default:
				return nil, fmt.Errorf("unsupported content type %T", v)
			}

			id, cerr := h.creator.CreateAutomation(ctx, name, size, fh)
			if cerr != nil {
				return nil, cerr
			}

			return h.resolveAndOutput(ctx, id)
		},
	}
}

func (h ngAttachmentHandler) Delete() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "attachmentDelete",
		Kind:   "function",
		Groups: []string{"Attachments"},
		Labels: map[string]string{"attachment": "step,workflow", "delete": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Delete Attachment",
			Description: "Delete an attachment",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "attachment",
				Name:         "",
				Types:        []string{"ID"}, Required: true,
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "Expression",
						Label:    "Attachment",
						Argument: "attachment",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &attachmentDeleteArgs{
					hasAttachment: in.Has("attachment"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			return out, h.h.delete(ctx, args)
		},
	}
}

func (h ngAttachmentHandler) OpenOriginal() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "attachmentOpenOriginal",
		Kind:   "function",
		Groups: []string{"Attachments"},
		Labels: map[string]string{"attachment": "step,workflow", "original-attachment": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Open Attachment",
			Description: "Open and read attachment content",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "attachment",
				Name:         "",
				Types:        []string{"ID", "Attachment"}, Required: true,
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "content",
				Name:         "",
				Types:        []string{"Reader"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "Expression",
						Label:    "Attachment",
						Argument: "attachment",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &attachmentOpenOriginalArgs{
					hasAttachment: in.Has("attachment"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Attachment argument
			if args.hasAttachment {
				aux := expr.Must(expr.Select(in, "attachment"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.attachmentID = aux.Get().(uint64)
				case h.tReg.Type("Attachment").Type():
					args.attachmentAttachment = aux.Get().(*types.Attachment)
				}
			}

			var results *attachmentOpenOriginalResults
			if results, err = h.h.openOriginal(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Content (io.Reader) to Reader
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("Reader").Cast(results.Content); err != nil {
					return
				} else if err = expr.Assign(out, "content", tval); err != nil {
					return
				}
			}

			return
		},
	}
}

func (h ngAttachmentHandler) OpenPreview() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "attachmentOpenPreview",
		Kind:   "function",
		Groups: []string{"Attachments"},
		Labels: map[string]string{"attachment": "step,workflow", "preview-attachment": "step"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Preview Attachment",
			Description: "Generate a preview of an attachment",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "paperclip"},
		},

		Parameters: []*atypes.Param{
			{
				ArgumentName: "attachment",
				Name:         "",
				Types:        []string{"ID", "Attachment"}, Required: true,
			},
		},

		Results: []*atypes.Param{
			{
				ArgumentName: "content",
				Name:         "",
				Types:        []string{"Reader"},
			},
		},

		Segments: []atypes.ConstructSegment{{
			Meta: atypes.ConstructSegmentMeta{},
			Sections: []atypes.ConstructSection{{
				Meta: atypes.ConstructSectionMeta{},
				Elements: []atypes.SectionElement{{
					Input: atypes.SectionElementInput{
						Type:     "Expression",
						Label:    "Attachment",
						Argument: "attachment",
					},
				}},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			var (
				args = &attachmentOpenPreviewArgs{
					hasAttachment: in.Has("attachment"),
				}
			)

			if err = in.Decode(args); err != nil {
				return
			}

			// Converting Attachment argument
			if args.hasAttachment {
				aux := expr.Must(expr.Select(in, "attachment"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					args.attachmentID = aux.Get().(uint64)
				case h.tReg.Type("Attachment").Type():
					args.attachmentAttachment = aux.Get().(*types.Attachment)
				}
			}

			var results *attachmentOpenPreviewResults
			if results, err = h.h.openPreview(ctx, args); err != nil {
				return
			}

			out = &expr.Vars{}

			{
				// converting results.Content (io.Reader) to Reader
				var (
					tval expr.TypedValue
				)

				if tval, err = h.tReg.Type("Reader").Cast(results.Content); err != nil {
					return
				} else if err = expr.Assign(out, "content", tval); err != nil {
					return
				}
			}

			return
		},
	}
}
