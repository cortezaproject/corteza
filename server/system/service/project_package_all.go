package service

import (
	"context"
	"sort"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// LiveProjectPackage is the package of a project's live version, under
	// the handle the project is known by
	LiveProjectPackage struct {
		ProjectID uint64
		Handle    string
		Revision  int
		Package   *ProjectPackage
	}

	// ProjectNotPackaged names a project no package was written for, and why
	ProjectNotPackaged struct {
		Handle string
		Status types.ProjectStatus
		Reason string
	}
)

// ExportLivePackages writes the live version of every project as a package,
// ordered by handle. A project that has no live version, or whose live
// version cannot be packaged, is named in skipped.
func (svc *project) ExportLivePackages(ctx context.Context) (out []LiveProjectPackage, skipped []ProjectNotPackaged, err error) {
	set, _, err := store.SearchProjects(ctx, svc.store, types.ProjectFilter{LiveOrHead: true})
	if err != nil {
		return nil, nil, err
	}

	for _, p := range set {
		root, err := chainRoot(ctx, svc.store, p)
		if err != nil {
			return nil, nil, err
		}

		if p.Status != types.ProjectStatusActive {
			skipped = append(skipped, ProjectNotPackaged{Handle: root.Handle, Status: p.Status, Reason: "no live version"})
			continue
		}

		pkg, err := svc.ExportPackage(ctx, p.ID)
		if err != nil {
			skipped = append(skipped, ProjectNotPackaged{Handle: root.Handle, Status: p.Status, Reason: err.Error()})
			continue
		}
		out = append(out, LiveProjectPackage{ProjectID: root.ID, Handle: root.Handle, Revision: p.Revision, Package: pkg})
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Handle < out[j].Handle })
	sort.Slice(skipped, func(i, j int) bool { return skipped[i].Handle < skipped[j].Handle })
	return out, skipped, nil
}
