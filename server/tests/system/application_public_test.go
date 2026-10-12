package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

func TestApplicationPublicSet_forbidden(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToManagePublic")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToManagePublic")).
		End()
}

func TestApplicationPublicSet_notCustom(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "public.manage")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notCustom")).
		End()
}

func TestApplicationPublicSet_needsRunAs(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "public.manage")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.publicRunAsMissing")).
		End()
}

// A visitor gets the run-as user's rights, so naming somebody else needs the
// right to impersonate them.
func TestApplicationPublicSet_runAsSomebodyElse(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	other := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "public.manage")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		FormData("runAs", fmt.Sprintf("%d", other.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToSetPublicRunAs")).
		End()

	helpers.AllowMe(h, types.UserRbacResource(0), "impersonate")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		FormData("runAs", fmt.Sprintf("%d", other.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.runAs`, fmt.Sprintf("%d", other.ID))).
		End()
}

func TestApplicationPublicSet_runAsSuspended(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	suspended := h.createUser(&types.User{Email: h.randEmail(), SuspendedAt: ptrTime(time.Now())})
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "public.manage")
	helpers.AllowMe(h, types.UserRbacResource(0), "impersonate")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		FormData("runAs", fmt.Sprintf("%d", suspended.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.publicRunAsInvalid")).
		End()
}

func TestApplicationPublicSet_limits(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	h.createUser(h.cUser)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "public.manage")

	for _, limits := range [][2]string{{"601", "10"}, {"5", "6"}, {"-1", "1"}} {
		h.apiInit().
			Put(fmt.Sprintf("/application/%d/public", app.ID)).
			Header("Accept", "application/json").
			FormData("enabled", "true").
			FormData("runAs", fmt.Sprintf("%d", h.cUser.ID)).
			FormData("callsPerMinute", limits[0]).
			FormData("writesPerMinute", limits[1]).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("application.errors.publicLimitsInvalid")).
			End()
	}
}

// Running as yourself needs no impersonation; the key is made when the app is
// first opened, kept on later changes and replaced only on regenerate, and
// neither it nor the settings ride the application's own payloads.
func TestApplicationPublicSet_keyLifecycle(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	h.createUser(h.cUser)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "access", "public.manage")
	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		FormData("runAs", fmt.Sprintf("%d", h.cUser.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.enabled`, true)).
		Assert(jsonpath.Equal(`$.response.callsPerMinute`, float64(service.ApplicationPublicCallsPerMinute))).
		Assert(jsonpath.Equal(`$.response.writesPerMinute`, float64(service.ApplicationPublicWritesPerMinute))).
		Assert(jsonpath.Present(`$.response.key`)).
		End()

	first := h.lookupApplicationByID(app.ID).PublicKey
	h.a.NotEmpty(first)

	byKey, err := store.LookupApplicationByPublicKey(context.Background(), service.DefaultStore, first)
	h.noError(err)
	h.a.Equal(app.ID, byKey.ID)

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "false").
		FormData("runAs", fmt.Sprintf("%d", h.cUser.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.key`, first)).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		FormData("enabled", "true").
		FormData("runAs", fmt.Sprintf("%d", h.cUser.ID)).
		FormData("regenerate", "true").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	second := h.lookupApplicationByID(app.ID).PublicKey
	h.a.NotEmpty(second)
	h.a.NotEqual(first, second)

	_, err = store.LookupApplicationByPublicKey(context.Background(), service.DefaultStore, first)
	h.a.Error(err)

	h.apiInit().
		Get(fmt.Sprintf("/application/%d", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(`$.response.public`)).
		Assert(jsonpath.NotPresent(`$.response.publicKey`)).
		Assert(jsonpath.Equal(`$.response.canManagePublicOnApplication`, true)).
		End()

	h.apiInit().
		Get("/application/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(`$.response.set[0].public`)).
		Assert(jsonpath.NotPresent(`$.response.set[0].publicKey`)).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/application/%d/public", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.key`, second)).
		Assert(jsonpath.Equal(`$.response.runAs`, fmt.Sprintf("%d", h.cUser.ID))).
		End()
}

func ptrTime(t time.Time) *time.Time { return &t }
