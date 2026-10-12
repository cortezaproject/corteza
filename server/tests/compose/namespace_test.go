package compose

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"github.com/stretchr/testify/require"
)

func (h helper) clearNamespaces() {
	h.noError(store.TruncateComposeAttachments(context.Background(), service.DefaultStore))
	h.noError(store.TruncateComposeNamespaces(context.Background(), service.DefaultStore))
}

func (h helper) makeNamespace(name string) *types.Namespace {
	ns := &types.Namespace{Name: name, Slug: name}
	ns.ID = id.Next()
	ns.CreatedAt = time.Now()
	h.noError(store.CreateComposeNamespace(context.Background(), service.DefaultStore, ns))
	return ns
}

func (h helper) lookupNamespaceByID(ID uint64) *types.Namespace {
	ns, err := store.LookupComposeNamespaceByID(context.Background(), service.DefaultStore, ID)
	h.noError(err)
	return ns
}

func TestNamespaceRead(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	ns := h.makeNamespace("some-namespace")

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d", ns.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.name`, ns.Name)).
		Assert(jsonpath.Equal(`$.response.namespaceID`, fmt.Sprintf("%d", ns.ID))).
		End()
}

func TestNamespaceReadByHandle(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	ns := h.makeNamespace("some-namespace-" + string(rand.Bytes(20)))

	nsbh, err := service.DefaultNamespace.FindByHandle(h.secCtx(), ns.Slug)

	h.noError(err)
	h.a.NotNil(nsbh)
	h.a.Equal(nsbh.ID, ns.ID)
	h.a.Equal(nsbh.Slug, ns.Slug)
}

func TestNamespaceList(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")

	h.makeNamespace("ns1")
	h.makeNamespace("ns2")

	h.apiInit().
		Get("/namespace/").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestNamespaceList_filterDisabled(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")

	on := h.makeNamespace("ns_enabled")
	on.Enabled = true
	h.noError(store.UpdateComposeNamespace(context.Background(), service.DefaultStore, on))
	h.makeNamespace("ns_disabled")

	list := func(disabled string) *apitest.Response {
		req := h.apiInit().Get("/namespace/")
		if disabled != "" {
			req = req.Query("disabled", disabled)
		}
		return req.Expect(t)
	}

	// Callers that never ask keep seeing disabled namespaces.
	list("").
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 2)).
		End()

	list("0").
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].name`, "ns_enabled")).
		End()

	list("1").
		Status(http.StatusOK).
		Assert(jsonpath.Len(`$.response.set`, 2)).
		End()

	list("2").
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].name`, "ns_disabled")).
		End()

	list("3").
		Assert(func(rsp *http.Response, _ *http.Request) error {
			bb, err := io.ReadAll(rsp.Body)
			if err != nil {
				return err
			}
			if !strings.Contains(string(bb), `invalid disabled filter "3": want 0, 1 or 2`) {
				return fmt.Errorf("expected the invalid filter error, got: %s", bb)
			}
			return nil
		}).
		End()
}

func TestNamespaceList_filterForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	h.makeNamespace("namespace")
	f := h.makeNamespace("namespace_forbidden")

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.DenyMe(h, types.NamespaceRbacResource(f.ID), "read")

	h.apiInit().
		Get("/namespace/").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(`$.response.set[? @.name=="namespace_forbidden"]`)).
		End()
}

func TestNamespaceCreateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")

	h.apiInit().
		Post("/namespace/").
		Header("Accept", "application/json").
		FormData("name", "some-namespace").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("namespace.errors.notAllowedToCreate")).
		End()
}

func TestNamespaceCreate(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespace.create")

	h.apiInit().
		Post("/namespace/").
		FormData("name", "some-namespace").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestNamespaceUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	ns := h.makeNamespace("some-namespace")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d", ns.ID)).
		Header("Accept", "application/json").
		FormData("name", "changed-name").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("namespace.errors.notAllowedToUpdate")).
		End()
}

func TestNamespaceUpdate(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "update")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d", ns.ID)).
		FormData("name", "changed-name").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	ns = h.lookupNamespaceByID(ns.ID)
	h.a.NotNil(ns)
	h.a.Equal("changed-name", ns.Name)
}

func TestNamespaceDeleteForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.DenyMe(h, types.NamespaceRbacResource(0), "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d", ns.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("namespace.errors.notAllowedToDelete")).
		End()
}

func TestNamespaceDelete(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "delete")

	ns := h.makeNamespace("some-namespace")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d", ns.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	ns = h.lookupNamespaceByID(ns.ID)
	h.a.NotNil(ns.DeletedAt)
}

func TestNamespaceLabels(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "namespace.create")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "delete", "update")

	var (
		ID uint64
	)

	t.Run("create", func(t *testing.T) {
		var (
			req     = require.New(t)
			payload = &types.Namespace{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			"/namespace/",
			types.Namespace{Labels: map[string]labelTypes.LabelValue{"foo": {Val: "bar"}, "bar": {Val: "42"}}},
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
			payload = &types.Namespace{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("/namespace/%d", ID),
			&types.Namespace{Labels: map[string]labelTypes.LabelValue{"foo": {Val: "baz"}, "baz": {Val: "123"}}},
			payload,
		)
		req.NotZero(payload.ID)
		req.NotNil(payload.UpdatedAt, "a label update is an update")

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
			set = types.NamespaceSet{}
		)

		helpers.SearchWithLabelsViaAPI(h.apiInit(), t, "/namespace/", &set, url.Values{"labels": []string{"baz=123"}})
		req.NotEmpty(set)
		req.NotNil(set.FindByID(ID))
		req.NotNil(set.FindByID(ID).Labels)
	})
}
