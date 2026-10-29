package dml

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// rejectingRecords refuses every record whose title is in reject, the way
// Bulk reports a value-level rejection: ValueError set, Error nil.
type rejectingRecords struct {
	reject map[string]bool
	err    error
}

func (r rejectingRecords) Bulk(_ context.Context, _ bool, oo ...*composeTypes.RecordBulkOperation) ([]composeTypes.RecordBulkOperationResult, error) {
	out := make([]composeTypes.RecordBulkOperationResult, len(oo))
	for i, op := range oo {
		if !r.reject[op.Record.Values.Get("title", 0).Value] {
			rec := *op.Record
			rec.ID = id.Next()
			out[i] = composeTypes.RecordBulkOperationResult{Record: &rec}
			continue
		}
		if r.err != nil {
			out[i] = composeTypes.RecordBulkOperationResult{Error: r.err}
			continue
		}
		out[i] = composeTypes.RecordBulkOperationResult{ValueError: &composeTypes.RecordValueErrorSet{Set: []composeTypes.RecordValueError{
			{Kind: "invalidValue", Message: "invalid value", Meta: map[string]any{"field": "title"}},
		}}}
	}
	return out, nil
}

func (rejectingRecords) Search(context.Context, composeTypes.RecordFilter) (composeTypes.RecordSet, composeTypes.RecordFilter, error) {
	return nil, composeTypes.RecordFilter{}, nil
}

func runFailingMigration(t *testing.T, records ComposeRecordSvc) error {
	t.Helper()
	req := require.New(t)
	ctx := context.Background()

	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	req.NoError(err)
	req.NoError(store.Upgrade(ctx, zap.NewNop(), s))

	ns := &composeTypes.Namespace{ID: id.Next(), Slug: "target"}
	mod := &composeTypes.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "lead", Fields: composeTypes.ModuleFieldSet{
		{Name: "title", Kind: "String"},
	}}
	mp := &types.DmlMapping{
		ID: id.Next(), ConnectionID: id.Next(), NamespaceHandle: ns.Slug,
		SourceIdent: "lead", ModuleHandle: "lead",
		Columns: types.DmlColumnMapSet{{SourceIdent: "title", FieldName: "title"}},
	}

	im := NewImporter(fixedMapping{mp}, nil, fixedModule{mod}, sourceDal{rows: []map[string]any{
		{"title": "good", SrcRecordID: uint64(1001)},
		{"title": "bad", SrcRecordID: uint64(1002)},
	}}, records, fixedNamespace{ns}, s, nil)

	return im.NewMigration().Run(ctx, mp.ID)
}

func TestMigrationNamesWhyARecordFailed(t *testing.T) {
	err := runFailingMigration(t, rejectingRecords{reject: map[string]bool{"bad": true}})
	require.Error(t, err)
	require.ErrorContains(t, err, "1 of 2 records could not be migrated")
	require.ErrorContains(t, err, "1002", "the source record that failed")
	require.ErrorContains(t, err, "title", "the field it failed on")
	require.ErrorContains(t, err, "invalid value", "why it failed")
}

func TestMigrationNamesAnOperationError(t *testing.T) {
	err := runFailingMigration(t, rejectingRecords{reject: map[string]bool{"bad": true}, err: errors.New("model 0 does not exist")})
	require.Error(t, err)
	require.ErrorContains(t, err, "1002")
	require.ErrorContains(t, err, "model 0 does not exist")
}
