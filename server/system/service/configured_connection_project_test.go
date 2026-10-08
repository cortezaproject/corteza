package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/system/types"
)

// runConnectionOp calls a connection operation's handler the way a step does,
// asking for configured connection configID.
func runConnectionOp(ctx context.Context, t *testing.T, ccs []types.ConfiguredConnection, configID uint64) error {
	t.Helper()

	conn := types.Connection{ID: 1, Handle: "probe"}
	fn := operationToFunction(conn, ccs, types.ConnectionOperation{Handle: "ping"})

	in, err := expr.NewVars(map[string]any{"configurationID": configID})
	if err != nil {
		t.Fatal(err)
	}

	_, err = fn.Handler(ctx, in)
	return err
}

func TestConnectionOperationStaysInItsProject(t *testing.T) {
	ccs := []types.ConfiguredConnection{
		{ID: 101, ProjectID: 10, Name: "A's"},
		{ID: 202, ProjectID: 20, Name: "B's"},
		{ID: 303, Name: "global"},
	}

	refused := func(err error) bool { return errType(err) == "otherProject" }

	cases := []struct {
		name    string
		run     uint64
		config  uint64
		refused bool
	}{
		{"project A runs B's", 10, 202, true},
		{"project A runs the global one", 10, 303, true},
		{"an automation outside projects runs A's", 0, 101, true},
		{"project A runs its own", 10, 101, false},
		{"an automation outside projects runs the global one", 0, 303, false},
	}

	byID := map[uint64]*types.ConfiguredConnection{}
	for i := range ccs {
		byID[ccs[i].ID] = &ccs[i]
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := projectrun.With(context.Background(), c.run)

			// A refusal is asserted through the step's handler; an allowed run
			// goes on to call the connector, so it is asserted on the check.
			var err error
			if c.refused {
				err = runConnectionOp(ctx, t, ccs, c.config)
			} else {
				err = runnableInProject(ctx, byID[c.config])
			}

			if got := refused(err); got != c.refused {
				t.Fatalf("refused = %v, want %v (err: %v)", got, c.refused, err)
			}
		})
	}
}
