package service

import (
	"context"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v3"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// shippedTemplatesTest stores every template the 002_templates config ships.
func shippedTemplatesTest(t *testing.T) (context.Context, store.Storer, *template, map[string]uint64) {
	ctx, s := newScenarioTestStore(t)

	prevStore, prevRenderer, prevSettings := DefaultStore, DefaultRenderer, CurrentSettings
	t.Cleanup(func() { DefaultStore, DefaultRenderer, CurrentSettings = prevStore, prevRenderer, prevSettings })
	DefaultStore = s
	r := Renderer(options.TemplateOpt{})
	r.store, r.ac = s, allowTemplates{}
	DefaultRenderer = r

	ids := make(map[string]uint64)
	files, err := filepath.Glob("../../provision/002_templates/*.yml")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, f := range files {
		raw, err := os.ReadFile(f)
		require.NoError(t, err)
		var doc struct {
			Templates map[string]struct {
				Type     string `yaml:"type"`
				Partial  bool   `yaml:"partial"`
				Template string `yaml:"template"`
			} `yaml:"templates"`
		}
		require.NoError(t, yaml.Unmarshal(raw, &doc), f)

		for h, d := range doc.Templates {
			tpl, err := store.LookupTemplateByHandle(ctx, s, h)
			if err == nil {
				tpl.Template, tpl.Type, tpl.Partial = d.Template, types.DocumentType(d.Type), d.Partial
				require.NoError(t, store.UpdateTemplate(ctx, s, tpl))
			} else {
				tpl = &types.Template{ID: nextID(), Handle: h, Type: types.DocumentType(d.Type), Partial: d.Partial, Template: d.Template, CreatedAt: *now()}
				require.NoError(t, store.CreateTemplate(ctx, s, tpl))
			}
			ids[h] = tpl.ID
		}
	}

	return ctx, s, r, ids
}

func renderShipped(ctx context.Context, t *testing.T, r *template, id uint64, vars map[string]interface{}) string {
	out, err := r.Render(ctx, id, "text/plain", vars, nil, types.TemplateRenderAux{})
	require.NoError(t, err)
	raw, err := io.ReadAll(out)
	require.NoError(t, err)
	return string(raw)
}

// TL;DR: every shipped email renders in the shared layout with the current
// logo, primary colour and signature, and leaves no value unfilled.
func TestSystemTemplates_RenderWithBranding(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, _, r, ids := shippedTemplatesTest(t)

	CurrentSettings = themed("#2563EB")
	CurrentSettings.Auth.Mail.FromName = "Acme"
	CurrentSettings.Auth.Mail.FromAddress = "help@acme.test"

	vars := func() map[string]interface{} {
		return map[string]interface{}{
			"URL": "https://h.test/auth/x?token=t", "EmailAddress": "ana@acme.test", "Code": "482913",
			"Headline": "Ana mentioned you on Account", "Excerpt": "look",
			"SenderName": "Ana", "ServerName": "Acme Hub", "NodeName": "Partner",
		}
	}

	contents := 0
	for h, id := range ids {
		if !strings.HasSuffix(h, "_content") && !strings.HasSuffix(h, "_subject") {
			continue
		}

		out := renderShipped(ctx, t, r, id, vars())
		require.NotContains(t, out, "<no value>", h)
		require.NotContains(t, out, "ZgotmplZ", h)

		if strings.HasSuffix(h, "_subject") {
			require.NotContains(t, out, "<", h)
			continue
		}

		contents++
		require.Contains(t, out, `src="http://h.test/assets/logo.png"`, h)
		require.Contains(t, out, `href="mailto:help@acme.test"`, h)
		require.Contains(t, out, "Acme", h)
		require.NotContains(t, out, systemDefaultPrimary, h)
		if strings.Contains(out, "<a href=\"https://h.test/auth/x?token=t\"") {
			require.Contains(t, out, "background:#2563EB", h)
		}
	}
	require.Equal(t, 7, contents, "every shipped email body was rendered")
}

// TL;DR: the federation pairing invitation puts the pairing link in its card,
// names the sender and the server, and names the instance when federation has
// no label.
func TestSystemTemplates_FederationInvite(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, _, r, ids := shippedTemplatesTest(t)
	CurrentSettings = themed("#2563EB")

	link := "https://42:tok@hub.test/api/federation?name=Acme+Hub"
	vars := map[string]interface{}{"URL": link, "SenderName": "Ana", "ServerName": "Acme Hub", "NodeName": "Partner"}

	subject := renderShipped(ctx, t, r, ids["federation_node_invite_subject"], vars)
	require.Equal(t, "Invitation to pair with Acme Hub", strings.TrimSpace(subject))

	out := renderShipped(ctx, t, r, ids["federation_node_invite_content"], vars)
	require.Contains(t, out, "Pair your server with Acme Hub")
	require.Contains(t, html.UnescapeString(out), ">"+link+"</div>", "the link sits in its own box")
	require.Contains(t, out, "Ana invites you to pair your server with Acme Hub")
	require.Contains(t, out, `src="http://h.test/assets/logo.png"`, "the shared layout wraps it")

	vars["ServerName"] = ""
	subject = renderShipped(ctx, t, r, ids["federation_node_invite_subject"], vars)
	require.Equal(t, "Invitation to pair with @Human", strings.TrimSpace(subject))
}

// TL;DR: a template rendered outside the system senders, as a workflow email
// is, still gets the system variables the shared layout reads.
func TestSystemTemplates_WorkflowEmailGetsBranding(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, s, r, ids := shippedTemplatesTest(t)
	CurrentSettings = themed("#0F766E")
	CurrentSettings.UI.MainLogo = "attachment:7"

	wf := &types.Template{ID: nextID(), Handle: "wf_record_changed", Type: "text/html", CreatedAt: *now(),
		Template: `{{template "email_general_header" .}}{{template "record_table" .}}{{template "email_general_footer" .}}`}
	require.NoError(t, store.CreateTemplate(ctx, s, wf))
	require.NotZero(t, ids["record_table"])

	out := renderShipped(ctx, t, r, wf.ID, map[string]interface{}{"values": map[string]interface{}{"Stage": "Won"}})
	require.Regexp(t, `src="http://h\.test/(api/)?system/attachment/settings/7/original/ui\.main-logo"`, out)
	require.Regexp(t, `>\s*@Human\s*<`, out, "the sender name falls back to the built-in one")
	require.Contains(t, out, "Won")
}

// TL;DR: the layout partials render on their own with every tag they open
// closed, so each previews as itself; the body shows a placeholder where an
// email's content goes, and an email's content lands inside its card.
func TestSystemTemplates_PartialsStandAlone(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, _, r, ids := shippedTemplatesTest(t)
	CurrentSettings = themed("#2563EB")

	balanced := func(h, out string) {
		for _, tag := range []string{"table", "tr", "td", "a"} {
			require.Equal(t,
				strings.Count(out, "<"+tag+" ")+strings.Count(out, "<"+tag+">"),
				strings.Count(out, "</"+tag+">"),
				"%s opens and closes <%s> alike", h, tag)
		}
	}

	for _, h := range []string{"email_general_header", "email_general_footer", "email_body"} {
		out := renderShipped(ctx, t, r, ids[h], map[string]interface{}{})
		require.NotContains(t, out, "<no value>", h)
		balanced(h, out)
	}

	body := renderShipped(ctx, t, r, ids["email_body"], map[string]interface{}{})
	require.Contains(t, body, "own content goes here.")
	require.Contains(t, body, `src="http://h.test/assets/logo.png"`)

	reset := renderShipped(ctx, t, r, ids["auth_email_password_reset_content"], map[string]interface{}{"URL": "https://h.test/r?t=1"})
	require.NotContains(t, reset, "own content goes here", "the email's content replaces the placeholder")
	require.Regexp(t, `class="email-card"[^>]*>\s*<h1[^>]*>Reset your password</h1>`, reset)
	require.Contains(t, reset, `Open <a href="https://h.test/r?t=1"`, "the fallback link is clickable")
	balanced("auth_email_password_reset_content", reset)
}

// TL;DR: the SMTP test email sent where its templates are missing still shows
// the theme's logo and the sender name.
func TestSmtpCheckFallbackBranding(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	s := themed("#2563EB")
	s.Auth.Mail.FromName = "Acme"

	body, err := smtpCheckFallbackBody(s)
	require.NoError(t, err)
	require.Contains(t, body, `src="http://h.test/assets/logo.png"`)
	require.Contains(t, body, "SMTP settings of Acme")
	require.NotContains(t, body, "ZgotmplZ")
}

// TL;DR: an email's preview line sits hidden at the top of its body, where
// inboxes read it; the body alone leaves it empty.
func TestSystemTemplates_Preheader(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	ctx, _, r, ids := shippedTemplatesTest(t)
	CurrentSettings = themed("#2563EB")

	hidden := regexp.MustCompile(`<div style="display:none;[^"]*">([^<&]*)&`)

	reset := renderShipped(ctx, t, r, ids["auth_email_password_reset_content"], map[string]interface{}{"URL": "https://h.test/r", "EmailAddress": "ana@acme.test"})
	m := hidden.FindStringSubmatch(reset)
	require.NotNil(t, m, "a hidden preview line opens the body")
	require.Equal(t, "Choose a new password for ana@acme.test.", m[1])

	body := renderShipped(ctx, t, r, ids["email_body"], map[string]interface{}{})
	m = hidden.FindStringSubmatch(body)
	require.NotNil(t, m)
	require.Empty(t, m[1])

	mfa := renderShipped(ctx, t, r, ids["auth_email_mfa_content"], map[string]interface{}{"Code": "482913"})
	require.Regexp(t, `user-select:all;[^>]*>482913</div>`, mfa, "one click selects the whole code")
}
