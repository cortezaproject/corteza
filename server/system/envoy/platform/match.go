package platform

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Kinds are the system resources that travel outside a project in a
// selection or instance export
var Kinds = map[string]bool{
	types.RoleResourceType:        true,
	types.ApplicationResourceType: true,
	types.TemplateResourceType:    true,
	types.ReportResourceType:      true,
}

// Index holds the roles, applications, templates and reports of no
// project, which is where an imported one is matched
type Index struct {
	roles     types.RoleSet
	apps      types.ApplicationSet
	templates types.TemplateSet
	reports   types.ReportSet
}

// LoadIndex reads the roles (archived ones too), applications,
// templates and reports that belong to no project
func LoadIndex(ctx context.Context, s store.Storer) (x *Index, err error) {
	x = &Index{}

	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{Archived: filter.StateInclusive})
	if err != nil {
		return
	}
	for _, r := range rr {
		if r.ProjectID == 0 {
			x.roles = append(x.roles, r)
		}
	}

	aa, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{})
	if err != nil {
		return
	}
	for _, a := range aa {
		if a.ProjectID == 0 {
			x.apps = append(x.apps, a)
		}
	}

	tt, _, err := store.SearchTemplates(ctx, s, types.TemplateFilter{})
	if err != nil {
		return
	}
	for _, t := range tt {
		if t.ProjectID == 0 {
			x.templates = append(x.templates, t)
		}
	}

	pp, _, err := store.SearchReports(ctx, s, types.ReportFilter{})
	if err != nil {
		return
	}
	for _, p := range pp {
		if p.ProjectID == 0 {
			x.reports = append(x.reports, p)
		}
	}
	return
}

// Roles, Applications, Templates and Reports are what the index holds
func (x *Index) Roles() types.RoleSet               { return x.roles }
func (x *Index) Applications() types.ApplicationSet { return x.apps }
func (x *Index) Templates() types.TemplateSet       { return x.templates }
func (x *Index) Reports() types.ReportSet           { return x.reports }

// Match is the stored resource of no project an imported node stands for, nil
// when there is none: by ID, then by handle whatever its case. A registry
// application (one with a section URL) is the one with that URL; any other
// application is found by ID, then by name.
func (x *Index) Match(n *envoyx.Node) rbac.Resource {
	ids, names := n.Identifiers.Idents()

	switch n.ResourceType {
	case types.RoleResourceType:
		for _, id := range ids {
			for _, r := range x.roles {
				if r.ID == id {
					return r
				}
			}
		}
		for _, h := range names {
			for _, r := range x.roles {
				if strings.EqualFold(r.Handle, h) {
					return r
				}
			}
		}

	case types.ApplicationResourceType:
		if res, ok := n.Resource.(*types.Application); ok {
			if url := res.SectionURL(); url != "" {
				for _, a := range x.apps {
					if a.SectionURL() == url {
						return a
					}
				}
				return nil
			}
		}
		for _, id := range ids {
			for _, a := range x.apps {
				if a.ID == id {
					return a
				}
			}
		}
		for _, name := range names {
			for _, a := range x.apps {
				if a.Name == name {
					return a
				}
			}
		}

	case types.TemplateResourceType:
		for _, id := range ids {
			for _, t := range x.templates {
				if t.ID == id {
					return t
				}
			}
		}
		for _, h := range names {
			for _, t := range x.templates {
				if strings.EqualFold(t.Handle, h) {
					return t
				}
			}
		}

	case types.ReportResourceType:
		for _, id := range ids {
			for _, p := range x.reports {
				if p.ID == id {
					return p
				}
			}
		}
		for _, h := range names {
			for _, p := range x.reports {
				if strings.EqualFold(p.Handle, h) {
					return p
				}
			}
		}
	}
	return nil
}

// Template is the stored template of no project with the ID
func (x *Index) Template(ID uint64) *types.Template {
	for _, t := range x.templates {
		if t.ID == ID {
			return t
		}
	}
	return nil
}
