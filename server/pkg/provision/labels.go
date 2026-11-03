package provision

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// labelCatalogue gives every label key in use a global catalogue entry, named
// after the key, grey with the tag icon. A key that has, or ever had, an entry
// in any scope is left alone, so a deleted entry stays deleted; bookkeeping
// keys never get one.
func labelCatalogue(ctx context.Context, log *zap.Logger, s store.Storer) error {
	ll, _, err := store.SearchLabels(ctx, s, labelTypes.LabelFilter{})
	if err != nil {
		return err
	}

	seen := make(map[string]bool)
	keys := make([]string, 0)
	for _, l := range ll {
		if seen[l.Name] || label.IsSystemKey(l.Name) {
			continue
		}
		seen[l.Name] = true
		keys = append(keys, l.Name)
	}

	if len(keys) == 0 {
		return nil
	}

	dd, _, err := store.SearchLabelDefinitions(ctx, s, types.LabelDefinitionFilter{
		Key:     keys,
		Deleted: filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	defined := make(map[string]bool, len(dd))
	for _, d := range dd {
		defined[d.Key] = true
	}

	for _, k := range keys {
		if defined[k] {
			continue
		}

		d := &types.LabelDefinition{
			ID:        id.Next(),
			Key:       k,
			Name:      k,
			Color:     types.LabelHueDefault,
			Icon:      types.LabelIconDefault,
			CreatedAt: *now(),
		}

		if err = store.CreateLabelDefinition(ctx, s, d); err != nil {
			return err
		}

		log.Info("label added to the catalogue", zap.String("key", k))
	}

	return nil
}
