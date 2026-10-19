package types

import (
	"encoding/json"
)

// CodeSnippetsSettingName is the setting holding every code snippet as one array.
const CodeSnippetsSettingName = "code-snippets"

// FillCodeSnippetIDs gives each snippet in a code-snippets setting value that
// has no id one from next, keeping every other field as stored. It reports
// whether any id was added.
func (v *SettingValue) FillCodeSnippetIDs(next func() string) (bool, error) {
	if v == nil || v.Name != CodeSnippetsSettingName || len(v.Value) == 0 {
		return false, nil
	}

	var snippets []map[string]any
	if err := json.Unmarshal(v.Value, &snippets); err != nil || snippets == nil {
		return false, err
	}

	var added bool
	for _, s := range snippets {
		if id, _ := s["id"].(string); id == "" {
			s["id"] = next()
			added = true
		}
	}

	if !added {
		return false, nil
	}

	return true, v.SetSetting(snippets)
}
