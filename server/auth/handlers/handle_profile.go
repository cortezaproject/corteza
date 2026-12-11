package handlers

import (
	"fmt"
	"strings"

	"github.com/crusttech/human/server/auth/request"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

func (h *AuthHandlers) profileForm(req *request.AuthReq) (err error) {
	req.Template = TmplProfile

	var (
		preferredLanguage string
		avatarUrl         string
	)

	u, err := h.UserService.FindByAny(req.Context(), req.AuthUser.User.ID)

	if err != nil {
		h.Log.Error("find user error", zap.Error(err))
		return err
	}

	// An empty language is the browser's; one no longer offered reads as that
	if langList := h.Locale.LocalizedList(req.Context()); len(langList) > 0 {
		req.Data["languages"] = langList

		for _, l := range langList {
			if u.Meta != nil && l.Tag.String() == u.Meta.PreferredLanguage {
				preferredLanguage = u.Meta.PreferredLanguage
			}
		}
	}

	avatarUrl = fmt.Sprintf("%s/system/attachment/avatar/%d/original/%s", getApiFullPath(), u.Meta.AvatarID, types.AttachmentKindAvatar)

	if form := req.PopKV(); len(form) > 0 {
		req.Data["form"] = form
	} else {
		req.Data["form"] = map[string]string{
			"email":             u.Email,
			"handle":            u.Handle,
			"name":              u.Name,
			"preferredLanguage": preferredLanguage,
			"theme":             formTheme(u.Meta.Theme),
			"textDirection":     pageDirection(u.Meta.TextDirection),
			"avatarUrl":         avatarUrl,
			"initials":          service.UserInitials(u),
			"initialTextColor":  u.Meta.AvatarColor,
			"initialBgColor":    u.Meta.AvatarBgColor,
			"mentionEmails":     mentionEmailsFormValue(u.Meta),
		}
	}

	req.Data["emailUnconfirmed"] = !u.EmailConfirmed
	req.Data["avatarEnabled"] = h.Settings.ProfileAvatarEnabled

	if h.Settings.ProfileAvatarEnabled {
		// Only an uploaded avatar is a picture; everyone else is shown by initials
		uploaded := u.Meta.AvatarID != 0 && u.Meta.AvatarKind == types.AttachmentKindAvatar
		req.Data["isAvatar"] = uploaded
		req.Data["isUploadedAvatar"] = uploaded
	}

	return nil
}

func (h *AuthHandlers) profileProc(req *request.AuthReq) error {
	req.RedirectTo = GetLinks().Profile
	req.SetKV(nil)

	var (
		t = translator(req, "auth")
	)

	u, err := h.UserService.FindByAny(req.Context(), req.AuthUser.User.ID)
	if err != nil {
		h.Log.Error("find user error", zap.Error(err))
		return err
	}

	u.Handle = req.Request.PostFormValue("handle")
	u.Name = req.Request.PostFormValue("name")

	if u.Meta == nil {
		u.Meta = &types.UserMeta{}
	}

	// The display fields send an empty value for the system's setting
	if req.Request.PostFormValue("displayShown") != "" {
		u.Meta.PreferredLanguage = req.Request.PostFormValue("preferredLanguage")
		u.Meta.Theme = formTheme(req.Request.PostFormValue("theme"))
		u.Meta.TextDirection = pageDirection(req.Request.PostFormValue("textDirection"))
	} else if pl := req.Request.PostFormValue("preferredLanguage"); pl != "" {
		u.Meta.PreferredLanguage = pl
	}

	if req.Request.PostFormValue("mentionEmailsShown") != "" {
		if u.Meta == nil {
			u.Meta = &types.UserMeta{}
		}

		u.Meta.MentionEmailsOff = req.Request.PostFormValue("mentionEmails") == ""
	}

	// a little workaround to inject current user as authenticated identity into context
	// this way user service will pass us through.
	user, err := h.UserService.Update(req.Context(), u)

	// process avatar initial generation
	bgColor := req.Request.PostFormValue("initial-bg")
	initialColor := req.Request.PostFormValue("initial-color")
	if bgColor != "" && initialColor != "" && (bgColor != u.Meta.AvatarBgColor || initialColor != u.Meta.AvatarColor) {
		err = h.UserService.GenerateAvatar(
			req.Context(),
			u.ID,
			bgColor,
			initialColor,
		)
	}

	// process avatar upload
	_, header, _ := req.Request.FormFile("avatar")
	if header != nil {
		err = h.UserService.UploadAvatar(
			req.Context(),
			u.ID,
			header,
		)
	}

	// Process avatar delete
	if req.Request.PostFormValue("avatar-delete") == "avatar-delete" {
		if err = h.UserService.DeleteAvatar(req.Context(), u.ID); err != nil {
			return err
		}
	}

	if err == nil {
		err = h.AuthService.LoadRoleMemberships(req.Context(), user)
	}

	if err == nil {
		req.AuthUser.User = user
		req.AuthUser.Save(req.Session)

		req.NewAlerts = append(req.NewAlerts, request.Alert{
			Type: "primary",
			Text: t("profile.alerts.profile-updated"),
		})

		req.RedirectTo = GetLinks().Profile
		return nil
	}

	avatarUrl := fmt.Sprintf("%s/system/attachment/avatar/%d/original/%s", getApiFullPath(), u.Meta.AvatarID, types.AttachmentKindAvatar)
	switch {
	case
		service.UserErrInvalidID().Is(err),
		service.UserErrInvalidHandle().Is(err),
		service.UserErrInvalidEmail().Is(err),
		service.UserErrHandleNotUnique().Is(err),
		service.UserErrNotAllowedToUpdate().Is(err),
		service.UserErrOwnAvatarUploadDisabled().Is(err),
		service.AttachmentErrInvalidAvatarFileType().Is(err),
		service.AttachmentErrInvalidAvatarFileSize().Is(err):
		req.SetKV(map[string]string{
			"error":             errorText(req, err),
			"email":             u.Email,
			"handle":            u.Handle,
			"name":              u.Name,
			"avatarUrl":         avatarUrl,
			"initials":          service.UserInitials(u),
			"initialTextColor":  u.Meta.AvatarColor,
			"initialBgColor":    u.Meta.AvatarBgColor,
			"mentionEmails":     mentionEmailsFormValue(u.Meta),
			"preferredLanguage": u.Meta.PreferredLanguage,
			"theme":             formTheme(u.Meta.Theme),
			"textDirection":     pageDirection(u.Meta.TextDirection),
		})

		t := translator(req, "auth")
		req.NewAlerts = append(req.NewAlerts, request.Alert{
			Type: "danger",
			Text: t("profile.alerts.profile-update-fail"),
		})

		h.Log.Warn("handled error", zap.Error(err))
		return nil

	default:
		h.Log.Error("unhandled error", zap.Error(err))
		return err
	}
}

func getApiFullPath() (path string) {
	return fmt.Sprintf("/%s", strings.TrimPrefix(options.CleanBase(options.HttpServer().BaseUrl, options.HttpServer().ApiBaseUrl), "/"))
}

// mentionEmailsFormValue is the profile form's value of the mention emails checkbox
func mentionEmailsFormValue(m *types.UserMeta) string {
	if m != nil && m.MentionEmailsOff {
		return ""
	}
	return "1"
}

// formTheme is the profile form's theme: light, dark, or empty for the system's
func formTheme(theme string) string {
	if theme == "light" || theme == "dark" {
		return theme
	}

	return ""
}
