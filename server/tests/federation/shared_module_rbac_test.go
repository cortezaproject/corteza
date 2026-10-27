package federation

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/federation/service"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
)

// The modules a peer shares are read only by users allowed to manage the node

func (h helper) createSharedModule(nodeID uint64) *types.SharedModule {
	sm := &types.SharedModule{
		ID:                         id.Next(),
		Handle:                     "shared",
		Name:                       "Shared",
		NodeID:                     nodeID,
		ExternalFederationModuleID: id.Next(),
		Fields:                     types.ModuleFieldSet{{Kind: "String", Name: "name"}},
		CreatedAt:                  time.Now(),
	}
	h.noError(store.CreateFederationSharedModule(context.Background(), service.DefaultStore, sm))
	return sm
}

func TestSharedModuleReadForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()
	h.noError(store.TruncateFederationSharedModules(context.Background(), service.DefaultStore))
	n := h.createNode()
	sm := h.createSharedModule(n.ID)

	_, err := service.DefaultSharedModule.FindByID(h.secCtx(), n.ID, sm.ID)
	h.a.ErrorContains(err, "not allowed to manage this module")

	_, _, err = service.DefaultSharedModule.Search(h.secCtx(), types.SharedModuleFilter{NodeID: n.ID})
	h.a.ErrorContains(err, "not allowed to manage this module")

	_, _, err = service.DefaultSharedModule.Search(h.secCtx(), types.SharedModuleFilter{})
	h.a.ErrorContains(err, "node does not exist")

	h.apiInit().
		Get(fmt.Sprintf("/nodes/%d/modules/%d/shared", n.ID, sm.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("not allowed to manage this module")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/nodes/%d/modules/", n.ID)).
		QueryParams(map[string]string{"shared": "true"}).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("not allowed to manage this module")).
		End()
}

func TestSharedModuleRead(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()
	h.noError(store.TruncateFederationSharedModules(context.Background(), service.DefaultStore))
	n := h.createNode()
	sm := h.createSharedModule(n.ID)
	helpers.AllowMe(h, types.NodeRbacResource(0), "manage")

	found, err := service.DefaultSharedModule.FindByID(h.secCtx(), n.ID, sm.ID)
	h.noError(err)
	h.a.Equal(sm.ID, found.ID)

	set, _, err := service.DefaultSharedModule.Search(h.secCtx(), types.SharedModuleFilter{NodeID: n.ID})
	h.noError(err)
	h.a.Len(set, 1)

	h.apiInit().
		Get(fmt.Sprintf("/nodes/%d/modules/", n.ID)).
		QueryParams(map[string]string{"shared": "true"}).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}
