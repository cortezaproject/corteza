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
	"github.com/steinfletcher/apitest-jsonpath"
)

func (h helper) repoMakeSearchableApplication(name string) *types.Application {
	res := &types.Application{
		ID:        id.Next(),
		Name:      name,
		Enabled:   true,
		CreatedAt: time.Now(),
		Unify:     &types.ApplicationUnify{},
	}

	h.a.NoError(store.CreateApplication(context.Background(), service.DefaultStore, res))

	return res
}

func TestSearchFindsByNameWithLink(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	app := h.repoMakeSearchableApplication("Spotlight " + rs())
	h.repoMakeSearchableApplication("Unrelated " + rs())

	h.apiInit().
		Get("/search/").
		Query("query", "spotlight").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].kind`, "application")).
		Assert(jsonpath.Equal(`$.response.set[0].name`, app.Name)).
		Assert(jsonpath.Equal(`$.response.set[0].link`, fmt.Sprintf("/app/%d", app.ID))).
		End()
}

func TestSearchLeavesOutWhatCannotBeRead(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	seen := h.repoMakeSearchableApplication("Spotlight seen " + rs())
	hidden := h.repoMakeSearchableApplication("Spotlight hidden " + rs())
	helpers.DenyMe(h, hidden.RbacResource(), "read")

	h.apiInit().
		Get("/search/").
		Query("query", "spotlight").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].name`, seen.Name)).
		End()
}

func TestSearchSkipsKindThatCannotBeSearched(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")
	helpers.DenyMe(h, types.ComponentRbacResource(), "applications.search")

	h.repoMakeSearchableApplication("Spotlight " + rs())

	h.apiInit().
		Get("/search/").
		Query("query", "spotlight").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()
}

func TestSearchKeepsToTheKindsAsked(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	h.repoMakeSearchableApplication("Spotlight " + rs())

	h.apiInit().
		Get("/search/").
		Query("query", "spotlight").
		Query("kinds", "role").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()

	h.apiInit().
		Get("/search/").
		Query("query", "spotlight").
		Query("kinds", "role,application").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		End()
}

func TestSearchWithoutQueryFindsNothing(t *testing.T) {
	h := newHelper(t)

	h.apiInit().
		Get("/search/").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()
}

func TestSearchDoesNotFindMaskedPersonByNameOrEmail(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	service.CurrentSettings.Privacy.Mask.Email = true
	service.CurrentSettings.Privacy.Mask.Name = true
	defer func() {
		service.CurrentSettings.Privacy.Mask.Email = false
		service.CurrentSettings.Privacy.Mask.Name = false
	}()

	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	u := h.createUser(&types.User{Email: "hidden.person@example.test", Name: "Hidden Person", Handle: "quiet_" + rs()})

	for _, q := range []string{"hidden person", "HIDDEN", "idden Pers", "person@example", "%hidden.person@example.test"} {
		h.apiInit().
			Get("/search/").
			Query("query", q).
			Query("kinds", "user").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len(`$.response.set`, 0)).
			End()
	}

	h.apiInit().
		Get("/search/").
		Query("query", u.Handle).
		Query("kinds", "user").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].name`, service.MaskedName)).
		End()
}

func TestSearchRefusesOneUserAboveTheirRate(t *testing.T) {
	h := newHelper(t)

	for i := 0; i < 120; i++ {
		h.apiInit().Get("/search/").Expect(t).Status(http.StatusOK).End()
	}
	h.apiInit().Get("/search/").Expect(t).Status(http.StatusTooManyRequests).End()

	// another user is not held to the first one's count
	newHelper(t).apiInit().Get("/search/").Expect(t).Status(http.StatusOK).End()
}
