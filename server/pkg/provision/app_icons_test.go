package provision

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/types"
)

func TestAppIcons(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	app := func(name string, meta types.ApplicationMeta, unify types.ApplicationUnify, projectID uint64) uint64 {
		a := &types.Application{ID: id.Next(), Name: name, Meta: &meta, Unify: &unify, ProjectID: projectID, CreatedAt: *now()}
		require.NoError(t, store.CreateApplication(ctx, s, a))
		return a.ID
	}

	desk := app("Service Desk", types.ApplicationMeta{}, types.ApplicationUnify{Url: "desk/", Logo: "applications/projects.png", Icon: "applications/projects.png"}, 0)
	slashed := app("Projects", types.ApplicationMeta{}, types.ApplicationUnify{Url: "/project", Logo: "applications/projects.png"}, 0)
	custom := app("Google", types.ApplicationMeta{}, types.ApplicationUnify{Url: "www.google.com"}, 0)
	ownColor := app("Agentic", types.ApplicationMeta{Color: "rose"}, types.ApplicationUnify{Url: "agentic/", Logo: "applications/agentic.png"}, 0)
	ownIcon := app("Mine", types.ApplicationMeta{Icon: "pi pi-heart", Color: "red"}, types.ApplicationUnify{Url: "taq/", Logo: "applications/taq.png"}, 0)
	uploaded := app("Branded", types.ApplicationMeta{}, types.ApplicationUnify{Url: "compose/", Logo: "/api/system/attachment/1/logo.png", LogoID: 42}, 0)
	linked := app("Linked", types.ApplicationMeta{}, types.ApplicationUnify{Url: "one/", Logo: "https://example.com/logo.png"}, 0)
	inProject := app("Project app", types.ApplicationMeta{}, types.ApplicationUnify{Url: "app/1"}, 7)

	read := func(appID uint64) *types.Application {
		a, err := store.LookupApplicationByID(ctx, s, appID)
		require.NoError(t, err)
		return a
	}

	for range 2 {
		require.NoError(t, appIcons(ctx, zap.NewNop(), s))

		a := read(desk)
		require.Equal(t, "pi pi-ticket", a.Meta.Icon)
		require.Equal(t, "amber", a.Meta.Color)
		require.Empty(t, a.Unify.Logo)
		require.Empty(t, a.Unify.Icon)

		require.Equal(t, "pi pi-folder", read(slashed).Meta.Icon)

		a = read(custom)
		require.Equal(t, "pi pi-window-maximize", a.Meta.Icon)
		require.Equal(t, "teal", a.Meta.Color)

		a = read(ownColor)
		require.Equal(t, "pi pi-sparkles", a.Meta.Icon)
		require.Equal(t, "rose", a.Meta.Color, "a colour the admin picked stays")

		a = read(ownIcon)
		require.Equal(t, "pi pi-heart", a.Meta.Icon)
		require.Equal(t, "applications/taq.png", a.Unify.Logo, "an app with its own icon is not touched")

		a = read(uploaded)
		require.Empty(t, a.Meta.Icon, "an uploaded logo stays the app's tile")
		require.Equal(t, uint64(42), a.Unify.LogoID)

		require.Empty(t, read(linked).Meta.Icon, "a logo given by address stays the app's tile")

		require.Equal(t, "pi pi-window-maximize", read(inProject).Meta.Icon)
	}
}

// The tiles shipped in the provisioning file are the ones the fixup gives an
// existing install, and every one of them is a preset the icon picker offers.
func TestAppIconsMatchProvisioning(t *testing.T) {
	raw, err := os.ReadFile("../../provision/101_applications/0200_applications.yaml")
	require.NoError(t, err)

	var doc struct {
		Applications []struct {
			Name string `yaml:"name"`
			Meta struct {
				Icon  string `yaml:"icon"`
				Color string `yaml:"color"`
			} `yaml:"meta"`
			Unify struct {
				Url  string `yaml:"url"`
				Logo string `yaml:"logo"`
				Icon string `yaml:"icon"`
			} `yaml:"unify"`
		} `yaml:"applications"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	require.NotEmpty(t, doc.Applications)

	for _, a := range doc.Applications {
		want, ok := builtinAppTiles[strings.Trim(a.Unify.Url, "/")]
		require.True(t, ok, "%s has no built-in tile", a.Name)
		require.Equal(t, want.icon, a.Meta.Icon, a.Name)
		require.Equal(t, want.color, a.Meta.Color, a.Name)
		require.Empty(t, a.Unify.Logo, a.Name)
		require.Empty(t, a.Unify.Icon, a.Name)
	}

	for key, tile := range builtinAppTiles {
		require.NoError(t, iconargs.Check(tile.icon, tile.color), key)
	}
	require.NoError(t, iconargs.Check(defaultAppTile.icon, defaultAppTile.color))
}
