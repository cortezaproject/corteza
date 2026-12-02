package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	composeTypes "github.com/crusttech/human/server/compose/types"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// newLabelTestStore opens the package's shared in-memory store; other tests'
// rows stay in it, so label names are made unique.
func newLabelTestStore(t *testing.T) (store.Storer, context.Context) {
	t.Helper()
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	return s, ctx
}

func TestLabelListSkipsDeletedNamespaces(t *testing.T) {
	s, ctx := newLabelTestStore(t)
	svc := labelSvc{store: s}

	live := &composeTypes.Namespace{ID: nextID(), Slug: fmt.Sprintf("live%d", nextID()), Name: "Live", CreatedAt: time.Now()}
	gone := &composeTypes.Namespace{ID: nextID(), Slug: fmt.Sprintf("gone%d", nextID()), Name: "Gone", CreatedAt: time.Now(), DeletedAt: now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, live))
	require.NoError(t, store.CreateComposeNamespace(ctx, s, gone))

	name := fmt.Sprintf("finance-%d", nextID())
	for _, ns := range []*composeTypes.Namespace{live, gone} {
		require.NoError(t, store.CreateLabel(ctx, s, &labelTypes.Label{
			Kind:       ns.LabelResourceKind(),
			ResourceID: ns.ID,
			Name:       name,
		}))
	}

	set, _, err := svc.List(ctx, labelTypes.LabelFilter{Name: name})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, live.ID, set[0].ResourceID)
}

// labelAdmin manages settings and deletes every label definition
type labelAdmin struct{}

func (labelAdmin) CanManageSettings(context.Context) bool { return true }
func (labelAdmin) CanDeleteLabelDefinition(context.Context, *types.LabelDefinition) bool {
	return true
}

func TestLabelDeleteRemovesOnlyThatName(t *testing.T) {
	s, ctx := newLabelTestStore(t)
	svc := labelSvc{store: s, ac: labelAdmin{}}

	keep := fmt.Sprintf("keep-%d", nextID())
	drop := fmt.Sprintf("drop-%d", nextID())
	resourceID := nextID()
	for _, name := range []string{keep, drop} {
		require.NoError(t, store.CreateLabel(ctx, s, &labelTypes.Label{Kind: "agent", ResourceID: resourceID, Name: name}))
	}

	require.NoError(t, svc.Delete(ctx, drop, ""))

	left, _, err := store.SearchLabels(ctx, s, labelTypes.LabelFilter{Kind: "agent", ResourceID: []uint64{resourceID}})
	require.NoError(t, err)
	require.Len(t, left, 1)
	require.Equal(t, keep, left[0].Name)
}
