package system

import (
	"context"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A workflow an API import writes to run as somebody other than the caller
// needs impersonate on them, as saving it by hand does
func TestBundleImportWorkflowRunAs(t *testing.T) {
	h := newHelper(t)
	h.grantImports()
	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflow.create")

	bot := &types.User{ID: id.Next(), Email: "wf-bot@example.com", Handle: "wf_bot", CreatedAt: time.Now()}
	h.noError(store.CreateUser(context.Background(), service.DefaultStore, bot))

	const file = `
workflow:
  - handle: bot_wf
    enabled: true
    runAs: wf-bot@example.com
    meta: { name: Runs as the bot }
    steps:
      - { id: 1, kind: termination }
`
	sessionID := h.bundleImportUpload(file, "bot-wf.yaml")
	plan := h.bundleImportPlan(sessionID, nil)
	h.a.NotEmpty(plan.Refusals)
	h.a.Contains(plan.Refusals[0], "impersonate")

	helpers.AllowMe(h, bot.RbacResource(), "impersonate")
	plan = h.bundleImportPlan(sessionID, nil)
	h.a.Empty(plan.Refusals)
	h.a.Equal([]string{"create workflow bot_wf"}, plan.lines())

	// running as the caller asks for nothing more
	const mine = `
workflow:
  - handle: my_wf
    enabled: true
    meta: { name: Runs as whoever triggers it }
    steps:
      - { id: 1, kind: termination }
`
	sessionID = h.bundleImportUpload(mine, "my-wf.yaml")
	plan = h.bundleImportPlan(sessionID, nil)
	h.a.Empty(plan.Refusals)
}
