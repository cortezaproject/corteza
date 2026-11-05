package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

func (h helper) allowPwas() {
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-pwa.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-pwas.search")
	helpers.AllowMe(h, types.ProjectPwaRbacResource(0), "read")
}

func TestProjectPwaCreateOnADraft(t *testing.T) {
	h := newHelper(t)
	h.allowPwas()

	root, draft := h.repoMakeProjectChain()
	client := h.repoMakeAuthClient()
	client.ProjectID, client.ValidGrant = root.ID, "authorization_code"
	h.noError(store.UpdateAuthClient(context.Background(), service.DefaultStore, client))

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/pwas/", draft.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"name":     "Field inspections",
			"url":      "https://inspect.example.com",
			"clientID": fmt.Sprint(client.ID),
			"controls": []string{"https", "csp"},
			"stores": []map[string]string{
				{"name": "inspections", "kind": "indexeddb", "encryption": "session"},
				{"name": "settings", "kind": "local", "encryption": "none"},
			},
			"maintainerType": "ai",
			"maintainerName": "Claude Code",
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.projectID`, fmt.Sprint(draft.ID))).
		Assert(jsonpath.Equal(`$.response.access`, "signin")).
		Assert(jsonpath.Equal(`$.response.meta.stores[1].name`, "settings")).
		Assert(jsonpath.Equal(`$.response.requirements[0].met`, true)).
		Assert(jsonpath.Equal(`$.response.requirements[1].plain`, []interface{}{"settings"})).
		Assert(jsonpath.Equal(`$.response.requirements[1].missing`, []interface{}{"tokens", "swscope", "cachepd", "wipe", "session"})).
		Assert(jsonpath.Equal(`$.response.requirements[3].met`, true)).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/pwas/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		End()
}

func TestProjectPwaRefusedOnAPublishedVersion(t *testing.T) {
	h := newHelper(t)
	h.allowPwas()

	root, _ := h.repoMakeProjectChain()

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/pwas/", root.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{"name": "Late app"})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project.errors.lockedHasDraft")).
		End()
}

func TestProjectPwaRefusesAMachineOrForeignClient(t *testing.T) {
	h := newHelper(t)
	h.allowPwas()

	root, draft := h.repoMakeProjectChain()
	machine := h.repoMakeAuthClient()
	machine.ProjectID, machine.ValidGrant = root.ID, "client_credentials"
	h.noError(store.UpdateAuthClient(context.Background(), service.DefaultStore, machine))
	other := h.repoMakeAuthClient()
	other.ProjectID, other.ValidGrant = id.Next(), "authorization_code"
	h.noError(store.UpdateAuthClient(context.Background(), service.DefaultStore, other))

	for c, want := range map[uint64]string{
		machine.ID: "project-pwa.errors.clientNotSignIn",
		other.ID:   "project-pwa.errors.clientNotInProject",
	} {
		h.apiInit().
			Post(fmt.Sprintf("/projects/%d/pwas/", draft.ID)).
			Header("Accept", "application/json").
			JSON(helpers.JSON(map[string]interface{}{"name": "App", "clientID": fmt.Sprint(c)})).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError(want)).
			End()
	}
}

func TestProjectPwaListHidesWhatCannotBeRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-pwas.search")

	_, draft := h.repoMakeProjectChain()
	h.noError(store.CreateProjectPwa(context.Background(), service.DefaultStore, &types.ProjectPwa{
		ID: id.Next(), ProjectID: draft.ID, Name: "Hidden", Access: types.ExternalAccessSignIn,
	}))

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/pwas/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()
}
