package profiler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	h "github.com/crusttech/human/server/pkg/http"
	"github.com/stretchr/testify/require"
)

const (
	day = time.Hour * 24
)

func Test_ApigwProfiler_newHit(t *testing.T) {
	var (
		p   = New()
		req = require.New(t)

		rr, err = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		hit     = p.Hit(rr)
	)

	req.NoError(err)
	req.Equal(hit.Status, http.StatusOK)
	req.NotNil(hit.Ts)
	req.NotNil(hit.ID)
}

func Test_ApigwProfiler_push(t *testing.T) {
	var (
		p       = New()
		req     = require.New(t)
		rr, err = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))

		hit = p.Hit(rr)
		id  = p.Push(hit)
	)

	_, found := p.l[id]

	req.NoError(err)
	req.NotEmpty(id)
	req.Len(p.l, 1)
	req.True(found)
}

func Test_ApigwProfiler_filterPath(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		now   = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)
		then  = now.Add(-1 * day)
		later = now.Add(day)

		hr, _  = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		hr2, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", strings.NewReader(`foo`)))
		hr3, _ = h.NewRequest(httptest.NewRequest("GET", "/baz", strings.NewReader(`foo`)))
	)

	pp.Push(&Hit{R: hr, Ts: &then})
	pp.Push(&Hit{R: hr, Ts: &then})
	pp.Push(&Hit{R: hr2, Ts: &now})
	pp.Push(&Hit{R: hr3, Ts: &later})

	list := pp.Hits(Sort{
		Path: hr3.RequestURI,
	})

	_, found := list[hr3.RequestURI]

	req.True(found)
	req.Len(list[hr3.RequestURI], 1)
}

func Test_ApigwProfiler_filterHit(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		now   = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)
		then  = now.Add(-1 * day)
		later = now.Add(day)

		hr, _  = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		hr2, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", strings.NewReader(`foo`)))
		hr3, _ = h.NewRequest(httptest.NewRequest("GET", "/baz", strings.NewReader(`foo`)))
	)

	pp.Push(&Hit{R: hr, Ts: &then})
	pp.Push(&Hit{R: hr, Ts: &now})
	pp.Push(&Hit{R: hr2, Ts: &now})
	pp.Push(&Hit{R: hr2, Ts: &later})
	pp.Push(&Hit{R: hr2, Ts: &later})

	h := pp.Hit(hr3)
	h.Ts = &later

	id := pp.Push(h)

	list := pp.Hits(Sort{
		Hit: h.ID,
	})

	_, found := list[id]

	req.True(found)
	req.Len(list[id], 1)
}

func Test_ApigwProfiler_purgeAll(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		now   = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)
		then  = now.Add(-1 * day)
		later = now.Add(day)

		hr, _  = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		hr2, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", strings.NewReader(`foo`)))
	)

	pp.Push(&Hit{R: hr, Ts: &then})
	pp.Push(&Hit{R: hr, Ts: &now})
	pp.Push(&Hit{R: hr2, Ts: &now})
	pp.Push(&Hit{R: hr2, Ts: &later})
	pp.Push(&Hit{R: hr2, Ts: &later})

	req.Len(pp.l, 2)
	pp.Purge(&PurgeFilter{})
	req.Len(pp.l, 0)
}

func Test_ApigwProfiler_purgeRoute(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		now   = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)
		then  = now.Add(-1 * day)
		later = now.Add(day)

		hr, _  = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		hr2, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", strings.NewReader(`foo`)))
	)

	pp.Push(&Hit{Route: 1, R: hr, Ts: &then})
	pp.Push(&Hit{Route: 1, R: hr, Ts: &now})
	pp.Push(&Hit{Route: 2, R: hr2, Ts: &now})
	pp.Push(&Hit{Route: 2, R: hr2, Ts: &later})
	pp.Push(&Hit{Route: 2, R: hr2, Ts: &later})

	req.Len(pp.l, 2)

	pp.Purge(&PurgeFilter{RouteID: 2})

	req.Len(pp.l, 1)
}

func Test_ApigwProfiler_keepsLatest(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		start = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)

		foo, _ = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		bar, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", nil))

		total = func() (n int) {
			for _, hh := range pp.Hits(Sort{}) {
				n += len(hh)
			}
			return
		}
	)

	// the oldest hit is the only one on /foo, the rest are on /bar
	ts := start
	pp.Push(&Hit{R: foo, Ts: &ts})

	for i := 1; i < MaxHits; i++ {
		ts := start.Add(time.Duration(i) * time.Second)
		pp.Push(&Hit{R: bar, Ts: &ts})
	}

	req.Equal(MaxHits, total())

	last := start.Add(time.Duration(MaxHits) * time.Second)
	pp.Push(&Hit{R: bar, Ts: &last})

	list := pp.Hits(Sort{})
	req.Equal(MaxHits, total())
	req.NotContains(list, "/foo")
	req.Equal(start.Add(time.Second), *list["/bar"][0].Ts)
	req.Equal(last, *list["/bar"][MaxHits-1].Ts)
}

func Test_ApigwProfiler_keepsLatestAfterPurge(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		ts     = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)
		foo, _ = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		bar, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", nil))
	)

	pp.Push(&Hit{Route: 1, R: foo, Ts: &ts})
	pp.Push(&Hit{Route: 2, R: bar, Ts: &ts})
	pp.Purge(&PurgeFilter{RouteID: 1})

	for i := 0; i < MaxHits; i++ {
		pp.Push(&Hit{Route: 2, R: bar, Ts: &ts})
	}

	list := pp.Hits(Sort{})
	req.NotContains(list, "/foo")
	req.Len(list["/bar"], MaxHits)
}

func Test_ApigwProfiler_purgePath(t *testing.T) {
	var (
		pp  = New()
		req = require.New(t)

		now = time.Date(2022, time.March, 1, 1, 1, 1, 0, time.UTC)

		hr, _  = h.NewRequest(httptest.NewRequest("POST", "/foo", strings.NewReader(`foo`)))
		hr2, _ = h.NewRequest(httptest.NewRequest("GET", "/bar", strings.NewReader(`foo`)))
	)

	pp.Push(&Hit{Route: 1, R: hr, Ts: &now})
	pp.Push(&Hit{Route: 0, R: hr, Ts: &now})
	pp.Push(&Hit{Route: 1, R: hr2, Ts: &now})

	pp.Purge(&PurgeFilter{Path: "/foo"})

	req.Len(pp.l, 1)
	req.Len(pp.l["/bar"], 1)
	req.Len(pp.order, 1)
}
