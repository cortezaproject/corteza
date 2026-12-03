package system

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// An import over the API puts the workflows it wrote on the running server:
// an enabled trigger is on the event bus once the import has been applied.
func TestBundleImportRegistersWorkflowTriggers(t *testing.T) {
	h := newHelper(t)
	h.grantImports()
	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflow.create")

	handlers := func() int {
		return reflect.ValueOf(eventbus.Service().Debug()).Len()
	}

	const file = `
workflow:
  - handle: registered_wf
    enabled: true
    meta: { name: Registered on import }
    steps:
      - { id: 1, kind: termination }
trigger:
  - workflowID: registered_wf
    enabled: true
    stepID: 1
    resourceType: corteza::system:user
    eventType: afterCreate
`
	sessionID := h.bundleImportUpload(file, "registered.yaml")
	plan := h.bundleImportPlan(sessionID, nil)
	h.a.Empty(plan.Refusals)

	before := handlers()
	h.bundleImportCall(http.MethodPost, "/import/"+sessionID+"/apply", nil, "", "")
	h.a.Equal(before+1, handlers(), "the imported workflow's trigger is registered")
}

// The same holds for a TAQ the import wrote
func TestBundleImportRegistersTAQTriggers(t *testing.T) {
	h := newHelper(t)
	h.grantImports()
	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "ng-automation.create")

	bot := &types.User{ID: id.Next(), Email: "register-bot@example.com", Handle: "register_bot", CreatedAt: time.Now()}
	h.noError(store.CreateUser(context.Background(), service.DefaultStore, bot))
	helpers.AllowMe(h, bot.RbacResource(), "impersonate")

	handlers := func() int {
		return reflect.ValueOf(eventbus.Service().Debug()).Len()
	}

	const file = `
taqs:
  registered_taq:
    enabled: true
    runAs: register-bot@example.com
    meta: { short: Registered on import }
    triggers: [{ handle: on_user, resourceType: "system:user", eventType: afterCreate, enabled: true }]
    steps:
      - { stepID: 1, handle: done, kind: termination, ref: termination }
`
	sessionID := h.bundleImportUpload(file, "registered-taq.yaml")
	plan := h.bundleImportPlan(sessionID, nil)
	h.a.Empty(plan.Refusals)

	before := handlers()
	h.bundleImportCall(http.MethodPost, "/import/"+sessionID+"/apply", nil, "", "")
	h.a.Equal(before+1, handlers(), "the imported TAQ's trigger is registered")
}
