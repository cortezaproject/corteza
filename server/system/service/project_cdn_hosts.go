package service

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
	"golang.org/x/net/html"
)

// A project version's own code — its custom apps, the Custom, Content and
// IFrame blocks of its pages and its templates — may load files only from the hosts
// of the version's approved CDNs, and from cdnjs unless the version has
// switched it off. What is named is checked when the code is stored.

// ProjectCdnjsAllowed reports whether a version's code may load from cdnjs.
func ProjectCdnjsAllowed(ctx context.Context, s store.Projects, projectID uint64) (bool, error) {
	p, err := store.LookupProjectByID(ctx, s, projectID)
	if err != nil {
		if errors.IsNotFound(err) {
			return true, nil
		}
		return false, err
	}
	return !p.Config.CdnjsOff, nil
}

// ProjectAllowedOrigins are the origins a project version's own code may load
// files from: every host of its approved CDNs, and cdnjs while it is on.
func ProjectAllowedOrigins(ctx context.Context, s store.Storer, projectID uint64) ([]string, error) {
	cc, _, err := store.SearchProjectCdns(ctx, s, types.ProjectCdnFilter{ProjectID: projectID, Status: types.CdnStatusApproved})
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(cc)+1)
	for _, c := range cc {
		out = append(out, c.Meta.Hosts...)
	}

	on, err := ProjectCdnjsAllowed(ctx, s, projectID)
	if err != nil {
		return nil, err
	}
	if on {
		out = append(out, types.CdnjsOrigin)
	}
	return out, nil
}

// CheckProjectOrigins refuses the first of origins not among allowed, naming
// it and where it is approved.
func CheckProjectOrigins(origins, allowed []string) error {
	for _, o := range origins {
		if slices.Contains(allowed, o) {
			continue
		}
		if o == types.CdnjsOrigin {
			return fmt.Errorf("%s is switched off for this project version; switch it on in Setup › Content Delivery Networks", o)
		}
		return fmt.Errorf("%s is not an approved content delivery network of this project version; add and approve it in Setup › Content Delivery Networks", o)
	}
	return nil
}

// CheckProjectHTML refuses HTML that loads a file from an origin not among
// allowed.
func CheckProjectHTML(source string, allowed []string) error {
	return CheckProjectOrigins(HTMLOrigins(source), allowed)
}

var (
	// The elements a document loads a file through, and the attributes that
	// name it. A link (<a>) or a form is a navigation, and an embedded page
	// (<iframe>) is not a file a CDN serves.
	htmlLoadAttrs = map[string][]string{
		"script": {"src"},
		"link":   {"href"},
		"img":    {"src", "srcset"},
		"source": {"src", "srcset"},
		"video":  {"src", "poster"},
		"audio":  {"src"},
		"track":  {"src"},
		"embed":  {"src"},
		"object": {"data"},
		"input":  {"src"},
		"image":  {"href", "xlink:href"},
		"use":    {"href", "xlink:href"},
	}

	cssURL    = regexp.MustCompile(`(?i)url\(\s*['"]?([^'")\s]+)`)
	cssImport = regexp.MustCompile(`(?i)@import\s+['"]([^'"]+)`)
)

// HTMLOrigins are the origins an HTML document loads files from: script,
// stylesheet, image, media and font addresses in its elements, its style
// attributes and its <style> blocks. Relative addresses, data: URIs and ones
// built by a template expression are not origins.
func HTMLOrigins(source string) []string {
	var (
		out     []string
		inStyle bool
		add     = func(raw string) {
			if o := originOf(raw); o != "" && !slices.Contains(out, o) {
				out = append(out, o)
			}
		}
		css = func(text string) {
			for _, m := range cssURL.FindAllStringSubmatch(text, -1) {
				add(m[1])
			}
			for _, m := range cssImport.FindAllStringSubmatch(text, -1) {
				add(m[1])
			}
		}
	)

	z := html.NewTokenizer(strings.NewReader(source))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return out
		case html.TextToken:
			if inStyle {
				css(string(z.Text()))
			}
		case html.EndTagToken:
			if name, _ := z.TagName(); string(name) == "style" {
				inStyle = false
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data == "style" {
				inStyle = true
			}
			for _, at := range t.Attr {
				key := strings.ToLower(at.Key)
				if key == "style" {
					css(at.Val)
					continue
				}
				if !slices.Contains(htmlLoadAttrs[t.Data], key) {
					continue
				}
				if key == "srcset" {
					for _, part := range strings.Split(at.Val, ",") {
						if f := strings.Fields(part); len(f) > 0 {
							add(f[0])
						}
					}
					continue
				}
				add(at.Val)
			}
		}
	}
}

// originOf is the origin of an absolute or protocol-relative address, "" for
// any other.
func originOf(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, "{{") {
		return ""
	}
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return u.Scheme + "://" + strings.ToLower(u.Host)
}

// PageOrigins are the origins a page's Custom blocks declare or load files
// from, its Content blocks load files from and its IFrame blocks embed by a
// fixed address. An IFrame that reads its address from a record field names
// no origin here.
func PageOrigins(blocks composeTypes.PageBlocks) []string {
	var out []string
	add := func(oo []string) {
		for _, o := range oo {
			if !slices.Contains(out, o) {
				out = append(out, o)
			}
		}
	}
	for _, b := range blocks {
		switch b.Kind {
		case "Custom":
			add(cast.ToStringSlice(b.Options["origins"]))
			add(HTMLOrigins(cast.ToString(b.Options["source"])))
		case "Content":
			add(HTMLOrigins(cast.ToString(b.Options["body"])))
		case "IFrame":
			if o := originOf(cast.ToString(b.Options["src"])); o != "" {
				add([]string{o})
			}
		}
	}
	return out
}

// projectOriginUses is what of a project version's own code names each
// origin: its custom apps by their declared origins and what their source
// loads, its pages by their Custom, Content and IFrame blocks, and its templates by
// what their markup loads.
func projectOriginUses(ctx context.Context, s store.Storer, projectID uint64) (map[string][]types.ProjectCdnUse, error) {
	out := map[string][]types.ProjectCdnUse{}
	note := func(origins []string, use types.ProjectCdnUse) {
		for _, o := range origins {
			out[o] = append(out[o], use)
		}
	}

	aa, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	for _, app := range aa {
		if app.SourceMeta == nil {
			continue
		}
		name := app.Name
		if app.Unify != nil && app.Unify.Name != "" {
			name = app.Unify.Name
		}
		origins := append(slices.Clone(app.SourceMeta.Origins), HTMLOrigins(app.Source)...)
		note(slices.Compact(origins), types.ProjectCdnUse{Kind: types.CdnUseApplication, ID: app.ID, Name: name})
	}

	p, err := store.LookupProjectByID(ctx, s, projectID)
	if err != nil {
		return nil, err
	}
	if p.Config.NamespaceID != 0 {
		pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{NamespaceID: p.Config.NamespaceID})
		if err != nil {
			return nil, err
		}
		for _, pg := range pp {
			note(PageOrigins(pg.Blocks), types.ProjectCdnUse{Kind: types.CdnUsePage, ID: pg.ID, Name: pg.Title})
		}
	}

	tt, _, err := store.SearchTemplates(ctx, s, types.TemplateFilter{
		Check: func(t *types.Template) (bool, error) { return t.ProjectID == projectID, nil },
	})
	if err != nil {
		return nil, err
	}
	for _, t := range tt {
		name := t.Meta.Short
		if name == "" {
			name = t.Handle
		}
		note(HTMLOrigins(t.Template), types.ProjectCdnUse{Kind: types.CdnUseTemplate, ID: t.ID, Name: name})
	}

	return out, nil
}
