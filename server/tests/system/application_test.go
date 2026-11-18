package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	ft "github.com/crusttech/human/server/pkg/flag/types"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"github.com/stretchr/testify/require"
)

func (h helper) clearApplications() {
	h.noError(store.TruncateApplications(context.Background(), service.DefaultStore))
}

func (h helper) repoMakeApplication(ss ...string) *types.Application {
	var res = &types.Application{
		ID:        id.Next(),
		CreatedAt: time.Now(),
		Unify:     &types.ApplicationUnify{},
	}

	if len(ss) > 0 {
		res.Name = ss[0]
	} else {
		res.Name = "n_" + rs()
	}

	h.a.NoError(store.CreateApplication(context.Background(), service.DefaultStore, res))

	return res
}

func (h helper) repoFlagApplication(appID, owner uint64, flag string, active bool) *ft.Flag {
	res := &ft.Flag{
		Kind:       "system:application",
		ResourceID: appID,
		OwnedBy:    owner,
		Name:       flag,
		Active:     active,
	}

	h.a.NoError(store.CreateFlag(context.Background(), service.DefaultStore, res))
	return res
}

func (h helper) lookupApplicationByID(ID uint64) *types.Application {
	res, err := store.LookupApplicationByID(context.Background(), service.DefaultStore, ID)
	h.noError(err)
	return res
}

func (h helper) searchApplicationFlags(ID, owner uint64, flag string) ft.FlagSet {
	res, _, err := store.SearchFlags(context.Background(), service.DefaultStore, ft.FlagFilter{
		Kind:       "system:application",
		ResourceID: []uint64{ID},
		OwnedBy:    []uint64{owner},
		Name:       []string{flag},
	})
	h.noError(err)

	return res
}

func (h helper) lookupApplicationByName(name string) *types.Application {
	res, _, err := store.SearchApplications(context.Background(), service.DefaultStore, types.ApplicationFilter{
		Name: name,
	})
	h.noError(err)
	if len(res) == 0 {
		return nil
	}
	return res[0]
}

func TestApplicationRead(t *testing.T) {
	h := newHelper(t)

	app := h.repoMakeApplication()
	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/application/%d", app.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.name`, app.Name)).
		Assert(jsonpath.Equal(`$.response.applicationID`, fmt.Sprintf("%d", app.ID))).
		End()
}

func TestApplicationList(t *testing.T) {
	h := newHelper(t)

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")

	h.repoMakeApplication(h.randEmail())
	h.repoMakeApplication(h.randEmail())

	h.apiInit().
		Get("/application/").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestApplicationList_filterForbidden(t *testing.T) {
	h := newHelper(t)

	// @todo this can be a problematic test because it leaves
	//       behind applications that are not denied this context
	//       db purge might be needed

	h.repoMakeApplication("application")
	f := h.repoMakeApplication()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.DenyMe(h, f.RbacResource(), "read")

	h.apiInit().
		Get("/application/").
		Query("name", f.Name).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(fmt.Sprintf(`$.response.set[? @.name=="%s"]`, f.Name))).
		End()
}

func TestApplicationCreateForbidden(t *testing.T) {
	h := newHelper(t)

	h.apiInit().
		Post("/application/").
		Header("Accept", "application/json").
		FormData("name", rs()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToCreate")).
		End()
}

func TestApplicationCreate(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")

	h.apiInit().
		Post("/application/").
		FormData("name", rs()).
		FormData("handle", "handle_"+rs()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestApplicationCreate_weight(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")
	name := "name_weight_create_" + rs()

	h.apiInit().
		Post("/application/").
		FormData("name", name).
		FormData("weight", "10").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res := h.lookupApplicationByName(name)
	h.a.NotNil(res)
	h.a.Equal(10, res.Weight)
}

func TestApplicationUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	u := h.repoMakeApplication()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d", u.ID)).
		Header("Accept", "application/json").
		FormData("email", h.randEmail()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToUpdate")).
		End()
}

func TestApplicationUpdate(t *testing.T) {
	h := newHelper(t)
	res := h.repoMakeApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "update")

	newName := "updated-" + rs()
	newHandle := "updated-" + rs()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d", res.ID)).
		Header("Accept", "application/json").
		FormData("name", newName).
		FormData("handle", newHandle).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupApplicationByID(res.ID)
	h.a.NotNil(res)
	h.a.Equal(newName, res.Name)
}

func TestApplicationUpdate_weight(t *testing.T) {
	h := newHelper(t)
	res := h.repoMakeApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "update")

	newName := "updated-" + rs()
	newHandle := "updated-" + rs()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d", res.ID)).
		Header("Accept", "application/json").
		FormData("name", newName).
		FormData("handle", newHandle).
		FormData("weight", "20").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupApplicationByID(res.ID)
	h.a.NotNil(res)
	h.a.Equal(20, res.Weight)
}

func TestApplicationReorder_forbidden(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "update")
	a := h.repoMakeApplication()
	b := h.repoMakeApplication()
	c := h.repoMakeApplication()
	helpers.DenyMe(h, b.RbacResource(), "update")

	h.apiInit().
		Post("/application/reorder").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{ "applicationIDs": ["%d", "%d", "%d"] }`, b.ID, a.ID, c.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToUpdate")).
		End()
}

func TestApplicationReorder(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "update")
	a := h.repoMakeApplication()
	b := h.repoMakeApplication()
	c := h.repoMakeApplication()

	h.apiInit().
		Post("/application/reorder").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{ "applicationIDs": ["%d", "%d", "%d"] }`, b.ID, a.ID, c.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	check := func(app uint64, w int) {
		res := h.lookupApplicationByID(app)
		h.a.NotNil(res)
		h.a.Equal(w, res.Weight)
	}

	check(b.ID, 1)
	check(a.ID, 2)
	check(c.ID, 3)
}

func TestApplicationDeleteForbidden(t *testing.T) {
	h := newHelper(t)
	u := h.repoMakeApplication()

	h.apiInit().
		Delete(fmt.Sprintf("/application/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToDelete")).
		End()
}

func TestApplicationDelete(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "delete")

	res := h.repoMakeApplication()

	h.apiInit().
		Delete(fmt.Sprintf("/application/%d", res.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupApplicationByID(res.ID)
	h.a.NotNil(res)
	h.a.NotNil(res.DeletedAt)
}

func TestApplicationUndelete(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "delete")

	res := h.repoMakeApplication()

	h.apiInit().
		Post(fmt.Sprintf("/application/%d/undelete", res.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupApplicationByID(res.ID)
	h.a.NotNil(res)
	h.a.Nil(res.DeletedAt)
}

func TestApplicationLabels(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "update", "delete")

	var (
		ID uint64
	)

	t.Run("create", func(t *testing.T) {
		var (
			req     = require.New(t)
			payload = &types.Application{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			"/application/",
			types.Application{Labels: map[string]labelTypes.LabelValue{"foo": {Val: "bar"}, "bar": {Val: "42"}}},
			payload,
		)
		req.NotZero(payload.ID)

		h.a.Equal(payload.Labels["foo"].Val, "bar",
			"labels must contain foo with value bar")
		h.a.Equal(payload.Labels["bar"].Val, "42",
			"labels must contain bar with value 42")
		req.Equal(helpers.LabelsToStrings(payload.Labels), helpers.LabelsToStrings(helpers.LoadLabelsFromStore(t, service.DefaultStore, payload.LabelResourceKind(), payload.ID)),
			"response must match stored labels")

		ID = payload.ID
	})

	t.Run("update", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			req     = require.New(t)
			payload = &types.Application{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("PUT /application/%d", ID),
			&types.Application{Labels: map[string]labelTypes.LabelValue{"foo": {Val: "baz"}, "baz": {Val: "123"}}},
			payload,
		)
		req.NotZero(payload.ID)
		//req.Nil(payload.UpdatedAt, "updatedAt must not change after changing labels")

		req.Equal(payload.Labels["foo"].Val, "baz",
			"labels must contain foo with value baz")
		req.NotContains(payload.Labels, "bar",
			"labels must not contain bar")
		req.Equal(payload.Labels["baz"].Val, "123",
			"labels must contain baz with value 123")
		req.Equal(helpers.LabelsToStrings(payload.Labels), helpers.LabelsToStrings(helpers.LoadLabelsFromStore(t, service.DefaultStore, payload.LabelResourceKind(), payload.ID)),
			"response must match stored labels")
	})

	t.Run("search", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			req = require.New(t)
			set = types.ApplicationSet{}
		)

		helpers.SearchWithLabelsViaAPI(h.apiInit(), t, "/application/", &set, url.Values{"labels": []string{"baz=123"}})
		req.NotEmpty(set)
		req.NotNil(set.FindByID(ID))
		req.NotNil(set.FindByID(ID).Labels)
	})
}

func TestApplicationFlags(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	t.Run("create", func(t *testing.T) {
		helpers.AllowMe(h, types.ComponentRbacResource(), "application.flag.global")
		res := h.repoMakeApplication()

		h.apiInit().
			Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, 0)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		ff := h.searchApplicationFlags(res.ID, 0, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
	})

	t.Run("create; not allowed", func(t *testing.T) {
		helpers.DenyMe(h, types.ComponentRbacResource(), "application.flag.global")
		res := h.repoMakeApplication()

		h.apiInit().
			Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, 0)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("application.errors.notAllowedToManageFlagGlobal")).
			End()

	})

	t.Run("create own", func(t *testing.T) {
		helpers.AllowMe(h, types.ComponentRbacResource(), "application.flag.self")
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, "testFlag", true)

		h.apiInit().
			Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, h.cUser.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		ff := h.searchApplicationFlags(res.ID, h.cUser.ID, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
	})

	t.Run("create own; not allowed", func(t *testing.T) {
		helpers.DenyMe(h, types.ComponentRbacResource(), "application.flag.self")
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, "testFlag", true)

		h.apiInit().
			Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, h.cUser.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("application.errors.notAllowedToManageFlag")).
			End()
	})

	t.Run("read application", func(t *testing.T) {
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, "testFlag", true)

		h.apiInit().
			Get(fmt.Sprintf("/application/%d", res.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Present(`$.response.flags`)).
			Assert(jsonpath.Len(`$.response.flags`, 1)).
			Assert(jsonpath.Equal(`$.response.flags[0]`, "testFlag")).
			End()
	})

	t.Run("list applications", func(t *testing.T) {
		h.clearApplications()
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, "testFlag", true)

		h.apiInit().
			Get("/application/").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len(`$.response.set`, 1)).
			Assert(jsonpath.Len(`$.response.set[0].flags`, 1)).
			Assert(jsonpath.Equal(`$.response.set[0].flags[0]`, "testFlag")).
			End()
	})

	t.Run("read application; with own flag", func(t *testing.T) {
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, "testFlag", true)
		h.repoFlagApplication(res.ID, h.cUser.ID, "testFlagOwn", true)

		h.apiInit().
			Get(fmt.Sprintf("/application/%d", res.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Present(`$.response.flags`)).
			Assert(jsonpath.Len(`$.response.flags`, 2)).
			End()
	})

	t.Run("read application; overwrite global", func(t *testing.T) {
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, "testFlag", true)
		h.repoFlagApplication(res.ID, h.cUser.ID, "testFlag", false)

		h.apiInit().
			Get(fmt.Sprintf("/application/%d", res.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.NotPresent(`$.response.flags`)).
			End()
	})

	t.Run("filter by flags", func(t *testing.T) {
		flag := rs()
		h.repoMakeApplication()
		h.repoMakeApplication()
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, flag, true)

		h.apiInit().
			Get(fmt.Sprintf("/application/")).
			QueryCollection(url.Values{"flags": []string{flag}}).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len("$.response.set", 1)).
			End()
	})

	t.Run("filter by flags; self inactive", func(t *testing.T) {
		flag := rs()
		h.repoMakeApplication()
		h.repoMakeApplication()
		res := h.repoMakeApplication()
		h.repoFlagApplication(res.ID, 0, flag, true)
		h.repoFlagApplication(res.ID, h.cUser.ID, flag, false)

		h.apiInit().
			Get(fmt.Sprintf("/application/")).
			QueryCollection(url.Values{"flags": []string{flag}}).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len("$.response.set", 0)).
			End()
	})
}

func TestApplicationFlags_Flow1(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	t.Run("create", func(t *testing.T) {
		helpers.AllowMe(h, types.ComponentRbacResource(), "application.flag.global", "application.flag.self")
		res := h.repoMakeApplication()
		a := h.apiInit()

		a.Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, h.cUser.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		a.Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, 0)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		a.Delete(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, h.cUser.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		ff := h.searchApplicationFlags(res.ID, 0, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
		h.a.True(ff[0].Active)

		ff = h.searchApplicationFlags(res.ID, h.cUser.ID, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
		h.a.False(ff[0].Active)

		a.Delete(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, h.cUser.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		ff = h.searchApplicationFlags(res.ID, 0, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
		h.a.True(ff[0].Active)

		ff = h.searchApplicationFlags(res.ID, h.cUser.ID, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
		h.a.False(ff[0].Active)

		a.Post(fmt.Sprintf("/application/%d/flag/%d/testFlag", res.ID, h.cUser.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		ff = h.searchApplicationFlags(res.ID, 0, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
		h.a.True(ff[0].Active)

		ff = h.searchApplicationFlags(res.ID, h.cUser.ID, "testFlag")
		h.a.NotNil(ff)
		h.a.Len(ff, 1)
		h.a.True(ff[0].Active)
	})
}

func (h helper) repoMakeCustomApplication() *types.Application {
	res := h.repoMakeApplication()
	res.Enabled = true
	res.Unify.Kind = service.ApplicationKindCustom
	h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, res))
	return res
}

// A namespace and modules for a custom app's declaration to name: storing a
// page resolves what it declares, so the declaration has to be real.
func (h helper) repoMakeComposeModules(handles ...string) string {
	ctx := context.Background()
	slug := "ns_" + rs()
	ns := &composeTypes.Namespace{ID: id.Next(), Name: slug, Slug: slug, CreatedAt: time.Now()}
	h.a.NoError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))

	for _, handle := range handles {
		h.a.NoError(store.CreateComposeModule(ctx, service.DefaultStore, &composeTypes.Module{
			ID: id.Next(), NamespaceID: ns.ID, Name: handle, Handle: handle, CreatedAt: time.Now(),
		}))
	}

	helpers.AllowMe(h, composeTypes.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, composeTypes.ModuleRbacResource(0, 0), "read")

	return slug
}

func TestApplicationSourceSetForbidden(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", "<b>hi</b>").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToManageSource")).
		End()
}

func TestApplicationSourceSet_notCustom(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", "<b>hi</b>").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notCustom")).
		End()
}

func TestApplicationSourceSet_tooLarge(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", strings.Repeat("x", service.ApplicationSourceMaxSize+1)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.sourceTooLarge")).
		End()
}

// An application's unify.sourceMaxSize (KB) replaces the default cap.
func TestApplicationSourceSet_ownLimit(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	app.Unify.SourceMaxSize = 1
	h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, app))
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")

	page := func(size int) string {
		return "<html>" + strings.Repeat("x", size-len("<html></html>")) + "</html>"
	}

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", page(1025)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.sourceTooLarge")).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", page(1024)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

// A source well past 64 KB is stored and read back whole: on MySQL that needs
// the column widened from TEXT.
func TestApplicationSourceSet_largeRoundTrip(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "access", "source.manage")

	src := "<html><body>" + strings.Repeat("<p>row</p>\n", 12*1024) + "</body></html>"
	h.a.Greater(len(src), 100*1024)

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", src).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.sourceMeta.size`, float64(len(src)))).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.source`, src)).
		End()
}

// The source round-trips through its own endpoint, its meta rides the resource,
// and neither the read nor the list payload ever carries the HTML.
func TestApplicationSourceSetAndRead(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "access", "source.manage")
	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	slug := h.repoMakeComposeModules("Lead", "Account")

	src := "<title>T</title><script>const SAMPLE = {}</script>"
	sum := sha256.Sum256([]byte(src))

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"source": %q, "namespace": %q, "modules": ["Lead", "Account"]}`, src, slug)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.sourceMeta.hash`, hex.EncodeToString(sum[:]))).
		Assert(jsonpath.Equal(`$.response.sourceMeta.size`, float64(len(src)))).
		Assert(jsonpath.Equal(`$.response.sourceMeta.namespace`, slug)).
		Assert(jsonpath.Len(`$.response.sourceMeta.modules`, 2)).
		Assert(jsonpath.NotPresent(`$.response.source`)).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.source`, src)).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/application/%d", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.NotPresent(`$.response.source`)).
		End()

	h.apiInit().
		Get("/application/").
		Query("name", app.Name).
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.NotPresent(`$.response.set[0].source`)).
		Assert(jsonpath.Present(`$.response.set[0].sourceMeta.hash`)).
		End()
}

func TestApplicationSourceReadForbidden(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.notAllowedToRead")).
		End()
}

// A created application records who made it, so a rule scoped to the author
// has something to test.
func TestApplicationCreate_owner(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")
	name := rs()

	h.apiInit().
		Post("/application/").
		FormData("name", name).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res := h.lookupApplicationByName(name)
	require.NotNil(t, res)
	require.Equal(t, h.cUser.ID, res.OwnerID)
}

// A custom application is served at its own ID; whatever url an update sends,
// the one stored is the one the launcher can open.
func TestApplicationUpdate_customURL(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "update")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"name": %q, "unify": {"kind": "custom", "url": "somewhere/else"}}`, app.Name)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.unify.url`, fmt.Sprintf("app/%d", app.ID))).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"name": %q, "unify": {"kind": "", "url": "somewhere/else"}}`, app.Name)).
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Equal(`$.response.unify.url`, "somewhere/else")).
		End()
}

// An app changes records only in modules it also reads: the writes list is a
// subset of the modules one, and it travels with the rest of the declaration.
func TestApplicationSourceSet_writes(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")
	slug := h.repoMakeComposeModules("Lead", "Deal")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"source": "<p>x</p>", "namespace": %q, "modules": ["Lead"], "writes": ["Deal"]}`, slug)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.undeclaredWrite")).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"source": "<p>x</p>", "namespace": %q, "modules": ["Lead", "Deal"], "writes": ["Deal"]}`, slug)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.sourceMeta.writes[0]`, "Deal")).
		End()
}

func TestApplicationSourceSet_unknownDeclaration(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")
	slug := h.repoMakeComposeModules("Lead")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		JSON(`{"source": "<p>x</p>", "namespace": "nope", "modules": ["Lead"]}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.unknownNamespace")).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"source": "<p>x</p>", "namespace": %q, "modules": ["Nope"]}`, slug)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("application.errors.unknownModule")).
		End()
}

// What a viewer reads by: the IDs travel with the declaration.
func TestApplicationSourceSet_resolvesTheDeclaration(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")
	slug := h.repoMakeComposeModules("Lead")

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"source": "<p>x</p>", "namespace": %q, "modules": ["Lead"]}`, slug)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.sourceMeta.namespaceID`)).
		Assert(jsonpath.Present(`$.response.sourceMeta.moduleIDs.Lead`)).
		End()
}

// A disabled or deleted application's page is read only by whoever may change
// it; someone who may merely open the app gets nothing.
func TestApplicationSourceRead_disabledOrDeleted(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		name  string
		shape func(*types.Application)
	}{
		{"disabled", func(a *types.Application) { a.Enabled = false }},
		{"deleted", func(a *types.Application) { now := time.Now(); a.DeletedAt = &now }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHelper(t)
			app := h.repoMakeCustomApplication()
			app.Source = "<p>secret page</p>"
			tc.shape(app)
			h.a.NoError(store.UpdateApplication(ctx, service.DefaultStore, app))

			helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "access")
			h.apiInit().
				Get(fmt.Sprintf("/application/%d/source", app.ID)).
				Header("Accept", "application/json").
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError("application.errors.notAllowedToRead")).
				End()

			helpers.AllowMe(h, types.ApplicationRbacResource(0), "source.manage")
			h.apiInit().
				Get(fmt.Sprintf("/application/%d/source", app.ID)).
				Header("Accept", "application/json").
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertNoErrors).
				Assert(jsonpath.Equal(`$.response.source`, app.Source)).
				End()
		})
	}
}
