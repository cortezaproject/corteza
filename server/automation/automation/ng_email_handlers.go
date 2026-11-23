package automation

import (
	"context"
	"io"
	"strings"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/microcosm-cc/bluemonday"
	"github.com/spf13/cast"
	gomail "gopkg.in/mail.v2"
)

type (
	ngEmailConstructSvc interface {
		AddFunctions(ff ...atypes.ConstructFunction)
	}

	ngEmailHandler struct {
		reg ngEmailConstructSvc
	}
)

// attachDocumentInput attaches a file made by an earlier step, picked from its
// results; typed content saved on an older step shows here too.
var attachDocumentInput = atypes.SectionElementInput{
	Type:     "DocumentReference",
	Label:    "Attach a document from an earlier step",
	Argument: "attach",
	Context: atypes.SectionElementInputContext{
		ReferenceReadonly: true,
		ReferenceTypes:    []string{"RenderedDocument"},
		Clears:            []string{"attachName"},
	},
}

func NgEmailHandler(reg ngEmailConstructSvc) *ngEmailHandler {
	h := &ngEmailHandler{reg: reg}
	h.register()
	return h
}

func (h ngEmailHandler) register() {
	h.reg.AddFunctions(
		h.SendEmail(),
	)
}

func (h ngEmailHandler) SendEmail() atypes.ConstructFunction {
	return atypes.ConstructFunction{
		Ref:    "ngEmailSend",
		Kind:   "function",
		Groups: []string{"Email"},
		Meta: &atypes.ConstructFunctionMeta{
			Short:       "Send Email",
			Description: "Send and configure an email message. Combines functionality of Message, Setting properties, and Sending.",
			Icon:        &atypes.NgAutomationIcon{Type: "name", Value: "send"},
		},

		Parameters: []*atypes.Param{
			{ArgumentName: "to", Types: []string{"String"}, Required: true, Meta: &atypes.ParamMeta{Label: "To Address"}},
			{ArgumentName: "cc", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "CC Address"}},
			{ArgumentName: "bcc", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "BCC Address"}},
			{ArgumentName: "replyTo", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Reply-To Address"}},
			{ArgumentName: "from", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "From Address"}},
			{ArgumentName: "subject", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Subject"}},
			{ArgumentName: "html", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Body"}},
			{ArgumentName: "plain", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Plain Body"}},
			{ArgumentName: "headers", Types: []string{"KVV"}, Meta: &atypes.ParamMeta{Label: "Custom Headers (KVV)"}},
			{ArgumentName: "attach", Types: []string{"RenderedDocument", "Reader", "String"}, Meta: &atypes.ParamMeta{Label: "Attachment Content"}},
			{ArgumentName: "attachName", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Attachment Name"}},
			{ArgumentName: "attachment", Types: []string{"String", "Attachment"}, Meta: &atypes.ParamMeta{Label: "Attachment Files"}},
			{ArgumentName: "embed", Types: []string{"Reader"}, Meta: &atypes.ParamMeta{Label: "Embed Content"}},
			{ArgumentName: "embedName", Types: []string{"String"}, Meta: &atypes.ParamMeta{Label: "Embed Name"}},
			{ArgumentName: "message", Types: []string{"EmailMessage"}, Meta: &atypes.ParamMeta{Label: "Base Email Message (Optional)"}},
		},

		Segments: []atypes.ConstructSegment{{
			Sections: []atypes.ConstructSection{{
				Elements: []atypes.SectionElement{
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "To", Argument: "to"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "CC", Argument: "cc"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "BCC", Argument: "bcc"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Reply-To", Argument: "replyTo"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "From", Argument: "from"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Subject", Argument: "subject"}},
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Custom Headers (KVV)", Argument: "headers"}},
					{Input: atypes.SectionElementInput{Type: "RichText", Label: "Body", Argument: "html"}},
					{Input: atypes.SectionElementInput{Type: "AttachmentUpload", Label: "Attach Files", Argument: "attachment"}},
					{Input: attachDocumentInput},
					// The name comes from the attached document; set only by API/MCP-built steps.
					{Input: atypes.SectionElementInput{Type: "Expression", Label: "Attachment Name", Argument: "attachName", Hidden: true}},
					// Hidden to keep the step simple; uncomment to bring back.
					// {Input: atypes.SectionElementInput{Type: "Expression", Label: "Embed Content", Argument: "embed"}},
					// {Input: atypes.SectionElementInput{Type: "Expression", Label: "Embed Name", Argument: "embedName"}},
					// {Input: atypes.SectionElementInput{Type: "Expression", Label: "Base Message", Argument: "message"}},
				},
			}},
		}},

		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			out = &expr.Vars{}

			var msg *gomail.Message

			if in != nil && in.Has("message") {
				v := expr.Must(expr.Select(in, "message"))
				if em, ok := v.Get().(*emailMessage); ok && em != nil && em.msg != nil {
					msg = em.msg
				}
			}

			if msg == nil {
				msg = mail.New()
			}

			if in != nil {
				if in.Has("headers") {
					v := expr.Must(expr.Select(in, "headers"))
					if hdrs, ok := v.Get().(map[string][]string); ok {
						msg.SetHeaders(hdrs)
					}
				}

				if in.Has("to") {
					v := expr.Must(expr.Select(in, "to"))
					if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.SetHeader("To", s)
					}
				}

				if in.Has("cc") {
					v := expr.Must(expr.Select(in, "cc"))
					if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.SetHeader("Cc", s)
					}
				}

				if in.Has("bcc") {
					v := expr.Must(expr.Select(in, "bcc"))
					if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.SetHeader("Bcc", s)
					}
				}

				if in.Has("replyTo") {
					v := expr.Must(expr.Select(in, "replyTo"))
					if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.SetHeader("Reply-To", s)
					}
				}

				if in.Has("from") {
					v := expr.Must(expr.Select(in, "from"))
					if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.SetHeader("From", s)
					}
				}

				if in.Has("subject") {
					v := expr.Must(expr.Select(in, "subject"))
					if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.SetHeader("Subject", s)
					}
				}

				var htmlStr, plainStr string
				if in.Has("html") {
					v := expr.Must(expr.Select(in, "html"))
					htmlStr, _ = expr.CastToString(v.Get())
				}
				if in.Has("plain") {
					v := expr.Must(expr.Select(in, "plain"))
					plainStr, _ = expr.CastToString(v.Get())
				}

				// The body is authored as rich text; a plain alternative is
				// derived from it for clients that do not render HTML.
				if plainStr == "" && htmlStr != "" {
					plainStr = bluemonday.StrictPolicy().Sanitize(htmlStr)
				}

				if plainStr != "" {
					msg.SetBody("text/plain", plainStr)
				}
				if htmlStr != "" {
					if plainStr != "" {
						msg.AddAlternative("text/html", htmlStr)
					} else {
						msg.SetBody("text/html", htmlStr)
					}
				}

				var attachName, embedName string
				if in.Has("attachName") {
					v := expr.Must(expr.Select(in, "attachName"))
					attachName, _ = expr.CastToString(v.Get())
				}
				if in.Has("embedName") {
					v := expr.Must(expr.Select(in, "embedName"))
					embedName, _ = expr.CastToString(v.Get())
				}

				if in.Has("attach") {
					mail.AttachContent(msg, expr.Must(expr.Select(in, "attach")).Get(), attachName)
				}

				// Uploaded files are referenced by a comma-separated list of
				// attachment IDs; a higher layer injects the reader that resolves
				// each to content.
				if in.Has("attachment") && attachmentOpener != nil {
					raw := attachmentIDString(expr.Must(expr.Select(in, "attachment")))
					for _, part := range strings.Split(raw, ",") {
						if id := cast.ToUint64(strings.TrimSpace(part)); id > 0 {
							if r, name, oerr := attachmentOpener.OpenAttachment(ctx, id); oerr == nil && r != nil {
								msg.AttachReader(name, r)
							}
						}
					}
				}

				if in.Has("embed") {
					v := expr.Must(expr.Select(in, "embed"))
					if r, ok := v.Get().(io.Reader); ok {
						msg.EmbedReader(embedName, r)
					} else if s, err := expr.CastToString(v.Get()); err == nil && s != "" {
						msg.EmbedReader(embedName, strings.NewReader(s))
					}
				}
			}

			// Assign the configured message to output just in case someone wants to chain it
			out.Set("message", &emailMessage{msg: msg})

			return out, mail.Send(msg)
		},
	}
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
