package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
)

type openConnectionAccess struct{}

func (openConnectionAccess) CanSearchConnections(context.Context) bool                   { return true }
func (openConnectionAccess) CanCreateConnection(context.Context) bool                    { return true }
func (openConnectionAccess) CanReadConnection(context.Context, *types.Connection) bool   { return true }
func (openConnectionAccess) CanUpdateConnection(context.Context, *types.Connection) bool { return true }
func (openConnectionAccess) CanDeleteConnection(context.Context, *types.Connection) bool { return true }

type fixedCatalog struct {
	appstore.Client
	entries []appstore.ConnectionSummary
}

func (c fixedCatalog) ListPage(_ context.Context, page, limit int) ([]appstore.ConnectionSummary, error) {
	from := min((page-1)*limit, len(c.entries))
	return c.entries[from:min(from+limit, len(c.entries))], nil
}

// Walking the connections list page by page shows what one full page shows:
// every installed and every catalog connector, each once.
func TestConnection_SearchPagesShowEveryEntryOnce(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	// Installed: mixed case, two sharing a name, one that is also in the catalog.
	for _, c := range []struct{ handle, name string }{
		{"pg_alpha", "alpha"}, {"pg_bravo", "Bravo"}, {"pg_mail_a", "Mail"}, {"pg_mail_b", "Mail"}, {"pg_zulu", "zulu"}, {"pg_notion", "Notion"},
	} {
		require.NoError(t, store.CreateConnection(ctx, s, &types.Connection{
			ID: nextID(), Handle: c.handle, Meta: types.ConnectionMeta{Short: c.name}, CreatedAt: *now(),
		}))
	}

	catalog := fixedCatalog{entries: []appstore.ConnectionSummary{
		{ID: "c1", Handle: "pg_airtable", Short: "Airtable"},
		{ID: "c2", Handle: "pg_charlie", Short: "charlie"},
		{ID: "c3", Handle: "pg_mail_c", Short: "Mail"},
		{ID: "c4", Handle: "pg_notion", Short: "Notion"},
		{ID: "c5", Handle: "pg_zeta", Short: "Zeta"},
		{ID: "c6", Handle: "pg_zz", Short: "zz"},
	}}
	svc := &connection{
		store: s, ac: openConnectionAccess{},
		services: &connectionServices{logger: zap.NewNop(), catalog: catalog, catalogUpdates: map[uint64][]types.ConnectionUpdateChange{}},
	}

	handles := func(limit uint) []string {
		var out []string
		var cursor *filter.PagingCursor
		for i := 0; i < 20; i++ {
			f := types.ConnectionFilter{}
			f.Limit, f.PageCursor = limit, cursor
			set, got, err := svc.Search(ctx, f)
			require.NoError(t, err)
			for _, c := range set {
				// The in-memory store is shared with the package's other tests.
				if strings.HasPrefix(c.Handle, "pg_") {
					out = append(out, c.Handle)
				}
			}
			if got.NextPage == nil {
				sort.Strings(out)
				return out
			}
			cursor = got.NextPage
		}
		t.Fatalf("limit %d: no last page", limit)
		return nil
	}

	want := handles(200)
	require.Len(t, want, 11, "six installed and five catalog-only")
	for _, limit := range []uint{1, 2, 3, 4, 5} {
		require.Equal(t, want, handles(limit), fmt.Sprintf("limit %d", limit))
	}
}
