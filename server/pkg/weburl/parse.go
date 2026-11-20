package weburl

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Ref is what a webapp link points at: its resource kind, as the webapp's
// resource kinds name it, and the identifiers its path carries.
type Ref struct {
	Kind string

	// Slug is a Compose namespace's.
	Slug string
	ID   uint64
	// PageID and ModuleID locate a record; PageID alone is a page's.
	PageID   uint64
	ModuleID uint64
	// Stage and Section are a project console's place; Panel is the item
	// open in its side pane.
	Stage   string
	Section string
	Panel   string
}

type linkPattern struct {
	re   *regexp.Regexp
	kind string
	ref  func(m []string, q url.Values) (Ref, bool)
}

const (
	slugPart = `([A-Za-z0-9][A-Za-z0-9_-]*)`
	idPart   = `([1-9][0-9]{0,19})`
)

func parseID(s string) uint64 {
	v, _ := strconv.ParseUint(s, 10, 64)
	return v
}

func onlyID(m []string, _ url.Values) (Ref, bool) {
	return Ref{ID: parseID(m[1])}, true
}

func inNamespace(m []string, _ url.Values) (Ref, bool) {
	return Ref{Slug: m[1], ID: parseID(m[2])}, true
}

// patterns mirror the builders in weburl.go; parse_test.go holds each
// builder's link to the kind it parses back to.
var patterns = []linkPattern{
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `/pages/` + idPart + `/records/` + idPart + `$`), kind: "compose:record",
		ref: func(m []string, _ url.Values) (Ref, bool) {
			return Ref{Slug: m[1], PageID: parseID(m[2]), ID: parseID(m[3])}, true
		}},
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `/admin/modules/` + idPart + `/records/` + idPart + `(?:/edit)?$`), kind: "compose:record",
		ref: func(m []string, _ url.Values) (Ref, bool) {
			return Ref{Slug: m[1], ModuleID: parseID(m[2]), ID: parseID(m[3])}, true
		}},
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `/pages/` + idPart + `$`), kind: "compose:page", ref: inNamespace},
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `/admin/pages/` + idPart + `/builder$`), kind: "compose:page", ref: inNamespace},
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `/admin/modules/` + idPart + `(?:/edit|/records)?$`), kind: "compose:module", ref: inNamespace},
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `/admin/charts/` + idPart + `/edit$`), kind: "compose:chart", ref: inNamespace},
	{re: regexp.MustCompile(`^/compose/namespace/` + slugPart + `(?:/pages)?$`), kind: "compose:namespace",
		ref: func(m []string, _ url.Values) (Ref, bool) { return Ref{Slug: m[1]}, true }},

	// A Manage section with ?panel= is one request; any other project path is
	// the project.
	{re: regexp.MustCompile(`^/projects/` + idPart + `/manage/([A-Za-z]+)$`), kind: "system:project-request",
		ref: func(m []string, q url.Values) (Ref, bool) {
			if p := parseID(q.Get("panel")); p > 0 {
				return Ref{ID: p, Stage: "manage", Section: m[2]}, true
			}
			return Ref{}, false
		}},
	{re: regexp.MustCompile(`^/projects/` + idPart + `(?:/([A-Za-z]+)(?:/([A-Za-z]+))?)?$`), kind: "system:project",
		ref: func(m []string, q url.Values) (Ref, bool) {
			ref := Ref{ID: parseID(m[1]), Stage: m[2], Section: m[3]}
			if p := parseID(q.Get("panel")); p > 0 && m[3] != "" {
				ref.Panel = strconv.FormatUint(p, 10)
			}
			return ref, true
		}},
	// An approval's panel is its project version and its request, "12-a1".
	{re: regexp.MustCompile(`^/desk/approvals$`), kind: "system:project-approval",
		ref: func(_ []string, q url.Values) (Ref, bool) {
			version, request, ok := strings.Cut(q.Get("panel"), "-")
			if v := parseID(version); ok && v > 0 && request != "" {
				return Ref{ID: v, Panel: request}, true
			}
			return Ref{}, false
		}},
	{re: regexp.MustCompile(`^/desk/([A-Za-z]+)$`), kind: "system:project-request",
		ref: func(m []string, q url.Values) (Ref, bool) {
			if p := parseID(q.Get("panel")); p > 0 && m[1] != "approvals" {
				return Ref{ID: p, Stage: "manage", Section: m[1]}, true
			}
			return Ref{}, false
		}},

	{re: regexp.MustCompile(`^/admin/system/users/` + idPart + `$`), kind: "system:user", ref: onlyID},
	{re: regexp.MustCompile(`^/admin/system/roles/` + idPart + `$`), kind: "system:role", ref: onlyID},
	{re: regexp.MustCompile(`^/admin/system/user-groups/` + idPart + `$`), kind: "system:user-group", ref: onlyID},
	{re: regexp.MustCompile(`^/admin/system/applications/` + idPart + `$`), kind: "system:application", ref: onlyID},
	{re: regexp.MustCompile(`^/app/` + idPart + `$`), kind: "system:application", ref: onlyID},
	{re: regexp.MustCompile(`^/messaging/` + idPart + `$`), kind: "system:chat-room", ref: onlyID},
	{re: regexp.MustCompile(`^/agentic/` + idPart + `/edit$`), kind: "system:agent", ref: onlyID},
	{re: regexp.MustCompile(`^/chatbot/` + idPart + `/edit$`), kind: "system:chatbot", ref: onlyID},
	{re: regexp.MustCompile(`^/workflow/` + idPart + `/edit$`), kind: "automation:workflow", ref: onlyID},
	{re: regexp.MustCompile(`^/taq/builder/` + idPart + `$`), kind: "automation:ng-automation", ref: onlyID},
	{re: regexp.MustCompile(`^/admin/system/auth-clients/` + idPart + `$`), kind: "system:auth-client", ref: onlyID},
}

// Parse reads what a webapp link points at, from its path and query alone;
// which host it names is the caller's to check. A link no builder here
// produces is not a Ref.
func Parse(link string) (Ref, bool) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		return Ref{}, false
	}
	path := u.Path
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}

	for _, p := range patterns {
		m := p.re.FindStringSubmatch(path)
		if m == nil {
			continue
		}
		ref, ok := p.ref(m, u.Query())
		if !ok {
			continue
		}
		ref.Kind = p.kind
		return ref, true
	}
	return Ref{}, false
}
