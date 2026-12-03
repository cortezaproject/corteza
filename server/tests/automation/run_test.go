package automation

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// The runs log lists a workflow's runs to whoever manages its sessions, a
// TAQ's to whoever manages its executions, script runs to whoever searches
// scripts, and a gone automation's runs to whoever manages every one
func TestRunList_perAutomationManage(t *testing.T) {
	var (
		h   = newHelper(t)
		ctx = context.Background()
		s   = service.DefaultStore
		now = time.Now().UTC()
	)

	h.noError(store.TruncateAutomationSessions(ctx, s))
	h.noError(store.TruncateAutomationNgExecutions(ctx, s))
	h.noError(store.TruncateAutomationScriptRuns(ctx, s))

	mineWf, theirsWf := h.repoMakeWorkflow(), h.repoMakeWorkflow()
	mineTaq := &types.NgAutomation{ID: id.Next(), Handle: "taq_" + rs(), CreatedAt: now}
	theirsTaq := &types.NgAutomation{ID: id.Next(), Handle: "taq_" + rs(), CreatedAt: now}
	h.noError(store.CreateAutomationNgAutomation(ctx, s, mineTaq, theirsTaq))

	mineSes := h.repoMakeSession(mineWf)
	theirsSes := h.repoMakeSession(theirsWf)
	goneSes := h.repoMakeSession(&types.Workflow{ID: id.Next()})

	mineExe := &types.NgExecution{ID: id.Next(), AutomationID: mineTaq.ID, Status: "failed", Error: "boom", CreatedAt: now}
	theirsExe := &types.NgExecution{ID: id.Next(), AutomationID: theirsTaq.ID, Status: "failed", Error: "secret", CreatedAt: now}
	h.noError(store.CreateAutomationNgExecution(ctx, s, mineExe, theirsExe))

	script := &types.ScriptRun{ID: id.Next(), Script: "/server-scripts/x.js", Kind: types.ScriptRunManual, Status: types.ScriptRunFailed, CreatedAt: now}
	h.noError(store.CreateAutomationScriptRun(ctx, s, script))

	helpers.AllowMe(h, types.ComponentRbacResource(), "sessions.search")
	helpers.AllowMe(h, mineWf.RbacResource(), "sessions.manage")
	helpers.DenyMe(h, theirsWf.RbacResource(), "sessions.manage")
	helpers.AllowMe(h, mineTaq.RbacResource(), "executions.manage")

	runIDs := func() map[string]bool {
		var payload struct {
			Response struct {
				Filter struct {
					Total uint `json:"total"`
				} `json:"filter"`
				Set []struct {
					RunID string `json:"runID"`
				} `json:"set"`
			} `json:"response"`
		}

		h.apiInit().
			Get("/runs/").
			Query("incTotal", "true").
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&payload)

		out := map[string]bool{}
		for _, r := range payload.Response.Set {
			out[r.RunID] = true
		}
		h.a.Len(out, int(payload.Response.Filter.Total), "the total counts only the runs listed")
		return out
	}

	h.a.Equal(map[string]bool{
		fmt.Sprint(mineSes.ID): true,
		fmt.Sprint(mineExe.ID): true,
	}, runIDs())

	h.apiInit().
		Get(fmt.Sprintf("/runs/%d", theirsExe.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("not found")).
		End()

	// sessions.manage on every workflow reaches the gone workflow's run but not
	// the denied one's; script search reaches the script run
	helpers.AllowMe(h, types.WorkflowRbacResource(0), "sessions.manage")
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "corredor-scripts.search")

	h.a.Equal(map[string]bool{
		fmt.Sprint(mineSes.ID): true,
		fmt.Sprint(mineExe.ID): true,
		fmt.Sprint(goneSes.ID): true,
		fmt.Sprint(script.ID):  true,
	}, runIDs())

	h.apiInit().
		Get(fmt.Sprintf("/runs/%d", mineExe.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.error`, "boom")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/runs/%d", theirsSes.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("not found")).
		End()
}
