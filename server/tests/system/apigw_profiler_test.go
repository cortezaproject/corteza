package system

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cortezaproject/corteza/server/pkg/apigw"
	"github.com/cortezaproject/corteza/server/pkg/apigw/profiler"
	pkgHttp "github.com/cortezaproject/corteza/server/pkg/http"
	"github.com/cortezaproject/corteza/server/pkg/id"
	"github.com/cortezaproject/corteza/server/system/types"
	"github.com/cortezaproject/corteza/server/tests/helpers"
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
