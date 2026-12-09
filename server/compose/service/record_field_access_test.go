package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// fieldAccessFixture is a module with a salary field the caller can not read
type fieldAccessFixture struct {
	ctx context.Context
	svc *record
	ns  *types.Namespace
	mod *types.Module
}

func newFieldAccessFixture(t *testing.T) *fieldAccessFixture {
	var (
		req         = require.New(t)
		rbacService = rbac.NewService(zap.NewNop(), nil)
		modConf     = types.ModuleConfig{DAL: types.ModuleConfigDAL{ConnectionID: 1}}

		user   = &sysTypes.User{ID: 1001}
		ns     = &types.Namespace{ID: 1002}
		mod    = &types.Module{ID: 1003, NamespaceID: ns.ID, Handle: "employees", Config: modConf}
		name   = &types.ModuleField{ID: 1004, NamespaceID: ns.ID, ModuleID: mod.ID, Name: "name", Kind: "String"}
		salary = &types.ModuleField{ID: 1005, NamespaceID: ns.ID, ModuleID: mod.ID, Name: "salary", Kind: "Number"}
		roleID = uint64(1006)
	)

	svc := makeTestRecordService(t, rbacService, user, ns, mod, name, salary)

	for i, p := range []struct {
		name   string
		salary string
	}{{"Ann", "100000"}, {"Bob", "50000"}, {"Cid", "150000"}} {
		r := &types.Record{ID: uint64(2000 + i), NamespaceID: ns.ID, ModuleID: mod.ID, Values: types.RecordValueSet{
			{Name: "name", Value: p.name},
			{Name: "salary", Value: p.salary},
		}}
		_, err := svc.dal.Create(context.Background(), ModelRef(svc, mod.ID).ToFilter(), nil, r)
		req.NoError(err)
	}

	rbacService.UpdateRoles(rbac.CommonRole.Make(roleID, "viewer"))
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(user.ID, roleID))
	for _, r := range []*rbac.Rule{
		rbac.AllowRule(roleID, types.ModuleRbacResource(ns.ID, 0), "records.search"),
		rbac.AllowRule(roleID, types.ModuleRbacResource(ns.ID, 0), "records.export"),
		rbac.AllowRule(roleID, types.RecordRbacResource(ns.ID, 0, 0), "read"),
		rbac.AllowRule(roleID, types.ModuleFieldRbacResource(ns.ID, 0, 0), "record.value.read"),
		rbac.DenyRule(roleID, salary.RbacResource(), "record.value.read"),
	} {
		req.NoError(rbacService.Grant(ctx, r))
	}

	return &fieldAccessFixture{ctx: ctx, svc: svc, ns: ns, mod: mod}
}

func (x *fieldAccessFixture) filter(query, sort string) types.RecordFilter {
	f := types.RecordFilter{NamespaceID: x.ns.ID, ModuleID: x.mod.ID, Query: query}
	_ = f.Sort.Set(sort)
	return f
}

func TestRecordFilterFieldAccess(t *testing.T) {
	var (
		x   = newFieldAccessFixture(t)
		req = require.New(t)
	)

	for _, q := range []string{
		"salary > 90000",
		"SALARY > 90000",
		"Salary > 90000 AND name LIKE '%'",
		"name = 'Ann' OR (salary < 60000)",
		"salary IN (50000, 100000)",
		"DATE(salary) = DATE('2020-01-01')",
	} {
		_, _, err := x.svc.Search(x.ctx, x.filter(q, ""))
		req.ErrorContains(err, "not allowed to filter by field salary", "Search %q", q)

		_, _, _, err = x.svc.FindN(x.ctx, x.filter(q, ""))
		req.ErrorContains(err, "not allowed to filter by field salary", "FindN %q", q)

		_, err = x.svc.PrepareExportQuery(x.ctx, x.ns.ID, x.mod.ID, q)
		req.ErrorContains(err, "not allowed to filter by field salary", "PrepareExportQuery %q", q)
	}

	for _, q := range []string{"", "name = 'Ann'", "NAME LIKE 'A%'", "ownedBy = 0", "recordID > 0"} {
		set, _, err := x.svc.Search(x.ctx, x.filter(q, ""))
		req.NoError(err, q)
		req.NotEmpty(set, q)
	}
}

func TestRecordSortFieldAccess(t *testing.T) {
	var (
		x   = newFieldAccessFixture(t)
		req = require.New(t)
	)

	for _, s := range []string{"salary", "SALARY DESC", "name, Salary ASC"} {
		_, _, err := x.svc.Search(x.ctx, x.filter("", s))
		req.ErrorContains(err, "not allowed to sort by field salary", "Search %q", s)

		_, _, _, err = x.svc.FindN(x.ctx, x.filter("", s))
		req.ErrorContains(err, "not allowed to sort by field salary", "FindN %q", s)
	}

	for _, s := range []string{"name", "createdAt DESC"} {
		set, _, err := x.svc.Search(x.ctx, x.filter("", s))
		req.NoError(err, s)
		req.Len(set, 3, s)
	}
}

func TestRecordCursorFieldAccess(t *testing.T) {
	var (
		x   = newFieldAccessFixture(t)
		req = require.New(t)
		fn  = func(context.Context, eventbus.Event) error { return nil }

		cursor = func(set func(*filter.PagingCursor)) types.RecordFilter {
			f := x.filter("", "")
			f.PageCursor = &filter.PagingCursor{}
			set(f.PageCursor)
			return f
		}
	)

	for name, f := range map[string]types.RecordFilter{
		"key":           cursor(func(c *filter.PagingCursor) { c.Set("salary", 100000, false) }),
		"key any case":  cursor(func(c *filter.PagingCursor) { c.Set("SALARY", 100000, true) }),
		"second key":    cursor(func(c *filter.PagingCursor) { c.Set("name", "Ann", false); c.Set("salary", 0, false) }),
		"coalesce":      cursor(func(c *filter.PagingCursor) { c.SetModifier("name", 100000, false, filter.COALESCE, "salary", "name") }),
		"isnull column": cursor(func(c *filter.PagingCursor) { c.SetModifier("name", 1, false, filter.ISNULL, "Salary") }),
	} {
		_, _, err := x.svc.Search(x.ctx, f)
		req.ErrorContains(err, "not allowed to sort by field salary", "Search %s", name)

		_, _, _, err = x.svc.FindN(x.ctx, f)
		req.ErrorContains(err, "not allowed to sort by field salary", "FindN %s", name)

		req.ErrorContains(x.svc.Iterator(x.ctx, f, fn, ""), "not allowed to sort by field salary", "Iterator %s", name)
	}

	set, _, err := x.svc.Search(x.ctx, cursor(func(c *filter.PagingCursor) { c.Set("name", "Ann", false) }))
	req.NoError(err)
	req.Len(set, 2)
}

func TestRecordIteratorFieldAccess(t *testing.T) {
	var (
		x    = newFieldAccessFixture(t)
		req  = require.New(t)
		seen int
		fn   = func(context.Context, eventbus.Event) error { seen++; return nil }
	)

	req.ErrorContains(x.svc.Iterator(x.ctx, x.filter("SALARY > 90000", ""), fn, ""), "not allowed to filter by field salary")
	req.ErrorContains(x.svc.Iterator(x.ctx, x.filter("", "salary"), fn, ""), "not allowed to sort by field salary")
	req.Zero(seen)

	req.NoError(x.svc.Iterator(x.ctx, x.filter("name LIKE '%'", ""), fn, ""))
	req.Equal(3, seen)
}

func TestQueryFieldMatchesCaseInsensitively(t *testing.T) {
	m := &types.Module{Fields: types.ModuleFieldSet{{Name: "salary"}, {Name: "account"}}}

	for ident, want := range map[string]string{
		"salary":           "salary",
		"SALARY":           "salary",
		"account.industry": "account",
		"ACCOUNT.name":     "account",
		"createdAt":        "",
		"nope":             "",
	} {
		got := queryField(m, ident)
		if want == "" {
			require.Nil(t, got, ident)
			continue
		}
		require.Equal(t, want, got.Name, ident)
	}
}

// A report naming a field the caller can not read is refused by that field's
// name, whether it aggregates, groups by or filters on it.
func TestRecordReportFieldAccess(t *testing.T) {
	var (
		x   = newFieldAccessFixture(t)
		req = require.New(t)
	)

	for _, c := range []struct{ metrics, dimensions, filter string }{
		{"SUM(salary)", "", ""},
		{"COUNT(*)", "salary", ""},
		{"COUNT(*)", "name", "salary > 90000"},
	} {
		_, err := x.svc.Report(x.ctx, x.ns.ID, x.mod.ID, c.metrics, c.dimensions, c.filter, filter.StateExcluded)
		req.ErrorContains(err, "not allowed to report on field salary", "%+v", c)
	}
}
