package workflows

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A workflow run by its trigger is logged as executed, like a manual run.
func Test_workflow_triggered_logged(t *testing.T) {
	var (
		ctx = bypassRBAC(context.Background())
		req = require.New(t)
	)

	req.NoError(defStore.TruncateActionlogs(ctx))
	loadNewScenario(ctx, t)

	wf, err := defStore.LookupAutomationWorkflowByHandle(ctx, "on_role_update")
	req.NoError(err)

	role := &sysTypes.Role{ID: id.Next(), Handle: "triggered"}
	req.NoError(eventBus.WaitFor(ctx, event.RoleAfterUpdate(role, role)))

	executed, _, err := store.SearchActionlogs(ctx, defStore, actionlog.Filter{
		Resource: fmt.Sprintf("corteza::automation:workflow/%d", wf.ID),
		Action:   "execute",
		Limit:    10,
	})
	req.NoError(err)
	req.Len(executed, 1)
	req.Equal("on_role_update executed", executed[0].Description)
}
