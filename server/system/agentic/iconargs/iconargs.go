// Package iconargs reads the `icon` and `color` arguments the MCP tools of
// agents, chatbots, TAQs, workflows and modules take: the preset icon and the palette
// hue of the item's tile in its section's navigation. Both are optional: an
// item with no icon has no tile, and an icon with no colour is drawn bare.
package iconargs

import (
	"fmt"
	"slices"
	"strings"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
)

// Icons are the preset icons any resource's tile can carry, as every icon
// picker offers them (lib/vue ITEM_ICONS, in the same order).
var Icons = []string{
	"pi pi-sparkles", "pi pi-comments", "pi pi-bolt", "pi pi-sitemap", "pi pi-microchip-ai", "pi pi-send", "pi pi-at",
	"pi pi-bell", "pi pi-envelope", "pi pi-inbox", "pi pi-users", "pi pi-user", "pi pi-briefcase",
	"pi pi-shield", "pi pi-chart-line", "pi pi-calendar", "pi pi-clock", "pi pi-book", "pi pi-globe",
	"pi pi-cog", "pi pi-file", "pi pi-heart", "pi pi-box", "pi pi-truck", "pi pi-search",
	"pi pi-home", "pi pi-folder", "pi pi-database", "pi pi-table", "pi pi-th-large", "pi pi-list",
	"pi pi-chart-bar", "pi pi-shopping-cart", "pi pi-wallet", "pi pi-ticket", "pi pi-check-square",
	"pi pi-list-check", "pi pi-building", "pi pi-building-columns", "pi pi-map-marker", "pi pi-flag", "pi pi-lock", "pi pi-sun",
	"pi pi-window-maximize", "pi pi-sign-in", "pi pi-server", "pi pi-id-card",
}

// Colors are the palette hues an item's tile can take (lib/vue HUE_NAMES).
var Colors = []string{
	"violet", "indigo", "teal", "orange", "red", "rose", "blue", "purple", "emerald", "green", "amber",
	"slate", "gray",
}

// IconChoices and ColorChoices list the presets for a tool's description;
// IconDoc and ColorDoc describe the arguments of a create or update tool.
var (
	IconChoices  = strings.Join(Icons, ", ")
	ColorChoices = strings.Join(Colors, ", ")

	IconDoc = `Icon of the item's tile in the section's navigation: one of ` + IconChoices +
		`. Omit to leave it as it is; an empty string clears it, and the item then has no tile.`
	ColorDoc = `Colour of the item's tile: one of ` + ColorChoices +
		`. Omit to leave it as it is; an empty string clears it, and the icon is then drawn bare, with no tile behind it.`
)

// Check refuses an icon or a colour the navigation cannot draw. Empty is
// allowed for either: it means none.
func Check(icon, color string) error {
	if icon != "" && !slices.Contains(Icons, icon) {
		return fmt.Errorf("icon %q is not one of the presets: %s", icon, IconChoices)
	}
	if color != "" && !slices.Contains(Colors, color) {
		return fmt.Errorf("color %q is not one of the palette hues: %s", color, ColorChoices)
	}
	return nil
}

// Apply sets icon and color from the arguments a tool was given and leaves
// either alone when it was not; an empty string clears it. A given value the
// navigation cannot draw is refused, and nothing is set.
func Apply(args map[string]any, icon, color *string) error {
	newIcon, iconGiven := toolkit.OptStr(args, "icon")
	newColor, colorGiven := toolkit.OptStr(args, "color")
	if err := Check(newIcon, newColor); err != nil {
		return err
	}
	if iconGiven {
		*icon = newIcon
	}
	if colorGiven {
		*color = newColor
	}
	return nil
}
