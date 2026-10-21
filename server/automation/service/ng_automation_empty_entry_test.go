package service

import (
	"fmt"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/stretchr/testify/require"
)

// A null in any of a TAQ's lists is refused by name, on create and on update.
func TestNgAutomation_EmptyEntryRefused(t *testing.T) {
	cases := map[string]func(a *types.NgAutomation){
		"trigger":                    func(a *types.NgAutomation) { a.Triggers = append(a.Triggers, nil) },
		"step":                       func(a *types.NgAutomation) { a.Steps = append(a.Steps, nil) },
		"path":                       func(a *types.NgAutomation) { a.Paths = append(a.Paths, nil) },
		`argument on step "step_21"`: func(a *types.NgAutomation) { a.Steps[0].Arguments = []*types.Expr{nil} },
		`result on step "step_21"`:   func(a *types.NgAutomation) { a.Steps[0].Results = []*types.Expr{nil} },
	}

	n := 0
	for entry, spoil := range cases {
		n++
		t.Run(entry, func(t *testing.T) {
			h := newTAQProjectHarness(t)

			bad := validTAQ(0, fmt.Sprintf("empty_entry_create_%d", n), true)
			spoil(bad)
			_, err := h.svc.Create(h.ctx, bad)
			requireEmptyEntry(t, err, entry)

			res, err := h.svc.Create(h.ctx, validTAQ(0, fmt.Sprintf("empty_entry_update_%d", n), true))
			require.NoError(t, err)

			upd := res.Clone()
			spoil(upd)
			_, err = h.svc.Update(h.ctx, upd)
			requireEmptyEntry(t, err, entry)
		})
	}
}

func requireEmptyEntry(t *testing.T, err error, entry string) {
	t.Helper()
	require.Error(t, err)

	var e *errors.Error
	require.ErrorAs(t, err, &e)
	require.Equal(t, "emptyEntry", e.Meta()["type"])
	require.Equal(t, "the TAQ has an empty "+entry, e.Error())
	require.Equal(t, entry, e.Meta()["entry"], "the translation fills {{entry}} from string meta")
}
