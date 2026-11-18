package service

import (
	"context"

	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/system/types"
)

// Links names the @Human links messages hold, each as the caller may see it:
// a link to something they may not read, or that is not there, carries only
// its kind. Nothing is recorded: naming a link reads only what the caller
// could open themselves.
func (svc *chat) Links(ctx context.Context, links []string) ([]weblink.Preview, error) {
	if _, err := svc.caller(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	if len(links) > types.ChatMaxLinks {
		return nil, ChatErrTooManyLinks()
	}

	out := make([]weblink.Preview, 0, len(links))
	named := map[string]weblink.Preview{}
	for _, link := range links {
		p, ok := named[link]
		if !ok {
			p = weblink.Resolve(ctx, link)
			named[link] = p
		}
		out = append(out, p)
	}
	return out, nil
}
