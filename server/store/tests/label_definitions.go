package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testLabelDefinitions(t *testing.T, s store.LabelDefinitions) {
	var (
		ctx = context.Background()

		makeNew = func(projectID uint64, key string) *types.LabelDefinition {
			return &types.LabelDefinition{
				ID:        id.Next(),
				ProjectID: projectID,
				Key:       key,
				Name:      key,
				Color:     "blue",
				Icon:      "pi pi-tag",
				CreatedAt: time.Now(),
			}
		}
	)

	t.Run("create and lookup", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateLabelDefinitions(ctx))
		res := makeNew(0, "finance")
		req.NoError(s.CreateLabelDefinition(ctx, res))

		fetched, err := s.LookupLabelDefinitionByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("finance", fetched.Key)
		req.Equal("blue", fetched.Color)
	})

	t.Run("search by scope and key", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateLabelDefinitions(ctx))

		projectID := id.Next()
		req.NoError(s.CreateLabelDefinition(ctx, makeNew(0, "global")))
		req.NoError(s.CreateLabelDefinition(ctx, makeNew(projectID, "mine")))
		req.NoError(s.CreateLabelDefinition(ctx, makeNew(id.Next(), "theirs")))

		set, _, err := s.SearchLabelDefinitions(ctx, types.LabelDefinitionFilter{ProjectID: projectID})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal("mine", set[0].Key)

		set, _, err = s.SearchLabelDefinitions(ctx, types.LabelDefinitionFilter{ProjectID: projectID, IncludeGlobal: true})
		req.NoError(err)
		req.Len(set, 2)

		set, _, err = s.SearchLabelDefinitions(ctx, types.LabelDefinitionFilter{GlobalOnly: true})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal("global", set[0].Key)

		set, _, err = s.SearchLabelDefinitions(ctx, types.LabelDefinitionFilter{Key: []string{"THEIRS"}})
		req.NoError(err)
		req.Len(set, 1)
	})

	t.Run("update", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateLabelDefinitions(ctx))
		res := makeNew(0, "finance")
		req.NoError(s.CreateLabelDefinition(ctx, res))

		res.Name = "Finance team"
		req.NoError(s.UpdateLabelDefinition(ctx, res))
		fetched, err := s.LookupLabelDefinitionByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("Finance team", fetched.Name)
	})
}
