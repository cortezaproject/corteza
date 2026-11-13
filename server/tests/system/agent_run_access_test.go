package system

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// TL;DR: reading an agent is not enough to chat with it; the Run permission is
func TestAgentExecNeedsRun(t *testing.T) {
	h := newHelper(t)

	ag := &types.Agent{
		ID:        id.Next(),
		Handle:    fmt.Sprintf("run_access_%d", id.Next()),
		Status:    "active",
		CreatedAt: time.Now(),
		Meta:      types.AgentMeta{Short: "Run access"},
	}
	h.noError(store.CreateAgent(context.Background(), service.DefaultStore, ag))
	helpers.AllowMe(h, ag.RbacResource(), "read")

	h.apiInit().
		Post(fmt.Sprintf("/agents/%d/exec", ag.ID)).
		Header("Accept", "application/json").
		JSON(`{"input":"hi"}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("You're not allowed to run this agent. Ask an administrator for the Run permission on it.")).
		End()

	helpers.AllowMe(h, ag.RbacResource(), "run")
	rsp := h.apiInit().
		Post(fmt.Sprintf("/agents/%d/exec", ag.ID)).
		Header("Accept", "application/json").
		JSON(`{"input":"hi"}`).
		Expect(t).
		End()
	body, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)
	h.a.NotContains(string(body), "Run permission", "with Run the call gets past the check")
}
