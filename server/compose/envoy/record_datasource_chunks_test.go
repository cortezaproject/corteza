package envoy

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx/datasource"
	"github.com/stretchr/testify/require"
)

// testRow is a stored row as the DAL hands it over
type testRow map[string]any

func (r testRow) CountValues() map[string]uint {
	out := make(map[string]uint, len(r))
	for k := range r {
		out[k] = 1
	}
	return out
}

func (r testRow) GetValue(name string, _ uint) (any, error) { return r[name], nil }

func resolvedRows(t *testing.T, n int) (out []datasource.RawRecord) {
	var (
		ctx = context.Background()
		req = require.New(t)
		mod = &types.Module{ID: 2, NamespaceID: 1, Fields: types.ModuleFieldSet{{Name: "name", Kind: "String"}}}
		vv  = make([]dal.ValueGetter, 0, n)
	)

	for i := 1; i <= n; i++ {
		vv = append(vv, testRow{"ID": uint64(i), "name": fmt.Sprintf("r%d", i)})
	}

	iter, err := dal.InMemoryBufferWith(ctx, vv...)
	req.NoError(err)

	ip, err := mkIteratorProvider(ctx, nil, nil, nil, iter, mod, true)
	req.NoError(err)

	for {
		row := make(datasource.RawRecord)
		more, err := ip.Next(ctx, row)
		req.NoError(err)
		if !more {
			return
		}
		out = append(out, row)
	}
}

// More rows than one pull holds, and rows that end exactly at a pull
func TestRecordExportResolvedChunks(t *testing.T) {
	req := require.New(t)

	req.Len(resolvedRows(t, bufferPullChunkSize*2+5), bufferPullChunkSize*2+5)
	req.Len(resolvedRows(t, bufferPullChunkSize), bufferPullChunkSize)
	req.Empty(resolvedRows(t, 0))
}
