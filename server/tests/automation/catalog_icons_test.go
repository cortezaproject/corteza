package automation

import (
	"strings"
	"testing"

	"github.com/crusttech/human/server/automation/service"
)

// TestCatalogStepIcons holds the builder's step glyphs: every step and trigger
// names an icon, and within a category no two steps share one, so the glyph
// tells steps apart while the category's tile hue tells categories apart. A
// Before and an After trigger of one event are one step and share a glyph.
func TestCatalogStepIcons(t *testing.T) {
	byGroup := map[string]map[string]string{} // group -> icon -> step that holds it

	claim := func(group, step, icon string) {
		if icon == "" {
			t.Errorf("%s / %s has no icon", group, step)
			return
		}
		if byGroup[group] == nil {
			byGroup[group] = map[string]string{}
		}
		if other, taken := byGroup[group][icon]; taken && other != step {
			t.Errorf("%s: %q and %q share the %q icon", group, other, step, icon)
			return
		}
		byGroup[group][icon] = step
	}

	for _, fn := range service.ConstructLibrary().Functions() {
		if fn.Kind == "gateway" || strings.HasPrefix(fn.Ref, connFunctionPrefix) {
			continue
		}
		icon := ""
		if fn.Meta != nil && fn.Meta.Icon != nil {
			icon = fn.Meta.Icon.Value
		}
		claim("step:"+firstOr(fn.Groups, "System"), fn.Ref, icon)
	}

	for _, tr := range service.ConstructLibrary().Triggers() {
		if strings.HasPrefix(tr.ResourceType, connTriggerPrefix) {
			continue
		}
		icon := ""
		if tr.Meta != nil && tr.Meta.Icon != nil {
			icon = tr.Meta.Icon.Value
		}
		event := strings.TrimPrefix(strings.TrimPrefix(tr.EventType, "before"), "after")
		claim("trigger:"+firstOr(tr.Groups, "General"), tr.ResourceType+"/"+event, icon)
	}
}
