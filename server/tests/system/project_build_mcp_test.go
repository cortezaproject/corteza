package system

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/id"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/store"
	sysAgentic "github.com/crusttech/human/server/system/agentic"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// The project build tools stamp the project on what they create, through the
// source handlers themselves, and list only what the project owns.
func TestProjectBuildToolsLinkWhatTheyCreate(t *testing.T) {
	h := newHelper(t)
	ctx := h.secCtx()

	proj := &types.Project{ID: id.Next(), Handle: "build-" + rs(), Status: types.ProjectStatusDraft}
	h.noError(store.CreateProject(context.Background(), service.DefaultStore, proj))

	helpers.AllowMe(h, types.ProjectRbacResource(proj.ID), "read")
	helpers.AllowMe(h, types.ComponentRbacResource(), "agent.create", "agents.search", "chatbot.create", "chatbots.search", "role.create", "roles.search")
	helpers.AllowMe(h, types.AgentRbacResource(0), "read")
	helpers.AllowMe(h, types.ChatbotRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	reg := hmcp.NewRegistry()
	sysAgentic.ProjectBuildHandler(reg, nil)

	pid := fmt.Sprintf("%d", proj.ID)
	call := func(tool string, args map[string]any) map[string]any {
		t.Helper()
		args["projectID"] = pid
		out, err := reg.ExecuteTool(ctx, tool, args)
		h.noError(err)
		res, ok := out.(map[string]any)
		h.a.Truef(ok, "%s returned %T: %v", tool, out, out)
		return res
	}
	idOf := func(res map[string]any, key string) uint64 {
		var v uint64
		_, err := fmt.Sscan(fmt.Sprint(res[key]), &v)
		h.noError(err)
		return v
	}

	agent := call("system_project_agent_create", map[string]any{"handle": "build_agent_" + rs(), "meta": `{"short":"Build agent"}`})
	a, err := store.LookupAgentByID(context.Background(), service.DefaultStore, idOf(agent, "agentID"))
	h.noError(err)
	h.a.Equal(proj.ID, a.ProjectID, "agent")

	bot := call("system_project_chatbot_create", map[string]any{"name": "Build bot", "handle": "build_bot_" + rs()})
	c, err := store.LookupChatbotByID(context.Background(), service.DefaultStore, idOf(bot, "chatbotID"))
	h.noError(err)
	h.a.Equal(proj.ID, c.ProjectID, "chatbot")

	role := call("system_project_role_create", map[string]any{"name": "Build role " + rs()})
	r, err := store.LookupRoleByID(context.Background(), service.DefaultStore, idOf(role, "roleID"))
	h.noError(err)
	h.a.Equal(proj.ID, r.ProjectID, "role")

	// An agent outside the project is neither listed nor reachable.
	other := &types.Agent{ID: id.Next(), Handle: "outside_" + rs(), Meta: types.AgentMeta{Short: "Outside"}}
	h.noError(store.CreateAgent(context.Background(), service.DefaultStore, other))

	list := call("system_project_agent_lookup", map[string]any{})
	agents, _ := list["agents"].([]any)
	h.a.Len(agents, 1)

	_, err = reg.ExecuteTool(ctx, "system_project_agent_lookup", map[string]any{"projectID": pid, "agent": fmt.Sprintf("%d", other.ID)})
	h.a.ErrorContains(err, "does not belong to project")
}
