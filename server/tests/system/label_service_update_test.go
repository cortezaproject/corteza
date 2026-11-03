package system

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/stretchr/testify/require"
)

// storedLabels reads r's labels from the store.
func storedLabels(t *testing.T, r label.LabeledResource) map[string]labelTypes.LabelValue {
	set, _, err := store.SearchLabels(context.Background(), service.DefaultStore, labelTypes.LabelFilter{
		Kind: r.LabelResourceKind(), ResourceID: []uint64{r.LabelResourceID()},
	})
	require.NoError(t, err)
	return set.FilterByResource(r.LabelResourceKind(), r.LabelResourceID())
}

func seedLabels(t *testing.T, r label.LabeledResource, keys ...string) {
	for _, k := range keys {
		r.SetLabel(k, labelTypes.LabelValue{})
	}
	require.NoError(t, label.Create(context.Background(), service.DefaultStore, r))
}

var (
	labelsAB = map[string]labelTypes.LabelValue{"a": {}, "b": {}}
	labelsB  = map[string]labelTypes.LabelValue{"b": {}}
)

// An update replaces the labels it carries, [] included, and one carrying none
// leaves them as stored.
func TestAuthClientUpdateWritesAndClearsLabels(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.AuthClientRbacResource(0), "read", "update")
	ctx := h.secCtx()

	c := h.repoMakeAuthClient()
	seedLabels(t, c, "a", "b")

	got, err := service.DefaultAuthClient.LookupByID(ctx, c.ID)
	require.NoError(t, err)
	require.Equal(t, labelsAB, got.Labels, "a lookup loads the labels")

	got.Meta = &types.AuthClientMeta{Name: "c"}
	got.Labels = nil
	_, err = service.DefaultAuthClient.Update(ctx, got)
	require.NoError(t, err)
	require.Equal(t, labelsAB, storedLabels(t, c), "an update without labels leaves them")

	got.Labels = map[string]labelTypes.LabelValue{}
	_, err = service.DefaultAuthClient.Update(ctx, got)
	require.NoError(t, err)
	require.Empty(t, storedLabels(t, c))
}

func TestProjectUpdateClearsLabels(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "update")
	ctx := h.secCtx()

	_, draft := h.repoMakeProjectChain()
	seedLabels(t, draft, "a", "b")

	p, err := service.DefaultProject.FindByID(ctx, draft.ID)
	require.NoError(t, err)

	p.Labels = nil
	p, err = service.DefaultProject.Update(ctx, p)
	require.NoError(t, err)
	require.Equal(t, labelsAB, storedLabels(t, draft), "an update without labels leaves them")

	p.Labels = map[string]labelTypes.LabelValue{}
	_, err = service.DefaultProject.Update(ctx, p)
	require.NoError(t, err)
	require.Empty(t, storedLabels(t, draft))
}

func TestKnowledgeBaseUpdateWritesLabels(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.KnowledgeBaseRbacResource(0), "read", "update")
	ctx := h.secCtx()

	_, draft := h.repoMakeProjectChain()
	kb := &types.KnowledgeBase{ID: id.Next(), ProjectID: draft.ID, Title: "kb", CreatedAt: time.Now()}
	require.NoError(t, store.CreateKnowledgeBase(context.Background(), service.DefaultStore, kb))
	seedLabels(t, kb, "a", "b")

	got, err := service.DefaultKnowledgeBase.FindByID(ctx, kb.ID)
	require.NoError(t, err)
	require.Equal(t, labelsAB, got.Labels, "a lookup loads the labels")

	got.Labels = map[string]labelTypes.LabelValue{"b": {}}
	_, err = service.DefaultKnowledgeBase.Update(ctx, got)
	require.NoError(t, err)
	require.Equal(t, labelsB, storedLabels(t, kb))
}
