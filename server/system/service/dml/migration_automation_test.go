package dml

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

type (
	fixedMapping struct{ mp *types.DmlMapping }

	fixedNamespace struct{ ns *composeTypes.Namespace }

	fixedModule struct{ mod *composeTypes.Module }

	// sourceDal serves rows as the source table and an empty target.
	sourceDal struct{ rows []map[string]any }

	// rowIterator walks a fixed set of rows.
	rowIterator struct {
		rows []map[string]any
		pos  int
	}

	// dispatchingRecords creates records the way the record service does as
	// far as events go: one afterCreate per record, on the caller's context.
	dispatchingRecords struct {
		bus interface {
			WaitForEach(context.Context, eventbus.Event) error
		}
		created int
	}

	recordCreated struct{}
)

func (f fixedMapping) LookupByID(context.Context, uint64) (*types.DmlMapping, error) {
	return f.mp, nil
}

func (f fixedNamespace) FindByHandle(context.Context, string) (*composeTypes.Namespace, error) {
	return f.ns, nil
}

func (f fixedNamespace) Create(context.Context, *composeTypes.Namespace) (*composeTypes.Namespace, error) {
	return f.ns, nil
}

func (f fixedModule) FindByHandle(context.Context, uint64, string) (*composeTypes.Module, error) {
	return f.mod, nil
}

func (f fixedModule) Create(context.Context, *composeTypes.Module) (*composeTypes.Module, error) {
	return f.mod, nil
}

func (f fixedModule) Update(context.Context, *composeTypes.Module) (*composeTypes.Module, error) {
	return f.mod, nil
}

func (d sourceDal) SearchExternalModels(context.Context, uint64) (dal.ModelSet, error) {
	return dal.ModelSet{{Ident: "lead"}}, nil
}

func (d sourceDal) SearchExternalData(context.Context, uint64, *dal.Model, filter.Filter) (dal.Iterator, error) {
	return &rowIterator{rows: d.rows, pos: -1}, nil
}

func (d sourceDal) Search(context.Context, dal.ModelRef, dal.OperationSet, filter.Filter) (dal.Iterator, error) {
	return &rowIterator{pos: -1}, nil
}

func (d sourceDal) Update(context.Context, dal.ModelRef, dal.OperationSet, ...dal.ValueGetter) error {
	return nil
}

func (d sourceDal) Delete(context.Context, dal.ModelRef, dal.OperationSet, ...dal.ValueGetter) error {
	return nil
}

func (i *rowIterator) Next(context.Context) bool {
	i.pos++
	return i.pos < len(i.rows)
}

func (i *rowIterator) More(uint, dal.ValueGetter) error { return nil }
func (i *rowIterator) Err() error                       { return nil }
func (i *rowIterator) Close() error                     { return nil }

func (i *rowIterator) Scan(dst dal.ValueSetter) error {
	for k, v := range i.rows[i.pos] {
		if err := dst.SetValue(k, 0, v); err != nil {
			return err
		}
	}
	return nil
}

func (i *rowIterator) BackCursor(dal.ValueGetter) (*filter.PagingCursor, error)    { return nil, nil }
func (i *rowIterator) ForwardCursor(dal.ValueGetter) (*filter.PagingCursor, error) { return nil, nil }

func (recordCreated) ResourceType() string                  { return "compose:record" }
func (recordCreated) EventType() string                     { return "afterCreate" }
func (recordCreated) Match(eventbus.ConstraintMatcher) bool { return true }

func (r *dispatchingRecords) Bulk(ctx context.Context, _ bool, oo ...*composeTypes.RecordBulkOperation) ([]composeTypes.RecordBulkOperationResult, error) {
	out := make([]composeTypes.RecordBulkOperationResult, len(oo))
	for i, op := range oo {
		rec := *op.Record
		rec.ID = id.Next()
		out[i] = composeTypes.RecordBulkOperationResult{Record: &rec}
		r.created++

		if err := r.bus.WaitForEach(ctx, recordCreated{}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *dispatchingRecords) Search(context.Context, composeTypes.RecordFilter) (composeTypes.RecordSet, composeTypes.RecordFilter, error) {
	return nil, composeTypes.RecordFilter{}, nil
}

// A publish migration writes every record and runs no record automation for
// it -- a migrated record is not a new one -- while other handlers still hear
// the creates, and a create outside the migration still runs automation.
func TestMigrationRunsNoRecordAutomation(t *testing.T) {
	var (
		req = require.New(t)
		ctx = context.Background()
		bus = eventbus.New()

		automation, other int
	)

	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	req.NoError(err)
	req.NoError(store.Upgrade(ctx, zap.NewNop(), s))

	bus.Register(func(context.Context, eventbus.Event) error { automation++; return nil },
		eventbus.For("compose:record"), eventbus.On("afterCreate"), eventbus.Automation())
	bus.Register(func(context.Context, eventbus.Event) error { other++; return nil },
		eventbus.For("compose:record"), eventbus.On("afterCreate"))

	ns := &composeTypes.Namespace{ID: id.Next(), Slug: "target"}
	mod := &composeTypes.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "lead", Fields: composeTypes.ModuleFieldSet{
		{Name: "title", Kind: "String"},
	}}
	mp := &types.DmlMapping{
		ID: id.Next(), ConnectionID: id.Next(), NamespaceHandle: ns.Slug,
		SourceIdent: "lead", ModuleHandle: "lead",
		Columns: types.DmlColumnMapSet{{SourceIdent: "title", FieldName: "title"}},
	}
	records := &dispatchingRecords{bus: bus}

	im := NewImporter(fixedMapping{mp}, nil, fixedModule{mod}, sourceDal{rows: []map[string]any{
		{"title": "one", SrcRecordID: uint64(1001)},
		{"title": "two", SrcRecordID: uint64(1002)},
	}}, records, fixedNamespace{ns}, s, nil)

	mig := im.NewMigration()
	req.NoError(mig.Run(ctx, mp.ID))

	req.Equal(2, records.created, "every source record is written")
	req.Len(mig.idMap, 2)
	req.Equal(0, automation, "migrated records must not run record automation")
	req.Equal(2, other, "non-automation handlers still hear the creates")

	_, err = records.Bulk(ctx, true, &composeTypes.RecordBulkOperation{
		Record:    &composeTypes.Record{ModuleID: mod.ID, NamespaceID: ns.ID},
		Operation: composeTypes.OperationTypeCreate,
	})
	req.NoError(err)
	req.Equal(1, automation, "a create outside the migration runs automation")
}
