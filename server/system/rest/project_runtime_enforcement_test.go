package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a create or update through the webapp carries every kind's meta, so
// saving a regex, PII or classifier enforcement keeps what it checks for.
// Example: an update with patterns, detectors and a classifier stores all
// three beside the terms; none is dropped by the meta the hook rebuilds.
func TestProjectRuntimeEnforcementHooksCarryEveryKind(t *testing.T) {
	ctrl := &ProjectRuntimeEnforcement{}
	want := types.ProjectRuntimeEnforcementMeta{
		Terms:                []string{"password"},
		Patterns:             []string{`\bINV-\d+\b`},
		Detectors:            []string{"card", "iban"},
		ClassifierProviderID: 42,
		ClassifierCategories: []string{"S1"},
		Message:              "Withheld.",
		Notes:                "why",
	}

	t.Run("update", func(t *testing.T) {
		res := &types.ProjectRuntimeEnforcement{}
		require.NoError(t, ctrl.beforeUpdate(context.Background(), res, &request.ProjectRuntimeEnforcementUpdate{
			Terms: want.Terms, Patterns: want.Patterns, Detectors: want.Detectors,
			ClassifierProviderID: want.ClassifierProviderID, ClassifierCategories: want.ClassifierCategories,
			Message: want.Message, Notes: want.Notes,
		}))
		require.Equal(t, want, res.Meta)
	})

	t.Run("create", func(t *testing.T) {
		res := &types.ProjectRuntimeEnforcement{}
		require.NoError(t, ctrl.beforeCreate(context.Background(), res, &request.ProjectRuntimeEnforcementCreate{
			ProjectID: 7,
			Terms:     want.Terms, Patterns: want.Patterns, Detectors: want.Detectors,
			ClassifierProviderID: want.ClassifierProviderID, ClassifierCategories: want.ClassifierCategories,
			Message: want.Message, Notes: want.Notes,
		}))
		require.Equal(t, want, res.Meta)
		require.EqualValues(t, 7, res.ProjectID)
	})
}
