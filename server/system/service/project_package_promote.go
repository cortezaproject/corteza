package service

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// PackagePromotion is how a package lands on an instance that may already
// hold its project: as a project of its own under the source's handle, or as
// the next draft version of the project with that handle.
type PackagePromotion struct {
	Handle string
	Name   string

	// The live version the package becomes the next draft of; nil for a
	// project this instance does not hold
	Target *types.Project

	Check *ProjectPackageCheck

	// Why the package cannot be promoted as things stand; empty when it can
	Refusal string
}

// projectHandleFree refuses a handle a project or a namespace already has
func projectHandleFree(ctx context.Context, s store.Storer, handle string) error {
	if _, err := store.LookupProjectByHandle(ctx, s, handle); err == nil {
		return errors.DuplicateData("a project with the handle %q already exists", handle)
	} else if !errors.IsNotFound(err) {
		return err
	}

	if _, err := store.LookupComposeNamespaceBySlug(ctx, s, handle); err == nil {
		return errors.DuplicateData("a namespace with the slug %q already exists", handle)
	} else if !errors.IsNotFound(err) {
		return err
	}
	return nil
}

// PlanPromotion reports how the package would be promoted here, and installs
// nothing. The project is found by the handle the package was exported under.
func (svc *project) PlanPromotion(ctx context.Context, in ProjectPackageInstall) (*PackagePromotion, error) {
	out := &PackagePromotion{Handle: in.Package.Source.Handle, Name: in.Package.Name}
	if !svc.ac.CanImportProjects(ctx) {
		out.Refusal = "not allowed to import projects (projects.import)"
		return out, nil
	}
	if out.Handle == "" {
		out.Refusal = "the package does not name the handle of the project it was exported from"
		return out, nil
	}

	here, err := store.LookupProjectByHandle(ctx, svc.store, out.Handle)
	switch {
	case errors.IsNotFound(err):
		if err = projectHandleFree(ctx, svc.store, out.Handle); err != nil {
			out.Refusal = err.Error()
			return out, nil
		}
	case err != nil:
		return nil, err
	default:
		versions, err := chainVersions(ctx, svc.store, here.RootProjectID())
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			if v.Status == types.ProjectStatusActive {
				out.Target = v
			}
		}
		if out.Target == nil {
			out.Refusal = "the project is here but has no live version; publish or discard its draft first"
			return out, nil
		}
		if _, err = svc.nextRevisionSpec(ctx, out.Target); err != nil {
			out.Refusal = fmt.Sprintf("the project cannot take a new draft version: %s", err.Error())
			return out, nil
		}
		in.ProjectID = out.Target.ID
	}

	resolved, err := resolvePackage(ctx, svc.store, in)
	if err != nil {
		return nil, err
	}
	if err = resolved.missing(); err != nil {
		out.Refusal = err.Error()
		return out, nil
	}

	out.Check, err = svc.CheckPackage(ctx, in)
	return out, err
}

// Promote installs the package the way PlanPromotion reported: a draft
// project under the source's handle, or the next draft version of the project
// that has it.
func (svc *project) Promote(ctx context.Context, in ProjectPackageInstall) (*ProjectPackageResult, error) {
	plan, err := svc.PlanPromotion(ctx, in)
	if err != nil {
		return nil, err
	}
	if plan.Refusal != "" {
		return nil, errors.InvalidData("project %q: %s", plan.Handle, plan.Refusal)
	}

	if plan.Target != nil {
		in.ProjectID = plan.Target.ID
	} else {
		in.Handle = plan.Handle
	}
	return svc.InstallPackage(ctx, in)
}
