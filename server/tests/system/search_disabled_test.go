package system

import (
	"context"
	"net/http"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest-jsonpath"
)

// A workflow, TAQ or chatbot that is switched off is found like any other,
// and says that it is off.
func TestSearchFindsDisabledAutomationsAndSaysSo(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()

	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflows.search", "ng-automations.search")
	helpers.AllowMe(h, automationTypes.WorkflowRbacResource(0), "read")
	helpers.AllowMe(h, automationTypes.NgAutomationRbacResource(0), "read")
	helpers.AllowMe(h, types.ComponentRbacResource(), "chatbots.search")
	helpers.AllowMe(h, types.ChatbotRbacResource(0), "read")

	word := "Dunnock" + rs()
	now := time.Now()
	for _, on := range []bool{true, false} {
		state := map[bool]string{true: "on", false: "off"}[on]
		h.a.NoError(store.CreateAutomationWorkflow(ctx, service.DefaultStore, &automationTypes.Workflow{
			ID: id.Next(), Handle: "wf_" + state + "_" + rs(), Enabled: on, CreatedAt: now,
			Meta: &automationTypes.WorkflowMeta{Name: word + " workflow " + state},
		}))
		h.a.NoError(store.CreateAutomationNgAutomation(ctx, service.DefaultStore, &automationTypes.NgAutomation{
			ID: id.Next(), Handle: "taq_" + state + "_" + rs(), Enabled: on, CreatedAt: now,
			Meta: &automationTypes.NgAutomationMeta{Short: word + " taq " + state},
		}))
		h.a.NoError(store.CreateChatbot(ctx, service.DefaultStore, &types.Chatbot{
			ID: id.Next(), Handle: "bot_" + state + "_" + rs(), Enabled: on, CreatedAt: now,
			Name: word + " chatbot " + state,
		}))
	}

	for _, kind := range []string{"workflow", "taq", "chatbot"} {
		h.apiInit().
			Get("/search/").
			Query("query", word).
			Query("kinds", kind).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len(`$.response.set`, 2)).
			Assert(jsonpath.Len(`$.response.set[?(@.disabled==true)]`, 1)).
			Assert(jsonpath.Contains(`$.response.set[?(@.disabled==true)].name`, word+" "+kind+" off")).
			End()
	}
}
