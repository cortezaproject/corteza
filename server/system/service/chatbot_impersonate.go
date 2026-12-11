package service

import (
	"context"
	"fmt"

	pkgAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// ImpersonateServiceAccount builds a context authenticated as the given user
// with their full role memberships loaded from the store. Used by surfaces
// whose caller has no identity of its own (chatbot widget and preview, public
// applications), so RBAC checks downstream rely entirely on it. A user who is
// gone, suspended or deleted is refused, as a workflow's or TAQ's run-as is.
func ImpersonateServiceAccount(ctx context.Context, s store.Storer, userID uint64) (context.Context, error) {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())
	u, err := store.LookupUserByID(svcCtx, s, userID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if u == nil || !u.Valid() {
		return nil, errors.Unauthorized("the run-as user is suspended or deleted")
	}

	mm, _, err := store.SearchRoleMembers(svcCtx, s, types.RoleMemberFilter{
		Resource: fmt.Sprintf("corteza::system:user/%d", userID),
	})
	var roles []uint64
	if err == nil {
		for _, m := range mm {
			roles = append(roles, m.RoleID)
		}
	}
	return pkgAuth.SetIdentityToContext(ctx, pkgAuth.Authenticated(userID, roles...)), nil
}
