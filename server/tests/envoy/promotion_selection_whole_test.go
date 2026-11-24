package envoy

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/system/commands"
)

// selectionBundle writes a selection of the staging fixture as a bundle
func selectionBundle(ctx context.Context, t *testing.T, req commands.ExportRequest) (bundle.Part, string) {
	t.Helper()
	selectionStaging(ctx, t)

	var file bytes.Buffer
	part, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, req, commands.ExportAccess{}, &file)
	require.NoError(t, err)

	path := t.TempDir() + "/release.zip"
	_, err = commands.WriteSelectionExport(path, file.Bytes(), part)
	require.NoError(t, err)
	return part, path
}

func leftoverLabels(plan commands.InstanceImportPlan) (out []string) {
	out = []string{}
	for _, l := range plan.File.Leftovers {
		out = append(out, l.Label())
	}
	return
}

func TestSelectionWholeNamespace(t *testing.T) {
	var (
		ctx  = context.Background()
		pp   = &fakePromoter{}
		crm  = commands.ExportSelection{Kind: "namespace", Handle: "crm"}
		deal = commands.ExportSelection{Kind: "module", Namespace: "crm", Handle: "deal"}
	)

	plan := func(path string) commands.InstanceImportPlan {
		t.Helper()
		cleanup(t)
		require.NoError(t, promoImport(ctx, t, promoProductionCompose))
		p, err := commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Empty(t, p.Refusals())
		return p
	}

	t.Run("a namespace chosen whole is named whole at every depth but bare", func(t *testing.T) {
		for _, depth := range []string{commands.DepthAlone, commands.DepthRelated, commands.DepthEverything} {
			part, _ := selectionBundle(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{crm}, Depth: depth})
			require.True(t, part.Partial, depth)
			require.Equal(t, []string{"crm"}, part.Whole, depth)
		}
		part, _ := selectionBundle(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{crm}, Depth: commands.DepthBare})
		require.Empty(t, part.Whole)

		part, _ = selectionBundle(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}, Depth: commands.DepthEverything})
		require.Equal(t, []string{"crm"}, part.Whole, "everything takes the namespace of a chosen module whole")
	})

	t.Run("its import lists what the target holds there beyond it, and nothing elsewhere", func(t *testing.T) {
		_, path := selectionBundle(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{crm}})
		require.Equal(t, []string{"field crm/deal.prod_only"}, leftoverLabels(plan(path)))
	})

	t.Run("prune removes those leftovers and nothing else", func(t *testing.T) {
		_, path := selectionBundle(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{crm}})
		plan(path)

		res, err := commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{Prune: true})
		require.NoError(t, err)
		require.True(t, res.File.Pruned)
		require.Nil(t, promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").Fields.FindByName("prod_only"))
		require.Equal(t, "Other deal", promoModule(ctx, t, promoNamespace(ctx, t, "other").ID, "deal").Name, "a namespace the release does not carry stays")
	})

	t.Run("a namespace only referred to is not compared", func(t *testing.T) {
		part, path := selectionBundle(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{deal}})
		require.Empty(t, part.Whole)
		require.Empty(t, leftoverLabels(plan(path)), "the target's own field of a chosen module is not left over")

		_, err := commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, commands.InstanceImportOptions{Prune: true})
		require.ErrorContains(t, err, "without --prune")
	})

	t.Run("a namespace with something left out of it is not whole", func(t *testing.T) {
		part, path := selectionBundle(ctx, t, commands.ExportRequest{
			Select:  []commands.ExportSelection{crm},
			Without: []commands.ExportSelection{{Kind: "chart", Namespace: "crm", Handle: "deal_chart"}},
		})
		require.Empty(t, part.Whole)
		require.Empty(t, leftoverLabels(plan(path)))
	})

	t.Run("a project is not among chosen resources", func(t *testing.T) {
		selectionStaging(ctx, t)
		_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, commands.ExportRequest{
			Select: []commands.ExportSelection{{Kind: "project", Handle: "crm"}},
		}, commands.ExportAccess{}, &bytes.Buffer{})
		require.ErrorContains(t, err, "travels as its package")
	})
}
