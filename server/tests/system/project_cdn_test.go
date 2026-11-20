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

func (h helper) allowCdns() {
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-cdn.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-cdns.search")
	helpers.AllowMe(h, types.ProjectCdnRbacResource(0), "read")
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read")
}

func TestProjectCdnCreateOnADraft(t *testing.T) {
	h := newHelper(t)
	h.allowCdns()

	_, draft := h.repoMakeProjectChain()
	h.noError(store.CreateApplication(context.Background(), service.DefaultStore, &types.Application{
		ID: id.Next(), ProjectID: draft.ID, Name: "Decisions", Unify: &types.ApplicationUnify{Kind: "custom"},
		SourceMeta: &types.ApplicationSourceMeta{Origins: []string{"https://cdn.jsdelivr.net"}},
	}))

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/cdns/", draft.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{"name": "jsDelivr", "status": "approved", "hosts": []string{"https://cdn.jsdelivr.net"}})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project-cdn.errors.approverRequired")).
		End()

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/cdns/", draft.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"name":     "jsDelivr",
			"hosts":    []string{"https://cdn.jsdelivr.net/"},
			"operator": "Prospect One",
			"assets":   []map[string]string{{"name": "chart.js", "version": "4.4.1", "kind": "JavaScript", "pin": "sha384"}},
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.projectID`, fmt.Sprint(draft.ID))).
		Assert(jsonpath.Equal(`$.response.status`, "awaiting")).
		Assert(jsonpath.Equal(`$.response.meta.hosts`, []interface{}{"https://cdn.jsdelivr.net"})).
		Assert(jsonpath.Equal(`$.response.meta.assets[0].pin`, "sha384")).
		Assert(jsonpath.Equal(`$.response.usedBy[0].name`, "Decisions")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/cdns/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.cdnjs`, true)).
		End()
}

func TestProjectCdnjsSwitch(t *testing.T) {
	h := newHelper(t)
	h.allowCdns()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "access")

	root, draft := h.repoMakeProjectChain()
	app := &types.Application{
		ID: id.Next(), ProjectID: draft.ID, Name: "Board", Enabled: true, Unify: &types.ApplicationUnify{Kind: "custom"},
		Source: "<p>x</p>", SourceMeta: &types.ApplicationSourceMeta{},
	}
	h.noError(store.CreateApplication(context.Background(), service.DefaultStore, app))

	h.apiInit().
		Put(fmt.Sprintf("/projects/%d/cdns/cdnjs", draft.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{"allowed": false})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.cdnjs`, false)).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/cdns/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Equal(`$.response.cdnjs`, false)).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.sourceMeta.noCdnjs`, true)).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/projects/%d/cdns/cdnjs", root.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{"allowed": false})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project.errors.lockedHasDraft")).
		End()
}

func TestProjectCdnRefusedOnAPublishedVersion(t *testing.T) {
	h := newHelper(t)
	h.allowCdns()

	root, _ := h.repoMakeProjectChain()

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/cdns/", root.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{"name": "Late", "hosts": []string{"https://unpkg.com"}})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project.errors.lockedHasDraft")).
		End()
}

func TestProjectCdnListHidesWhatCannotBeRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-cdns.search")
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read")

	_, draft := h.repoMakeProjectChain()
	h.noError(store.CreateProjectCdn(context.Background(), service.DefaultStore, &types.ProjectCdn{
		ID: id.Next(), ProjectID: draft.ID, Name: "Hidden", Status: types.CdnStatusAwaiting,
	}))

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/cdns/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()
}

// The list carries the project's cdnjs setting and what uses each origin, so
// it is refused to who cannot read the project.
func TestProjectCdnListNeedsTheProjectsRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "project-cdns.search")
	helpers.AllowMe(h, types.ProjectCdnRbacResource(0), "read")

	_, draft := h.repoMakeProjectChain()

	h.apiInit().
		Get(fmt.Sprintf("/projects/%d/cdns/", draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("project-cdn.errors.notAllowedToRead")).
		End()
}
