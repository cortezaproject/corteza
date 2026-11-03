package envoy

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// matchupApplicationsCustom finds the stored application each node stands for.
// A registry application (one with a section URL, such as desk/) is the stored
// one with that URL, so an application that merely carries its name never
// stands in for it. Any other application is found by ID, then by name.
func (e StoreEncoder) matchupApplicationsCustom(ctx context.Context, s store.Storer, uu map[int]types.Application, _ envoyx.NodeSet, nn envoyx.NodeSet) (err error) {
	aa, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{})
	if err != nil {
		return
	}

	var (
		byID      = make(map[uint64]*types.Application, len(aa))
		byName    = make(map[string]*types.Application, len(aa))
		bySection = make(map[string]*types.Application, len(aa))
	)
	for _, a := range aa {
		byID[a.ID] = a
		byName[a.Name] = a
		if url := a.SectionURL(); url != "" {
			bySection[url] = a
		}
	}

	for i, n := range nn {
		if res, ok := n.Resource.(*types.Application); ok {
			if url := res.SectionURL(); url != "" {
				if a, ok := bySection[url]; ok {
					uu[i] = *a
				}
				continue
			}
		}

		for _, idf := range n.Identifiers.Slice {
			if id, err := strconv.ParseUint(idf, 10, 64); err == nil {
				if a, ok := byID[id]; ok {
					uu[i] = *a
					break
				}
			}
			if a, ok := byName[idf]; ok {
				uu[i] = *a
				break
			}
		}
	}

	return
}
