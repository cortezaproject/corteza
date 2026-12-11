package handlers

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/crusttech/human/server/auth/request"
	"github.com/crusttech/human/server/auth/settings"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func Test_profileForm(t *testing.T) {
	var (
		user = makeMockUser()

		req = &http.Request{
			URL: &url.URL{},
		}

		authService  authService
		userService  userService
		authHandlers *AuthHandlers
		authReq      *request.AuthReq

		authSettings = &settings.Settings{
			EmailConfirmationRequired: false,
		}

		rq = require.New(t)
	)

	userService = &userServiceMocked{
		findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
			u := makeMockUser()
			u.ID = i.(uint64)

			return u, nil
		},
	}
	authHandlers = prepareClientAuthHandlers(authService, authSettings)
	authHandlers.UserService = userService
	authReq = prepareClientAuthReq(authHandlers, req, user)

	avatarUrl := fmt.Sprintf("//system/attachment/avatar/%d/original/%s", user.Meta.AvatarID, types.AttachmentKindAvatar)

	userForm := map[string]string{
		"email":             user.Email,
		"handle":            user.Handle,
		"name":              user.Name,
		"avatarUrl":         avatarUrl,
		"preferredLanguage": user.Meta.PreferredLanguage,
		"theme":             "",
		"textDirection":     "",
		"initials":          service.UserInitials(user),
		"initialTextColor":  user.Meta.AvatarColor,
		"initialBgColor":    user.Meta.AvatarBgColor,
		"mentionEmails":     "1",
	}

	authReq.SetKV(map[string]string{})

	err := authHandlers.profileForm(authReq)

	rq.NoError(err)
	rq.Equal(TmplProfile, authReq.Template)
	rq.Equal(authReq.Data["form"], userForm)
	rq.Equal(authReq.Data["emailUnconfirmed"], true)
}

func Test_profileFormProc(t *testing.T) {
	var (
		user = makeMockUser()

		req = &http.Request{
			PostForm: url.Values{},
		}

		authService  authService
		userService  userService
		authHandlers *AuthHandlers
		authReq      *request.AuthReq
	)

	tcc := []testingExpect{
		{
			name:    "success",
			err:     "request Content-Type isn't multipart/form-data",
			alerts:  []request.Alert{{Type: "primary", Text: "profile.alerts.profile-updated", Html: ""}},
			link:    GetLinks().Profile,
			payload: map[string]string(nil),
			fn: func(_ *settings.Settings) {
				req.PostForm.Add("handle", "handle")
				req.PostForm.Add("name", "name")

				authService = &authServiceMocked{}

				userService = &userServiceMocked{
					update: func(c context.Context, u *types.User) (*types.User, error) {
						u = makeMockUser()
						u.SetRoles()

						return u, nil
					},
					findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
						u := makeMockUser()
						u.ID = i.(uint64)

						return u, nil
					},
				}
			},
		},
		{
			name:   "proc invalid ID",
			err:    "",
			alerts: []request.Alert{{Type: "danger", Text: "profile.alerts.profile-update-fail", Html: ""}},
			link:   GetLinks().Profile,
			payload: map[string]string{
				"email":             "mockuser@example.tld",
				"error":             "invalid ID",
				"handle":            "handle",
				"name":              "name",
				"initialBgColor":    "",
				"initialTextColor":  "",
				"initials":          "NA",
				"avatarUrl":         "//system/attachment/avatar/0/original/avatar",
				"mentionEmails":     "1",
				"preferredLanguage": "",
				"theme":             "",
				"textDirection":     "",
			},
			fn: func(_ *settings.Settings) {
				req.PostForm.Add("handle", "handle")
				req.PostForm.Add("name", "name")

				userService = &userServiceMocked{
					update: func(c context.Context, u *types.User) (*types.User, error) {
						return nil, service.UserErrInvalidID()
					},
					findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
						u := makeMockUser()
						u.ID = i.(uint64)

						return u, nil
					},
				}
			},
		},
		{
			name:   "proc invalid handle",
			err:    "",
			alerts: []request.Alert{{Type: "danger", Text: "profile.alerts.profile-update-fail", Html: ""}},
			link:   GetLinks().Profile,
			payload: map[string]string{
				"email":             "mockuser@example.tld",
				"error":             "invalid handle",
				"handle":            "handle",
				"name":              "name",
				"initialBgColor":    "",
				"initialTextColor":  "",
				"initials":          "NA",
				"avatarUrl":         "//system/attachment/avatar/0/original/avatar",
				"mentionEmails":     "1",
				"preferredLanguage": "",
				"theme":             "",
				"textDirection":     "",
			},
			fn: func(_ *settings.Settings) {
				req.PostForm.Add("handle", "handle")
				req.PostForm.Add("name", "name")

				userService = &userServiceMocked{
					update: func(c context.Context, u *types.User) (*types.User, error) {
						return nil, service.UserErrInvalidHandle()
					},
					findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
						u := makeMockUser()
						u.ID = i.(uint64)

						return u, nil
					},
				}
			},
		},
		{
			name:   "proc invalid email",
			err:    "",
			alerts: []request.Alert{{Type: "danger", Text: "profile.alerts.profile-update-fail", Html: ""}},
			link:   GetLinks().Profile,
			payload: map[string]string{
				"email":             "mockuser@example.tld",
				"error":             "invalid email",
				"handle":            "handle",
				"name":              "name",
				"initialBgColor":    "",
				"initialTextColor":  "",
				"initials":          "NA",
				"avatarUrl":         "//system/attachment/avatar/0/original/avatar",
				"mentionEmails":     "1",
				"preferredLanguage": "",
				"theme":             "",
				"textDirection":     "",
			},
			fn: func(_ *settings.Settings) {
				req.PostForm.Add("handle", "handle")
				req.PostForm.Add("name", "name")

				userService = &userServiceMocked{
					update: func(c context.Context, u *types.User) (*types.User, error) {
						return nil, service.UserErrInvalidEmail()
					},
					findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
						u := makeMockUser()
						u.ID = i.(uint64)

						return u, nil
					},
				}
			},
		},
		{
			name:   "proc handle not unique",
			err:    "",
			alerts: []request.Alert{{Type: "danger", Text: "profile.alerts.profile-update-fail", Html: ""}},
			link:   GetLinks().Profile,
			payload: map[string]string{
				"email":             "mockuser@example.tld",
				"error":             "handle not unique",
				"handle":            "handle",
				"name":              "name",
				"initialBgColor":    "",
				"initialTextColor":  "",
				"initials":          "NA",
				"avatarUrl":         "//system/attachment/avatar/0/original/avatar",
				"mentionEmails":     "1",
				"preferredLanguage": "",
				"theme":             "",
				"textDirection":     "",
			},
			fn: func(_ *settings.Settings) {
				req.PostForm.Add("handle", "handle")
				req.PostForm.Add("name", "name")

				userService = &userServiceMocked{
					update: func(c context.Context, u *types.User) (*types.User, error) {
						return nil, service.UserErrHandleNotUnique()
					},
					findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
						u := makeMockUser()
						u.ID = i.(uint64)

						return u, nil
					},
				}
			},
		},
		{
			name:   "user.errors.notAllowedToUpdate",
			err:    "",
			alerts: []request.Alert{{Type: "danger", Text: "profile.alerts.profile-update-fail", Html: ""}},
			link:   GetLinks().Profile,
			payload: map[string]string{
				"email":             "mockuser@example.tld",
				"error":             "not allowed to update this user",
				"handle":            "handle",
				"name":              "name",
				"initialBgColor":    "",
				"initialTextColor":  "",
				"initials":          "NA",
				"avatarUrl":         "//system/attachment/avatar/0/original/avatar",
				"mentionEmails":     "1",
				"preferredLanguage": "",
				"theme":             "",
				"textDirection":     "",
			},
			fn: func(_ *settings.Settings) {
				req.PostForm.Add("handle", "handle")
				req.PostForm.Add("name", "name")

				userService = &userServiceMocked{
					update: func(c context.Context, u *types.User) (*types.User, error) {
						return nil, service.UserErrNotAllowedToUpdate()
					},
					findByAny: func(ctx context.Context, i interface{}) (*types.User, error) {
						u := makeMockUser()
						u.ID = i.(uint64)

						return u, nil
					},
				}
			},
		},
	}

	for _, tc := range tcc {
		t.Run(tc.name, func(t *testing.T) {
			rq := require.New(t)

			// reset from previous
			req.Form = url.Values{}
			req.PostForm = url.Values{}

			authSettings := &settings.Settings{}

			tc.fn(authSettings)

			authHandlers = prepareClientAuthHandlers(authService, authSettings)
			authHandlers.UserService = userService
			authReq = prepareClientAuthReq(authHandlers, req, user)

			err := authHandlers.profileProc(authReq)

			rq.NoError(err)
			rq.Equal(tc.template, authReq.Template)
			rq.Equal(tc.payload, authReq.GetKV())
			rq.Equal(tc.alerts, authReq.NewAlerts)
			rq.Equal(tc.link, authReq.RedirectTo)
		})
	}
}

// TL;DR: the profile form turns mention emails off and on, and leaves them
// alone when the form did not show the checkbox.
func Test_profileFormProcMentionEmails(t *testing.T) {
	cases := []struct {
		name     string
		form     url.Values
		startOff bool
		wantOff  bool
	}{
		{"unchecked", url.Values{"mentionEmailsShown": {"1"}}, false, true},
		{"checked", url.Values{"mentionEmailsShown": {"1"}, "mentionEmails": {"1"}}, true, false},
		{"not on the form", url.Values{}, true, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var saved *types.User
			userSvc := &userServiceMocked{
				update: func(_ context.Context, u *types.User) (*types.User, error) {
					saved = u
					return u, nil
				},
				findByAny: func(_ context.Context, i interface{}) (*types.User, error) {
					u := makeMockUser()
					u.ID = i.(uint64)
					u.Meta.MentionEmailsOff = c.startOff
					return u, nil
				},
			}

			form := url.Values{"handle": {"handle"}, "name": {"name"}}
			for k, v := range c.form {
				form[k] = v
			}

			h := prepareClientAuthHandlers(&authServiceMocked{}, &settings.Settings{})
			h.UserService = userSvc
			_ = h.profileProc(prepareClientAuthReq(h, &http.Request{PostForm: form}, makeMockUser()))

			require.NotNil(t, saved)
			require.Equal(t, c.wantOff, saved.Meta.MentionEmailsOff)
		})
	}
}

// TL;DR: the profile form saves theme, language and text direction, an empty
// value putting each back to the system's, and leaves them alone when the form
// did not show them.
func Test_profileFormProcDisplay(t *testing.T) {
	start := types.UserMeta{Theme: "light", PreferredLanguage: "de", TextDirection: "ltr"}

	cases := []struct {
		name string
		form url.Values
		want types.UserMeta
	}{
		{
			"picked",
			url.Values{"displayShown": {"1"}, "theme": {"dark"}, "preferredLanguage": {"sl"}, "textDirection": {"rtl"}},
			types.UserMeta{Theme: "dark", PreferredLanguage: "sl", TextDirection: "rtl"},
		},
		{
			"back to the system's",
			url.Values{"displayShown": {"1"}, "theme": {""}, "preferredLanguage": {""}, "textDirection": {""}},
			types.UserMeta{},
		},
		{
			"unknown values read as the system's",
			url.Values{"displayShown": {"1"}, "theme": {"purple"}, "textDirection": {"up"}},
			types.UserMeta{},
		},
		{"not on the form", url.Values{}, start},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var saved *types.User
			userSvc := &userServiceMocked{
				update: func(_ context.Context, u *types.User) (*types.User, error) {
					saved = u
					return u, nil
				},
				findByAny: func(_ context.Context, i interface{}) (*types.User, error) {
					u := makeMockUser()
					u.ID = i.(uint64)
					m := start
					u.Meta = &m
					return u, nil
				},
			}

			form := url.Values{"handle": {"handle"}, "name": {"name"}}
			for k, v := range c.form {
				form[k] = v
			}

			h := prepareClientAuthHandlers(&authServiceMocked{}, &settings.Settings{})
			h.UserService = userSvc
			_ = h.profileProc(prepareClientAuthReq(h, &http.Request{PostForm: form}, makeMockUser()))

			require.NotNil(t, saved)
			require.Equal(t, c.want.Theme, saved.Meta.Theme)
			require.Equal(t, c.want.PreferredLanguage, saved.Meta.PreferredLanguage)
			require.Equal(t, c.want.TextDirection, saved.Meta.TextDirection)
		})
	}
}

// TL;DR: a page is drawn in the user's light or dark theme and direction, and
// in the system's wherever the user picked neither.
func Test_pageThemeAndDirection(t *testing.T) {
	require.Equal(t, "dark", pageTheme("dark"))
	require.Equal(t, "light", pageTheme("light"))
	require.Equal(t, "system", pageTheme(""))
	require.Equal(t, "system", pageTheme("system"))

	require.Equal(t, "rtl", pageDirection("rtl"))
	require.Equal(t, "ltr", pageDirection("ltr"))
	require.Equal(t, "", pageDirection(""))
	require.Equal(t, "", pageDirection("sideways"))
}

// Only an uploaded avatar is shown as a picture; a user with an old initials
// image, or none, is shown by their initials.
func Test_profileFormAvatarPicture(t *testing.T) {
	cases := []struct {
		name    string
		meta    types.UserMeta
		picture bool
	}{
		{"uploaded", types.UserMeta{AvatarID: 5, AvatarKind: types.AttachmentKindAvatar}, true},
		{"old initials image", types.UserMeta{AvatarID: 5, AvatarKind: types.AttachmentKindAvatarInitials}, false},
		{"none", types.UserMeta{}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			user := makeMockUser()
			user.Name = "Ada Lovelace"
			user.Meta = &c.meta

			authHandlers := prepareClientAuthHandlers(nil, &settings.Settings{ProfileAvatarEnabled: true})
			authHandlers.UserService = &userServiceMocked{
				findByAny: func(context.Context, interface{}) (*types.User, error) { return user, nil },
			}
			authReq := prepareClientAuthReq(authHandlers, &http.Request{URL: &url.URL{}}, user)
			authReq.SetKV(map[string]string{})

			require.NoError(t, authHandlers.profileForm(authReq))
			require.Equal(t, c.picture, authReq.Data["isAvatar"])
			require.Equal(t, "AL", authReq.Data["form"].(map[string]string)["initials"])
		})
	}
}

// An avatar upload the user service refuses, with profile avatars turned off,
// comes back to the profile form as its error.
func Test_profileFormProcOwnAvatarRefused(t *testing.T) {
	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	require.NoError(t, mw.WriteField("handle", "handle"))
	require.NoError(t, mw.WriteField("name", "name"))
	fw, err := mw.CreateFormFile("avatar", "me.png")
	require.NoError(t, err)
	_, err = fw.Write([]byte("png"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	r := httptest.NewRequest(http.MethodPost, "/auth/profile", body)
	r.Header.Set("Content-Type", mw.FormDataContentType())

	uploaded := false
	h := prepareClientAuthHandlers(&authServiceMocked{}, &settings.Settings{})
	h.UserService = &userServiceMocked{
		update: func(_ context.Context, u *types.User) (*types.User, error) { return u, nil },
		findByAny: func(_ context.Context, i interface{}) (*types.User, error) {
			u := makeMockUser()
			u.ID = i.(uint64)
			return u, nil
		},
		uploadAvatar: func(context.Context, uint64, *multipart.FileHeader) error {
			uploaded = true
			return service.UserErrOwnAvatarUploadDisabled()
		},
	}
	authReq := prepareClientAuthReq(h, r, makeMockUser())

	require.NoError(t, h.profileProc(authReq))
	require.True(t, uploaded)
	require.Equal(t, "uploading your own profile picture is turned off", authReq.GetKV()["error"])
	require.Equal(t, []request.Alert{{Type: "danger", Text: "profile.alerts.profile-update-fail"}}, authReq.NewAlerts)
}
