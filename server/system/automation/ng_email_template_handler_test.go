package automation

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	gomail "gopkg.in/mail.v2"
)

type fakeTemplateService struct {
	renderedID   uint64
	renderedType string
	renderedVars map[string]interface{}
	out          string
}

func (f *fakeTemplateService) Render(_ context.Context, id uint64, dstType string, vars map[string]interface{}, _ map[string]string, _ types.TemplateRenderAux) (io.ReadSeeker, error) {
	f.renderedID = id
	f.renderedType = dstType
	f.renderedVars = vars
	return strings.NewReader(f.out), nil
}

func (f *fakeTemplateService) FindByID(context.Context, uint64) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) FindByHandle(context.Context, string) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) FindByAny(context.Context, interface{}) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) Search(context.Context, types.TemplateFilter) (types.TemplateSet, types.TemplateFilter, error) {
	return nil, types.TemplateFilter{}, nil
}
func (f *fakeTemplateService) Create(context.Context, *types.Template) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) Update(context.Context, *types.Template) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) DeleteByID(context.Context, uint64) error   { return nil }
func (f *fakeTemplateService) UndeleteByID(context.Context, uint64) error { return nil }

// renderTemplateEmail must render the named template as HTML with the given
// variables and carry the headers onto the message.
func TestNgTemplatesHandler_RenderTemplateEmail(t *testing.T) {
	req := require.New(t)

	fake := &fakeTemplateService{out: "<p>Hello Ada</p>"}
	h := ngTemplatesHandler{h: &templatesHandler{tSvc: fake}}

	msg, err := h.renderTemplateEmail(
		context.Background(),
		42,
		map[string]interface{}{"name": "Ada"},
		map[string]string{"To": "a@b.co", "Subject": "Hi"},
		"", nil,
	)
	req.NoError(err)
	req.NotNil(msg)

	req.Equal(uint64(42), fake.renderedID)
	req.Equal("text/html", fake.renderedType)
	req.Equal("Ada", fake.renderedVars["name"])

	req.Equal([]string{"a@b.co"}, msg.GetHeader("To"))
	req.Equal([]string{"Hi"}, msg.GetHeader("Subject"))
}

// The variables field saves one Expr per row (targeted), so the merger must fold
// those rows back into a single nested Vars the handler reads as *expr.Vars.
// Without the fold the rows are dropped and the field reads back empty.
func TestNgTemplatesHandler_SendFromTemplateMergesVariables(t *testing.T) {
	req := require.New(t)

	merger := ngTemplatesHandler{}.SendFromTemplate().ArgsMerger
	req.NotNil(merger, "SendFromTemplate must fold variable rows")

	args := atypes.ExprSet{
		{ArgumentName: "subject", Value: "Hi"},
		{ArgumentName: "variables", Target: "name"},
		{ArgumentName: "variables", Target: "order.total"},
	}
	raw := []expr.TypedValue{
		expr.Must(expr.NewString("Hi")),
		expr.Must(expr.NewString("Ada")),
		expr.Must(expr.NewString("42")),
	}

	merged, err := merger(context.Background(), args, raw)
	req.NoError(err)

	// subject passes through untouched
	s, err := expr.CastToString(expr.Must(expr.Select(merged, "subject")).Get())
	req.NoError(err)
	req.Equal("Hi", s)

	// variables round-trips as the nested Vars the handler reads via Dict()
	vv, ok := expr.Must(expr.Select(merged, "variables")).(*expr.Vars)
	req.True(ok, "variables must fold into a *expr.Vars")
	dict := vv.Dict()

	name, err := expr.CastToString(dict["name"])
	req.NoError(err)
	req.Equal("Ada", name)

	order, ok := dict["order"].(map[string]interface{})
	req.True(ok, "dotted targets must nest")
	total, err := expr.CastToString(order["total"])
	req.NoError(err)
	req.Equal("42", total)
}

// The template and rendered inputs are one field: Template accepts a picked
// template or a dragged rendered result, and Variables hides when Template is a
// reference. There is no separate rendered field.
func TestNgTemplatesHandler_SendFromTemplateMergedField(t *testing.T) {
	req := require.New(t)

	fn := (ngTemplatesHandler{}).SendFromTemplate()

	var inputs = map[string]atypes.SectionElementInput{}
	for _, seg := range fn.Segments {
		for _, sec := range seg.Sections {
			for _, el := range sec.Elements {
				inputs[el.Input.Argument] = el.Input
			}
		}
	}

	_, hasRendered := inputs["rendered"]
	req.False(hasRendered, "the rendered field is merged into Template")

	req.Contains(inputs, "template")
	req.True(inputs["template"].Context.ReferenceReadonly, "a template reference is picked, never typed")
	req.Equal([]string{"template"}, inputs["variables"].Context.VisibleWhenPicked)
	req.Equal("template", inputs["variables"].Context.DependsOn["templateId"])

	var tplParam *atypes.Param
	for _, p := range fn.Parameters {
		if p.ArgumentName == "template" {
			tplParam = p
		}
		req.NotEqual("rendered", p.ArgumentName, "no rendered parameter remains")
	}
	req.NotNil(tplParam)
	req.NotContains(tplParam.Types, "Template", "a template object would re-render with no variables")
	req.Contains(tplParam.Types, "RenderedDocument")
	req.NotContains(tplParam.Types, "String", "a rendered body is a RenderedDocument, not raw content")
}

// The send-from-template function must register under the Email group so it sits
// in the same folder as Send Email.
func TestNgTemplatesHandler_SendFromTemplateInEmailGroup(t *testing.T) {
	req := require.New(t)

	reg := &fakeTemplatesConstructReg{}
	NgTemplatesHandler(reg, nil, nil, nil)

	var found bool
	for _, f := range reg.funcs {
		if f.Ref == "ngEmailSendFromTemplate" {
			found = true
			req.Contains(f.Groups, "Email")
		}
	}
	req.True(found, "ngEmailSendFromTemplate must be registered")
}

// Send Email from Template cannot run without a template or a recipient, so
// exactly those two parameters are required.
func TestNgTemplatesHandler_SendFromTemplateRequired(t *testing.T) {
	var required []string
	for _, p := range (ngTemplatesHandler{}).SendFromTemplate().Parameters {
		if p.Required {
			required = append(required, p.ArgumentName)
		}
	}

	require.ElementsMatch(t, []string{"template", "to"}, required)
}

// Attachment Content is an "Attach a document from an earlier step" input: picked
// from the results panel, offering only rendered documents, and never hidden, so a
// saved value can be seen and removed. Attachment Name stays a parameter only.
func TestNgTemplatesHandler_SendFromTemplateAttachesDocumentFromEarlierStep(t *testing.T) {
	req := require.New(t)

	fn := (ngTemplatesHandler{}).SendFromTemplate()

	var inputs = map[string]atypes.SectionElementInput{}
	for _, seg := range fn.Segments {
		for _, sec := range seg.Sections {
			for _, el := range sec.Elements {
				inputs[el.Input.Argument] = el.Input
			}
		}
	}

	attach := inputs["attach"]
	req.Equal("DocumentReference", attach.Type, "a document is picked, never typed")
	req.False(attach.Hidden, "a saved attachment stays visible and removable")
	req.True(attach.Context.ReferenceReadonly)
	req.Equal([]string{"RenderedDocument"}, attach.Context.ReferenceTypes, "only results that carry a name and type")
	req.Equal([]string{"attachName"}, attach.Context.Clears, "clearing the attachment drops its name too")
	req.True(inputs["attachName"].Hidden, "the name comes from the document")
	req.False(inputs["attachment"].Hidden, "Attach Files stays")

	for _, p := range fn.Parameters {
		if p.ArgumentName == "attach" {
			req.Contains(p.Types, "RenderedDocument", "a rendered document can be bound")
			req.Contains(p.Types, "String", "API/MCP steps can still send typed content")
		}
	}
}

// Render Template's document result can be attached as it is: it gives its
// content, its own filename and its content type.
func TestRenderedDocument_IsAttachableDocument(t *testing.T) {
	req := require.New(t)

	var doc interface{} = &renderedDocument{Document: strings.NewReader("%PDF-1.4"), Name: "invoice.pdf", Type: "application/pdf"}
	att, ok := doc.(mail.Document)
	req.True(ok, "a rendered document must be attachable")

	content, name, ctype := att.AttachmentContent()
	raw, _ := io.ReadAll(content)
	req.Equal("%PDF-1.4", string(raw))
	req.Equal("invoice.pdf", name)
	req.Equal("application/pdf", ctype)
}

// captureDialer collects the messages a step sends instead of delivering them.
type captureDialer struct{ sent []*gomail.Message }

func (d *captureDialer) DialAndSend(mm ...*gomail.Message) error {
	d.sent = append(d.sent, mm...)
	return nil
}

// sentAttachments is the filename of every attachment in the message.
func sentAttachments(t *testing.T, msg *gomail.Message) []string {
	t.Helper()
	var buf bytes.Buffer
	_, err := msg.WriteTo(&buf)
	require.NoError(t, err)

	var names []string
	for _, line := range strings.Split(buf.String(), "\r\n") {
		if i := strings.Index(line, `attachment; filename="`); i >= 0 {
			rest := line[i+len(`attachment; filename="`):]
			names = append(names, rest[:strings.IndexByte(rest, '"')])
		}
	}
	return names
}

// runSendFromTemplate runs Send Email from Template with an HTML body passed in
// as a rendered document, and returns the attachments of the one message sent.
func runSendFromTemplate(t *testing.T, args map[string]interface{}) []string {
	t.Helper()
	req := require.New(t)

	d := &captureDialer{}
	defer mail.UseDialer(d)()

	body := expr.Must(NewRenderedDocument(&renderedDocument{Document: strings.NewReader("<p>Hello</p>"), Name: "body", Type: "text/html"}))
	args["template"] = body
	args["to"] = "ada@example.com"
	in, err := expr.NewVars(args)
	req.NoError(err)

	_, err = (ngTemplatesHandler{}).SendFromTemplate().Handler(context.Background(), in)
	req.NoError(err)
	req.Len(d.sent, 1)
	return sentAttachments(t, d.sent[0])
}

// Empty attachment content, whether a saved empty value read as a reader or
// empty text, sends the email with no attachment.
func TestNgTemplatesHandler_SendFromTemplateSkipsEmptyAttachment(t *testing.T) {
	emptyReader := expr.Must(expr.NewReader(""))

	require.Empty(t, runSendFromTemplate(t, map[string]interface{}{"attach": emptyReader, "attachName": "x.txt"}))
	require.Empty(t, runSendFromTemplate(t, map[string]interface{}{"attach": "", "attachName": "x.txt"}))
}

// Attachment content is sent under the name the step gives it.
func TestNgTemplatesHandler_SendFromTemplateAttachesContentUnderItsName(t *testing.T) {
	require.Equal(t, []string{"note.txt"},
		runSendFromTemplate(t, map[string]interface{}{"attach": "hello", "attachName": "note.txt"}))
}

// The same rendered document can be attached more than once, as when a loop
// sends it to several recipients: each attachment carries the whole document.
func TestRenderedDocument_AttachesTheSameDocumentTwice(t *testing.T) {
	req := require.New(t)

	doc := &renderedDocument{Document: bytes.NewReader([]byte("%PDF-1.4 invoice")), Name: "invoice.pdf", Type: "application/pdf"}

	for i := 0; i < 2; i++ {
		content, _, _ := doc.AttachmentContent()
		raw, err := io.ReadAll(content)
		req.NoError(err)
		req.Equal("%PDF-1.4 invoice", string(raw), "attachment %d carries the whole document", i+1)
	}

	first, second := gomail.NewMessage(), gomail.NewMessage()
	req.True(mail.AttachContent(first, doc, ""), "first email attaches the document")
	req.True(mail.AttachContent(second, doc, ""), "second email attaches it too")
}

// A rendered document whose reader cannot seek is still attachable more than once.
func TestRenderedDocument_AttachesAnUnseekableDocumentTwice(t *testing.T) {
	req := require.New(t)

	doc := &renderedDocument{Document: io.MultiReader(strings.NewReader("%PDF-1.4 invoice")), Name: "invoice.pdf", Type: "application/pdf"}

	for i := 0; i < 2; i++ {
		content, _, _ := doc.AttachmentContent()
		raw, err := io.ReadAll(content)
		req.NoError(err)
		req.Equal("%PDF-1.4 invoice", string(raw), "attachment %d carries the whole document", i+1)
	}
}

// A rendered document passed in as the template sends whole every time, as
// when a loop sends it to several recipients.
func TestNgTemplatesHandler_SendFromTemplateSendsTheSameDocumentTwice(t *testing.T) {
	req := require.New(t)

	d := &captureDialer{}
	defer mail.UseDialer(d)()

	doc := expr.Must(NewRenderedDocument(&renderedDocument{Document: bytes.NewReader([]byte("%PDF-1.4 invoice")), Name: "invoice.pdf", Type: "application/pdf"}))
	fn := (ngTemplatesHandler{}).SendFromTemplate()

	for _, to := range []string{"ada@example.com", "bob@example.com"} {
		in, err := expr.NewVars(map[string]interface{}{"template": doc, "to": to})
		req.NoError(err)
		_, err = fn.Handler(context.Background(), in)
		req.NoError(err)
	}

	req.Len(d.sent, 2)
	for i, msg := range d.sent {
		req.Equal([]string{"invoice.pdf"}, sentAttachments(t, msg), "email %d carries the document", i+1)
	}
}

// Reading a rendered document as text leaves it whole for the next reader.
func TestRenderedDocument_StringLeavesTheDocumentWhole(t *testing.T) {
	req := require.New(t)

	doc := &renderedDocument{Document: bytes.NewReader([]byte("<p>Hi</p>")), Name: "body", Type: "text/html"}
	req.Equal("<p>Hi</p>", doc.String())

	content, _, _ := doc.AttachmentContent()
	raw, _ := io.ReadAll(content)
	req.Equal("<p>Hi</p>", string(raw))
	req.Equal("<p>Hi</p>", doc.String())
}
