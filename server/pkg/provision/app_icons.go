package provision

import (
	"context"
	"strings"

	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type appTile struct{ icon, color string }

// builtinAppTiles are the tiles of the shipped applications, by their URL, in
// the hue of the area each opens (lib/vue CONCERN_HUES and RESOURCE_KINDS).
var builtinAppTiles = map[string]appTile{
	"home":       {"pi pi-home", "blue"},
	"project":    {"pi pi-folder", "blue"},
	"desk":       {"pi pi-ticket", "amber"},
	"compliance": {"pi pi-list-check", "rose"},
	"assistant":  {"pi pi-sparkles", "violet"},
	"messaging":  {"pi pi-send", "emerald"},
	"agentic":    {"pi pi-sparkles", "violet"},
	"chatbot":    {"pi pi-comments", "violet"},
	"taq":        {"pi pi-bolt", "orange"},
	"workflow":   {"pi pi-sitemap", "orange"},
	"compose":    {"pi pi-box", "indigo"},
	"admin":      {"pi pi-cog", "slate"},
	"one":        {"pi pi-th-large", "teal"},
}

var defaultAppTile = appTile{types.DefaultApplicationIcon, types.DefaultApplicationColor}

// shippedAppImage is an illustration the install shipped as an application's
// logo, as opposed to one an admin uploaded.
func shippedAppImage(path string) bool {
	return path == "" || strings.HasPrefix(path, "applications/")
}

func appTileFor(app *types.Application) appTile {
	if t, ok := builtinAppTiles[strings.Trim(strings.ToLower(app.Unify.Url), "/")]; ok {
		return t
	}
	return defaultAppTile
}

// appIcons gives every application that has neither its own icon nor
// an uploaded logo the tile of its kind, and drops the shipped illustration
// it showed instead.
func appIcons(ctx context.Context, log *zap.Logger, s store.Storer) error {
	aa, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{})
	if err != nil {
		return err
	}

	for _, app := range aa {
		if app.Meta == nil {
			app.Meta = &types.ApplicationMeta{}
		}
		if app.Unify == nil {
			app.Unify = &types.ApplicationUnify{}
		}
		if app.Meta.Icon != "" || app.Unify.LogoID != 0 || app.Unify.IconID != 0 ||
			!shippedAppImage(app.Unify.Logo) || !shippedAppImage(app.Unify.Icon) {
			continue
		}

		t := appTileFor(app)
		app.Meta.Icon = t.icon
		if app.Meta.Color == "" {
			app.Meta.Color = t.color
		}
		app.Unify.Logo = ""
		app.Unify.Icon = ""
		app.UpdatedAt = now()

		if err = store.UpdateApplication(ctx, s, app); err != nil {
			return err
		}
		log.Info("application tile set", zap.Uint64("applicationID", app.ID), zap.String("icon", t.icon))
	}

	return nil
}
