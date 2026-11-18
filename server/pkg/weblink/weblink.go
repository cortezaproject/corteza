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
	}

	// Lookup gives the label and context of what ref points at, or an error
	// when the caller in ctx may not read it or it is not there.
	Lookup func(ctx context.Context, ref weburl.Ref) (label, context string, err error)
)

var (
	mux     sync.RWMutex
	lookups = map[string]Lookup{}
)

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
	fn := lookups[ref.Kind]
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
	return
}
