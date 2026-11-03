package envoy

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A built-in application (one with a section URL, such as desk/) is the one
// already there only when an application has that URL; another application
// carrying its name does not stand in for it. A custom application still
// matches by name.
func TestBuiltinApplicationsMatchByURL(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)

	existing := []*types.Application{
		{ID: id.Next(), Name: "Service Desk", Enabled: true, Unify: &types.ApplicationUnify{Url: "app/1", Kind: "custom"}},
		{ID: id.Next(), Name: "Notes", Enabled: true, Unify: &types.ApplicationUnify{Url: "app/2", Kind: "custom"}},
	}
	req.NoError(store.CreateApplication(ctx, defaultStore, existing...))

	provision := func() {
		nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeURI,
			Params: map[string]any{"uri": "file://testdata/builtin_apps"},
		})
		req.NoError(err)

		params := envoyx.EncodeParams{
			Type:   envoyx.EncodeTypeStore,
			Params: map[string]any{"storer": defaultStore, "dal": defaultDal},
		}
		gg, err := defaultEnvoy.Bake(ctx, params, nil, nodes...)
		req.NoError(err)
		req.NoError(defaultEnvoy.Encode(ctx, params, gg))
	}

	byURL := func() map[string][]*types.Application {
		aa, _, err := store.SearchApplications(ctx, defaultStore, types.ApplicationFilter{})
		req.NoError(err)
		out := map[string][]*types.Application{}
		for _, a := range aa {
			out[a.Unify.Url] = append(out[a.Unify.Url], a)
		}
		return out
	}

	provision()
	apps := byURL()
	req.Len(apps["desk/"], 1, "the built-in Service Desk is created beside the custom one of that name")
	req.Len(apps["app/1"], 1, "the custom Service Desk is left as it was")
	req.Equal(existing[0].ID, apps["app/1"][0].ID)
	req.Len(apps["app/2"], 1, "a custom application still matches by name")
	req.Empty(apps["app/999"])

	provision()
	apps = byURL()
	req.Len(apps["desk/"], 1, "provisioning again finds the built-in one by its URL")
	req.Len(apps["app/2"], 1)
	req.Empty(apps["app/999"])
}
