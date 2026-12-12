package handlers

import (
	"fmt"

	"github.com/crusttech/human/server/auth/request"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	provider struct {
		Label, Handle, Icon string
	}
)

func (h *AuthHandlers) loginForm(req *request.AuthReq) error {
	req.Template = TmplLogin
	kv := req.PopKV()

	if kv == nil && h.Settings.SplitCredentialsCheck {
		// Force login form to show only email input
		//
		// KV is nil (means that this is first load of the form)
		// and credentials check is split into two parts (email first then credentials)
		kv = map[string]string{
			"splitCredentialsCheck": "split",
		}
	}

	req.Data["form"] = kv
	req.Data["enableRememberMe"] = h.Opt.SessionPermLifetime > 0
	return nil
}

func (h *AuthHandlers) loginProc(req *request.AuthReq) (err error) {
	// In most cases, we want to redirect back to login
	req.RedirectTo = GetLinks().Login
	req.SetKV(nil)

	var (
		user     *types.User
		email    = req.Request.PostFormValue("email")
		password = req.Request.PostFormValue("password")
	)

	err = func() (err error) {
		if len(email) > 0 && len(password) == 0 && h.Settings.SplitCredentialsCheck {
			// Email provided but no password and the
			// split credentials check enabled
			//
			// SetKV w/ email will prevent the login form to show only email input
			req.SetKV(map[string]string{"email": email})

			// If user does not have password set (or in case there is no user with such email)
			// and the sign-in page offers exactly one IdP we redirect user to that IdP
			if pp := h.signInProviders(); !h.AuthService.PasswordSet(req.Context(), email) && len(pp) == 1 {
				// User w/o the password
				// In case there is one single IdP automatically redirect user there
				req.RedirectTo = fmt.Sprintf("%s/%s", GetLinks().External, pp[0].Handle)

				// for the clarity of the flow
				// keeping this optional return here
				return
			}

			// This user has existing password credentials or with more than one IdP
			//
			// Take user back to the login form and ask for the password
			// or any other kind of login
			return
		}

		user, err = h.AuthService.InternalLogin(req.Context(), email, password)

		if err != nil {
			return
		}

		var (
			isPerm   = len(req.Request.PostFormValue("keep-session")) > 0
			lifetime = h.Opt.SessionLifetime
		)

		if isPerm {
			lifetime = h.Opt.SessionPermLifetime
		}

		req.AuthUser = request.NewAuthUser(h.Settings, user, isPerm)

		req.AuthUser.Save(req.Session)

		h.Log.Info(
			"login with password successful",
			zap.Any("mfa", req.AuthUser.MFAStatus),
			zap.Bool("perm-login", isPerm),
			zap.Duration("lifetime", lifetime),
		)

		if err = h.sendPendingEmailOTP(req); err != nil {
			return
		}

		handleSuccessfulAuth(req)

		return
	}()

	if err == nil {
		return nil
	}

	switch {
	case service.AuthErrInternalLoginDisabledByConfig().Is(err):
		h.localDisabledAlert(req)
		return nil
	case service.AuthErrInvalidEmailFormat().Is(err),
		service.AuthErrInvalidCredentials().Is(err),
		service.AuthErrCredentialsLinkedToInvalidUser().Is(err):
		req.SetKV(map[string]string{
			"error": errorText(req, err),
			"email": email,
		})

		h.Log.Warn("handled error", zap.Error(err))
		return nil

	default:
		h.Log.Error("unhandled error", zap.Error(err))
		return err
	}
}

// sendPendingEmailOTP emails the code to a person whose sign-in waits for it
// (email OTP enforced globally or by the person's own security policy).
func (h *AuthHandlers) sendPendingEmailOTP(req *request.AuthReq) error {
	if !req.AuthUser.PendingEmailOTP() {
		return nil
	}

	if err := h.AuthService.SendEmailOTP(auth.SetIdentityToContext(req.Context(), req.AuthUser.User)); err != nil {
		return errors.Internal("could not send OTP via email, contact your administrator").Wrap(err)
	}

	return nil
}

func (h *AuthHandlers) onlyIfLocalEnabled(fn handlerFn) handlerFn {
	return func(req *request.AuthReq) error {
		if !h.Settings.LocalEnabled {
			h.localDisabledAlert(req)
			return nil
		}

		return fn(req)
	}
}

func (h *AuthHandlers) localDisabledAlert(req *request.AuthReq) {
	if req.AuthUser != nil && req.AuthUser.User != nil {
		req.RedirectTo = GetLinks().Profile
	} else {
		req.RedirectTo = GetLinks().Login
	}

	t := translator(req, "auth")

	req.PushDangerAlert(t("login.alerts.local-disabled"))
}
