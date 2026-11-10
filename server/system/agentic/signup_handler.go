package agentic

import (
	"context"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	signupOpenSetting    = "auth.internal.signup.enabled"
	signupDecidedSetting = "auth.internal.signup.decided"
	signupConfirmSetting = "auth.internal.signup.email-confirmation-required"
)

var (
	// readSettings reads stored settings by prefix; the service refuses a
	// caller without settings read.
	readSettings = func(ctx context.Context, prefix string) (sysTypes.SettingValueSet, error) {
		return sysService.DefaultSettings.FindByPrefix(ctx, prefix)
	}
	// writeSettings stores values; the service refuses a caller without
	// settings manage.
	writeSettings = func(ctx context.Context, vv sysTypes.SettingValueSet) error {
		return sysService.DefaultSettings.BulkSet(ctx, vv)
	}
	// currentSettings are the settings in effect, defaults included.
	currentSettings = func() *sysTypes.AppSettings {
		return sysService.CurrentSettings
	}
)

// Declarations for these handlers are in signup_tools.go, in the same order.
type signupHandler struct {
	reg toolRegistrar
}

func SignupHandler(reg toolRegistrar) *signupHandler {
	h := &signupHandler{reg: reg}
	h.register()
	return h
}

type signupView struct {
	PasswordSignIn            bool     `json:"passwordSignIn"`
	SignupOpen                bool     `json:"signupOpen"`
	EmailConfirmationRequired bool     `json:"emailConfirmationRequired"`
	PasswordReset             bool     `json:"passwordReset"`
	ExternalSignIn            []string `json:"externalSignIn"`
	URL                       string   `json:"url"`
}

func (h *signupHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := readSettings(ctx, "auth"); err != nil {
		return nil, toolkit.Errf("sign-up settings", err)
	}
	return toolkit.JSONResult(newSignupView(currentSettings()))
}

func newSignupView(s *sysTypes.AppSettings) signupView {
	out := signupView{ExternalSignIn: []string{}, URL: weburl.AdminSettings()}
	if s == nil {
		return out
	}
	in := s.Auth.Internal
	out.PasswordSignIn = in.Enabled
	out.SignupOpen = in.Enabled && in.Signup.Enabled
	out.EmailConfirmationRequired = in.Signup.EmailConfirmationRequired
	out.PasswordReset = in.PasswordReset.Enabled

	ext := s.Auth.External
	if ext.Enabled {
		for _, p := range ext.Providers {
			if p != nil && p.Enabled {
				name := p.Label
				if name == "" {
					name = p.Handle
				}
				out.ExternalSignIn = append(out.ExternalSignIn, name)
			}
		}
		if ext.Saml.Enabled {
			out.ExternalSignIn = append(out.ExternalSignIn, "SAML")
		}
	}
	return out
}

func (h *signupHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	var vv sysTypes.SettingValueSet
	set := func(name string, value bool) error {
		v := &sysTypes.SettingValue{Name: name, UpdatedAt: time.Now()}
		if err := v.SetSetting(value); err != nil {
			return toolkit.Errf("sign-up settings", err)
		}
		vv = append(vv, v)
		return nil
	}

	if open, ok := toolkit.OptBool(args, "signupOpen"); ok {
		if err = set(signupOpenSetting, open); err != nil {
			return nil, err
		}
		// Choosing either way settles Home's sign-up setup step.
		if err = set(signupDecidedSetting, true); err != nil {
			return nil, err
		}
	}
	if confirm, ok := toolkit.OptBool(args, "emailConfirmationRequired"); ok {
		if err = set(signupConfirmSetting, confirm); err != nil {
			return nil, err
		}
	}
	if len(vv) == 0 {
		return nil, toolkit.Requiredf("send signupOpen, emailConfirmationRequired or both")
	}

	if err = writeSettings(ctx, vv); err != nil {
		return nil, toolkit.Errf("sign-up settings", err)
	}
	return toolkit.JSONResult(newSignupView(currentSettings()))
}
