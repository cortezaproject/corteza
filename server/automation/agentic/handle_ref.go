package agentic

import (
	"context"
	"fmt"

	autoService "github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
)

// callerProject is the project an MCP call works in: a project tool's, else
// a project agent's, else none
func callerProject(ctx context.Context) uint64 {
	if p := projectlink.From(ctx); p != 0 {
		return p
	}
	return projectlink.Caller(ctx)
}

// pickByHandle picks the resource a call means by handle out of every one
// answering to it (see autoService.PickByHandle)
func pickByHandle[T any](ctx context.Context, set []T, projectOf func(T) uint64, kind, ref string) (out T, err error) {
	out, n := autoService.PickByHandle(set, projectOf, callerProject(ctx))
	switch {
	case n == 0:
		err = toolkit.NotFoundf("%s %q not found", kind, ref)
	case n > 1:
		err = toolkit.WithCode(
			fmt.Errorf("%s handle %q matches more than one %s", kind, ref, kind),
			toolkit.CodeConflict,
			fmt.Sprintf("name the %s by its ID", kind),
		)
	}
	return
}
