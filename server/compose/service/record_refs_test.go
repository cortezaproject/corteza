package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/rbac"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func refPathMod() *types.Module {
	return &types.Module{
		NamespaceID: 1,
		Fields: types.ModuleFieldSet{
			{Name: "card", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": "22"}},
			{Name: "storage", Kind: "Select"},
			{Name: "quantity", Kind: "Number"},
		},
	}
}

func TestResolveRefPathsLeavesUnrelatedExpressions(t *testing.T) {
	svc := record{}
	for _, expr := range []string{
		"",
		"storage = 'Binder'",
		"quantity > 2 AND storage = 'Binder'",
		// not a reference field
		"storage.name = 'Binder'",
		// a dot inside a literal is not a path
		"storage = 'Deck.Box'",
		"notes = 'see card.name = ' AND storage = 'Binder'",
	} {
		got, err := svc.resolveRefPaths(context.Background(), refPathMod(), expr)
		require.NoError(t, err, expr)
		assert.Equal(t, expr, got, "should leave %q alone", expr)
	}
}

func TestResolveRefPathsRefusesUnsupportedOperators(t *testing.T) {
	svc := record{}
	for _, expr := range []string{
		"card.name != 'Bolt'",
		"card.mana_value > 3",
		"card.name NOT LIKE 'B%'",
		"card.name IS NULL",
		"ownedBy.email <> 'a@b.c'",
	} {
		_, err := svc.resolveRefPaths(context.Background(), refPathMod(), expr)
		require.Error(t, err, expr)
		assert.Contains(t, err.Error(), "only '=' and LIKE", expr)
	}
}

func TestIDDisjunction(t *testing.T) {
	single := &types.ModuleField{Name: "card"}
	multi := &types.ModuleField{Name: "cards", Multi: true}

	assert.Equal(t, "card = '0'", idDisjunction(single, nil))
	assert.Equal(t, "cards = '0'", idDisjunction(multi, nil))
	assert.Equal(t, "(card IN ('7'))", idDisjunction(single, []uint64{7}))
	assert.Equal(t, "(card IN ('7', '8'))", idDisjunction(single, []uint64{7, 8}))
	assert.Equal(t, "('7' IN cards OR '8' IN cards)", idDisjunction(multi, []uint64{7, 8}))
}

func TestRefPathTermMatches(t *testing.T) {
	cases := map[string]bool{
		"card.name = 'Bolt'":   true,
		"card.name='Bolt'":     true,
		"card.name LIKE 'Bo%'": true,
		"card.name like 'Bo%'": true,
		`card.name = 'O\'B'`:   true,
		"card = '123'":         false,
		"name = 'Bolt'":        false,
		"card.name = 3":        false,
	}
	for expr, want := range cases {
		assert.Equal(t, want, refPathTerm.MatchString(expr), "for %q", expr)
	}
}

func TestLiteralRanges(t *testing.T) {
	assert.Nil(t, LiteralRanges("a = b"))
	assert.Equal(t, [][2]int{{4, 9}}, LiteralRanges("a = 'bolt'"))
	assert.Equal(t, [][2]int{{4, 11}}, LiteralRanges(`a = 'O\'Bri'`))
	// doubling closes one literal and opens the next
	assert.Len(t, LiteralRanges("a = 'O''Bri'"), 2)
	assert.Equal(t, [][2]int{{4, 7}}, LiteralRanges("a = 'bo"))

	rr := [][2]int{{4, 9}}
	assert.False(t, InRanges(rr, 4), "the opening quote itself is not inside")
	assert.True(t, InRanges(rr, 5))
	assert.False(t, InRanges(rr, 9))
}

func TestUnescapeLiteral(t *testing.T) {
	assert.Equal(t, "O'Brien", unescapeLiteral(`O\'Brien`))
	assert.Equal(t, "plain", unescapeLiteral("plain"))
}

// refFixture is a namespace with accounts and contacts linked three ways: a
// single Record field, a multi-value Record field and the record owner
type refFixture struct {
	t   *testing.T
	ctx context.Context
	svc *record
	rb  interface {
		Grant(context.Context, ...*rbac.Rule) error
	}
	role uint64

	ns                     *types.Namespace
	accounts, contacts     *types.Module
	industry               *types.ModuleField
	a1, a2, a3, c1, c2, c3 *types.Record
	owner, other           *sysTypes.User
}

func newRefFixture(t *testing.T) *refFixture {
	var (
		req            = require.New(t)
		ctx            = context.Background()
		nextIDi uint64 = 100
		nextID         = func() uint64 { nextIDi++; return nextIDi }

		rbacService = rbac.NewService(zap.NewNop(), nil)
		modConf     = types.ModuleConfig{DAL: types.ModuleConfigDAL{ConnectionID: 1}}

		x = &refFixture{t: t}
	)

	x.owner = &sysTypes.User{ID: nextID(), Email: "owner@example.com", Handle: "owner", Name: "Owner"}
	x.other = &sysTypes.User{ID: nextID(), Email: "other@example.com", Handle: "other", Name: "Other"}
	x.ns = &types.Namespace{ID: nextID()}
	x.accounts = &types.Module{ID: nextID(), NamespaceID: x.ns.ID, Handle: "accounts", Config: modConf}
	x.contacts = &types.Module{ID: nextID(), NamespaceID: x.ns.ID, Handle: "contacts", Config: modConf}
	x.industry = &types.ModuleField{ID: nextID(), NamespaceID: x.ns.ID, ModuleID: x.accounts.ID, Name: "industry", Kind: "String"}

	var (
		accRef  = types.ModuleFieldOptions{"moduleID": strconv.FormatUint(x.accounts.ID, 10)}
		account = &types.ModuleField{ID: nextID(), NamespaceID: x.ns.ID, ModuleID: x.contacts.ID, Name: "account", Kind: "Record", Options: accRef}
		related = &types.ModuleField{ID: nextID(), NamespaceID: x.ns.ID, ModuleID: x.contacts.ID, Name: "related", Kind: "Record", Options: accRef, Multi: true}
		name    = &types.ModuleField{ID: nextID(), NamespaceID: x.ns.ID, ModuleID: x.contacts.ID, Name: "name", Kind: "String"}
	)

	x.svc = makeTestRecordService(t, rbacService, x.owner, x.ns, x.accounts, x.contacts, x.industry, account, related, name)
	x.rb = rbacService

	mk := func(m *types.Module, owner uint64, vv ...*types.RecordValue) *types.Record {
		r := &types.Record{ID: nextID(), NamespaceID: x.ns.ID, ModuleID: m.ID, OwnedBy: owner, Values: vv}
		_, err := x.svc.dal.Create(ctx, ModelRef(x.svc, m.ID).ToFilter(), nil, r)
		req.NoError(err)
		return r
	}
	ref := func(name string, r *types.Record, place uint) *types.RecordValue {
		return &types.RecordValue{Name: name, Value: strconv.FormatUint(r.ID, 10), Place: place}
	}

	x.a1 = mk(x.accounts, 0, &types.RecordValue{Name: "industry", Value: "Tech"})
	x.a2 = mk(x.accounts, 0, &types.RecordValue{Name: "industry", Value: "Retail"})
	x.a3 = mk(x.accounts, 0, &types.RecordValue{Name: "industry", Value: "Tech"})

	x.c1 = mk(x.contacts, x.other.ID, ref("account", x.a1, 0), ref("related", x.a2, 0), ref("related", x.a3, 1))
	x.c2 = mk(x.contacts, x.other.ID, ref("account", x.a2, 0), ref("related", x.a2, 0))
	x.c3 = mk(x.contacts, x.owner.ID, ref("account", x.a3, 0))

	users := []*sysTypes.User{x.owner, x.other}
	findRefUsers = func(_ context.Context, f sysTypes.UserFilter) (out sysTypes.UserSet, _ error) {
		for _, u := range users {
			switch {
			case len(f.UserID) > 0:
				for _, id := range f.UserID {
					if id == strconv.FormatUint(u.ID, 10) {
						out = append(out, u)
					}
				}
			case f.Email != "" && f.Email == u.Email, f.Handle != "" && f.Handle == u.Handle:
				out = append(out, u)
			}
		}
		return
	}
	t.Cleanup(func() { findRefUsers = defaultFindRefUsers })

	x.role = nextID()
	rbacService.UpdateRoles(rbac.CommonRole.Make(x.role, "tester"))
	x.ctx = auth.SetIdentityToContext(ctx, auth.Authenticated(x.owner.ID, x.role))

	x.allow(types.ModuleRbacResource(x.ns.ID, 0), "records.search")
	x.allow(types.ModuleRbacResource(x.ns.ID, 0), "records.export")
	x.allow(types.RecordRbacResource(x.ns.ID, 0, 0), "read")
	x.allow(types.ModuleFieldRbacResource(x.ns.ID, 0, 0), "record.value.read")

	return x
}

func (x *refFixture) allow(res, op string) {
	require.NoError(x.t, x.rb.Grant(x.ctx, rbac.AllowRule(x.role, res, op)))
}

func (x *refFixture) deny(res, op string) {
	require.NoError(x.t, x.rb.Grant(x.ctx, rbac.DenyRule(x.role, res, op)))
}

func (x *refFixture) search(query string) ([]uint64, error) {
	set, f, err := x.svc.Search(x.ctx, types.RecordFilter{NamespaceID: x.ns.ID, ModuleID: x.contacts.ID, Query: query})
	if err != nil {
		return nil, err
	}

	assert.Equal(x.t, query, f.Query, "the returned filter carries the query as asked")

	ids := make([]uint64, 0, len(set))
	for _, r := range set {
		ids = append(ids, r.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

func TestRecordRefPathFilter(t *testing.T) {
	var (
		x   = newRefFixture(t)
		req = require.New(t)
	)

	for _, c := range []struct {
		query string
		want  []uint64
	}{
		{"account.industry = 'Tech'", []uint64{x.c1.ID, x.c3.ID}},
		{"account.industry LIKE 'Ret%'", []uint64{x.c2.ID}},
		{"account.industry = 'Mining'", []uint64{}},
		// multi-value paths ('id' IN field) are not exercised here: SQLite's
		// JSON array containment never matches a literal; Postgres does
		{"account.industry = 'Tech' AND ownedBy.handle = 'other'", []uint64{x.c1.ID}},
		{"ownedBy.email = 'owner@example.com'", []uint64{x.c3.ID}},
		{"ownedBy.handle = 'other'", []uint64{x.c1.ID, x.c2.ID}},
	} {
		got, err := x.search(c.query)
		req.NoError(err, c.query)
		req.Equal(c.want, got, c.query)
	}

	_, err := x.search("ownedBy.email LIKE 'owner%'")
	req.ErrorContains(err, "only '='")

	_, err = x.search("ownedBy.name = 'Owner'")
	req.ErrorContains(err, "exposes email, handle")

	_, err = x.search("account.nope = 'x'")
	req.ErrorContains(err, `has no field "nope"`)

	t.Log("an account the caller cannot read does not match")
	x.deny(x.a3.RbacResource(), "read")
	got, err := x.search("account.industry = 'Tech'")
	req.NoError(err)
	req.Equal([]uint64{x.c1.ID}, got)

	t.Log("a target field the caller cannot read is refused, not probed")
	x.deny(x.industry.RbacResource(), "record.value.read")
	_, err = x.search("account.industry = 'Tech'")
	req.ErrorContains(err, "not allowed to read")
}

func TestRecordRefPathFilterMatchLimit(t *testing.T) {
	var (
		x   = newRefFixture(t)
		req = require.New(t)
	)

	for i := 0; i < RefPathMatchLimit+1; i++ {
		r := &types.Record{ID: uint64(10000 + i), NamespaceID: x.ns.ID, ModuleID: x.accounts.ID, Values: types.RecordValueSet{{Name: "industry", Value: "Bulk"}}}
		_, err := x.svc.dal.Create(x.ctx, ModelRef(x.svc, x.accounts.ID).ToFilter(), nil, r)
		req.NoError(err)
	}

	_, err := x.search("account.industry = 'Bulk'")
	req.ErrorContains(err, fmt.Sprintf("more than %d", RefPathMatchLimit))
}

func TestRecordExpand(t *testing.T) {
	var (
		x     = newRefFixture(t)
		req   = require.New(t)
		paths = []string{"account.industry", "related.industry", "ownedBy.email"}
	)

	rr := types.RecordSet{x.c1, x.c2, x.c3}

	exp, err := x.svc.Expand(x.ctx, x.ns.ID, x.contacts.ID, rr, paths)
	req.NoError(err)
	req.Equal(map[string][]string{
		"account.industry": {"Tech"},
		"related.industry": {"Retail", "Tech"},
		"ownedBy.email":    {"other@example.com"},
	}, exp[x.c1.ID])
	req.Equal(map[string][]string{
		"account.industry": {"Tech"},
		"ownedBy.email":    {"owner@example.com"},
	}, exp[x.c3.ID])

	_, err = x.svc.Expand(x.ctx, x.ns.ID, x.contacts.ID, rr, []string{"ownedBy.password"})
	req.ErrorContains(err, "exposes name, email, handle")

	t.Log("an account the caller cannot read contributes nothing")
	x.deny(x.a3.RbacResource(), "read")
	exp, err = x.svc.Expand(x.ctx, x.ns.ID, x.contacts.ID, rr, paths)
	req.NoError(err)
	req.Equal([]string{"Retail"}, exp[x.c1.ID]["related.industry"])
	req.NotContains(exp[x.c3.ID], "account.industry")

	t.Log("a target field the caller cannot read is refused")
	x.deny(x.industry.RbacResource(), "record.value.read")
	_, err = x.svc.Expand(x.ctx, x.ns.ID, x.contacts.ID, rr, paths)
	req.ErrorContains(err, "not allowed to read")
}

func TestRecordRefPathIterator(t *testing.T) {
	var (
		x    = newRefFixture(t)
		req  = require.New(t)
		seen []uint64
	)

	err := x.svc.Iterator(x.ctx, types.RecordFilter{
		NamespaceID: x.ns.ID,
		ModuleID:    x.contacts.ID,
		Query:       "account.industry = 'Tech'",
	}, func(_ context.Context, ev eventbus.Event) error {
		seen = append(seen, ev.(interface{ Record() *types.Record }).Record().ID)
		return nil
	}, "")
	req.NoError(err)
	sort.Slice(seen, func(i, j int) bool { return seen[i] < seen[j] })
	req.Equal([]uint64{x.c1.ID, x.c3.ID}, seen)
}

func TestRecordPrepareQuery(t *testing.T) {
	var (
		x   = newRefFixture(t)
		req = require.New(t)
	)

	got, err := x.svc.PrepareExportQuery(x.ctx, x.ns.ID, x.contacts.ID, "account.industry = 'Retail'")
	req.NoError(err)
	req.Equal(fmt.Sprintf("(account IN ('%d'))", x.a2.ID), got)

	got, err = x.svc.PrepareExportQuery(x.ctx, x.ns.ID, x.contacts.ID, "name = 'Ann'")
	req.NoError(err)
	req.Equal("name = 'Ann'", got)
}
