package types

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/crusttech/human/server/pkg/resourceref"
)

// FieldRefs are the module fields a monitoring rule's steps watch: a step on
// a module names the field whose change it waits for.
func (r ProjectMonitoringRule) FieldRefs() (out []resourceref.FieldRef) {
	for i, s := range r.Meta.Steps {
		mid, _ := resourceref.FieldModule(strings.TrimPrefix(s.Target, resourceref.KindComposeModule+"/"))
		out = append(out, resourceref.FieldsAt(mid, "", fmt.Sprintf("Meta.Steps.%d.Field", i), resourceref.FieldInSetting, s.Field)...)
	}

	return
}

// FieldRefs are the module fields a sensitive data entry lists as database
// field locations: a location on a module by ID names fields by name; one
// written as text names its module by handle in Place and may name a field by
// its label, so it only may be the field. A location's Field can list several
// paths, split by "/" or ",", each ending in the field.
func (d ProjectSensitiveData) FieldRefs() (out []resourceref.FieldRef) {
	for i, l := range d.Meta.Locations {
		if normName(l.Kind) != "databasefield" {
			continue
		}

		var leaves []string
		for _, p := range strings.FieldsFunc(l.Field, func(r rune) bool { return r == '/' || r == ',' }) {
			if seg := strings.TrimSpace(p[strings.LastIndex(p, ".")+1:]); seg != "" {
				leaves = append(leaves, seg)
			}
		}

		path := fmt.Sprintf("Meta.Locations.%d.Field", i)
		if mid, _ := resourceref.FieldModule(l.ModuleID); mid != 0 {
			out = append(out, resourceref.FieldsAt(mid, "", path, resourceref.FieldInSetting, leaves...)...)
			continue
		}

		place := strings.TrimSpace(trailingModule.ReplaceAllString(l.Place, ""))
		out = append(out, resourceref.FieldsAt(0, place, path, resourceref.FieldInExpression, leaves...)...)
	}

	return
}

var trailingModule = regexp.MustCompile(`(?i)\s*module\s*$`)

// normName is a name with case and everything but letters and digits dropped.
func normName(v string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		case r >= 'A' && r <= 'Z':
			return r + 'a' - 'A'
		}
		return -1
	}, v)
}
