package envoy

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx/datasource"
	"github.com/stretchr/testify/require"
)

// readAccess hides one record and the salary field
type readAccess struct{ hiddenRecord uint64 }

func (a readAccess) CanReadRecord(_ context.Context, r *types.Record) bool {
	return r.ID != a.hiddenRecord
}

func (a readAccess) CanReadRecordValueOnModuleField(_ context.Context, f *types.ModuleField) bool {
	return f.Name != "salary"
}

func exportRows(t *testing.T, n int, ac recordReadAccess, resolveRefs bool) []datasource.RawRecord {
	var (
		ctx = context.Background()
		req = require.New(t)
		mod = &types.Module{ID: 2, NamespaceID: 1, Fields: types.ModuleFieldSet{
			{Name: "name", Kind: "String"},
			{Name: "salary", Kind: "Number"},
		}}
		vv = make([]dal.ValueGetter, 0, n)
	)

	for i := 1; i <= n; i++ {
		vv = append(vv, testRow{"ID": uint64(i), "name": fmt.Sprintf("r%d", i), "salary": fmt.Sprintf("%d", i*1000)})
	}

	iter, err := dal.InMemoryBufferWith(ctx, vv...)
	req.NoError(err)

	ip, err := mkIteratorProvider(ctx, ac, nil, nil, iter, mod, resolveRefs)
	req.NoError(err)

	var out []datasource.RawRecord
	for {
		row := make(datasource.RawRecord)
		more, err := ip.Next(ctx, row)
		req.NoError(err)
		if !more {
			return out
		}
		out = append(out, row)
	}
}

func rowNames(rr []datasource.RawRecord) (out []string) {
	for _, r := range rr {
		out = append(out, r["name"].Values...)
	}
	sort.Strings(out)
	return
}

func TestRecordExportReadAccess(t *testing.T) {
	for _, resolveRefs := range []bool{false, true} {
		t.Run(fmt.Sprintf("resolveRefs=%v", resolveRefs), func(t *testing.T) {
			req := require.New(t)

			rows := exportRows(t, 3, readAccess{hiddenRecord: 2}, resolveRefs)
			req.Equal([]string{"r1", "r3"}, rowNames(rows), "a record that can not be read is left out")
			for _, r := range rows {
				req.NotContains(r, "salary", "a field that can not be read is left out")
				req.Contains(r, "name")
			}

			rows = exportRows(t, 3, nil, resolveRefs)
			req.Len(rows, 3, "without access control everything is exported")
			req.Contains(rows[0], "salary")
		})
	}
}

// A pull that keeps nothing ends the export instead of reading past it
func TestRecordExportAllHidden(t *testing.T) {
	req := require.New(t)
	req.Empty(exportRows(t, 3, hideAll{}, true))
	req.Empty(exportRows(t, 3, hideAll{}, false))
}

type hideAll struct{}

func (hideAll) CanReadRecord(context.Context, *types.Record) bool { return false }
func (hideAll) CanReadRecordValueOnModuleField(context.Context, *types.ModuleField) bool {
	return true
}
