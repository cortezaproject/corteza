package envoy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// importAccess may update the records it lists and reads every field but secret
type importAccess struct {
	update      map[uint64]bool
	manageOwner bool
	createOwned bool
}

func (importAccess) CanReadRecord(context.Context, *types.Record) bool         { return true }
func (a importAccess) CanUpdateRecord(_ context.Context, r *types.Record) bool { return a.update[r.ID] }
func (a importAccess) CanManageOwnerOnRecord(context.Context, *types.Record) bool {
	return a.manageOwner
}
func (a importAccess) CanCreateOwnedRecordOnModule(context.Context, *types.Module) bool {
	return a.createOwned
}
func (importAccess) CanReadRecordValueOnModuleField(_ context.Context, f *types.ModuleField) bool {
	return f.Name != "secret"
}
func (importAccess) CanUpdateRecordValueOnModuleField(context.Context, *types.ModuleField) bool {
	return true
}

// An imported row is checked as a save by hand: an import used to write
// every row unchecked, and a reader overwrote a record by mapping its id.
func TestRecordImportRowsAreCheckedLikeASave(t *testing.T) {
	const invoker, creator, owner, other = uint64(10), uint64(20), uint64(30), uint64(40)
	var (
		req = require.New(t)
		ctx = auth.SetIdentityToContext(context.Background(), auth.Authenticated(invoker))
		mod = &types.Module{ID: 2, NamespaceID: 1, Fields: types.ModuleFieldSet{
			{Name: "name", Kind: "String"},
			{Name: "secret", Kind: "String"},
			{Name: "notes", Kind: "String"},
			{Name: "account", Kind: "String"},
		}}
		stored = &types.Record{ID: 5, NamespaceID: 1, ModuleID: 2, OwnedBy: owner, CreatedBy: creator, Values: types.RecordValueSet{
			{Name: "name", Value: "Big deal"},
			{Name: "secret", Value: "s3cr3t"},
			{Name: "notes", Value: "n1"},
			{Name: "account", Value: "acme"},
		}}
		mapped = map[string]bool{"name": true, "secret": true, "notes": true}
		find   = func(uint64) (*types.Record, error) { return stored.Clone(), nil }
	)

	s, err := sqlite.ConnectInMemory(ctx)
	req.NoError(err)
	req.NoError(store.Upgrade(ctx, zap.NewNop(), s))
	req.NoError(store.CreateUser(ctx, s, &sysTypes.User{ID: invoker}, &sysTypes.User{ID: owner}, &sysTypes.User{ID: other}))

	row := func(id, named uint64) *types.Record {
		return &types.Record{ID: id, NamespaceID: 1, ModuleID: 2, OwnedBy: named, CreatedBy: other, Values: types.RecordValueSet{{Name: "name", Value: "Renamed"}}}
	}

	t.Run("an existing record takes update on it", func(t *testing.T) {
		err := checkRecordImport(ctx, importAccess{}, s, find, mod, mapped, row(5, 0), 0, true)
		require.ErrorIs(t, err, service.RecordErrNotAllowedToUpdate())
	})

	t.Run("an existing record keeps its owner, creator, unmapped values and those the caller can not read", func(t *testing.T) {
		r := row(5, 0)
		require.NoError(t, checkRecordImport(ctx, importAccess{update: map[uint64]bool{5: true}}, s, find, mod, mapped, r, 0, true))
		require.Equal(t, owner, r.OwnedBy)
		require.Equal(t, creator, r.CreatedBy)
		require.Equal(t, "s3cr3t", r.Values.Get("secret", 0).Value)
		require.Equal(t, "Renamed", r.Values.Get("name", 0).Value)
		require.Equal(t, "acme", r.Values.Get("account", 0).Value, "a field the import does not map")
		require.Nil(t, r.Values.Get("notes", 0), "a mapped field the row leaves empty is cleared")
	})

	t.Run("moving an existing record to another owner takes owner rights", func(t *testing.T) {
		ac := importAccess{update: map[uint64]bool{5: true}}
		require.Error(t, checkRecordImport(ctx, ac, s, find, mod, mapped, row(5, other), other, true))
		ac.manageOwner = true
		require.NoError(t, checkRecordImport(ctx, ac, s, find, mod, mapped, row(5, other), other, true))
	})

	t.Run("a new record is the caller's unless they may create it for someone else", func(t *testing.T) {
		r := row(6, 0)
		require.NoError(t, checkRecordImport(ctx, importAccess{}, s, find, mod, mapped, r, 0, false))
		require.Equal(t, invoker, r.OwnedBy)
		require.Equal(t, invoker, r.CreatedBy)

		require.Error(t, checkRecordImport(ctx, importAccess{}, s, find, mod, mapped, row(6, other), other, false))
		require.NoError(t, checkRecordImport(ctx, importAccess{createOwned: true}, s, find, mod, mapped, row(6, other), other, false))
	})
}
