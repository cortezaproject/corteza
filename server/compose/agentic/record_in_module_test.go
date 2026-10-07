package agentic

import (
	"context"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

// The record service finds a record by ID whatever module is named; a record
// of another module is refused rather than read through the wrong fields.
func TestFindRecordInModuleRefusesAnotherModulesRecord(t *testing.T) {
	orig := findRecordByID
	t.Cleanup(func() { findRecordByID = orig })
	findRecordByID = func(_ context.Context, _, _, recID uint64) (*cmpTypes.Record, error) {
		return &cmpTypes.Record{ID: recID, ModuleID: 7}, nil
	}

	rec, err := findRecordInModule(t.Context(), 1, 7, 99)
	require.NoError(t, err)
	require.EqualValues(t, 99, rec.ID)

	_, err = findRecordInModule(t.Context(), 1, 8, 99)
	require.EqualError(t, err, "record 99 is not in this module: it is a record of module 7 — name that module")
}
