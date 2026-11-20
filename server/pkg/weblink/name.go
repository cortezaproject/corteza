package weblink

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/weburl"
)

var (
	// A web address, or a path standing as a word of its own.
	textLink    = regexp.MustCompile(`(?:^|[\s(])(https?://[^\s<>"']+|/[A-Za-z][^\s<>"']*)`)
	textLinkEnd = regexp.MustCompile(`[.,;:!?)\]}]+$`)
	quoteBreaks = strings.NewReplacer(`"`, `'`, "\n", " ", "\r", " ")
)

// Name is text with each link into @Human followed by what it points at, as
// the caller in ctx sees it: its kind and IDs, and the name and place a chip
// shows when the caller may read it.
// "/agentic/12/edit" reads `/agentic/12/edit (agent 12, "Triage")`. Only a
// path and a link to this instance's own host count.
func Name(ctx context.Context, text string) string {
	base, _ := url.Parse(weburl.Base())
	var (
		b  strings.Builder
		at int
	)
	for _, m := range textLink.FindAllStringSubmatchIndex(text, -1) {
		link := textLinkEnd.ReplaceAllString(text[m[2]:m[3]], "")
		u, err := url.Parse(link)
		if err != nil || (u.Host != "" && (base == nil || !strings.EqualFold(u.Host, base.Host))) {
			continue
		}
		ref, ok := weburl.Parse(link)
		if !ok {
			continue
		}

		what := Describe(ref)
		if p := Resolve(ctx, link); p.Readable {
			if p.Label != "" {
				what += `, "` + quoteBreaks.Replace(p.Label) + `"`
			}
			if p.Context != "" {
				what += `, in "` + quoteBreaks.Replace(p.Context) + `"`
			}
		}

		end := m[2] + len(link)
		b.WriteString(text[at:end] + " (" + what + ")")
		at = end
	}
	b.WriteString(text[at:])
	return b.String()
}

// Describe is what ref points at in the words the agent tools use:
// "record 3, page 2, in namespace crm".
func Describe(ref weburl.Ref) string {
	kind := ref.Kind
	if i := strings.IndexByte(kind, ':'); i >= 0 {
		kind = kind[i+1:]
	}
	kind = strings.ReplaceAll(kind, "-", " ")
	if kind == "ng automation" {
		kind = "TAQ"
	}

	parts := []string{kind}
	switch {
	case kind == "project approval":
		parts[0] += " " + ref.Panel
		parts = append(parts, "project version "+strconv.FormatUint(ref.ID, 10))
	case ref.ID != 0:
		parts[0] += " " + strconv.FormatUint(ref.ID, 10)
	case kind == "namespace":
		parts[0] += " " + ref.Slug
	}
	if ref.ModuleID != 0 {
		parts = append(parts, "module "+strconv.FormatUint(ref.ModuleID, 10))
	}
	if ref.PageID != 0 {
		parts = append(parts, "page "+strconv.FormatUint(ref.PageID, 10))
	}
	if ref.Slug != "" && kind != "namespace" {
		parts = append(parts, "in namespace "+ref.Slug)
	}
	if ref.Stage != "" {
		parts = append(parts, "stage "+ref.Stage)
	}
	if ref.Section != "" {
		parts = append(parts, "section "+ref.Section)
	}
	if ref.Panel != "" && kind == "project" {
		parts = append(parts, "item "+ref.Panel+" of that section")
	}
	return strings.Join(parts, ", ")
}
