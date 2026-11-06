package agentic

import (
	"encoding/json"
	"fmt"

	"github.com/jmoiron/sqlx/types"

	"github.com/crusttech/human/server/system/agentic/iconargs"
)

// DefaultModuleIcon is the icon a module is created with when none is given.
const DefaultModuleIcon = "pi pi-database"

// newModuleTileArgs is a create tool's tile arguments: the icon given, or the
// default one when the call names none. An empty icon still means none.
func newModuleTileArgs(args map[string]any) map[string]any {
	if _, given := args["icon"]; given {
		return args
	}
	out := map[string]any{"icon": DefaultModuleIcon}
	if color, given := args["color"]; given {
		out["color"] = color
	}
	return out
}

// applyModuleTile sets meta.icon and meta.color from a tool's `icon` and
// `color` arguments: the preset icon and palette colour of the module's tile
// wherever the module is shown. The rest of meta stays as it is; an argument not given
// leaves its key alone, and an empty one removes it.
func applyModuleTile(args map[string]any, meta types.JSONText) (types.JSONText, error) {
	_, iconGiven := args["icon"]
	_, colorGiven := args["color"]
	if !iconGiven && !colorGiven {
		return meta, nil
	}

	m := map[string]any{}
	if len(meta) > 0 && string(meta) != "null" {
		if err := json.Unmarshal(meta, &m); err != nil {
			return nil, fmt.Errorf("module meta is not a JSON object: %w", err)
		}
	}

	icon, _ := m["icon"].(string)
	color, _ := m["color"].(string)
	if err := iconargs.Apply(args, &icon, &color); err != nil {
		return nil, err
	}

	set := func(key, v string) {
		if v == "" {
			delete(m, key)
		} else {
			m[key] = v
		}
	}
	set("icon", icon)
	set("color", color)

	out, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return types.JSONText(out), nil
}
