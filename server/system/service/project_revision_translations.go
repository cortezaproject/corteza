package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// namespaceTranslations reads the translations of a namespace and of
// everything in it: a compose resource names its namespace first
func namespaceTranslations(ctx context.Context, s store.Storer, namespaceID uint64) (out types.ResourceTranslationSet, err error) {
	all, _, err := store.SearchResourceTranslations(ctx, s, types.ResourceTranslationFilter{Deleted: filter.StateExcluded})
	if err != nil {
		return nil, err
	}

	ns := strconv.FormatUint(namespaceID, 10)
	for _, t := range all {
		if pp := strings.Split(t.Resource, "/"); len(pp) > 1 && pp[1] == ns {
			out = append(out, t)
		}
	}
	return
}

// cloneResourceTranslations gives the draft's namespace, modules, fields,
// pages, layouts and charts the translations of the ones they were copied
// from. A translation the draft already has is kept.
func cloneResourceTranslations(ctx context.Context, s store.Storer, c *projectClone) error {
	from, err := namespaceTranslations(ctx, c.src, c.parent.Config.NamespaceID)
	if err != nil || len(from) == 0 {
		return err
	}

	have, err := namespaceTranslations(ctx, s, c.draft.Config.NamespaceID)
	if err != nil {
		return err
	}
	key := func(t *types.ResourceTranslation) string {
		return t.Lang.String() + "\x00" + t.Resource + "\x00" + t.K
	}
	seen := make(map[string]bool, len(have))
	for _, t := range have {
		seen[key(t)] = true
	}

	for _, t := range from {
		pp := strings.Split(t.Resource, "/")
		copied := true
		for i := 1; i < len(pp); i++ {
			id, err := strconv.ParseUint(pp[i], 10, 64)
			if err != nil {
				continue
			}
			mapped, ok := c.ids.lookupAny(id)
			if !ok {
				copied = false
				break
			}
			pp[i] = strconv.FormatUint(mapped, 10)
		}
		if !copied {
			continue
		}

		cp := *t
		cp.ID, cp.Resource, cp.CreatedAt, cp.UpdatedAt = nextID(), strings.Join(pp, "/"), *now(), nil
		if seen[key(&cp)] {
			continue
		}
		seen[key(&cp)] = true
		if err = store.CreateResourceTranslation(ctx, s, &cp); err != nil {
			return err
		}
	}
	return nil
}

// reloadResourceTranslations lets the running instance read translations
// written straight to the store
func reloadResourceTranslations(ctx context.Context) {
	if l := locale.Global(); l != nil {
		_ = l.ReloadResourceTranslations(ctx)
	}
}
