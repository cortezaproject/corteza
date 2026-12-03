// Package weblink names what a link into the webapp points at, as the person
// asking may see it.
//
// Each component registers how to look up its own kinds (compose its
// namespaces, pages and records; system its projects, people and rooms), so
// the lookups run through that component's services, under the caller's
// identity and its access checks.
package weblink

import (
	"context"
	"sync"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/weburl"
)

type (
	// Preview is a link as the asker sees it. Kind is empty for a link that is
	// not to anything in @Human. A link to something the asker may not read,
	// or that does not exist, has its Kind and nothing else.
	Preview struct {
		URL      string `json:"url"`
		Kind     string `json:"kind,omitempty"`
		Readable bool   `json:"readable"`
		// Label is the thing's name; Context where it lives (a record's
		// module, a page's namespace).
		Label   string `json:"label,omitempty"`
		Context string `json:"context,omitempty"`
		// Status is the state the thing is in (a record's status field), for
		// kinds that have one; StatusStyle the colours its option sets, when
		// it sets any.
		Status      string `json:"status,omitempty"`
		StatusStyle *Style `json:"statusStyle,omitempty"`
	}

	// Style is the colours a status is drawn in.
	Style struct {
		BackgroundColor string `json:"backgroundColor,omitempty"`
		TextColor       string `json:"textColor,omitempty"`
	}

	// Lookup gives the label and context of what ref points at, or an error
	// when the caller in ctx may not read it or it is not there.
	Lookup func(ctx context.Context, ref weburl.Ref) (label, context string, err error)

	// StatusLookup gives the status of what ref points at, once Lookup has
	// named it, and the colours it is drawn in; "" when it has none.
	StatusLookup func(ctx context.Context, ref weburl.Ref) (string, *Style)
)

var (
	mux      sync.RWMutex
	lookups  = map[string]Lookup{}
	statuses = map[string]StatusLookup{}
)

// RegisterStatus sets how the status of a link of kind is looked up.
func RegisterStatus(kind string, fn StatusLookup) {
	mux.Lock()
	defer mux.Unlock()
	statuses[kind] = fn
}

// Register sets how links of kind are looked up.
func Register(kind string, fn Lookup) {
	mux.Lock()
	defer mux.Unlock()
	lookups[kind] = fn
}

// Resolve is link as the caller in ctx sees it.
func Resolve(ctx context.Context, link string) (p Preview) {
	p.URL = link

	ref, ok := weburl.Parse(link)
	if !ok {
		return
	}

	mux.RLock()
	fn, status := lookups[ref.Kind], statuses[ref.Kind]
	mux.RUnlock()
	if fn == nil {
		return
	}

	p.Kind = ref.Kind
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return
	}
	defer func() {
		if recover() != nil {
			p = Preview{URL: link, Kind: ref.Kind}
		}
	}()

	label, where, err := fn(ctx, ref)
	if err != nil {
		return
	}
	p.Readable, p.Label, p.Context = true, label, where
	if status != nil {
		p.Status, p.StatusStyle = status(ctx, ref)
	}
	return
}

// ResolveAll is each link as the caller in ctx sees it, in order, each
// distinct link looked up once.
func ResolveAll(ctx context.Context, links []string) []Preview {
	out := make([]Preview, 0, len(links))
	named := map[string]Preview{}
	for _, link := range links {
		p, ok := named[link]
		if !ok {
			p = Resolve(ctx, link)
			named[link] = p
		}
		out = append(out, p)
	}
	return out
}
