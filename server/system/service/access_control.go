// Hand-written companion to access_control.gen.go.
package service

import (
	"context"
	"fmt"

	a "github.com/crusttech/human/server/pkg/auth"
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

// CanEditContextInProject checks whether the current user may write the
// project's policies and risk: context on it, which the contextual
// project-context-editor role holds for its context editors. A resource in no
// project (0) is never written this way.
func (svc accessControl) CanEditContextInProject(ctx context.Context, projectID uint64) bool {
	if projectID == 0 {
		return false
	}
	return svc.can(ctx, "context", &types.Project{ID: projectID})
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
