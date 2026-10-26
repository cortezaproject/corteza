package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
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

// The check is what the run-as user may do with each declared module and
// field, read as that user; checking somebody else needs the right to
// impersonate them.
func TestApplicationPublicCheck(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()
	app := h.repoMakeCustomApplication()
	h.createUser(h.cUser)
	h.createRoleMember(h.cUser.ID, h.roleID)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "public.manage")

	slug := "ns_" + rs()
	ns := &composeTypes.Namespace{ID: id.Next(), Name: slug, Slug: slug, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
	mod := &composeTypes.Module{ID: id.Next(), NamespaceID: ns.ID, Name: "Leads", Handle: "leads", CreatedAt: time.Now()}
	h.noError(store.CreateComposeModule(ctx, service.DefaultStore, mod))
	field := &composeTypes.ModuleField{ID: id.Next(), NamespaceID: ns.ID, ModuleID: mod.ID, Name: "email", Kind: "Email", Label: "Email", CreatedAt: time.Now()}
	h.noError(store.CreateComposeModuleField(ctx, service.DefaultStore, field))

	app.SourceMeta = &types.ApplicationSourceMeta{
		Namespace: slug, NamespaceID: ns.ID,
		Modules: []string{"leads"}, ModuleIDs: map[string]string{"leads": fmt.Sprintf("%d", mod.ID)},
		Writes: []string{"leads"},
	}
	app.Public = &types.ApplicationPublic{RunAs: h.cUser.ID}
	h.noError(store.UpdateApplication(ctx, service.DefaultStore, app))

	check := func() *apitest.Response {
		return h.apiInit().
			Get(fmt.Sprintf("/application/%d/public/check", app.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors)
	}

	check().
		Assert(jsonpath.Equal(`$.response[0].handle`, "leads")).
		Assert(jsonpath.Equal(`$.response[0].missing`, true)).
		End()

	helpers.AllowMe(h, composeTypes.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, composeTypes.ModuleRbacResource(0, 0), "read", "record.create")

	check().
		Assert(jsonpath.NotPresent(`$.response[0].missing`)).
		Assert(jsonpath.Equal(`$.response[0].writes`, true)).
		Assert(jsonpath.Equal(`$.response[0].create`, true)).
		Assert(jsonpath.Equal(`$.response[0].list`, false)).
		Assert(jsonpath.Equal(`$.response[0].fields[0].name`, "email")).
		Assert(jsonpath.Equal(`$.response[0].fields[0].write`, false)).
		End()

	helpers.AllowMe(h, composeTypes.RecordRbacResource(0, 0, 0), "read")

	check().
		Assert(jsonpath.Equal(`$.response[0].read`, true)).
		Assert(jsonpath.Equal(`$.response[0].update`, false)).
		End()

	helpers.AllowMe(h, composeTypes.ModuleFieldRbacResource(0, 0, 0), "record.value.update")

	check().
		Assert(jsonpath.Equal(`$.response[0].fields[0].write`, true)).
		End()

	other := h.createUserWithEmail(h.randEmail())
	h.apiInit().
		Get(fmt.Sprintf("/application/%d/public/check", app.ID)).
		Query("runAs", fmt.Sprintf("%d", other.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToSetPublicRunAs")).
		End()
}

// A public page's code acts as its run-as user for every visitor, so only
// that user or someone who may impersonate them changes it
func TestApplicationSourceSet_publicRunAs(t *testing.T) {
	h := newHelper(t)
	other := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")

	public := func(runAs uint64, enabled bool) *types.Application {
		app := h.repoMakeCustomApplication()
		app.Public = &types.ApplicationPublic{Enabled: enabled, RunAs: runAs}
		h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, app))
		return app
	}

	setSource := func(app *types.Application) *apitest.Response {
		return h.apiInit().
			Put(fmt.Sprintf("/application/%d/source", app.ID)).
			Header("Accept", "application/json").
			FormData("source", "<b>hi</b>").
			Expect(t).
			Status(http.StatusOK)
	}

	app := public(other.ID, true)
	setSource(app).Assert(helpers.AssertError("application.errors.notAllowedToChangePublicSource")).End()
	stored, err := store.LookupApplicationByID(context.Background(), service.DefaultStore, app.ID)
	h.a.NoError(err)
	h.a.Empty(stored.Source)

	setSource(public(other.ID, false)).Assert(helpers.AssertNoErrors).End()
	setSource(public(h.cUser.ID, true)).Assert(helpers.AssertNoErrors).End()

	helpers.AllowMe(h, types.UserRbacResource(0), "impersonate")
	setSource(app).Assert(helpers.AssertNoErrors).End()
}
