package workflows

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	cmpEvent "github.com/crusttech/human/server/compose/service/event"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A triggered workflow that fails says which workflow, step and event it
// failed on; an error step's message is left as written.
func Test_workflow_trigger_errors(t *testing.T) {
	var (
		ctx = bypassRBAC(context.Background())

		setup = func(t *testing.T, handle string, wf *types.Workflow) func() error {
			req := require.New(t)

			wf.Handle = handle
			wf.Enabled = true
			if wf.Meta == nil {
				wf.Meta = &types.WorkflowMeta{Name: handle}
			}

			wf, err := service.DefaultWorkflow.Create(ctx, wf)
			req.NoError(err)
			req.Empty(wf.Issues)

			_, err = service.DefaultTrigger.Create(ctx, &types.Trigger{
				WorkflowID:   wf.ID,
				Enabled:      true,
				ResourceType: "compose:record",
				EventType:    "beforeCreate",
				StepID:       1,
				Constraints:  types.TriggerConstraintSet{{Name: "module", Op: "=", Values: []string{handle}}},
			})
			req.NoError(err)

			return func() error {
				ns := &cmpTypes.Namespace{ID: id.Next(), Slug: "crm"}
				m := &cmpTypes.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: handle}
				r := &cmpTypes.Record{ModuleID: m.ID, NamespaceID: ns.ID}
				return eventBus.WaitFor(ctx, cmpEvent.RecordBeforeCreate(r, nil, m, ns, nil, nil, nil, ""))
			}
		}
	)

	cleanup(t)

	t.Run("a failing step", func(t *testing.T) {
		save := setup(t, "failing_step", &types.Workflow{
			Meta: &types.WorkflowMeta{Name: "Update last contact date"},
			Steps: types.WorkflowStepSet{{
				ID:        1,
				Kind:      types.WorkflowStepKindExpressions,
				Meta:      types.WorkflowStepMeta{Name: "Lookup account"},
				Arguments: []*types.Expr{{Target: "a", Expr: `account.missing`, Type: "Any"}},
			}},
		})

		err := save()
		require.Error(t, err)
		require.Regexp(t, `^workflow "Update last contact date" failed at step "Lookup account" before a record was created: .+`, err.Error())
		require.NotContains(t, err.Error(), "execution failed")
	})

	t.Run("a step without a name", func(t *testing.T) {
		save := setup(t, "unnamed_step", &types.Workflow{
			Steps: types.WorkflowStepSet{{
				ID:        1,
				Kind:      types.WorkflowStepKindExpressions,
				Arguments: []*types.Expr{{Target: "a", Expr: `account.missing`, Type: "Any"}},
			}},
		})

		err := save()
		require.Error(t, err)
		require.Regexp(t, `^workflow "unnamed_step" failed at step 1 \(expressions\) before a record was created: .+`, err.Error())
	})

	t.Run("a failure before the first step", func(t *testing.T) {
		req := require.New(t)

		runner := &sysTypes.User{ID: id.Next(), Handle: "trigger-errors-runner", Email: "trigger-errors-runner@test.local", CreatedAt: time.Now()}
		req.NoError(defStore.CreateUser(ctx, runner))

		save := setup(t, "suspended_runner", &types.Workflow{
			RunAs: runner.ID,
			Steps: types.WorkflowStepSet{{
				ID:        1,
				Kind:      types.WorkflowStepKindExpressions,
				Arguments: []*types.Expr{{Target: "a", Expr: "1", Type: "Integer"}},
			}},
		})

		now := time.Now()
		runner.SuspendedAt = &now
		req.NoError(defStore.UpdateUser(ctx, runner))

		err := save()
		req.Error(err)
		req.Regexp(`^workflow "suspended_runner" failed before a record was created: run-as user \d+ is suspended or deleted$`, err.Error())
	})

	t.Run("an error step", func(t *testing.T) {
		save := setup(t, "error_step", &types.Workflow{
			Steps: types.WorkflowStepSet{{
				ID:        1,
				Kind:      types.WorkflowStepKindError,
				Arguments: []*types.Expr{{Target: "message", Expr: `"Order is not ready"`, Type: "String"}},
			}},
		})

		err := save()
		require.Error(t, err)
		require.Equal(t, "Order is not ready", err.Error())
	})
}
