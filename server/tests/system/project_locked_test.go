package system

import (
	"context"
	"fmt"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A write refused on a published version names the open draft of its chain,
// where the change is made, with the draft's namespace; a chain with no open
// draft says so.
func TestProjectLockedNamesTheOpenDraft(t *testing.T) {
	ctx, s := context.Background(), service.DefaultStore

	ns := &composeTypes.Namespace{ID: id.Next(), Slug: "desk_" + rs() + "-rev1", Name: "Desk", CreatedAt: time.Now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, ns))

	root := &types.Project{ID: id.Next(), Handle: "lk_" + rs(), Status: types.ProjectStatusActive, CreatedAt: time.Now()}
	draft := &types.Project{ID: id.Next(), ProjectID: root.ID, Revision: 1, Handle: root.Handle + "_rev1", Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	draft.Config.NamespaceID = ns.ID
	alone := &types.Project{ID: id.Next(), Handle: "lk_" + rs(), Status: types.ProjectStatusActive, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProject(ctx, s, root, draft, alone))

	err := service.ProjectLockedErr(ctx, s, root, "system:project", "system")
	require.ErrorContains(t, err, "only draft projects can be modified")
	require.ErrorContains(t, err, fmt.Sprintf("its open draft is revision 1 (projectID %d) with namespace %s (namespaceID %d): make the change there", draft.ID, ns.Slug, ns.ID))

	err = service.ProjectLockedErr(ctx, s, alone, "system:project", "system")
	require.ErrorContains(t, err, "it has no open draft: the project owner creates a new revision in the console")
}
