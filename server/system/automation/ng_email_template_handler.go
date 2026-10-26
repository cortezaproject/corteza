package automation

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/system/types"
	"github.com/microcosm-cc/bluemonday"
	"github.com/spf13/cast"
	gomail "gopkg.in/mail.v2"
)

// SendFromTemplate sends an email whose body is a rendered template. The body
// comes from one of two sources: a rendered result wired in from a Render
// Template step, or — if none is wired — a template and variables it renders
// itself.
func (h ngTemplatesHandler) SendFromTemplate() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "ngEmailSendFromTemplate",
		Kind:   "function",
		Groups: []string{"Email"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Send Email from Template",
			Description: "Send an email whose body is a rendered template — either wired in from a Render Template step, or rendered here from a template and variables.",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "envelope"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "rendered", Types: []string{"RenderedDocument", "String"}, Meta: &atypes.ParamMeta{Label: "Rendered Template"}},
			{ArgumentName: "template", Types: []string{"ID", "Handle", "Template"}, Meta: &atypes.ParamMeta{Label: "Template"}},
			{ArgumentName: "variables", Types: []string{"Vars", "Any"}, Aggregate: true, Meta: &atypes.ParamMeta{Label: "Variables"}},
			{ArgumentName: "to", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "To Address"}},
			{ArgumentName: "cc", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "CC Address"}},
			{ArgumentName: "bcc", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "BCC Address"}},
			{ArgumentName: "replyTo", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Reply-To Address"}},
			{ArgumentName: "from", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "From Address"}},
			{ArgumentName: "subject", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Subject"}},
			{ArgumentName: "attach", Types: []string{"Reader", "String"}, Meta: &atypes.ParamMeta{Label: "Attachment Content"}},
			{ArgumentName: "attachName", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Attachment Name"}},
			{ArgumentName: "attachment", Types: []string{"String", "Attachment"}, Meta: &atypes.ParamMeta{Label: "Attachment Files"}},
		},

		Segments: []atypes.ConstructSegment{{
			Sections: []atypes.ConstructSection{{
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Rendered Template", Description: "Output of a Render Template step. If set, Template and Variables below are ignored.", Argument: "rendered"}},
					{Input: atypes.SectionElementInput{Type: "TemplateSelector", Label: "Template", Argument: "template"}},
					{Input: atypes.SectionElementInput{Type: "TemplateVariables", Label: "Variables", Argument: "variables", Context: atypes.SectionElementInputContext{DependsOn: map[string]string{"templateId": "template"}}}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "To", Argument: "to"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "CC", Argument: "cc"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "BCC", Argument: "bcc"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Reply-To", Argument: "replyTo"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "From", Argument: "from"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Subject", Argument: "subject"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Attachment Content", Argument: "attach"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Attachment Name", Argument: "attachName"}},
					{Input: atypes.SectionElementInput{Type: "AttachmentUpload", Label: "Attach Files", Argument: "attachment"}},
				},
			}},
		}},

		// Fold the per-variable rows (each targeting a variable name) into a
		// single nested Vars, so `order.total` reaches the template nested.
		ArgsMerger: func(ctx context.Context, args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
			aux := map[string]any{}
			vars := map[string]any{}
			for i, e := range args {
				if e.ArgumentName == "variables" {
					if e.Target != "" {
						assignVarPath(vars, e.Target, raw[i])
					}
					continue
				}
				aux[e.ArgumentName] = raw[i]
			}

			if len(vars) > 0 {
				aux["variables"] = vars
			}

			return expr.NewVars(aux)
		},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			headers := map[string]string{}
			for arg, key := range map[string]string{"to": "To", "cc": "Cc", "bcc": "Bcc", "replyTo": "Reply-To", "from": "From", "subject": "Subject"} {
				if in.Has(arg) {
					if s, e := expr.CastToString(expr.Must(expr.Select(in, arg)).Get()); e == nil {
						headers[key] = s
					}
				}
			}

			var (
				attachName string
				attach     io.Reader
			)
			if in.Has("attachName") {
				attachName, _ = expr.CastToString(expr.Must(expr.Select(in, "attachName")).Get())
			}
			if in.Has("attach") {
				v := expr.Must(expr.Select(in, "attach"))
				if r, ok := v.Get().(io.Reader); ok {
					attach = r
				} else if s, e := expr.CastToString(v.Get()); e == nil && s != "" {
					attach = strings.NewReader(s)
				}
			}

			// Uploaded files are referenced by a comma-separated list of
			// attachment IDs; the opener resolves each to content and a filename.
			opener := attachmentOpenerOverride
			if opener == nil {
				opener = h.opener
			}
			var uploads []emailUpload
			if opener != nil && in.Has("attachment") {
				raw := attachmentIDString(expr.Must(expr.Select(in, "attachment")))
				for _, part := range strings.Split(raw, ",") {
					if id := cast.ToUint64(strings.TrimSpace(part)); id > 0 {
						if r, name, oerr := opener.OpenAttachment(ctx, id); oerr == nil && r != nil {
							uploads = append(uploads, emailUpload{name: name, r: r})
						}
					}
				}
			}

			// send attaches the uploaded files, then sends — every exit below
			// goes through it so uploads land whichever body path is taken.
			send := func(msg *gomail.Message) error {
				for _, u := range uploads {
					attachDocument(msg, u.name, "", u.r)
				}
				return mail.Send(msg)
			}

			// Option 1: a rendered result wired in from a Render Template step.
			// A text document becomes the body; a binary one (e.g. a PDF) is
			// attached so clients never render its bytes as the message.
			if in.Has("rendered") {
				v := expr.Must(expr.Select(in, "rendered")).Get()
				if rd, cerr := CastToRenderedDocument(v); cerr == nil && rd != nil && rd.Document != nil {
					raw, rerr := io.ReadAll(rd.Document)
					if rerr != nil {
						return nil, rerr
					}
					if isInlineType(rd.Type) {
						return nil, send(buildEmail(string(raw), headers, attachName, attach))
					}
					msg := buildEmail("", headers, attachName, attach)
					attachDocument(msg, rd.Name, rd.Type, bytes.NewReader(raw))
					return nil, send(msg)
				}
				if s, serr := expr.CastToString(v); serr == nil && s != "" {
					return nil, send(buildEmail(s, headers, attachName, attach))
				}
			}

			// Option 2: render here from the chosen template and variables.
			lookup := &templatesLookupArgs{hasLookup: in.Has("template")}
			if lookup.hasLookup {
				aux := expr.Must(expr.Select(in, "template"))
				switch aux.Type() {
				case h.tReg.Type("ID").Type():
					lookup.lookupID = aux.Get().(uint64)
				case h.tReg.Type("Handle").Type():
					lookup.lookupHandle = aux.Get().(string)
				case h.tReg.Type("Template").Type():
					lookup.lookupRes = aux.Get().(*types.Template)
				}
			}

			tplID, err := getTemplateID(ctx, h.h.tSvc, lookup)
			if err != nil {
				return nil, err
			}

			var vars map[string]interface{}
			if in.Has("variables") {
				if vv, ok := expr.Must(expr.Select(in, "variables")).(*expr.Vars); ok && vv != nil {
					vars = vv.Dict()
				}
			}

			msg, err := h.renderTemplateEmail(ctx, tplID, vars, headers, attachName, attach)
			if err != nil {
				return nil, err
			}

			return nil, send(msg)
		},
	}
}

// emailUpload is an uploaded attachment resolved to its content and filename.
type emailUpload struct {
	name string
	r    io.Reader
}

// isInlineType reports whether a rendered document's content type belongs in the
// email body rather than as an attachment. Text renders inline; anything binary
// (a PDF, say) is attached.
func isInlineType(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(ct))
	return ct == "" || strings.HasPrefix(ct, "text/html") || strings.HasPrefix(ct, "text/plain")
}

// attachDocument attaches a reader with a real content type and a matching
// filename extension, so clients open it as its true kind instead of a generic
// binary blob. The content type is sniffed from the bytes when not known.
func attachDocument(msg *gomail.Message, name, contentType string, r io.Reader) {
	data, err := io.ReadAll(r)
	if err != nil {
		return
	}

	if strings.TrimSpace(contentType) == "" {
		contentType = http.DetectContentType(data)
	}

	if name == "" {
		name = "attachment"
	}
	name = withExtension(name, contentType)

	msg.AttachReader(name, bytes.NewReader(data))
}

// withExtension gives a filename an extension matching its content type when it
// lacks one, so the recipient sees e.g. document.pdf rather than document.
func withExtension(name, contentType string) string {
	if filepath.Ext(name) != "" {
		return name
	}

	mt := contentType
	if i := strings.IndexByte(mt, ';'); i >= 0 {
		mt = mt[:i]
	}

	if exts, _ := mime.ExtensionsByType(strings.TrimSpace(mt)); len(exts) > 0 {
		return name + exts[0]
	}

	return name
}

// buildEmail assembles the message from body HTML, deriving a plain alternative
// for clients that do not render HTML.
func buildEmail(htmlStr string, headers map[string]string, attachName string, attach io.Reader) *gomail.Message {
	msg := mail.New()

	for key, val := range headers {
		if val != "" {
			msg.SetHeader(key, val)
		}
	}

	if plain := bluemonday.StrictPolicy().Sanitize(htmlStr); plain != "" {
		msg.SetBody("text/plain", plain)
		msg.AddAlternative("text/html", htmlStr)
	} else if htmlStr != "" {
		msg.SetBody("text/html", htmlStr)
	}

	if attach != nil {
		attachDocument(msg, attachName, "", attach)
	}

	return msg
}

// renderTemplateEmail renders the template as HTML and builds the email message.
func (h ngTemplatesHandler) renderTemplateEmail(ctx context.Context, tplID uint64, vars map[string]interface{}, headers map[string]string, attachName string, attach io.Reader) (*gomail.Message, error) {
	doc, err := h.h.tSvc.Render(ctx, tplID, "text/html", vars, nil, types.TemplateRenderAux{})
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(doc)
	if err != nil {
		return nil, err
	}

	return buildEmail(string(body), headers, attachName, attach), nil
}

// attachmentIDString turns the attachment argument into a comma-separated list
// of IDs: a plain string passes through; an Attachment object (e.g. from Create
// Attachment) becomes its ID.
func attachmentIDString(tv expr.TypedValue) string {
	if a, ok := tv.(interface{ GetID() uint64 }); ok {
		return cast.ToString(a.GetID())
	}
	s, _ := expr.CastToString(tv.Get())
	return s
}
