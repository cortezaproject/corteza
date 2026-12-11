package service

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

const hostileText = `<b>x</b><script>`

// TL;DR: every shipped email body, rendered as the senders render it, prints a
// person's text as text, keeps its links working and its subject plain.
func TestSystemTemplates_EscapeValues(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, _, r, ids := shippedTemplatesTest(t)
	CurrentSettings = themed("#2563EB")
	CurrentSettings.Auth.Mail.FromName = "Bo & Co " + hostileText
	CurrentSettings.Auth.Mail.FromAddress = "help@acme.test"

	link := "https://h.test/auth/reset-password?token=a%2Bb&x=1"
	vars := func() map[string]interface{} {
		return map[string]interface{}{
			"URL": link, "EmailAddress": hostileText, "Code": hostileText,
			"Headline": hostileText, "Excerpt": hostileText,
			"SenderName": hostileText, "ServerName": hostileText, "NodeName": hostileText,
		}
	}

	contents := 0
	for h, id := range ids {
		if !strings.HasSuffix(h, "_content") && !strings.HasSuffix(h, "_subject") {
			continue
		}

		out := renderShipped(ctx, t, r, id, vars())
		require.NotContains(t, out, "ZgotmplZ", h)

		if strings.HasSuffix(h, "_subject") {
			require.NotContains(t, out, "&amp;", h)
			require.NotContains(t, out, "&lt;", h)
			continue
		}

		contents++
		require.NotContains(t, out, "<script>", h)
		require.NotContains(t, out, "<b>x</b>", h)
		require.NotContains(t, out, "&amp;lt;", h, "escaped once, not twice")
		require.Contains(t, out, "Bo &amp; Co &lt;b&gt;x&lt;/b&gt;&lt;script&gt;", h)
		require.Contains(t, out, `href="mailto:help@acme.test"`, h)
		if strings.Contains(out, "<a href=\"https://h.test/auth") {
			require.Contains(t, out, `href="https://h.test/auth/reset-password?token=a%2Bb&amp;x=1"`, h)
		}
	}
	require.Equal(t, 7, contents, "every shipped email body was rendered")

	for _, h := range []string{"auth_email_password_reset_content", "auth_email_confirm_content", "auth_email_user_invite_content", "notification_mention_content"} {
		out := renderShipped(ctx, t, r, ids[h], vars())
		require.Contains(t, out, `<a href="https://h.test/auth/reset-password?token=a%2Bb&amp;x=1"`, h)
	}

	subject := renderShipped(ctx, t, r, ids["notification_mention_subject"], map[string]interface{}{"Headline": "Bo & Ana " + hostileText})
	require.Equal(t, "Bo & Ana "+hostileText, strings.TrimSpace(subject))
	subject = renderShipped(ctx, t, r, ids["federation_node_invite_subject"], map[string]interface{}{"ServerName": "Q&A"})
	require.Equal(t, "Invitation to pair with Q&A", strings.TrimSpace(subject))
}

// TL;DR: a template a workflow renders gets its values escaped whatever output
// it asks for, and prints markup only where it says safeHTML.
func TestSystemTemplates_WorkflowTemplateEscapesValues(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, s, r, _ := shippedTemplatesTest(t)
	CurrentSettings = themed("#2563EB")

	wf := &types.Template{ID: nextID(), Handle: "wf_escape", Type: "text/html", CreatedAt: *now(),
		Template: `<p>{{ .name }}</p>{{ .body | safeHTML }}{{template "record_table" .}}`}
	require.NoError(t, store.CreateTemplate(ctx, s, wf))

	for _, dst := range []string{"text/plain", "text/html"} {
		doc, err := r.Render(ctx, wf.ID, dst, map[string]interface{}{
			"name":   hostileText,
			"body":   "<p>built</p>",
			"values": map[string]interface{}{"Note": hostileText},
		}, nil, types.TemplateRenderAux{})
		require.NoError(t, err)
		raw, err := io.ReadAll(doc)
		require.NoError(t, err)
		out := string(raw)

		require.NotContains(t, out, "<script>", dst)
		require.Contains(t, out, "<p>&lt;b&gt;x&lt;/b&gt;&lt;script&gt;</p><p>built</p>", dst)
		require.Contains(t, out, ">&lt;b&gt;x&lt;/b&gt;&lt;script&gt;</td>", dst)
	}
}

// TL;DR: the mention email escapes a person's text once, in the body of the
// built-in fallback and of a picked template of either type, and keeps the
// subject as typed.
func TestNotification_MentionEmailEscapesOnce(t *testing.T) {
	ctx, s, svc := mentionRenderTest(t)
	vars := func() map[string]interface{} {
		return withSystemVariables(map[string]interface{}{"Headline": "Bo & Ana " + hostileText, "Excerpt": hostileText, "URL": "http://h.test/x?a=1&b=2"}, CurrentSettings)
	}
	escaped := "Bo &amp; Ana &lt;b&gt;x&lt;/b&gt;&lt;script&gt;"

	var sb, cb strings.Builder
	require.NoError(t, mentionEmailSubjectFallback.Execute(&sb, vars()))
	require.NoError(t, mentionEmailContentFallback.Execute(&cb, vars()))
	require.Equal(t, "Bo & Ana "+hostileText, sb.String(), "the fallback subject is plain text")
	require.Contains(t, cb.String(), escaped)
	require.Contains(t, cb.String(), `href="http://h.test/x?a=1&amp;b=2"`)
	require.NotContains(t, cb.String(), "<script>")

	if _, err := store.LookupTemplateByHandle(ctx, s, mentionEmailTemplate+"_subject"); err != nil {
		require.NoError(t, store.CreateTemplate(ctx, s, &types.Template{
			ID: nextID(), Handle: mentionEmailTemplate + "_subject", Type: "text/plain", Template: "{{ .Headline }}", CreatedAt: *now(),
		}))
	}

	for _, typ := range []types.DocumentType{"text/html", "text/plain"} {
		picked := &types.Template{ID: nextID(), Handle: "picked_" + strconv.Itoa(len(typ)), Type: typ, Template: `ours: {{ .Headline }}`, CreatedAt: *now()}
		require.NoError(t, store.CreateTemplate(ctx, s, picked))
		CurrentSettings.Notification.MentionEmailTemplateID = strconv.FormatUint(picked.ID, 10)

		subject, content, err := svc.renderMentionEmail(ctx, vars(), mentionEmailTemplateID(false))
		require.NoError(t, err)
		require.Equal(t, "Bo & Ana "+hostileText, subject, typ)
		require.Equal(t, "ours: "+escaped, content, typ)
	}
}

// bodyAsked is a template service that records the output type each template
// was asked for and stops at the body, before anything is sent.
type bodyAsked struct {
	TemplateService
	asked map[string]string
}

func (b bodyAsked) FindByHandle(_ context.Context, handle string) (*types.Template, error) {
	id := uint64(1)
	if strings.HasSuffix(handle, "_content") {
		id = 2
	}
	return &types.Template{ID: id, Handle: handle}, nil
}

func (b bodyAsked) Render(_ context.Context, id uint64, dst string, _ map[string]interface{}, _ map[string]string, _ types.TemplateRenderAux) (io.ReadSeeker, error) {
	if id == 2 {
		b.asked["content"] = dst
		return nil, errors.New("stop before sending")
	}
	b.asked["subject"] = dst
	return strings.NewReader("subject"), nil
}

// TL;DR: the sign-in emails and the SMTP test email are sent as HTML, so their
// body is asked for as HTML and the renderer escapes its values even when the
// stored template was retyped as plain text; the subject stays plain text.
func TestEmailSenders_AskForAnHTMLBody(t *testing.T) {
	ctx := context.Background()
	want := map[string]string{"subject": "text/plain", "content": "text/html"}

	ts := bodyAsked{asked: map[string]string{}}
	auth := authNotification{logger: zap.NewNop(), settings: &types.AppSettings{}, ts: ts}
	require.Error(t, auth.send(ctx, "auth_email_password_reset", "ana@acme.test", map[string]interface{}{}))
	require.Equal(t, want, ts.asked, "sign-in email")

	ts = bodyAsked{asked: map[string]string{}}
	_, _, err := smtpConfigurationChecker{ts: ts}.procEmailTemplate(ctx, 1, 2)
	require.Error(t, err)
	require.Equal(t, want, ts.asked, "SMTP test email")
}
