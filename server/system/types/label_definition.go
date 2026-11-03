package types

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/crusttech/human/server/pkg/filter"
	"golang.org/x/text/unicode/norm"
)

type (
	// LabelDefinitionFilter is the hand-written counterpart of the
	// filter.struct block in system/label_definition.cue.
	LabelDefinitionFilter struct {
		LabelDefinitionID []uint64 `json:"labelDefinitionID"`
		TenantID          uint64   `json:"tenantID,string,omitempty"`
		ProjectID         uint64   `json:"projectID,string,omitempty"`
		IncludeGlobal     bool     `json:"includeGlobal,omitempty"`
		GlobalOnly        bool     `json:"globalOnly,omitempty"`
		Key               []string `json:"key,omitempty"`
		Query             string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*LabelDefinition) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// LabelHues are the colours a label can be drawn in: the palette page and
// project icons are drawn in, in its order (lib/vue utils/hues.ts). A label
// stores the name, never a hex code.
var LabelHues = []string{
	"violet", "indigo", "teal", "orange", "red", "rose", "blue",
	"purple", "emerald", "green", "amber", "slate", "gray",
}

const (
	LabelHueDefault  = "gray"
	LabelIconDefault = "pi pi-tag"
)

var (
	labelIcon        = regexp.MustCompile(`^pi pi-[a-z0-9-]+$`)
	labelKeyInvalid  = regexp.MustCompile(`[^a-z0-9_\-.]+`)
	labelKeyDashRuns = regexp.MustCompile(`-{2,}`)
)

func IsLabelHue(s string) bool { return slices.Contains(LabelHues, s) }

func IsLabelIcon(s string) bool { return labelIcon.MatchString(s) }

// LabelKeyFromName derives the key resources store from a label's name:
// lower case, accents dropped, anything but letters, digits, '_', '-' and '.'
// turned into '-'. It returns "" when nothing usable is left.
func LabelKeyFromName(name string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(strings.TrimSpace(name))) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}

	key := labelKeyInvalid.ReplaceAllString(b.String(), "-")
	key = labelKeyDashRuns.ReplaceAllString(key, "-")
	key = strings.TrimLeft(key, "0123456789_-.")
	key = strings.TrimRight(key, "_-.")

	if len(key) > 64 {
		key = strings.TrimRight(key[:64], "_-.")
	}

	return key
}
