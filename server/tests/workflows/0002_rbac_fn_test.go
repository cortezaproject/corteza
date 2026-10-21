package workflows

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

func Test0002_rbac_fn(t *testing.T) {
	var (
		ctx = bypassRBAC(context.Background())
		req = require.New(t)
	)

	loadScenario(ctx, t)

	// Boot already grants what the shipped system agents need.
	before := len(rbac.Global().Rules())

	testers, err := store.LookupRoleByHandle(ctx, defStore, "testers")
	req.NoError(err)
	req.NotContains(rbac.Global().Rules(), rbac.AllowRule(testers.ID, testers.RbacResource(), "read"))

	var (
		aux = struct {
			CanCurrentRead string
			CanOtherRead   string
		}{}
		vars, _ = mustExecWorkflow(ctx, t, "check-and-grant", types.WorkflowExecParams{})
	)

	req.NoError(vars.Decode(&aux))
	req.Equal("y", aux.CanCurrentRead)
	req.Equal("n", aux.CanOtherRead)
	req.Len(rbac.Global().Rules(), before+1)
	req.Contains(rbac.Global().Rules(), rbac.AllowRule(testers.ID, testers.RbacResource(), "read"))
}
