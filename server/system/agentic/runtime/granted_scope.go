package runtime

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	herrors "github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/types"
)

// goneScopeNote ends a prompt's namespace list when none of the namespaces an
// agent was granted can be reached.
const goneScopeNote = "None of the namespaces this agent was granted can be reached, so its compose tools reach nothing. " +
	"If a question needs them, tell the person that this agent's access names namespaces that no longer exist " +
	"or that they cannot read, and that only the agent's administrator can change it. Do not look for other namespaces.\n"

// unreachableNamespaceLine is a granted namespace the lookup did not return,
// in the prompt's namespace list.
func unreachableNamespaceLine(id uint64, err error) string {
	why := "cannot be read by the person using this agent"
	if herrors.IsNotFound(err) {
		why = "no longer exists"
	}
	return fmt.Sprintf("\n- namespace id=%q %s: nothing in it can be reached\n", strconv.FormatUint(id, 10), why)
}

// grantedNamespaces is the namespaces a call to tool may reach when the
// agent's scope or its grant for tool names any: both when both do, so only
// the namespaces in each. Nil means neither narrows the tool.
func grantedNamespaces(agent *types.Agent, tool string) []uint64 {
	ids := func(aa []types.AgentAccessAllow) []uint64 {
		var out []uint64
		for _, a := range aa {
			if a.NamespaceID != 0 && !slices.Contains(out, a.NamespaceID) {
				out = append(out, a.NamespaceID)
			}
		}
		return out
	}

	var grant []uint64
	for _, t := range agent.Access.Tools {
		if t.Name == tool {
			grant = ids(t.Allow)
			break
		}
	}
	scope := ids(agent.Access.Allow)

	switch {
	case len(scope) == 0:
		return grant
	case len(grant) == 0:
		return scope
	}
	var both []uint64
	for _, id := range grant {
		if slices.Contains(scope, id) {
			both = append(both, id)
		}
	}
	if both == nil {
		both = []uint64{}
	}
	return both
}

// scopedNotFound is a "namespace not found" for a tool its grant narrows: it
// names the namespaces the grant reaches rather than every one the person
// can read, which the call could not use anyway.
func scopedNotFound(ctx context.Context, resolver NsModResolver, ref string, granted []uint64) error {
	var reach []string
	for _, id := range granted {
		ns, err := resolver.LookupNamespace(ctx, id)
		if err != nil {
			continue
		}
		reach = append(reach, fmt.Sprintf("%s (id %d)", ns.Handle, ns.ID))
	}
	if len(reach) == 0 {
		return toolkit.WithCode(fmt.Errorf(
			"namespace %q not found, and none of the namespaces this agent was granted exist or can be read; "+
				"tell the person this agent's access needs updating by its administrator, and do not look for other namespaces", ref),
			toolkit.CodeNotFound, "")
	}
	return toolkit.WithCode(fmt.Errorf("namespace %q not found. This agent may use only: %s", ref, strings.Join(reach, ", ")),
		toolkit.CodeNotFound, "")
}

// isNotFound says whether err is a tool error coded not found.
func isNotFound(err error) bool {
	var coded interface{ ToolErrorCode() string }
	return errors.As(err, &coded) && coded.ToolErrorCode() == toolkit.CodeNotFound
}
