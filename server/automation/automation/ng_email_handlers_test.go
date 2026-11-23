package automation

import (
	"bytes"
	"context"
	"strings"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/stretchr/testify/require"
	gomail "gopkg.in/mail.v2"
)

type fakeEmailConstructReg struct {
	funcs []atypes.ConstructFunction
}

func (r *fakeEmailConstructReg) AddFunctions(ff ...atypes.ConstructFunction) {
	r.funcs = append(r.funcs, ff...)
}

func (r *fakeEmailConstructReg) AddTriggers(tt ...atypes.ConstructTrigger) {}

func constructRefs(ff []atypes.ConstructFunction) []string {
	out := make([]string, len(ff))
	for i := range ff {
		out[i] = ff[i].Ref
	}
	return out
}

// Constructing the handler must register the email construct function so it
// reaches the TAQ catalogue; an empty register() leaves it invisible.
func TestNgEmailHandler_RegistersSendEmail(t *testing.T) {
	req := require.New(t)

	reg := &fakeEmailConstructReg{}
	NgEmailHandler(reg)

	req.Contains(constructRefs(reg.funcs), "ngEmailSend")
}

// Send Email cannot run without a recipient, so To is its one required parameter.
func TestNgEmailHandler_SendEmailRequiresTo(t *testing.T) {
	reg := &fakeEmailConstructReg{}
	NgEmailHandler(reg)

	var required []string
	for _, f := range reg.funcs {
		if f.Ref != "ngEmailSend" {
			continue
		}
		for _, p := range f.Parameters {
			if p.Required {
				required = append(required, p.ArgumentName)
			}
		}
	}

	require.Equal(t, []string{"to"}, required)
}

// Attachment Content is an "Attach a document from an earlier step" input: picked
// from the results panel, offering only rendered documents, and never hidden, so a
// saved value can be seen and removed. Attachment Name stays a parameter only.
func TestNgEmailHandler_SendEmailAttachesDocumentFromEarlierStep(t *testing.T) {
	req := require.New(t)

	reg := &fakeEmailConstructReg{}
	NgEmailHandler(reg)

	var fn *atypes.ConstructFunction
	for i := range reg.funcs {
		if reg.funcs[i].Ref == "ngEmailSend" {
			fn = &reg.funcs[i]
		}
	}
	req.NotNil(fn)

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

// runSendEmail runs the Send Email step with the given arguments and returns
// the attachments of the one message it sent.
func runSendEmail(t *testing.T, args map[string]interface{}) []string {
	t.Helper()
	req := require.New(t)

	reg := &fakeEmailConstructReg{}
	NgEmailHandler(reg)
	var fn atypes.ConstructFunction
	for _, f := range reg.funcs {
		if f.Ref == "ngEmailSend" {
			fn = f
		}
	}

	d := &captureDialer{}
	defer mail.UseDialer(d)()

	args["to"] = "ada@example.com"
	in, err := expr.NewVars(args)
	req.NoError(err)

	_, err = fn.Handler(context.Background(), in)
	req.NoError(err)
	req.Len(d.sent, 1)
	return sentAttachments(t, d.sent[0])
}

// Empty attachment content, whether a saved empty value read as a reader or
// empty text, sends the email with no attachment.
func TestNgEmailHandler_SendEmailSkipsEmptyAttachment(t *testing.T) {
	emptyReader := expr.Must(expr.NewReader(""))

	require.Empty(t, runSendEmail(t, map[string]interface{}{"attach": emptyReader, "attachName": "x.txt"}))
	require.Empty(t, runSendEmail(t, map[string]interface{}{"attach": "", "attachName": "x.txt"}))
}

// Attachment content is sent under the name the step gives it.
func TestNgEmailHandler_SendEmailAttachesContentUnderItsName(t *testing.T) {
	require.Equal(t, []string{"note.txt"},
		runSendEmail(t, map[string]interface{}{"attach": "hello", "attachName": "note.txt"}))
}
