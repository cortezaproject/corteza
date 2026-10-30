package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// repoMakeProjectChain is a published project and a draft of it.
func (h helper) repoMakeProjectChain() (root, draft *types.Project) {
	root = &types.Project{ID: id.Next(), Handle: "acl_" + rs(), Status: types.ProjectStatusActive, CreatedAt: time.Now()}
	draft = &types.Project{ID: id.Next(), ProjectID: root.ID, Revision: 1, Handle: root.Handle + "_rev1", Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	h.noError(store.CreateProject(context.Background(), service.DefaultStore, root, draft))
	return
}

func TestAuthClientProjectListIsTheChains(t *testing.T) {
	h := newHelper(t)
	h.clearAuthClients()
	helpers.AllowMe(h, types.ComponentRbacResource(), "auth-clients.search")
	helpers.AllowMe(h, types.AuthClientRbacResource(0), "read")

	root, draft := h.repoMakeProjectChain()
	project := h.repoMakeAuthClient()
	project.ProjectID = root.ID
	h.noError(store.UpdateAuthClient(context.Background(), service.DefaultStore, project))
	h.repoMakeAuthClient()

	h.apiInit().
		Get("/auth/clients/").
		Query("projectID", fmt.Sprint(draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].authClientID`, fmt.Sprint(project.ID))).
		End()
}

func TestAuthClientProjectCreateIsOnTheRootWithItsSecretOnce(t *testing.T) {
	h := newHelper(t)
	h.clearAuthClients()
	helpers.AllowMe(h, types.ComponentRbacResource(), "auth-client.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "auth-clients.search")
	helpers.AllowMe(h, types.AuthClientRbacResource(0), "read")

	root, draft := h.repoMakeProjectChain()

	h.apiInit().
		Post("/auth/clients/").
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"projectID":  fmt.Sprint(draft.ID),
			"handle":     "form_" + rs(),
			"meta":       &types.AuthClientMeta{Name: rs()},
			"scope":      "profile api",
			"validGrant": "authorization_code",
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.projectID`, fmt.Sprint(root.ID))).
		Assert(jsonpath.Present(`$.response.secret`)).
		End()

	h.apiInit().
		Get("/auth/clients/").
		Query("projectID", fmt.Sprint(root.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.NotPresent(`$.response.set[0].secret`)).
		End()
}

func TestAuthClientProjectCreateRefusesAnOutsideGroup(t *testing.T) {
	h := newHelper(t)
	h.clearAuthClients()
	helpers.AllowMe(h, types.ComponentRbacResource(), "auth-client.create")

	_, draft := h.repoMakeProjectChain()

	h.apiInit().
		Post("/auth/clients/").
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"projectID":  fmt.Sprint(draft.ID),
			"meta":       &types.AuthClientMeta{Name: rs()},
			"validGrant": "authorization_code",
			"security":   &types.AuthClientSecurity{UserGroup: id.Next()},
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("auth-client.errors.userGroupNotInProject")).
		End()
}
