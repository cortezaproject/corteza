package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func TestLabelKeyFromName(t *testing.T) {
	for name, want := range map[string]string{
		"High priority":    "high-priority",
		"  GDPR  ":         "gdpr",
		"Čas & Šola":       "cas-sola",
		"2026 roadmap":     "roadmap",
		"team.ops_on-call": "team.ops_on-call",
		"!!!":              "",
	} {
		require.Equal(t, want, types.LabelKeyFromName(name), name)
	}
}

func TestLabelDefinitionBeforeCreate(t *testing.T) {
	s, ctx := newLabelTestStore(t)
	require.NoError(t, store.TruncateLabelDefinitions(ctx, s))
	svc := &labelDefinition{store: s}

	draft := &types.Project{ID: nextID(), Status: types.ProjectStatusDraft, TenantID: 7, CreatedAt: time.Now()}
	other := &types.Project{ID: nextID(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProject(ctx, s, draft))
	require.NoError(t, store.CreateProject(ctx, s, other))

	save := func(d *types.LabelDefinition) error {
		if err := svc.beforeCreate(ctx, d); err != nil {
			return err
		}
		d.ID = nextID()
		d.CreatedAt = time.Now()
		return store.CreateLabelDefinition(ctx, s, d)
	}

	t.Run("derives key and defaults", func(t *testing.T) {
		d := &types.LabelDefinition{Name: "High priority"}
		require.NoError(t, save(d))
		require.Equal(t, "high-priority", d.Key)
		require.Equal(t, types.LabelHueDefault, d.Color)
		require.Empty(t, d.Icon, "a label starts with no icon")
	})

	t.Run("refuses a hue outside the palette", func(t *testing.T) {
		err := save(&types.LabelDefinition{Name: "Brand", Color: "#8a3ffc"})
		require.True(t, errors.Is(err, LabelDefinitionErrInvalidColor()))
	})

	t.Run("refuses an icon that is not a PrimeIcons class", func(t *testing.T) {
		err := save(&types.LabelDefinition{Name: "Brand", Icon: "<svg>"})
		require.True(t, errors.Is(err, LabelDefinitionErrInvalidIcon()))
	})

	t.Run("refuses a name with no usable key", func(t *testing.T) {
		err := save(&types.LabelDefinition{Name: "!!!"})
		require.True(t, errors.Is(err, LabelDefinitionErrInvalidKey()))
	})

	t.Run("a project label cannot reuse a global key", func(t *testing.T) {
		err := save(&types.LabelDefinition{ProjectID: draft.ID, Name: "High priority"})
		require.True(t, errors.Is(err, LabelDefinitionErrKeyTaken()))
	})

	t.Run("two projects may share a key, and take the project's tenant", func(t *testing.T) {
		mine := &types.LabelDefinition{ProjectID: draft.ID, Name: "Onboarding"}
		require.NoError(t, save(mine))
		require.Equal(t, uint64(7), mine.TenantID)
		require.NoError(t, save(&types.LabelDefinition{ProjectID: other.ID, Name: "Onboarding"}))
	})

	t.Run("a global label cannot reuse a project key", func(t *testing.T) {
		err := save(&types.LabelDefinition{Name: "onboarding"})
		require.True(t, errors.Is(err, LabelDefinitionErrKeyTaken()))
	})

	t.Run("a published project's labels are locked", func(t *testing.T) {
		live := &types.Project{ID: nextID(), Status: "published", CreatedAt: time.Now()}
		require.NoError(t, store.CreateProject(ctx, s, live))
		require.Error(t, save(&types.LabelDefinition{ProjectID: live.ID, Name: "Late"}))
	})
}
