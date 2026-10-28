// Hand-written companion to access_control.gen.go.
package service

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/rbac"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// CanImpersonateUser checks if current user can impersonate the given user
func (svc accessControl) CanImpersonateUser(ctx context.Context, u *sysTypes.User) bool {
	return svc.can(ctx, "impersonate", u)
}

// CanBuildInProject checks whether the current user may build in the project:
// build on it, which the contextual project-builder role holds for a
// project's builders. A resource in no project (0) is never built this way.
func (svc accessControl) CanBuildInProject(ctx context.Context, projectID uint64) bool {
	if projectID == 0 {
		return false
	}
	return svc.can(ctx, "build", &sysTypes.Project{ID: projectID})
}

// CanTestScript checks whether the current user may test-run a Script step's
// source: whoever may build a TAQ where it would run, so a project's builders
// in a project and whoever may create TAQs anywhere
func (svc accessControl) CanTestScript(ctx context.Context, projectID uint64) bool {
	return svc.CanCreateNgAutomation(ctx) || svc.CanBuildInProject(ctx, projectID)
}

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
