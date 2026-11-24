package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// ProjectPackagePlatformRef is a resource outside the project that a rule of
// the package's roles names, as it is found on another instance: an
// application by its name, a namespace by its slug, a module, page or chart
// by its handle in that namespace, a field by its name in that module and a
// page layout by its handle in that page.
type ProjectPackagePlatformRef struct {
	Ref       uint64 `json:"ref,string"`
	Kind      string `json:"kind"`
	Handle    string `json:"handle"`
	Namespace string `json:"namespace,omitempty"`
	// The module of a field, the page of a page layout
	Parent string `json:"parent,omitempty"`
}

const (
	platformApplication = "application"
	platformNamespace   = "namespace"
	platformModule      = "module"
	platformPage        = "page"
	platformChart       = "chart"
	platformField       = "field"
	platformLayout      = "page layout"
)

func (r ProjectPackagePlatformRef) String() string {
	switch {
	case r.Parent != "":
		return fmt.Sprintf("%s %q in %s/%s", r.Kind, r.Handle, r.Namespace, r.Parent)
	case r.Namespace != "":
		return fmt.Sprintf("%s %q in %s", r.Kind, r.Handle, r.Namespace)
	}
	return fmt.Sprintf("%s %q", r.Kind, r.Handle)
}

// packagePlatformRefs names the resources outside the project that the rules
// name. A segment of the project's own, its namespace and what is in it, is
// left to the copy, which repoints it.
func packagePlatformRefs(ctx context.Context, s store.Storer, ownNamespaceID uint64, rules []*rbac.Rule) (out []ProjectPackagePlatformRef, err error) {
	seen := map[uint64]bool{}
	add := func(r ProjectPackagePlatformRef) {
		if !seen[r.Ref] {
			seen[r.Ref] = true
			out = append(out, r)
		}
	}

	for _, rule := range rules {
		kind, ids := rbacPathIDs(rule.Resource)
		switch {
		case kind == types.ApplicationResourceType && len(ids) > 0:
			app, err := store.LookupApplicationByID(ctx, s, ids[0])
			if errors.IsNotFound(err) {
				continue
			} else if err != nil {
				return nil, err
			}
			if app.ProjectID == 0 {
				add(ProjectPackagePlatformRef{Ref: app.ID, Kind: platformApplication, Handle: app.Name})
			}

		case strings.HasPrefix(kind, "corteza::compose:") && len(ids) > 0 && ids[0] != ownNamespaceID:
			if err = composePlatformRefs(ctx, s, kind, ids, add); err != nil {
				return nil, err
			}
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Ref < out[j].Ref })
	return
}

// composePlatformRefs adds what a compose rule names in a namespace of no
// project: the namespace, then the module, page or chart, then a field or a
// page layout
func composePlatformRefs(ctx context.Context, s store.Storer, kind string, ids []uint64, add func(ProjectPackagePlatformRef)) error {
	ns, err := store.LookupComposeNamespaceByID(ctx, s, ids[0])
	if errors.IsNotFound(err) {
		return nil
	} else if err != nil {
		return err
	}
	if ns.ProjectID != 0 {
		return nil
	}
	add(ProjectPackagePlatformRef{Ref: ns.ID, Kind: platformNamespace, Handle: ns.Slug})
	if len(ids) < 2 {
		return nil
	}

	switch kind {
	case composeTypes.ModuleResourceType, composeTypes.ModuleFieldResourceType, composeTypes.RecordResourceType:
		m, err := store.LookupComposeModuleByID(ctx, s, ids[1])
		if errors.IsNotFound(err) {
			return nil
		} else if err != nil {
			return err
		}
		add(ProjectPackagePlatformRef{Ref: m.ID, Kind: platformModule, Handle: m.Handle, Namespace: ns.Slug})
		if kind == composeTypes.ModuleFieldResourceType && len(ids) > 2 {
			f, err := store.LookupComposeModuleFieldByID(ctx, s, ids[2])
			if errors.IsNotFound(err) {
				return nil
			} else if err != nil {
				return err
			}
			add(ProjectPackagePlatformRef{Ref: f.ID, Kind: platformField, Handle: f.Name, Namespace: ns.Slug, Parent: m.Handle})
		}

	case composeTypes.PageResourceType, composeTypes.PageLayoutResourceType:
		p, err := store.LookupComposePageByID(ctx, s, ids[1])
		if errors.IsNotFound(err) {
			return nil
		} else if err != nil {
			return err
		}
		add(ProjectPackagePlatformRef{Ref: p.ID, Kind: platformPage, Handle: p.Handle, Namespace: ns.Slug})
		if kind == composeTypes.PageLayoutResourceType && len(ids) > 2 {
			l, err := store.LookupComposePageLayoutByID(ctx, s, ids[2])
			if errors.IsNotFound(err) {
				return nil
			} else if err != nil {
				return err
			}
			add(ProjectPackagePlatformRef{Ref: l.ID, Kind: platformLayout, Handle: l.Handle, Namespace: ns.Slug, Parent: p.Handle})
		}

	case composeTypes.ChartResourceType:
		c, err := store.LookupComposeChartByID(ctx, s, ids[1])
		if errors.IsNotFound(err) {
			return nil
		} else if err != nil {
			return err
		}
		add(ProjectPackagePlatformRef{Ref: c.ID, Kind: platformChart, Handle: c.Handle, Namespace: ns.Slug})
	}
	return nil
}

// rbacPathIDs splits a rule's resource into its type and the IDs of its path,
// up to the first segment that is not one
func rbacPathIDs(res string) (kind string, ids []uint64) {
	pp := strings.Split(res, "/")
	for _, p := range pp[1:] {
		id, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			break
		}
		ids = append(ids, id)
	}
	return pp[0], ids
}

// pointRulesAtThisInstance points each rule's segment naming a resource
// outside the project at this instance's resource of the same name or
// handle. A rule naming one this instance does not have is left out, and
// what it named is listed.
func pointRulesAtThisInstance(ctx context.Context, s store.Storer, refs []ProjectPackagePlatformRef, rules []*rbac.Rule) (kept []*rbac.Rule, notCarried []string, err error) {
	if len(refs) == 0 {
		return rules, nil, nil
	}

	here, err := resolvePlatformRefs(ctx, s, refs)
	if err != nil {
		return nil, nil, err
	}
	byRef := make(map[uint64]ProjectPackagePlatformRef, len(refs))
	for _, r := range refs {
		byRef[r.Ref] = r
	}

	left := map[string]int{}
	for _, rule := range rules {
		pp := strings.Split(rule.Resource, "/")
		var missing *ProjectPackagePlatformRef
		for i := 1; i < len(pp); i++ {
			id, err := strconv.ParseUint(pp[i], 10, 64)
			if err != nil {
				continue
			}
			ref, named := byRef[id]
			if !named {
				continue
			}
			if to := here[id]; to != 0 {
				pp[i] = strconv.FormatUint(to, 10)
			} else {
				missing = &ref
				break
			}
		}
		if missing != nil {
			left[missing.String()]++
			continue
		}
		rule.Resource = strings.Join(pp, "/")
		kept = append(kept, rule)
	}

	for what, n := range left {
		notCarried = append(notCarried, fmt.Sprintf("%s is not here: %d %s left out", what, n, plural(n, "rule", "rules")))
	}
	sort.Strings(notCarried)
	return kept, notCarried, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// resolvePlatformRefs finds each ref on this instance among the resources of
// no project; zero for one that is not here
func resolvePlatformRefs(ctx context.Context, s store.Storer, refs []ProjectPackagePlatformRef) (map[uint64]uint64, error) {
	out := make(map[uint64]uint64, len(refs))
	namespaces := map[string]uint64{}
	parents := map[string]uint64{}

	nsID := func(slug string) (uint64, error) {
		if id, ok := namespaces[slug]; ok {
			return id, nil
		}
		var id uint64
		if slug != "" {
			ns, err := store.LookupComposeNamespaceBySlug(ctx, s, slug)
			if err != nil && !errors.IsNotFound(err) {
				return 0, err
			}
			if err == nil && ns.ProjectID == 0 && ns.DeletedAt == nil {
				id = ns.ID
			}
		}
		namespaces[slug] = id
		return id, nil
	}

	// namespaces, then modules and pages, then what is in them
	order := map[string]int{platformApplication: 0, platformNamespace: 0, platformModule: 1, platformPage: 1, platformChart: 1, platformField: 2, platformLayout: 2}
	sorted := append([]ProjectPackagePlatformRef(nil), refs...)
	sort.SliceStable(sorted, func(i, j int) bool { return order[sorted[i].Kind] < order[sorted[j].Kind] })

	for _, r := range sorted {
		if r.Handle == "" {
			continue
		}
		switch r.Kind {
		case platformApplication:
			set, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{Name: r.Handle})
			if err != nil {
				return nil, err
			}
			for _, a := range set {
				if a.ProjectID == 0 && a.DeletedAt == nil && a.Name == r.Handle {
					out[r.Ref] = a.ID
					break
				}
			}

		case platformNamespace:
			id, err := nsID(r.Handle)
			if err != nil {
				return nil, err
			}
			out[r.Ref] = id

		case platformModule, platformPage, platformChart:
			ns, err := nsID(r.Namespace)
			if err != nil || ns == 0 {
				if err != nil {
					return nil, err
				}
				continue
			}
			var id uint64
			switch r.Kind {
			case platformModule:
				m, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, ns, r.Handle)
				if err == nil && m.DeletedAt == nil {
					id = m.ID
				} else if err != nil && !errors.IsNotFound(err) {
					return nil, err
				}
			case platformPage:
				p, err := store.LookupComposePageByNamespaceIDHandle(ctx, s, ns, r.Handle)
				if err == nil && p.DeletedAt == nil {
					id = p.ID
				} else if err != nil && !errors.IsNotFound(err) {
					return nil, err
				}
			case platformChart:
				c, err := store.LookupComposeChartByNamespaceIDHandle(ctx, s, ns, r.Handle)
				if err == nil && c.DeletedAt == nil {
					id = c.ID
				} else if err != nil && !errors.IsNotFound(err) {
					return nil, err
				}
			}
			out[r.Ref] = id
			parents[r.Kind+"\x00"+r.Namespace+"\x00"+r.Handle] = id

		case platformField:
			m := parents[platformModule+"\x00"+r.Namespace+"\x00"+r.Parent]
			if m == 0 {
				continue
			}
			f, err := store.LookupComposeModuleFieldByModuleIDName(ctx, s, m, r.Handle)
			if err == nil && f.DeletedAt == nil {
				out[r.Ref] = f.ID
			} else if err != nil && !errors.IsNotFound(err) {
				return nil, err
			}

		case platformLayout:
			ns, err := nsID(r.Namespace)
			if err != nil {
				return nil, err
			}
			p := parents[platformPage+"\x00"+r.Namespace+"\x00"+r.Parent]
			if ns == 0 || p == 0 {
				continue
			}
			l, err := store.LookupComposePageLayoutByNamespaceIDPageIDHandle(ctx, s, ns, p, r.Handle)
			if err == nil && l.DeletedAt == nil {
				out[r.Ref] = l.ID
			} else if err != nil && !errors.IsNotFound(err) {
				return nil, err
			}
		}
	}
	return out, nil
}
