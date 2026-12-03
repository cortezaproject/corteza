package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/system/types"
)

// This file owns the server side of the generic OAuth2 authorization-code "Connect"
// flow. The auth-handlers mux drives the browser round-trip and single-use state;
// these methods build the consent URL and complete the exchange. Everything
// provider-specific is read off the connector's ConnectionAuth block + the instance
// OAuth app registry — no per-provider code.

// oauth2ConfigFor builds an oauth2.Config from the instance OAuth app record
// (client id/secret + endpoints + shared redirect — all provider-level) and the
// connector blueprint (per-connector scopes).
func oauth2ConfigFor(app *types.ConnectionOAuthApp, auth types.ConnectionAuth, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     app.ClientID,
		ClientSecret: app.ClientSecret,
		RedirectURL:  redirectURL,
		Scopes:       auth.Scopes,
		Endpoint:     oauth2.Endpoint{AuthURL: app.AuthURL, TokenURL: app.TokenURL},
	}
}

// parseAuthParams decodes the provider record's authParams JSON (extra consent-URL
// params, e.g. access_type=offline). Malformed or empty yields no params.
func parseAuthParams(s string) map[string]string {
	if s == "" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil
	}
	return m
}

// findOAuthOption returns the connector's oauth2_authorization_code auth block,
// whether it is the connector's single auth method or one of its authOptions.
// "Connect" means "use the oauth method", so this does not depend on a prior
// authMethod selection on the configured connection.
func findOAuthOption(conn *types.Connection) (types.ConnectionAuth, bool) {
	if conn.Service.Auth.Method == "oauth2_authorization_code" {
		return conn.Service.Auth, true
	}
	for _, opt := range conn.Service.AuthOptions {
		if opt.Method == "oauth2_authorization_code" {
			return opt, true
		}
	}
	return types.ConnectionAuth{}, false
}

// resolveOAuth2 loads the configured connection (with RBAC + live connection) and
// resolves the oauth2_authorization_code auth block + instance OAuth app.
func (svc *configuredConnection) resolveOAuth2(ctx context.Context, ccID uint64) (cc *types.ConfiguredConnection, auth types.ConnectionAuth, app *types.ConnectionOAuthApp, redirect string, err error) {
	if cc, err = svc.FindByID(ctx, ccID); err != nil {
		return
	}

	// Authorising links the caller's account to the connection, a write.
	if !svc.ac.CanUpdateConfiguredConnection(ctx, cc) {
		err = ConfiguredConnectionErrNotAllowedToUpdate()
		return
	}
	if err = svc.guard(ctx, cc); err != nil {
		return
	}

	var ok bool
	if auth, ok = findOAuthOption(&cc.Connection); !ok {
		err = errors.InvalidData("connection does not offer oauth2_authorization_code")
		return
	}

	app, redirect, ok = CurrentSettings.ConnectionOAuthApp(auth.OAuthApp)
	if !ok || redirect == "" {
		err = errors.New(
			errors.KindInvalidData,
			fmt.Sprintf("no OAuth app configured for provider: %s", auth.OAuthApp),
			errors.Meta("type", OAuth2NoAppErrType),
		)
		return
	}

	// Public provider config (endpoints, identity, consent params, PKCE) is
	// docs-driven: overlay the catalog blueprint onto a copy, keeping the
	// admin-supplied client id/secret from settings. Fall back to the stored
	// values when the catalog has no blueprint for this provider.
	appCopy := *app
	app = &appCopy
	if cat := svc.services.connectionSvc.services.catalog; cat != nil {
		if bp, e := cat.GetOAuthApp(ctx, auth.OAuthApp); e == nil && bp != nil {
			if bp.AuthURL != "" {
				app.AuthURL = bp.AuthURL
			}
			if bp.TokenURL != "" {
				app.TokenURL = bp.TokenURL
			}
			app.IdentityURL = bp.IdentityURL
			app.IdentityEmailField = bp.IdentityEmailField
			app.PKCE = bp.PKCE
			if len(bp.AuthParams) > 0 {
				if raw, e2 := json.Marshal(bp.AuthParams); e2 == nil {
					app.AuthParams = string(raw)
				}
			}
		}
	}
	return
}

// OAuth2NoAppErrType is the error type of a sign-in whose provider has no OAuth
// app set up on this instance.
const OAuth2NoAppErrType = "oauth2NoApp"

// OAuth2Start is how a sign-in begins: the provider's consent URL, and the
// connector's and provider's names the sign-in window shows.
type OAuth2Start struct {
	URL       string
	Connector string
	Provider  string
}

// OAuth2ProviderLabel is a provider's name in words, from its OAuth app handle
// ("google" is "Google").
func OAuth2ProviderLabel(handle string) string {
	words := strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(handle))
	if words == "" {
		return ""
	}
	return strings.ToUpper(words[:1]) + words[1:]
}

// OAuth2AuthorizeURL builds the provider consent URL for a configured connection:
// scopes + any blueprint authParams + a PKCE challenge (when declared) + the given
// single-use state. verifier is the PKCE verifier the caller must keep for callback.
// The names are filled in as far as they are known, on an error too.
func (svc *configuredConnection) OAuth2AuthorizeURL(ctx context.Context, ccID uint64, state, verifier string) (start OAuth2Start, err error) {
	cc, auth, app, redirect, err := svc.resolveOAuth2(ctx, ccID)
	if cc != nil {
		start.Connector = cc.Connection.Meta.Short
		if a, ok := findOAuthOption(&cc.Connection); ok {
			start.Provider = OAuth2ProviderLabel(a.OAuthApp)
		}
	}
	if err != nil {
		return start, err
	}

	cfg := oauth2ConfigFor(app, auth, redirect)

	authParams := parseAuthParams(app.AuthParams)
	opts := make([]oauth2.AuthCodeOption, 0, len(authParams)+1)
	for k, v := range authParams {
		opts = append(opts, oauth2.SetAuthURLParam(k, v))
	}
	if app.PKCE {
		opts = append(opts, oauth2.S256ChallengeOption(verifier))
	}

	start.URL = cfg.AuthCodeURL(state, opts...)
	return start, nil
}

// OAuth2Complete exchanges the authorization code and links the resulting delegated
// token to the configured connection. It applies Model B: one credential per
// (oauthApp, user, account), reused across that provider's connectors — so a user
// connects an account once and its connectors share the token (scopes accumulate
// via the blueprint's include_granted_scopes), while another account of the same
// provider gets its own. Returns the consenting account email, if any.
func (svc *configuredConnection) OAuth2Complete(ctx context.Context, ccID uint64, code, verifier string, userID uint64) (email string, err error) {
	cc, auth, app, redirect, err := svc.resolveOAuth2(ctx, ccID)
	if err != nil {
		return "", err
	}

	cfg := oauth2ConfigFor(app, auth, redirect)

	var opts []oauth2.AuthCodeOption
	if app.PKCE {
		opts = append(opts, oauth2.VerifierOption(verifier))
	}

	tok, err := cfg.Exchange(ctx, code, opts...)
	if err != nil {
		return "", fmt.Errorf("oauth2 token exchange failed: %w", err)
	}

	email = fetchIdentityEmail(ctx, app.IdentityURL, app.IdentityEmailField, tok.AccessToken)

	// Model B: find-or-create one credential per (oauthApp, user, account).
	rec, err := svc.upsertOAuth2Credential(ctx, userID, auth.OAuthApp, email, tok.RefreshToken, app.TokenURL, cc.Config.CredentialID)
	if err != nil {
		return "", err
	}

	// Link the shared credential + method to this configured connection.
	cc.Config.CredentialID = rec.ID
	cc.Config.AuthMethod = "oauth2_authorization_code"
	cc.UpdatedAt = now()
	if err = store.UpdateConfiguredConnection(ctx, svc.store, cc); err != nil {
		return "", err
	}

	// Load into the registry so the connection is usable immediately and the
	// refresher keeps it alive; route rotated refresh tokens to the shared record.
	cred := cred_registry.NewOAuth2AuthCodeCredential(
		cc.ID, app.ClientID, app.ClientSecret, app.TokenURL, auth.Scopes,
		tok.AccessToken, tok.RefreshToken, tok.Expiry,
	)
	credID := rec.ID
	s := svc.store
	cred.SetOnRotate(func(ctx context.Context, refreshToken string) error {
		c, err := store.LookupCredentialByID(ctx, s, credID)
		if err != nil {
			return err
		}
		c.Credentials = types.CredentialSecret(refreshToken)
		return store.UpdateCredential(ctx, s, c)
	})
	_ = cred_registry.Default().Store(cred, nil)

	return email, nil
}

// upsertOAuth2Credential returns the credential for (oauthApp, user, account),
// creating it or updating its refresh token/label. The account is the consenting
// email, and a credential with no account recorded is taken for it; when the
// provider gives none, the credential the connection already uses (currentID)
// is kept, then one with no account, then the first one. The
// refresh token is only overwritten when the provider returned a new one (Google
// omits it on re-consent without prompt=consent). The token URL is kept on the
// credential so refreshing it never needs the appstore.
func (svc *configuredConnection) upsertOAuth2Credential(ctx context.Context, userID uint64, oauthApp, email, refreshToken, tokenURL string, currentID uint64) (*types.Credential, error) {
	kind := "oauth2:" + oauthApp
	label := oauthApp
	if email != "" {
		label = oauthApp + " " + email
	}

	set, _, err := store.SearchCredentials(ctx, svc.store, types.CredentialFilter{OwnerID: userID, Kind: kind})
	if err != nil {
		return nil, err
	}

	var live types.CredentialSet
	for _, c := range set {
		if c.DeletedAt == nil {
			live = append(live, c)
		}
	}

	if c := pickOAuth2Credential(live, oauthApp, email, currentID); c != nil {
		if refreshToken != "" {
			c.Credentials = types.CredentialSecret(refreshToken)
		}
		if email != "" {
			c.Label = label
			setCredentialAccount(c, email)
		}
		setCredentialTokenURL(c, tokenURL)
		c.UpdatedAt = now()
		if err = store.UpdateCredential(ctx, svc.store, c); err != nil {
			return nil, err
		}
		return c, nil
	}

	rec := &types.Credential{
		ID:          nextID(),
		OwnerID:     userID,
		Kind:        kind,
		Label:       label,
		Credentials: types.CredentialSecret(refreshToken),
		CreatedAt:   *now(),
	}
	setCredentialTokenURL(rec, tokenURL)
	setCredentialAccount(rec, email)
	if err = store.CreateCredential(ctx, svc.store, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// pickOAuth2Credential finds the credential an OAuth2 consent belongs to
// among a user's credentials of one provider; nil means a new one
func pickOAuth2Credential(set types.CredentialSet, oauthApp, email string, currentID uint64) *types.Credential {
	if email != "" {
		for _, c := range set {
			if strings.EqualFold(credentialAccount(c, oauthApp), email) {
				return c
			}
		}
		// a token whose account was never recorded is taken to be this one
		for _, c := range set {
			if credentialAccount(c, oauthApp) == "" {
				return c
			}
		}
		return nil
	}

	for _, c := range set {
		if currentID != 0 && c.ID == currentID {
			return c
		}
	}
	for _, c := range set {
		if credentialAccount(c, oauthApp) == "" {
			return c
		}
	}
	if len(set) > 0 {
		return set[0]
	}
	return nil
}

// credentialAccount returns the provider account an OAuth2 credential holds a
// token for: kept in its meta, or read from a label of the form
// "<oauthApp> <email>"
func credentialAccount(c *types.Credential, oauthApp string) string {
	var m map[string]any
	if len(c.Meta) > 0 && json.Unmarshal(c.Meta, &m) == nil {
		if a, _ := m["account"].(string); a != "" {
			return a
		}
	}
	return strings.TrimSpace(strings.TrimPrefix(c.Label, oauthApp))
}

func setCredentialAccount(c *types.Credential, account string) {
	if account == "" {
		return
	}
	m := map[string]any{}
	if len(c.Meta) > 0 {
		_ = json.Unmarshal(c.Meta, &m)
		if m == nil {
			m = map[string]any{}
		}
	}
	m["account"] = account
	if raw, err := json.Marshal(m); err == nil {
		c.Meta = raw
	}
}

// credentialTokenURL returns the token URL kept in an OAuth2 credential's meta.
func credentialTokenURL(c *types.Credential) string {
	var m map[string]any
	if len(c.Meta) == 0 || json.Unmarshal(c.Meta, &m) != nil {
		return ""
	}
	s, _ := m["tokenURL"].(string)
	return s
}

// setCredentialTokenURL keeps the token URL in an OAuth2 credential's meta,
// leaving other meta keys as they are. An empty URL changes nothing.
func setCredentialTokenURL(c *types.Credential, tokenURL string) {
	if tokenURL == "" {
		return
	}
	m := map[string]any{}
	if len(c.Meta) > 0 {
		_ = json.Unmarshal(c.Meta, &m)
		if m == nil {
			m = map[string]any{}
		}
	}
	m["tokenURL"] = tokenURL
	if raw, err := json.Marshal(m); err == nil {
		c.Meta = raw
	}
}

// fetchIdentityEmail calls the blueprint's identity endpoint (when declared) with
// the fresh access token and returns the email from the declared field. Best-effort:
// any failure yields an empty label rather than an error.
func fetchIdentityEmail(ctx context.Context, identityURL, emailField, accessToken string) string {
	if identityURL == "" || emailField == "" {
		return ""
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, identityURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	var m map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return ""
	}
	if v, ok := m[emailField].(string); ok {
		return v
	}
	return ""
}
