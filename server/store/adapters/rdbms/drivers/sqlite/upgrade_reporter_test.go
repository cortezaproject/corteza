package sqlite_test

import (
	"context"
	"testing"
	"time"

	flagTypes "github.com/crusttech/human/server/pkg/flag/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/text/language"
)

// A database the Corteza Reporter was used on: a reports table with a row,
// rules and a translation on a report, the report operations on the system,
// and the Reporter application with a rule and a flag, next to what stays.
func reporterStore(t *testing.T) *rdbms.Store {
	ctx := context.Background()
	s, err := sqlite.Connect(ctx, "sqlite3://file:upgrade_reporter?mode=memory&cache=shared")
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	rs := s.(*rdbms.Store)
	_, err = rs.DB.ExecContext(ctx, `CREATE TABLE reports (id INTEGER NOT NULL PRIMARY KEY, handle TEXT, meta TEXT)`)
	require.NoError(t, err)
	_, err = rs.DB.ExecContext(ctx, `INSERT INTO reports VALUES (7, 'legacy', '{}')`)
	require.NoError(t, err)

	require.NoError(t, store.CreateRbacRule(ctx, s,
		rbac.AllowRule(1, "corteza::system:report/7", "run"),
		rbac.AllowRule(1, "corteza::system:report/*", "read"),
		rbac.AllowRule(1, "corteza::system/", "report.create"),
		rbac.AllowRule(1, "corteza::system/", "reports.search"),
		rbac.AllowRule(1, "corteza::system/", "templates.search"),
		rbac.AllowRule(1, "corteza::system:application/2", "read"),
		rbac.AllowRule(1, "corteza::system:application/5", "read"),
	))

	now := time.Now()
	require.NoError(t, store.CreateResourceTranslation(ctx, s,
		&types.ResourceTranslation{ID: 1, Lang: types.Lang{Tag: language.English}, Resource: "system:report/7", K: "name", Message: "Legacy", CreatedAt: now},
		&types.ResourceTranslation{ID: 2, Lang: types.Lang{Tag: language.English}, Resource: "compose:module/1/2", K: "name", Message: "Kept", CreatedAt: now},
	))

	require.NoError(t, store.CreateApplication(ctx, s,
		&types.Application{ID: 2, Name: "Reporter", Unify: &types.ApplicationUnify{Url: "reporter/"}, CreatedAt: now},
		&types.Application{ID: 5, Name: "Reports", Unify: &types.ApplicationUnify{Url: "https://reports.example.com/reporter/"}, CreatedAt: now},
	))

	require.NoError(t, store.CreateFlag(ctx, s,
		&flagTypes.Flag{Kind: "system:application", ResourceID: 2, Name: "pinned", Active: true},
		&flagTypes.Flag{Kind: "system:application", ResourceID: 5, Name: "pinned", Active: true},
	))

	return rs
}

func reporterRules(t *testing.T, s *rdbms.Store) (out []string) {
	rr, _, err := store.SearchRbacRules(context.Background(), s, rbac.RuleFilter{})
	require.NoError(t, err)
	for _, r := range rr {
		out = append(out, r.Resource+" "+r.Operation)
	}
	return
}

// The upgrade removes the Reporter's table, rules, translations and
// application once; what is not the Reporter's stays, and an application
// given the Reporter's URL later is left alone.
func TestUpgradeRemovesTheReporter(t *testing.T) {
	ctx := context.Background()
	s := reporterStore(t)

	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	_, err := s.DataDefiner.TableLookup(ctx, "reports")
	require.Error(t, err, "the reports table is dropped")

	require.ElementsMatch(t, []string{
		"corteza::system/ templates.search",
		"corteza::system:application/5 read",
	}, reporterRules(t, s))

	tt, _, err := store.SearchResourceTranslations(ctx, s, types.ResourceTranslationFilter{})
	require.NoError(t, err)
	require.Len(t, tt, 1)
	require.Equal(t, "compose:module/1/2", tt[0].Resource)

	aa, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{Deleted: 1})
	require.NoError(t, err)
	require.Len(t, aa, 1, "the Reporter application is deleted outright")
	require.Equal(t, "Reports", aa[0].Name)

	ff, _, err := store.SearchFlags(ctx, s, flagTypes.FlagFilter{Kind: "system:application"})
	require.NoError(t, err)
	require.Len(t, ff, 1)
	require.Equal(t, uint64(5), ff[0].ResourceID)

	require.NoError(t, store.CreateApplication(ctx, s,
		&types.Application{ID: 9, Name: "Reporter served elsewhere", Unify: &types.ApplicationUnify{Url: "reporter/"}, CreatedAt: time.Now()},
	))
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	_, err = store.LookupApplicationByID(ctx, s, 9)
	require.NoError(t, err, "a later boot does not remove the Reporter again")
}
