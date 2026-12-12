package profiler

import (
	"net/http"
	"sync"
	"time"

	h "github.com/crusttech/human/server/pkg/http"
)

// MaxHits is how many recorded requests the profiler keeps, on all paths
// together; pushing past it drops the oldest
const MaxHits = 1000

type (
	Profiler struct {
		mux sync.RWMutex
		l   Hits

		// every kept hit, oldest first
		order []*Hit
	}
)

func New() *Profiler {
	return &Profiler{l: make(Hits)}
}

func (p *Profiler) Hit(r *h.Request) (h *Hit) {
	var (
		n = time.Now()
	)

	h = &Hit{"", http.StatusOK, 0, r, &n, nil, nil}
	h.generateID()

	return
}

func (p *Profiler) Push(h *Hit) (id string) {
	p.mux.Lock()
	defer p.mux.Unlock()

	if h.Tf == nil {
		n := time.Now()
		d := n.Sub(*h.Ts)

		h.Tf = &n
		h.D = &d
	}

	h.generateID()

	id = p.id(h.R)
	p.l[id] = append(p.l[id], h)
	p.order = append(p.order, h)

	if len(p.order) > MaxHits {
		p.dropOldest()
	}

	return
}

// dropOldest removes the hit pushed first; it is also the first on its path
func (p *Profiler) dropOldest() {
	old := p.order[0]
	p.order[0] = nil
	p.order = p.order[1:]

	k := p.id(old.R)
	if len(p.l[k]) <= 1 {
		delete(p.l, k)
		return
	}

	p.l[k][0] = nil
	p.l[k] = p.l[k][1:]
}

func (p *Profiler) Hits(s Sort) Hits {
	p.mux.RLock()
	defer p.mux.RUnlock()

	ll := p.l.Filter(func(k string, v *Hit) bool {
		var b bool = true

		if s.Path != "" && v.R.URL.Path != s.Path {
			b = false
		}

		if s.Hit != "" && v.ID != s.Hit {
			b = false
		}

		return b
	})

	return ll
}

func (p *Profiler) Purge(f *PurgeFilter) {
	p.mux.Lock()
	defer p.mux.Unlock()

	switch {
	case f.Path != "":
		delete(p.l, f.Path)
	case f.RouteID != 0:
		p.l = p.l.Filter(func(k string, v *Hit) bool {
			return v.Route != f.RouteID
		})
	default:
		p.l = make(Hits, 0)
		p.order = nil
		return
	}

	kept := make([]*Hit, 0, len(p.order))
	for _, h := range p.order {
		if f.Path != "" && p.id(h.R) != f.Path || f.Path == "" && h.Route != f.RouteID {
			kept = append(kept, h)
		}
	}

	p.order = kept
}

func (p *Profiler) id(r *h.Request) string {
	return r.URL.Path
}
