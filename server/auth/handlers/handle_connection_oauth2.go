package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"strconv"

	"github.com/crusttech/human/server/auth/request"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/service"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

// Generic OAuth2 authorization-code "Connect" for catalog connections. authorize
// redirects the logged-in user to the provider's consent screen; callback validates
// the single-use state (held in the session, CSRF guard), exchanges the code and
// links the delegated token to the configured connection. Both end the window on
// a page that says how it went. Provider-agnostic — one flow for every provider.

const connectionOAuth2SessionKey = "oauth2_connect"

type connectionOAuth2State struct {
	CCID      uint64 `json:"ccID"`
	State     string `json:"state"`
	Verifier  string `json:"verifier"`
	Connector string `json:"connector"`
	Provider  string `json:"provider"`
}

// connectionOAuth2Reason is why a sign-in did not finish: a key under
// connection-oauth2.template.reasons and its replacement pairs.
type connectionOAuth2Reason struct {
	Key   string
	Pairs []string
}

func (h *AuthHandlers) connectionOAuth2Authorize(req *request.AuthReq) error {
	if req.AuthUser == nil || req.AuthUser.User == nil {
		return fmt.Errorf("authentication required")
	}

	ccID, err := strconv.ParseUint(req.Request.URL.Query().Get("configuredConnectionID"), 10, 64)
	if err != nil || ccID == 0 {
		return fmt.Errorf("invalid configuredConnectionID")
	}

	state, err := randomToken()
	if err != nil {
		return err
	}
	verifier := oauth2.GenerateVerifier()

	start, err := service.DefaultConfiguredConnection.OAuth2AuthorizeURL(req.Context(), ccID, state, verifier)
	if err != nil {
		h.Log.Warn("oauth2 connection sign-in could not start", zap.Error(err))
		h.connectionOAuth2Done(req, ccID, start.Provider, "", "", connectionOAuth2ServiceReason(err, start.Provider))
		return nil
	}

	buf, _ := json.Marshal(connectionOAuth2State{
		CCID:      ccID,
		State:     state,
		Verifier:  verifier,
		Connector: start.Connector,
		Provider:  start.Provider,
	})
	req.Session.Values[connectionOAuth2SessionKey] = string(buf)

	req.RedirectTo = start.URL
	return nil
}

func (h *AuthHandlers) connectionOAuth2Callback(req *request.AuthReq) error {
	if req.AuthUser == nil || req.AuthUser.User == nil {
		h.connectionOAuth2Done(req, 0, "", "", "", &connectionOAuth2Reason{Key: "not-signed-in"})
		return nil
	}

	// Single-use: consume the pending state regardless of outcome.
	raw, _ := req.Session.Values[connectionOAuth2SessionKey].(string)
	delete(req.Session.Values, connectionOAuth2SessionKey)

	q := req.Request.URL.Query()

	var st connectionOAuth2State
	if raw == "" || json.Unmarshal([]byte(raw), &st) != nil || q.Get("state") == "" || q.Get("state") != st.State {
		h.connectionOAuth2Done(req, 0, "", "", "", &connectionOAuth2Reason{Key: "no-pending"})
		return nil
	}

	if code := q.Get("error"); code != "" {
		h.connectionOAuth2Done(req, st.CCID, st.Provider, "", "", connectionOAuth2ProviderReason(code, q.Get("error_description"), st.Provider))
		return nil
	}

	code := q.Get("code")
	if code == "" {
		h.connectionOAuth2Done(req, st.CCID, st.Provider, "", "", connectionOAuth2ProviderReason("missing_code", "", st.Provider))
		return nil
	}

	email, err := service.DefaultConfiguredConnection.OAuth2Complete(req.Context(), st.CCID, code, st.Verifier, req.AuthUser.User.ID)
	if err != nil {
		h.Log.Error("oauth2 connection callback failed", zap.Error(err))
		h.connectionOAuth2Done(req, st.CCID, st.Provider, "", "", connectionOAuth2ServiceReason(err, st.Provider))
		return nil
	}

	h.connectionOAuth2Done(req, st.CCID, st.Provider, st.Connector, email, nil)
	return nil
}

// connectionOAuth2Done renders the page the sign-in window ends on: signed in
// (reason nil) or why not. Its script tells the console that opened the window.
func (h *AuthHandlers) connectionOAuth2Done(req *request.AuthReq, ccID uint64, provider, connector, account string, reason *connectionOAuth2Reason) {
	t := func(key string, pairs ...string) string {
		if h.Locale == nil {
			return key
		}
		return h.Locale.T(req.Context(), "auth", "connection-oauth2.template."+key, pairs...)
	}

	data := map[string]any{
		"ok":                     reason == nil,
		"configuredConnectionID": strconv.FormatUint(ccID, 10),
		"account":                "",
		"reason":                 "",
	}

	if reason == nil {
		if connector == "" {
			connector = provider
		}
		data["title"] = t("signed-in.title", "connector", connector)
		if account != "" {
			data["account"] = t("signed-in.account", "account", account)
		}
	} else {
		if provider == "" {
			data["title"] = t("failed.title-unknown")
		} else {
			data["title"] = t("failed.title", "provider", provider)
		}
		data["reason"] = t("reasons."+reason.Key, reason.Pairs...)
	}

	req.Data["signIn"] = data
	req.Template = TmplConnectionOAuth2
}

// connectionOAuth2ProviderReason is the reason for an error the provider sent
// back to the callback.
func connectionOAuth2ProviderReason(code, description, provider string) *connectionOAuth2Reason {
	switch {
	case code == "access_denied":
		return &connectionOAuth2Reason{Key: "cancelled", Pairs: []string{"provider", provider}}
	case description != "":
		return &connectionOAuth2Reason{Key: "provider-error-described", Pairs: []string{"provider", provider, "code", code, "description", description}}
	default:
		return &connectionOAuth2Reason{Key: "provider-error", Pairs: []string{"provider", provider, "code", code}}
	}
}

// connectionOAuth2ServiceReason is the reason for a sign-in the server could
// not start or finish.
func connectionOAuth2ServiceReason(err error, provider string) *connectionOAuth2Reason {

	var re *oauth2.RetrieveError
	if stderrors.As(err, &re) {
		code := re.ErrorCode
		if code == "" && re.Response != nil {
			code = re.Response.Status
		}
		if re.ErrorDescription != "" {
			return &connectionOAuth2Reason{Key: "exchange-described", Pairs: []string{"provider", provider, "code", code, "description", re.ErrorDescription}}
		}
		return &connectionOAuth2Reason{Key: "exchange", Pairs: []string{"provider", provider, "code", code}}
	}

	var e *errors.Error
	if stderrors.As(err, &e) {
		t, _ := e.MetaValue("type")
		switch t {
		case service.OAuth2NoAppErrType:
			return &connectionOAuth2Reason{Key: "no-app", Pairs: []string{"provider", provider}}
		case "notAllowedToUpdate":
			return &connectionOAuth2Reason{Key: "no-access"}
		case "notAllowedToRead":
			return &connectionOAuth2Reason{Key: "no-read"}
		}
	}

	return &connectionOAuth2Reason{Key: "failed", Pairs: []string{"error", err.Error()}}
}

func randomToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
