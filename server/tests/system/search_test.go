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
		Unify:     &types.ApplicationUnify{Kind: "custom"},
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

// An application is found only where it can be opened: at its section, or at
// its own page when it is a custom one.
func TestSearchLinksAnApplicationWhereItOpens(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	word := "Wheatear" + rs()
	custom := h.repoMakeSearchableApplication(word + " custom")

	section := h.repoMakeSearchableApplication(word + " section")
	section.Unify = &types.ApplicationUnify{Url: "/compose/"}
	h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, section))

	nowhere := h.repoMakeSearchableApplication(word + " nowhere")
	nowhere.Unify = &types.ApplicationUnify{}
	h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, nowhere))

	bare := h.repoMakeSearchableApplication(word + " bare")
	bare.Unify = nil
	h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, bare))

	h.apiInit().
		Get("/search/").
		Query("query", word).
		Query("kinds", "application").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 2)).
		Assert(jsonpath.Contains(`$.response.set[*].link`, fmt.Sprintf("/app/%d", custom.ID))).
		Assert(jsonpath.Contains(`$.response.set[*].link`, "/compose")).
		End()
}

// Spaces between words count once, and a kind is named in any case; a kind
// the search does not have is refused, not answered with nothing.
func TestSearchReadsItsParametersLeniently(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	word := "Wheatear" + rs()
	h.repoMakeSearchableApplication(word + " northern")

	for _, kinds := range []string{"application", "APPLICATION", " Application ,role"} {
		h.apiInit().
			Get("/search/").
			Query("query", "  "+word+"    northern ").
			Query("kinds", kinds).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len(`$.response.set`, 1)).
			End()
	}

	h.apiInit().
		Get("/search/").
		Query("query", word).
		Query("kinds", "application,aplication").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError(`unknown search kind "aplication"`)).
		End()
}

// An agent is found by its name and handle, not by the status it is in.
func TestSearchDoesNotFindAnAgentByItsStatus(t *testing.T) {
	h := newHelper(t)

	helpers.AllowMe(h, types.ComponentRbacResource(), "agents.search")
	helpers.AllowMe(h, types.AgentRbacResource(0), "read")

	word := "wheatear" + rs()
	h.a.NoError(store.CreateAgent(context.Background(), service.DefaultStore, &types.Agent{
		ID: id.Next(), Handle: "named_" + word, Status: "active", CreatedAt: time.Now(),
	}))
	h.a.NoError(store.CreateAgent(context.Background(), service.DefaultStore, &types.Agent{
		ID: id.Next(), Handle: "other_" + rs(), Status: word, CreatedAt: time.Now(),
	}))

	h.apiInit().
		Get("/search/").
		Query("query", word).
		Query("kinds", "agent").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].name`, "named_"+word)).
		End()
}

// A % or _ in the query is that character: it matches itself, not anything.
func TestSearchTakesWildcardCharactersLiterally(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	literal := h.repoMakeSearchableApplication("Siskin 50%_done! " + rs())
	plain := h.repoMakeSearchableApplication("Siskin 50 and done " + rs())

	find := func(query string, names ...string) {
		t.Helper()
		out, err := service.DefaultSearch.Find(h.secCtx(), query, []string{"application"}, 50)
		h.a.NoError(err)
		got := []string{}
		for _, hit := range out.Set {
			got = append(got, hit.Name)
		}
		h.a.ElementsMatch(names, got, query)
	}

	find("siskin 50", literal.Name, plain.Name)
	find("50%_DONE!", literal.Name)
	find("%%")
	find("__")
	find("n%d")
	find("0_a")
}

// Applications the search leaves out do not use up the limit.
func TestSearchFillsItsLimitPastApplicationsItLeavesOut(t *testing.T) {
	h := newHelper(t)
	h.clearApplications()

	helpers.AllowMe(h, types.ComponentRbacResource(), "applications.search")
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read")

	word := "Redstart" + rs()
	for i := 0; i < 4; i++ {
		off := h.repoMakeSearchableApplication(fmt.Sprintf("%s off %d", word, i))
		off.Enabled = false
		h.a.NoError(store.UpdateApplication(context.Background(), service.DefaultStore, off))
	}
	for i := 0; i < 3; i++ {
		h.repoMakeSearchableApplication(fmt.Sprintf("%s on %d", word, i))
	}

	out, err := service.DefaultSearch.Find(h.secCtx(), word, []string{"application"}, 3)
	h.a.NoError(err)
	h.a.Len(out.Set, 3)
	for _, hit := range out.Set {
		h.a.Contains(hit.Name, " on ")
	}
}
