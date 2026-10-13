package automation

import (
	"context"
	"io"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/system/types"
	"github.com/microcosm-cc/bluemonday"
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
			{ArgumentName: "variables", Types: []string{"Vars"}, Meta: &atypes.ParamMeta{Label: "Variables"}},
			{ArgumentName: "to", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "To Address"}},
			{ArgumentName: "cc", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "CC Address"}},
			{ArgumentName: "bcc", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "BCC Address"}},
			{ArgumentName: "replyTo", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Reply-To Address"}},
			{ArgumentName: "from", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "From Address"}},
			{ArgumentName: "subject", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Subject"}},
			{ArgumentName: "attach", Types: []string{"Reader", "String"}, Meta: &atypes.ParamMeta{Label: "Attachment Content"}},
			{ArgumentName: "attachName", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Attachment Name"}},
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
				},
			}},
		}},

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

			// Option 1: a rendered result wired in from a Render Template step.
			if in.Has("rendered") {
				body, berr := readRendered(expr.Must(expr.Select(in, "rendered")).Get())
				if berr != nil {
					return nil, berr
				}
				if body != "" {
					return nil, mail.Send(buildEmail(body, headers, attachName, attach))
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
				if vv, ok := expr.Must(expr.Select(in, "variables")).Get().(*expr.Vars); ok && vv != nil {
					vars = vv.Dict()
				}
			}

			msg, err := h.renderTemplateEmail(ctx, tplID, vars, headers, attachName, attach)
			if err != nil {
				return nil, err
			}

			return nil, mail.Send(msg)
		},
	}
}

// readRendered turns a wired-in Render result — a RenderedDocument or a plain
// string — into the email body text.
func readRendered(val interface{}) (string, error) {
	if rd, err := CastToRenderedDocument(val); err == nil && rd != nil && rd.Document != nil {
		raw, rerr := io.ReadAll(rd.Document)
		if rerr != nil {
			return "", rerr
		}
		return string(raw), nil
	}
	if s, err := expr.CastToString(val); err == nil {
		return s, nil
	}
	return "", nil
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
	} else {
		msg.SetBody("text/html", htmlStr)
	}

	if attach != nil {
		msg.AttachReader(attachName, attach)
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
