package system

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/pkg/apigw"
	"github.com/crusttech/human/server/pkg/apigw/profiler"
	pkgHttp "github.com/crusttech/human/server/pkg/http"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// pushProfilerHit adds a hit for the given route and path to the profiler
// and returns its ID
func (h helper) pushProfilerHit(routeID uint64, path string) string {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Token", "route-secret")
	req.Header.Set("Authorization", "Bearer user-jwt")
	req.Header.Set("Cookie", "session=user-session")

	ar, err := pkgHttp.NewRequest(req)
	h.noError(err)

	hit := apigw.Service().Profiler().Hit(ar)
	hit.Route = routeID
	apigw.Service().Profiler().Push(hit)

	return hit.ID
}

func (h helper) clearProfiler() {
	apigw.Service().Profiler().Purge(&profiler.PurgeFilter{})
}

func (h helper) apiInitAnonymous() *apitest.APITest {
	InitTestApp()

	return apitest.
		New().
		Handler(r)
}

func profilerRouteKey(path string) string {
	return base64.URLEncoding.EncodeToString([]byte(path))
}

func TestApigwProfilerAnonymous(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()
	hitID := h.pushProfilerHit(routeID, "/profiled")

	h.apiInitAnonymous().
		Get("/apigw/profiler/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInitAnonymous().
		Get("/apigw/profiler/route/"+profilerRouteKey("/profiled")).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInitAnonymous().
		Get("/apigw/profiler/hit/"+hitID).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInitAnonymous().
		Post(fmt.Sprintf("/apigw/profiler/purge/%d", routeID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToUpdate")).
		End()

	h.apiInitAnonymous().
		Post("/apigw/profiler/purge").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInitAnonymous().
		Post("/apigw/profiler/purge-path").
		Header("Accept", "application/json").
		FormData("path", "/profiled").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToUpdate")).
		End()

	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{}), 1)
}

func TestApigwProfilerForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()
	hitID := h.pushProfilerHit(routeID, "/profiled")

	h.apiInit().
		Get("/apigw/profiler/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInit().
		Get("/apigw/profiler/route/"+profilerRouteKey("/profiled")).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInit().
		Get("/apigw/profiler/hit/"+hitID).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInit().
		Post(fmt.Sprintf("/apigw/profiler/purge/%d", routeID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToUpdate")).
		End()

	h.apiInit().
		Post("/apigw/profiler/purge").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToSearch")).
		End()

	h.apiInit().
		Post("/apigw/profiler/purge-path").
		Header("Accept", "application/json").
		FormData("path", "/profiled").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToUpdate")).
		End()

	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{}), 1)
}

func TestApigwProfilerRouteNotReadable(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()
	hitID := h.pushProfilerHit(routeID, "/profiled")

	helpers.AllowMe(h, types.ComponentRbacResource(), "apigw-routes.search")
	helpers.DenyMe(h, types.ApigwRouteRbacResource(routeID), "read")

	h.apiInit().
		Get("/apigw/profiler/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()

	h.apiInit().
		Get("/apigw/profiler/route/"+profilerRouteKey("/profiled")).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 0)).
		End()

	h.apiInit().
		Get("/apigw/profiler/hit/"+hitID).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(`$.response`)).
		End()
}

func TestApigwProfilerRead(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()
	hitID := h.pushProfilerHit(routeID, "/profiled")

	helpers.AllowMe(h, types.ComponentRbacResource(), "apigw-routes.search")
	helpers.AllowMe(h, types.ApigwRouteRbacResource(routeID), "read")

	h.apiInit().
		Get("/apigw/profiler/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].path`, "/profiled")).
		End()

	h.apiInit().
		Get("/apigw/profiler/route/"+profilerRouteKey("/profiled")).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		End()

	h.apiInit().
		Get("/apigw/profiler/hit/"+hitID).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.ID`, hitID)).
		Assert(jsonpath.Equal(`$.response.request.Header.Authorization[0]`, "[masked]")).
		Assert(jsonpath.Equal(`$.response.request.Header.Cookie[0]`, "[masked]")).
		Assert(jsonpath.Equal(`$.response.request.Header.Token[0]`, "route-secret")).
		End()

	// masking must not alter the captured request
	hh := apigw.Service().Profiler().Hits(profiler.Sort{Hit: hitID})
	h.a.Equal("Bearer user-jwt", hh["/profiled"][0].R.Header.Get("Authorization"))
}

func TestApigwProfilerPurge(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	var (
		routeID      = id.Next()
		otherRouteID = id.Next()
	)

	h.pushProfilerHit(routeID, "/profiled")
	h.pushProfilerHit(otherRouteID, "/other")

	helpers.AllowMe(h, types.ApigwRouteRbacResource(routeID), "update")

	h.apiInit().
		Post(fmt.Sprintf("/apigw/profiler/purge/%d", routeID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{}), 1)

	helpers.AllowMe(h, types.ComponentRbacResource(), "apigw-routes.search")

	// route path key instead of route ID must not purge all hits
	h.apiInit().
		Post("/apigw/profiler/purge/"+profilerRouteKey("/other")).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.invalidID")).
		End()

	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{}), 1)

	// purging all hits needs update permission on every profiled route
	h.apiInit().
		Post("/apigw/profiler/purge").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("apigw-route.errors.notAllowedToUpdate")).
		End()

	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{}), 1)

	helpers.AllowMe(h, types.ApigwRouteRbacResource(otherRouteID), "update")

	h.apiInit().
		Post("/apigw/profiler/purge").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.Empty(apigw.Service().Profiler().Hits(profiler.Sort{}))
}

type profilerPage struct {
	Response struct {
		Filter struct {
			Next string `json:"next"`
		} `json:"filter"`
		Set []struct {
			ID    string `json:"ID"`
			Path  string `json:"path"`
			Count uint64 `json:"count"`
		} `json:"set"`
	} `json:"response"`
}

func (h helper) profilerAggregation(sort string) (paths []string) {
	req := h.apiInit().
		Get("/apigw/profiler/").
		Header("Accept", "application/json")

	if sort != "" {
		req = req.Query("sort", sort)
	}

	var p profilerPage
	req.Expect(h.t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&p)

	for _, a := range p.Response.Set {
		paths = append(paths, a.Path)
	}

	return
}

// The profiler lists every recorded path in the order asked for, ties by path.
func TestApigwProfilerAggregationListsEveryPath(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()
	helpers.AllowMe(h, types.ComponentRbacResource(), "apigw-routes.search")
	helpers.AllowMe(h, types.ApigwRouteRbacResource(routeID), "read")

	// path-NN gets NN%3+1 hits
	for i := 0; i < 12; i++ {
		for n := 0; n <= i%3; n++ {
			h.pushProfilerHit(routeID, fmt.Sprintf("/path-%02d", i))
		}
	}

	h.a.Equal([]string{
		"/path-02", "/path-05", "/path-08", "/path-11",
		"/path-01", "/path-04", "/path-07", "/path-10",
		"/path-00", "/path-03", "/path-06", "/path-09",
	}, h.profilerAggregation("count DESC"))

	byPath := []string{
		"/path-00", "/path-01", "/path-02", "/path-03", "/path-04", "/path-05",
		"/path-06", "/path-07", "/path-08", "/path-09", "/path-10", "/path-11",
	}

	for n := 0; n < 5; n++ {
		h.a.Equal(byPath, h.profilerAggregation(""), "unsorted list is by path")
	}
}

// A path's requests page newest first through the cursor the server hands back.
func TestApigwProfilerRoutePagesNewestFirst(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()
	helpers.AllowMe(h, types.ComponentRbacResource(), "apigw-routes.search")
	helpers.AllowMe(h, types.ApigwRouteRbacResource(routeID), "read")

	var want []string
	for i := 0; i < 5; i++ {
		want = append([]string{h.pushProfilerHit(routeID, "/paged")}, want...)
	}

	var (
		got    []string
		cursor string
	)

	for n := 0; n < 5; n++ {
		req := h.apiInit().
			Get("/apigw/profiler/route/"+profilerRouteKey("/paged")).
			Header("Accept", "application/json").
			Query("limit", "2").
			Query("sort", "time_start DESC")

		if cursor != "" {
			req = req.Query("before", cursor)
		}

		var p profilerPage
		req.Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&p)

		for _, hit := range p.Response.Set {
			got = append(got, hit.ID)
		}

		if cursor = p.Response.Filter.Next; cursor == "" {
			break
		}
	}

	h.a.Equal(want, got)
}

// Purging a path removes its requests, routed or not, and nothing else.
func TestApigwProfilerPurgePath(t *testing.T) {
	h := newHelper(t)
	h.clearProfiler()

	routeID := id.Next()

	h.pushProfilerHit(routeID, "/purged")
	h.pushProfilerHit(0, "/purged")
	h.pushProfilerHit(routeID, "/kept")
	h.pushProfilerHit(0, "/unrouted")

	purge := func(path, err string) {
		assert := helpers.AssertNoErrors
		if err != "" {
			assert = helpers.AssertError(err)
		}

		h.apiInit().
			Post("/apigw/profiler/purge-path").
			Header("Accept", "application/json").
			FormData("path", path).
			Expect(t).
			Status(http.StatusOK).
			Assert(assert).
			End()
	}

	// unrouted requests on the path take the routes search right
	purge("/unrouted", "apigw-route.errors.notAllowedToSearch")
	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{})["/unrouted"], 1)

	// routed requests take update on their route
	helpers.AllowMe(h, types.ComponentRbacResource(), "apigw-routes.search")
	purge("/purged", "apigw-route.errors.notAllowedToUpdate")
	h.a.Len(apigw.Service().Profiler().Hits(profiler.Sort{})["/purged"], 2)

	helpers.AllowMe(h, types.ApigwRouteRbacResource(routeID), "update")
	purge("/purged", "")

	hits := apigw.Service().Profiler().Hits(profiler.Sort{})
	h.a.Empty(hits["/purged"])
	h.a.Len(hits["/kept"], 1)
	h.a.Len(hits["/unrouted"], 1)
}
