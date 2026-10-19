package workflows

import (
	"context"
	"fmt"
	"testing"
	"time"

	autTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

// Test_iterator_records_total iterates with incTotal over more records than
// the buffer holds; total is fetched with the first page and reported on every
// iteration
func Test_iterator_records_total(t *testing.T) {
	wfexec.MaxIteratorBufferSize = 2
	defer func() {
		wfexec.MaxIteratorBufferSize = wfexec.DefaultMaxIteratorBufferSize
	}()

	var (
		ctx = bypassRBAC(context.Background())
		req = require.New(t)
	)

	loadNewScenario(ctx, t)

	ns, err := store.LookupComposeNamespaceBySlug(ctx, defStore, "ns1")
	req.NoError(err)
	mod, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, defStore, ns.ID, "mod1")
	req.NoError(err)
	mod.Fields, _, err = store.SearchComposeModuleFields(ctx, defStore, types.ModuleFieldFilter{ModuleID: []uint64{mod.ID}})
	req.NoError(err)

	for j := 0; j < 5; j++ {
		rec := &types.Record{ID: id.Next(), NamespaceID: ns.ID, ModuleID: mod.ID, CreatedAt: time.Now()}
		rec.SetModule(mod)
		rec.Values = types.RecordValueSet{{Name: "f1", Value: fmt.Sprintf("%d", j+1), RecordID: rec.ID}}
		_, err = dalutils.ComposeRecordCreate(ctx, defDal, mod, rec)
		req.NoError(err)
	}

	var (
		_, trace = mustExecWorkflow(ctx, t, "testing", autTypes.WorkflowExecParams{Trace: true})
	)

	// 6x iterator, 5x continue, 1x terminator, 1x completed
	req.Len(trace, 13)

	for j := 0; j <= 4; j++ {
		total, err := expr.Integer{}.Cast(trace[j*2].Results.GetValue()["t"])
		req.NoError(err)
		req.Equal(int64(5), total.Get().(int64), "iteration %d reports the total", j)
	}
}
