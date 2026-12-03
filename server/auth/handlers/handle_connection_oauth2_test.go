package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/system/service"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// keyLocale translates a key into the key and its replacement pairs, so a test
// reads which text a page asked for.
type keyLocale struct{}

func (keyLocale) NS(context.Context, string) func(string, ...string) string { return nil }
func (keyLocale) HasLanguage(language.Tag) bool                             { return false }
func (keyLocale) LocalizedList(context.Context) []*locale.Language          { return nil }
func (keyLocale) T(_ context.Context, _, key string, rr ...string) string {
	return strings.Join(append([]string{key}, rr...), "|")
}

func connectionOAuth2Req(t *testing.T, query string, pending *connectionOAuth2State, signedIn bool) (*AuthHandlers, func() map[string]any, func() error) {
	h := prepareClientAuthHandlers(&authServiceMocked{}, &settings.Settings{})
	h.Locale = keyLocale{}

	r := &http.Request{URL: &url.URL{Path: "/auth/oauth2/connection/callback", RawQuery: query}}
	user := makeMockUser()
	if !signedIn {
		user = nil
	}
	req := prepareClientAuthReq(h, r, user)
	if pending != nil {
		buf, _ := json.Marshal(pending)
		req.Session.Values[connectionOAuth2SessionKey] = string(buf)
	}

	data := func() map[string]any {
		require.Equal(t, TmplConnectionOAuth2, req.Template)
		require.Empty(t, req.RedirectTo)
		_, still := req.Session.Values[connectionOAuth2SessionKey]
		require.False(t, still, "the pending sign-in is used up")
		return req.Data["signIn"].(map[string]any)
	}
	return h, data, func() error { return h.connectionOAuth2Callback(req) }
}

// TL;DR: the sign-in window ends on a page saying why it did not finish,
// never on a redirect to a page that does not exist.
func Test_connectionOAuth2CallbackSaysWhy(t *testing.T) {
	pending := &connectionOAuth2State{CCID: 42, State: "s1", Verifier: "v", Connector: "Google Tasks", Provider: "Google"}

	cases := []struct {
		name     string
		query    string
		pending  *connectionOAuth2State
		signedIn bool
		title    string
		reason   string
	}{
		{
			name:   "not signed in to @Human",
			query:  "state=s1&code=c",
			title:  "connection-oauth2.template.failed.title-unknown",
			reason: "connection-oauth2.template.reasons.not-signed-in",
		},
		{
			name:     "no sign-in waiting",
			query:    "state=s1&code=c",
			signedIn: true,
			title:    "connection-oauth2.template.failed.title-unknown",
			reason:   "connection-oauth2.template.reasons.no-pending",
		},
		{
			name:     "another sign-in's state",
			query:    "state=other&code=c",
			pending:  pending,
			signedIn: true,
			title:    "connection-oauth2.template.failed.title-unknown",
			reason:   "connection-oauth2.template.reasons.no-pending",
		},
		{
			name:     "cancelled at the provider",
			query:    "state=s1&error=access_denied",
			pending:  pending,
			signedIn: true,
			title:    "connection-oauth2.template.failed.title|provider|Google",
			reason:   "connection-oauth2.template.reasons.cancelled|provider|Google",
		},
		{
			name:     "another provider error",
			query:    "state=s1&error=admin_policy_enforced&error_description=" + url.QueryEscape("Blocked by policy"),
			pending:  pending,
			signedIn: true,
			title:    "connection-oauth2.template.failed.title|provider|Google",
			reason:   "connection-oauth2.template.reasons.provider-error-described|provider|Google|code|admin_policy_enforced|description|Blocked by policy",
		},
		{
			name:     "no code",
			query:    "state=s1",
			pending:  pending,
			signedIn: true,
			title:    "connection-oauth2.template.failed.title|provider|Google",
			reason:   "connection-oauth2.template.reasons.provider-error|provider|Google|code|missing_code",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, data, run := connectionOAuth2Req(t, c.query, c.pending, c.signedIn)
			require.NoError(t, run())

			d := data()
			require.Equal(t, false, d["ok"])
			require.Equal(t, c.title, d["title"])
			require.Equal(t, c.reason, d["reason"])
		})
	}
}

// TL;DR: a sign-in the server could not start or finish names the cause.
func Test_connectionOAuth2ServiceReason(t *testing.T) {
	typed := func(typ string) error {
		return errors.New(errors.KindInternal, "refused", errors.Meta("type", typ))
	}
	exchange := func(code, description string) error {
		return fmt.Errorf("oauth2 token exchange failed: %w", &oauth2.RetrieveError{
			Response:         &http.Response{Status: "401 Unauthorized"},
			ErrorCode:        code,
			ErrorDescription: description,
		})
	}

	cases := []struct {
		err  error
		want connectionOAuth2Reason
	}{
		{exchange("invalid_client", "Unauthorized"), connectionOAuth2Reason{"exchange-described", []string{"provider", "Google", "code", "invalid_client", "description", "Unauthorized"}}},
		{exchange("invalid_grant", ""), connectionOAuth2Reason{"exchange", []string{"provider", "Google", "code", "invalid_grant"}}},
		{exchange("", ""), connectionOAuth2Reason{"exchange", []string{"provider", "Google", "code", "401 Unauthorized"}}},
		{typed(service.OAuth2NoAppErrType), connectionOAuth2Reason{"no-app", []string{"provider", "Google"}}},
		{typed("notAllowedToUpdate"), connectionOAuth2Reason{Key: "no-access"}},
		{typed("notAllowedToRead"), connectionOAuth2Reason{Key: "no-read"}},
		{fmt.Errorf("store down"), connectionOAuth2Reason{"failed", []string{"error", "store down"}}},
	}

	for _, c := range cases {
		require.Equal(t, &c.want, connectionOAuth2ServiceReason(c.err, "Google"), c.err.Error())
	}
}

// TL;DR: every text the sign-in window asks for is in the English strings.
func Test_connectionOAuth2Strings(t *testing.T) {
	raw, err := os.ReadFile(authLocale + "/connection-oauth2.yaml")
	require.NoError(t, err)

	var tree map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &tree))

	has := func(path string) bool {
		var node any = tree
		for _, part := range strings.Split(path, ".") {
			m, ok := node.(map[string]any)
			if !ok {
				return false
			}
			if node, ok = m[part]; !ok {
				return false
			}
		}
		_, leaf := node.(string)
		return leaf
	}

	keys := []string{
		"template.signed-in.pill", "template.signed-in.title", "template.signed-in.account", "template.signed-in.closes",
		"template.failed.pill", "template.failed.title", "template.failed.title-unknown", "template.close",
		"template.reasons.not-signed-in", "template.reasons.no-pending",
	}
	for _, r := range []*connectionOAuth2Reason{
		connectionOAuth2ProviderReason("access_denied", "", "Google"),
		connectionOAuth2ProviderReason("x", "y", "Google"),
		connectionOAuth2ProviderReason("x", "", "Google"),
		connectionOAuth2ServiceReason(&oauth2.RetrieveError{ErrorCode: "x", ErrorDescription: "y"}, "Google"),
		connectionOAuth2ServiceReason(&oauth2.RetrieveError{ErrorCode: "x"}, "Google"),
		connectionOAuth2ServiceReason(errors.New(errors.KindInternal, "", errors.Meta("type", service.OAuth2NoAppErrType)), "Google"),
		connectionOAuth2ServiceReason(errors.New(errors.KindInternal, "", errors.Meta("type", "notAllowedToUpdate")), "Google"),
		connectionOAuth2ServiceReason(errors.New(errors.KindInternal, "", errors.Meta("type", "notAllowedToRead")), "Google"),
		connectionOAuth2ServiceReason(fmt.Errorf("x"), "Google"),
	} {
		keys = append(keys, "template.reasons."+r.Key)
	}

	for _, k := range keys {
		require.True(t, has(k), "connection-oauth2.yaml has no %s", k)
	}
}

// TL;DR: the page tells the console how it went, closes itself only when
// signed in, and a reason from the provider is text, not markup.
func Test_connectionOAuth2Page(t *testing.T) {
	tpl := parseAuthTemplates(t)

	render := func(signIn map[string]any) string {
		var out bytes.Buffer
		require.NoError(t, tpl.ExecuteTemplate(&out, TmplConnectionOAuth2, map[string]any{"signIn": signIn}))
		return out.String()
	}

	ok := render(map[string]any{"ok": true, "configuredConnectionID": "42", "title": "Google Tasks is signed in", "account": "", "reason": ""})
	require.Regexp(t, `ok:\s*true\s*,`, ok)
	require.Contains(t, ok, `configuredConnectionID: "42"`)
	require.Contains(t, ok, `if (result.ok)`)
	require.Contains(t, ok, `window.opener.postMessage(result, '*')`)
	require.NotContains(t, ok, `role="alert"`)

	evil := `</script><script>alert(1)</script>`
	failed := render(map[string]any{"ok": false, "configuredConnectionID": "42", "title": "Signing in with Google did not finish", "account": "", "reason": evil})
	require.Regexp(t, `ok:\s*false\s*,`, failed)
	require.Contains(t, failed, `role="alert"`)
	require.NotContains(t, failed, evil)
	require.Contains(t, failed, `&lt;/script&gt;&lt;script&gt;alert(1)&lt;/script&gt;`)
	require.Contains(t, failed, `reason: "\u003c/script\u003e\u003cscript\u003ealert(1)\u003c/script\u003e"`)
}
