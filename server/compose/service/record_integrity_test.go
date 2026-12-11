package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// integrityFixture is a deals module whose secret field a limited user may
// update but not read, and the writer and limited contexts on it
type integrityFixture struct {
	svc             *record
	grant           func(context.Context, ...*rbac.Rule) error
	ns              *types.Namespace
	mod             *types.Module
	writer, limited context.Context
	writerRole      uint64
	limitedRole     uint64
}

func newIntegrityFixture(t *testing.T) *integrityFixture {
	var (
		req     = require.New(t)
		rs      = rbac.NewService(zap.NewNop(), nil)
		modConf = types.ModuleConfig{DAL: types.ModuleConfigDAL{ConnectionID: 1}}

		u      = &sysTypes.User{ID: nextID()}
		ns     = &types.Namespace{ID: nextID()}
		mod    = &types.Module{ID: nextID(), NamespaceID: ns.ID, Config: modConf}
		name   = &types.ModuleField{ID: nextID(), ModuleID: mod.ID, Name: "name", Kind: "String"}
		secret = &types.ModuleField{ID: nextID(), ModuleID: mod.ID, Name: "secret", Kind: "String"}

		writerRole, limitedRole = nextID(), nextID()
	)

	svc := makeTestRecordService(t, rs, u, ns, mod, name, secret)
	rs.UpdateRoles(rbac.CommonRole.Make(writerRole, "writer"), rbac.CommonRole.Make(limitedRole, "limited"))

	ctx := context.Background()
	for _, r := range []*rbac.Rule{
		rbac.AllowRule(writerRole, mod.RbacResource(), "record.create"),
		rbac.AllowRule(writerRole, types.ModuleRbacResource(0, 0), "records.search"),
		rbac.AllowRule(writerRole, types.RecordRbacResource(0, 0, 0), "read"),
		rbac.AllowRule(writerRole, types.RecordRbacResource(0, 0, 0), "update"),
		rbac.AllowRule(writerRole, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read"),
		rbac.AllowRule(writerRole, types.ModuleFieldRbacResource(0, 0, 0), "record.value.update"),

		rbac.AllowRule(limitedRole, types.ModuleRbacResource(0, 0), "records.search"),
		rbac.AllowRule(limitedRole, types.RecordRbacResource(0, 0, 0), "read"),
		rbac.AllowRule(limitedRole, types.RecordRbacResource(0, 0, 0), "update"),
		rbac.AllowRule(limitedRole, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read"),
		rbac.AllowRule(limitedRole, types.ModuleFieldRbacResource(0, 0, 0), "record.value.update"),
		rbac.DenyRule(limitedRole, secret.RbacResource(), "record.value.read"),
	} {
		req.NoError(rs.Grant(ctx, r))
	}

	return &integrityFixture{
		svc:         svc,
		grant:       rs.Grant,
		ns:          ns,
		mod:         mod,
		writer:      auth.SetIdentityToContext(ctx, auth.Authenticated(u.ID, writerRole)),
		limited:     auth.SetIdentityToContext(ctx, auth.Authenticated(u.ID, limitedRole)),
		writerRole:  writerRole,
		limitedRole: limitedRole,
	}
}

func (x *integrityFixture) create(t *testing.T, name, secret string) *types.Record {
	r, _, err := x.svc.Create(x.writer, &types.Record{NamespaceID: x.ns.ID, ModuleID: x.mod.ID, Values: types.RecordValueSet{
		{Name: "name", Value: name},
		{Name: "secret", Value: secret},
	}})
	verifyRecErrSet(t, err)
	return r
}

func (x *integrityFixture) stored(t *testing.T, id uint64) *types.Record {
	r, _, err := x.svc.FindByID(x.writer, x.ns.ID, x.mod.ID, id)
	require.NoError(t, err)
	return r
}

func value(r *types.Record, name string) string {
	if v := r.Values.Get(name, 0); v != nil {
		return v.Value
	}
	return ""
}

// A form never sends a value its user can not read, so a save leaving it out
// must not clear it; one that names it still writes it.
func TestRecordSaveKeepsValuesTheCallerCannotRead(t *testing.T) {
	var (
		req = require.New(t)
		x   = newIntegrityFixture(t)
		r   = x.create(t, "Big deal", "s1")
	)

	_, _, err := x.svc.Update(x.limited, &types.Record{ID: r.ID, NamespaceID: x.ns.ID, ModuleID: x.mod.ID, Values: types.RecordValueSet{
		{Name: "name", Value: "Bigger deal"},
	}})
	verifyRecErrSet(t, err)
	req.Equal("Bigger deal", value(x.stored(t, r.ID), "name"))
	req.Equal("s1", value(x.stored(t, r.ID), "secret"), "a value the caller can not read survives a save that leaves it out")

	_, _, err = x.svc.Update(x.limited, &types.Record{ID: r.ID, NamespaceID: x.ns.ID, ModuleID: x.mod.ID, Values: types.RecordValueSet{
		{Name: "name", Value: "Bigger deal"},
		{Name: "secret", Value: "s2"},
	}})
	verifyRecErrSet(t, err)
	req.Equal("s2", value(x.stored(t, r.ID), "secret"), "a save that names it writes it")

	_, _, err = x.svc.Update(x.writer, &types.Record{ID: r.ID, NamespaceID: x.ns.ID, ModuleID: x.mod.ID, Values: types.RecordValueSet{
		{Name: "name", Value: "Bigger deal"},
	}})
	verifyRecErrSet(t, err)
	req.Empty(value(x.stored(t, r.ID), "secret"), "a caller who reads it clears it by leaving it out")
}

// A patch naming records changes every one of them or none.
func TestRecordBulkPatchByIDChangesAllOrNone(t *testing.T) {
	var (
		req = require.New(t)
		x   = newIntegrityFixture(t)

		open     = x.create(t, "open", "")
		hidden   = x.create(t, "hidden", "")
		readOnly = x.create(t, "read-only", "")
		ctx      = context.Background()
	)
	req.NoError(x.grant(ctx, rbac.DenyRule(x.limitedRole, hidden.RbacResource(), "read")))
	req.NoError(x.grant(ctx, rbac.DenyRule(x.limitedRole, readOnly.RbacResource(), "update")))

	patch := func(ids ...uint64) error {
		return x.svc.BulkModifyByFilter(x.limited, types.RecordFilter{NamespaceID: x.ns.ID, ModuleID: x.mod.ID, RecordID: ids},
			types.RecordValueSet{{Name: "name", Value: "patched"}}, types.OperationTypePatch)
	}

	req.ErrorIs(patch(open.ID, hidden.ID), RecordErrNotFound(), "a record the caller can not read")
	req.Equal("open", value(x.stored(t, open.ID), "name"))

	req.ErrorIs(patch(open.ID, readOnly.ID), RecordErrNotAllowedToUpdate(), "a record the caller can not update")
	req.Equal("open", value(x.stored(t, open.ID), "name"))

	req.NoError(patch(open.ID))
	req.Equal("patched", value(x.stored(t, open.ID), "name"))
}

// A delete or undelete naming records changes every one of them or none.
func TestRecordBulkDeleteByIDChangesAllOrNone(t *testing.T) {
	var (
		req = require.New(t)
		x   = newIntegrityFixture(t)

		open   = x.create(t, "open", "")
		hidden = x.create(t, "hidden", "")
		kept   = x.create(t, "kept", "")
		ctx    = context.Background()
	)
	req.NoError(x.grant(ctx,
		rbac.AllowRule(x.limitedRole, types.RecordRbacResource(0, 0, 0), "delete"),
		rbac.AllowRule(x.limitedRole, types.RecordRbacResource(0, 0, 0), "undelete"),
		rbac.DenyRule(x.limitedRole, hidden.RbacResource(), "read"),
		rbac.DenyRule(x.limitedRole, kept.RbacResource(), "delete"),
		rbac.DenyRule(x.limitedRole, kept.RbacResource(), "undelete"),
	))

	bulk := func(op types.OperationType, deleted filter.State, ids ...uint64) error {
		return x.svc.BulkModifyByFilter(x.limited, types.RecordFilter{NamespaceID: x.ns.ID, ModuleID: x.mod.ID, RecordID: ids, Deleted: deleted}, nil, op)
	}
	isDeleted := func(r *types.Record) bool { return x.stored(t, r.ID).DeletedAt != nil }

	req.ErrorIs(bulk(types.OperationTypeDelete, filter.StateExcluded, open.ID, hidden.ID), RecordErrNotFound(), "a record the caller can not read")
	req.False(isDeleted(open))
	req.False(isDeleted(hidden))

	req.ErrorIs(bulk(types.OperationTypeDelete, filter.StateExcluded, open.ID, kept.ID), RecordErrNotAllowedToDelete(), "a record the caller can not delete")
	req.False(isDeleted(open))

	req.NoError(bulk(types.OperationTypeDelete, filter.StateExcluded, open.ID))
	req.True(isDeleted(open))

	req.NoError(x.grant(ctx,
		rbac.AllowRule(x.writerRole, types.RecordRbacResource(0, 0, 0), "delete"),
		rbac.AllowRule(x.writerRole, types.RecordRbacResource(0, 0, 0), "undelete"),
	))
	req.NoError(x.svc.BulkModifyByFilter(x.writer, types.RecordFilter{NamespaceID: x.ns.ID, ModuleID: x.mod.ID, RecordID: []uint64{hidden.ID, kept.ID}}, nil, types.OperationTypeDelete))
	req.True(isDeleted(hidden))
	req.True(isDeleted(kept))

	req.ErrorIs(bulk(types.OperationTypeUndelete, filter.StateInclusive, open.ID, hidden.ID), RecordErrNotFound(), "a record the caller can not read")
	req.True(isDeleted(open))
	req.True(isDeleted(hidden))

	req.ErrorIs(bulk(types.OperationTypeUndelete, filter.StateInclusive, open.ID, kept.ID), RecordErrNotAllowedToUndelete(), "a record the caller can not undelete")
	req.True(isDeleted(open))

	req.NoError(bulk(types.OperationTypeUndelete, filter.StateInclusive, open.ID))
	req.False(isDeleted(open))
}
