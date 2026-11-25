// Hand-written companion to access_control.gen.go.
package service

import (
	"context"
	"fmt"
	"slices"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
)

// EffectiveFor answers the caller's effective permissions on one resource,
// addressed by its RBAC resource string.
//
// The generated Effective() takes typed resources, and a REST caller has only
// the string. A context role (owner, creator) is evaluated against the record
// itself, so the resource has to be loaded before it can be answered at all —
// which is what separates this from asking about the component.
func (svc accessControl) EffectiveFor(ctx context.Context, resource string) (ee rbac.EffectiveSet, err error) {
	if err = rbacResourceValidator(resource); err != nil {
		return nil, fmt.Errorf("can not use resource %q: %w", resource, err)
	}

	res, err := svc.resourceLoader(ctx, resource)
	if err != nil {
		return nil, err
	}

	return svc.Effective(ctx, res), nil
}

// CanBuildInProject checks whether the current user may build in the project:
// build on it, which the contextual project-builder role holds for a
// project's builders. A resource in no project (0) is never built this way.
func (svc accessControl) CanBuildInProject(ctx context.Context, projectID uint64) bool {
	if projectID == 0 {
		return false
	}
	return svc.can(ctx, "build", &types.Project{ID: projectID})
}

// CanEditSectionInProject checks whether the current user may edit one of
// areas ("context.policies") of the project, a draft, by the matrices of the
// project roles they hold on it. A resource in no project (0) is never
// written this way.
func (svc accessControl) CanEditSectionInProject(ctx context.Context, projectID uint64, areas ...string) bool {
	if projectID == 0 {
		return false
	}
	acc := projectaccess.Of(projectID)
	if !acc.Draft {
		return false
	}
	userID := a.GetIdentityFromContext(ctx).Identity()
	for _, area := range areas {
		if slices.Contains(acc.SectionEditors[area], userID) {
			return true
		}
	}
	return false
}

// CanEditChainSection checks whether the current user may edit one of areas
// ("manage.incidents") of what belongs to the whole chain, on any of its
// versions, by the matrices of the chain's live version.
func (svc accessControl) CanEditChainSection(ctx context.Context, projectID uint64, areas ...string) bool {
	if projectID == 0 {
		return false
	}
	acc := projectaccess.Of(projectID)
	userID := a.GetIdentityFromContext(ctx).Identity()
	for _, area := range areas {
		if slices.Contains(acc.ChainEditors[area], userID) {
			return true
		}
	}
	return false
}

// ReadsProjectSection reports whether the current user reads one of areas
// ("context.policies") of the project version, by the matrices of the project
// roles they hold on it. The matrix governs the project's members only:
// organisation owners read every section, and so does anyone reaching the
// project without being a member, whose own permissions answer instead.
func ReadsProjectSection(ctx context.Context, projectID uint64, areas ...string) bool {
	acc := projectaccess.Of(projectID)
	return readsSection(ctx, projectID, acc.Members, acc.SectionReaders, areas)
}

// ReadsProjectChainSection is ReadsProjectSection by the matrices of the
// chain's live version, for what belongs to the whole chain.
func ReadsProjectChainSection(ctx context.Context, projectID uint64, areas ...string) bool {
	acc := projectaccess.Of(projectID)
	return readsSection(ctx, projectID, acc.Members, acc.ChainReaders, areas)
}

// ProjectSectionsRead answers which sections of the project the current user
// reads, by the same rule as ReadsProjectSection: every one (all) for an
// organisation owner or anyone reaching it without being a member, else the
// areas their roles' matrices on this version allow.
func ProjectSectionsRead(ctx context.Context, projectID uint64) (all bool, areas []string) {
	if projectID == 0 {
		return false, nil
	}
	acc := projectaccess.Of(projectID)
	ident := a.GetIdentityFromContext(ctx)
	if holdsBypassRole(ident.Roles()) || !slices.Contains(acc.Members, ident.Identity()) {
		return true, nil
	}
	areas = []string{}
	for _, area := range types.ProjectSectionAreas() {
		if slices.Contains(acc.SectionReaders[area], ident.Identity()) {
			areas = append(areas, area)
		}
	}
	return false, areas
}

func readsSection(ctx context.Context, projectID uint64, members []uint64, readers map[string][]uint64, areas []string) bool {
	if projectID == 0 {
		return false
	}
	ident := a.GetIdentityFromContext(ctx)
	if holdsBypassRole(ident.Roles()) || !slices.Contains(members, ident.Identity()) {
		return true
	}
	for _, area := range areas {
		if slices.Contains(readers[area], ident.Identity()) {
			return true
		}
	}
	return false
}

// CanReadInProject checks whether the current user reads the project, which
// the contextual project-member role holds for its members. A resource in no
// project (0) is never read this way.
func (svc accessControl) CanReadInProject(ctx context.Context, projectID uint64) bool {
	if projectID == 0 {
		return false
	}
	return svc.can(ctx, "read", &types.Project{ID: projectID})
}

// CanBuildInSomeProject checks whether the current user builds in any project:
// a member whose role's matrix allows edit on Build. Picking a model for an
// agent is part of building one, so such a member lists the LLM providers.
func (svc accessControl) CanBuildInSomeProject(ctx context.Context) bool {
	return defaultProjectAccess.buildsAnywhere(a.GetIdentityFromContext(ctx).Identity())
}
