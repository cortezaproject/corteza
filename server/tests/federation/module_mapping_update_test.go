package federation

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/federation/service"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
)

// Updating one module mapping leaves the node's other mappings as they were

func TestModuleMappingUpdateTouchesOneMapping(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()
	h.noError(store.TruncateFederationModuleMappings(ctx, service.DefaultStore))

	nodeID, namespaceID := id.Next(), id.Next()
	first := &types.ModuleMapping{NodeID: nodeID, FederationModuleID: id.Next(), ComposeModuleID: id.Next(), ComposeNamespaceID: namespaceID}
	second := &types.ModuleMapping{NodeID: nodeID, FederationModuleID: id.Next(), ComposeModuleID: id.Next(), ComposeNamespaceID: namespaceID}
	h.noError(store.CreateFederationModuleMapping(ctx, service.DefaultStore, first, second))

	remapped := id.Next()
	first.ComposeModuleID = remapped
	h.noError(store.UpdateFederationModuleMapping(ctx, service.DefaultStore, first))

	got, err := store.LookupFederationModuleMappingByFederationModuleID(ctx, service.DefaultStore, first.FederationModuleID)
	h.noError(err)
	h.a.Equal(remapped, got.ComposeModuleID)

	got, err = store.LookupFederationModuleMappingByFederationModuleID(ctx, service.DefaultStore, second.FederationModuleID)
	h.noError(err)
	h.a.Equal(second.ComposeModuleID, got.ComposeModuleID)
}
