package envoy

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPromotionMatchesHandlesWhateverTheirCase(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionCompose))
	crm := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, crm.ID, "deal")
	title := deal.Fields.FindByName("title")

	// staging spells the same namespace, module and field in capitals
	bundle := strings.NewReplacer("crm:", "CRM:", "deal:", "Deal:", "title:", "Title:").Replace(`
namespace:
  crm:
    name: CRM
    modules:
      deal:
        name: Deal renamed
        fields:
          title: { label: Renamed title }
`)
	req.NoError(promoImport(ctx, t, bundle))

	got := promoModule(ctx, t, crm.ID, "deal")
	req.Equal(deal.ID, got.ID)
	req.Equal("Deal renamed", got.Name)
	req.Equal("deal", got.Handle, "the stored spelling stays")
	req.Equal("crm", promoNamespace(ctx, t, "crm").Slug)
	req.NotNil(got.Fields.FindByName("title"), "the stored field name stays")
	req.Equal(title.ID, got.Fields.FindByName("title").ID)
	req.Equal("Renamed title", got.Fields.FindByName("title").Label)
	req.Equal(2, promoNamespaceCount(ctx, t))
	cleanup(t)
}
