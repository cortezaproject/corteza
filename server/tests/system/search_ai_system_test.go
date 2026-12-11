package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest-jsonpath"
)

func TestSearchFindsAiSystemByItsName(t *testing.T) {
	h := newHelper(t)

	helpers.AllowMe(h, types.ComponentRbacResource(), "project-ai-systems.search")
	helpers.AllowMe(h, types.ProjectAiSystemRbacResource(0), "read")

	project := &types.Project{ID: id.Next(), Handle: "ai_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	h.a.NoError(store.CreateProject(context.Background(), service.DefaultStore, project))

	res := &types.ProjectAiSystem{
		ID:        id.Next(),
		ProjectID: project.ID,
		Handle:    "h_" + rs(),
		Meta:      types.ProjectAiSystemMeta{Short: "Spotlight scoring " + rs()},
		CreatedAt: time.Now(),
	}
	h.a.NoError(store.CreateProjectAiSystem(context.Background(), service.DefaultStore, res))

	h.apiInit().
		Get("/search/").
		Query("query", res.Meta.Short).
		Query("kinds", "aiSystem").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].name`, res.Meta.Short)).
		Assert(jsonpath.Equal(`$.response.set[0].link`, fmt.Sprintf("/projects/%d/govern/aiSystems?panel=%d", res.ProjectID, res.ID))).
		End()
}
