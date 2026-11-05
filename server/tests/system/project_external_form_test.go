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

func (h helper) allowExternalForms() {
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-external-form.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-external-forms.search")
	helpers.AllowMe(h, types.ProjectExternalFormRbacResource(0), "read")
}

func TestProjectExternalFormCreateOnADraft(t *testing.T) {
	h := newHelper(t)
	h.allowExternalForms()

	root, draft := h.repoMakeProjectChain()
	client := h.repoMakeAuthClient()
	client.ProjectID, client.ValidGrant = root.ID, "authorization_code"
	h.noError(store.UpdateAuthClient(context.Background(), service.DefaultStore, client))

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/external-forms/", draft.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"name":           "Benefit change",
			"url":            "https://forms.example.com/benefit",
			"access":         "signin",
			"clientID":       fmt.Sprint(client.ID),
			"controls":       []string{"https", "session"},
			"maintainerType": "org",
			"maintainerName": "Acme",
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.projectID`, fmt.Sprint(draft.ID))).
		Assert(jsonpath.Equal(`$.response.url`, "https://forms.example.com/benefit")).
		Assert(jsonpath.Equal(`$.response.meta.maintainer.name`, "Acme")).
		Assert(jsonpath.Equal(`$.response.requirements[0].key`, "auth")).
		Assert(jsonpath.Equal(`$.response.requirements[0].met`, true)).
		Assert(jsonpath.Equal(`$.response.requirements[1].missing`, []interface{}{"validate", "nostore", "csp"})).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/external-forms/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].requirements[3].met`, true)).
		End()
}

func TestProjectExternalFormRefusedOnAPublishedVersion(t *testing.T) {
	h := newHelper(t)
	h.allowExternalForms()

	root, _ := h.repoMakeProjectChain()

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/external-forms/", root.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{"name": "Late form"})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project.errors.lockedHasDraft")).
		End()
}

func TestProjectExternalFormRefusesAnotherProjectsClient(t *testing.T) {
	h := newHelper(t)
	h.allowExternalForms()

	_, draft := h.repoMakeProjectChain()
	other := h.repoMakeAuthClient()
	other.ProjectID = id.Next()
	h.noError(store.UpdateAuthClient(context.Background(), service.DefaultStore, other))

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/external-forms/", draft.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"name":     "Borrowed client",
			"clientID": fmt.Sprint(other.ID),
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project-external-form.errors.clientNotInProject")).
		End()
}

func TestProjectExternalFormListHidesWhatCannotBeRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-external-forms.search")

	_, draft := h.repoMakeProjectChain()
	h.noError(store.CreateProjectExternalForm(context.Background(), service.DefaultStore, &types.ProjectExternalForm{
		ID: id.Next(), ProjectID: draft.ID, Name: "Hidden", Access: types.ExternalAccessPublic,
	}))

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/external-forms/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()
}
