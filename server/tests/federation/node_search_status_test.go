package federation

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/federation/service"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
)

// Searching nodes by status returns only the nodes in that status

func TestNodeSearchByStatus(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()
	helpers.AllowMe(h, types.ComponentRbacResource(), "nodes.search")
	helpers.AllowMe(h, types.NodeRbacResource(0), "manage")

	paired := h.createNode()
	pending := &types.Node{ID: id.Next(), Name: "pending", BaseURL: "https://pending.tld/federation", Status: types.NodeStatusPending, CreatedAt: time.Now()}
	h.noError(store.CreateFederationNode(context.Background(), service.DefaultStore, pending))

	set, _, err := service.DefaultNode.Search(h.secCtx(), types.NodeFilter{Status: types.NodeStatusPaired})
	h.noError(err)
	h.a.Len(set, 1)
	h.a.Equal(paired.ID, set[0].ID)

	set, _, err = service.DefaultNode.Search(h.secCtx(), types.NodeFilter{})
	h.noError(err)
	h.a.Len(set, 2)
}
