package envoy

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/require"
)

type promoBlockRefs struct {
	recordModule, navModule, navPage, navLayout, geoModule string
	recordTitle                                            string
}

func promoBlocks(ctx context.Context, t *testing.T, nsID uint64) (out promoBlockRefs) {
	p, err := store.LookupComposePageByNamespaceIDHandle(ctx, defaultStore, nsID, "deals")
	require.NoError(t, err)
	for _, b := range p.Blocks {
		switch b.Kind {
		case "Record":
			out.recordModule = cast.ToString(b.Options["referenceModuleID"])
			out.recordTitle = b.Title
		case "Navigation":
			item := b.Options["navigationItems"].([]any)[0].(map[string]any)["options"].(map[string]any)["item"].(map[string]any)
			out.navModule = cast.ToString(item["moduleID"])
			out.navPage = cast.ToString(item["pageID"])
			out.navLayout = cast.ToString(item["pageLayoutID"])
		case "Geometry":
			feed := b.Options["feeds"].([]any)[0].(map[string]any)
			out.geoModule = cast.ToString(feed["options"].(map[string]any)["moduleID"])
		}
	}
	return
}

// promoPointBlocks gives the deals page a Record, a Navigation and a Geometry
// block pointing at the namespace's resources by ID, as the page builder
// stores them
func promoPointBlocks(ctx context.Context, t *testing.T, nsID uint64, title string) promoBlockRefs {
	req := require.New(t)
	deal := promoModule(ctx, t, nsID, "deal")
	account := promoModule(ctx, t, nsID, "account")
	accounts, err := store.LookupComposePageByNamespaceIDHandle(ctx, defaultStore, nsID, "accounts")
	req.NoError(err)
	ll, _, err := store.SearchComposePageLayouts(ctx, defaultStore, types.PageLayoutFilter{NamespaceID: nsID, PageID: accounts.ID})
	req.NoError(err)
	req.Len(ll, 1)

	p, err := store.LookupComposePageByNamespaceIDHandle(ctx, defaultStore, nsID, "deals")
	req.NoError(err)
	p.Blocks = append(p.Blocks,
		types.PageBlock{BlockID: 2, Kind: "Record", Title: title, Options: map[string]any{"referenceModuleID": fmt.Sprint(account.ID)}},
		types.PageBlock{BlockID: 3, Kind: "Navigation", Options: map[string]any{"navigationItems": []any{
			map[string]any{"type": "compose", "options": map[string]any{"item": map[string]any{
				"pageID": fmt.Sprint(accounts.ID), "pageLayoutID": fmt.Sprint(ll[0].ID), "moduleID": fmt.Sprint(deal.ID),
			}}},
		}}},
		types.PageBlock{BlockID: 4, Kind: "Geometry", Options: map[string]any{"feeds": []any{
			map[string]any{"options": map[string]any{"moduleID": fmt.Sprint(deal.ID)}},
		}}},
	)
	req.NoError(store.UpdateComposePage(ctx, defaultStore, p))

	return promoBlockRefs{
		recordModule: fmt.Sprint(account.ID), navModule: fmt.Sprint(deal.ID),
		navPage: fmt.Sprint(accounts.ID), navLayout: fmt.Sprint(ll[0].ID), geoModule: fmt.Sprint(deal.ID),
		recordTitle: title,
	}
}

func TestPromotionRepointsPageBlockReferences(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	staging := promoPointBlocks(ctx, t, promoNamespace(ctx, t, "crm").ID, "Staging record")
	bundle := promoExport(ctx, t, promoComposeFilter)

	// production holds the same namespace under other IDs
	cleanup(t)
	req.NoError(promoImport(ctx, t, strings.Replace(promoStagingCompose, "Deal from staging", "Deal", 1)))
	nsID := promoNamespace(ctx, t, "crm").ID
	production := promoPointBlocks(ctx, t, nsID, "Production record")
	req.NotEqual(staging, production)

	req.NoError(promoImport(ctx, t, bundle))
	want := production
	want.recordTitle = "Staging record"
	req.Equal(want, promoBlocks(ctx, t, nsID))
	cleanup(t)
}
