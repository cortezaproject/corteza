package types

import (
	"encoding/json"
	"reflect"
	"time"
)

// CodeSnippetsSettingName is the setting holding every code snippet as one array.
const CodeSnippetsSettingName = "code-snippets"

// The snippet fields the server keeps; a caller's values for them are ignored.
var codeSnippetStamps = []string{"createdAt", "updatedAt"}

// FillCodeSnippetIDs gives each snippet in a code-snippets setting value that
// has no id one from next, keeping every other field as stored. It reports
// whether any id was added.
func (v *SettingValue) FillCodeSnippetIDs(next func() string) (bool, error) {
	snippets, err := v.codeSnippets()
	if err != nil || snippets == nil {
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

// StampCodeSnippets prepares a code-snippets setting value for storing over
// stored (nil when there is none): every snippet gets an id, a snippet stored
// for the first time gets createdAt, and one whose content differs from its
// stored version gets updatedAt. Otherwise both are carried over from stored.
func (v *SettingValue) StampCodeSnippets(stored *SettingValue, next func() string, now time.Time) error {
	snippets, err := v.codeSnippets()
	if err != nil || snippets == nil {
		return err
	}

	before := map[string]map[string]any{}
	if stored != nil && stored.Name == v.Name {
		old, err := stored.codeSnippets()
		if err != nil {
			return err
		}
		for _, s := range old {
			if id, _ := s["id"].(string); id != "" {
				before[id] = s
			}
		}
	}

	stamp := now.UTC().Format(time.RFC3339)
	for _, s := range snippets {
		id, _ := s["id"].(string)
		if id == "" {
			id = next()
			s["id"] = id
		}

		old, known := before[id]
		for _, k := range codeSnippetStamps {
			delete(s, k)
			if known && old[k] != nil {
				s[k] = old[k]
			}
		}

		switch {
		case !known:
			s["createdAt"] = stamp
		case !sameCodeSnippet(s, old):
			s["updatedAt"] = stamp
		}
	}

	return v.SetSetting(snippets)
}

func (v *SettingValue) codeSnippets() (out []map[string]any, err error) {
	if v == nil || v.Name != CodeSnippetsSettingName || len(v.Value) == 0 {
		return nil, nil
	}

	return out, json.Unmarshal(v.Value, &out)
}

func sameCodeSnippet(a, b map[string]any) bool {
	strip := func(s map[string]any) map[string]any {
		out := make(map[string]any, len(s))
		for k, v := range s {
			out[k] = v
		}
		for _, k := range codeSnippetStamps {
			delete(out, k)
		}
		return out
	}

	return reflect.DeepEqual(strip(a), strip(b))
}
