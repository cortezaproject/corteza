package workflows

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/stretchr/testify/require"
)

// TL;DR: a workflow's agentRun step runs the agent as the workflow's run-as
// user, and that user needs the Run permission on the agent, not only Read.
func Test_agent_run_needs_run(t *testing.T) {
	var (
		ctx = bypassRBAC(context.Background())
		req = require.New(t)
	)

	req.NoError(defStore.TruncateUsers(ctx))
	req.NoError(defStore.TruncateRoleMembers(ctx))
	req.NoError(defStore.TruncateRbacRules(ctx))

	loadNewScenario(ctx, t)

	runner, err := defStore.LookupUserByHandle(ctx, "wf-agent-runner")
	req.NoError(err)

	role := &sysTypes.Role{ID: id.Next(), Name: "Agent runners", Handle: fmt.Sprintf("agent_runners_%d", id.Next()), CreatedAt: time.Now()}
	req.NoError(store.CreateRole(ctx, defStore, role))
	req.NoError(store.CreateRoleMember(ctx, defStore, &sysTypes.RoleMember{
		RoleID:   role.ID,
		Resource: fmt.Sprintf("corteza::system:user/%d", runner.ID),
	}))

	ag := &sysTypes.Agent{
		ID:        id.Next(),
		Handle:    fmt.Sprintf("wf_run_access_%d", id.Next()),
		Status:    "active",
		CreatedAt: time.Now(),
		Meta:      sysTypes.AgentMeta{Short: "Workflow run access"},
	}
	req.NoError(store.CreateAgent(ctx, defStore, ag))

	helpers.UpdateRBAC(role.ID)
	helpers.Allow(role, ag.RbacResource(), "read")
	rbac.Global().Reload(ctx)

	run := func() error {
		input := &expr.Vars{}
		req.NoError(input.Set("agentID", expr.Must(expr.NewID(ag.ID))))
		_, _, _, err := execWorkflow(ctx, "agent_runner", types.WorkflowExecParams{Input: input, Wait: true})
		return err
	}

	err = run()
	req.ErrorContains(err, "You're not allowed to run this agent")

	helpers.Allow(role, ag.RbacResource(), "run")
	err = run()
	if err != nil {
		req.NotContains(err.Error(), "Run permission", "with Run the step gets past the check")
	}
}
