package values

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/compose/types"
)

// A required Record field held back for a record passes that record's required
// check only; the same field of another record, and a required field of any
// other kind, are still refused.
func Test_validator_heldBackLinks(t *testing.T) {
	var (
		vldtr = validator{localeSvc: makeLocaleService()}
		m     = &types.Module{Fields: types.ModuleFieldSet{
			&types.ModuleField{Name: "parent", Kind: "Record", Required: true},
			&types.ModuleField{Name: "title", Kind: "String", Required: true},
		}}

		empty = func(out *types.RecordValueErrorSet) (ff []string) {
			for _, e := range out.Set {
				if e.Kind == "empty" {
					ff = append(ff, e.Meta["field"].(string))
				}
			}
			return
		}
	)

	held, other := &types.Record{}, &types.Record{}
	ctx := WithHeldBackLinks(context.Background(), HeldBackLinks{
		held: {"parent": true, "title": true},
	})

	require.Equal(t, []string{"parent", "title"}, empty(vldtr.Run(context.Background(), nil, m, held)), "without the mark")
	require.Equal(t, []string{"title"}, empty(vldtr.Run(ctx, nil, m, held)), "the marked record")
	require.Equal(t, []string{"parent", "title"}, empty(vldtr.Run(ctx, nil, m, other)), "another record")
}
