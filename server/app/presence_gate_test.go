package app

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// The gate asks RBAC whether the viewer may read the resource, as the
// viewer, and refuses one it could not find.
func TestPresenceGate(t *testing.T) {
	req := require.New(t)
	var gotOp string
	var gotUser uint64
	var gotRes rbac.Resource
	gate := presenceGate(context.Background(), func(s rbac.Session, op string, r rbac.Resource) bool {
		gotOp, gotRes, gotUser = op, r, s.Identity()
		return r.RbacResource() == "corteza::compose:module/1/2"
	}, func(path string) rbac.Resource {
		if path == "gone" {
			return nil
		}
		return rbacPath(path)
	})

	req.True(gate(auth.Authenticated(100), "corteza::compose:module/1/2"))
	req.Equal("read", gotOp)
	req.Equal(rbacPath("corteza::compose:module/1/2"), gotRes)
	req.Equal(uint64(100), gotUser)
	req.False(gate(auth.Authenticated(100), "corteza::compose:record/1/2/3"))
	req.False(gate(auth.Authenticated(100), "gone"))
}

// The thread gate asks RBAC whether the viewer may search a module's
// records, as the viewer; any other kind of thread is refused unasked.
func TestThreadGate(t *testing.T) {
	req := require.New(t)
	var gotOp string
	var gotUser uint64
	asked := 0
	gate := threadGate(context.Background(), func(s rbac.Session, op string, r rbac.Resource) bool {
		asked++
		gotOp, gotUser = op, s.Identity()
		return r.RbacResource() == "corteza::compose:module/1/2"
	}, func(path string) rbac.Resource {
		if path == "corteza::compose:module/1/9" {
			return nil
		}
		return rbacPath(path)
	})

	req.True(gate(auth.Authenticated(100), "corteza::compose:module/1/2"))
	req.Equal("records.search", gotOp)
	req.Equal(uint64(100), gotUser)
	req.False(gate(auth.Authenticated(100), "corteza::compose:module/1/3"))
	req.False(gate(auth.Authenticated(100), "corteza::compose:module/1/9"))

	asked = 0
	req.False(gate(auth.Authenticated(100), "corteza::compose:record/1/2/3"))
	req.Zero(asked)
}

// A kind whose rules read its own fields is loaded, as the service user, and
// kept a while; any other kind is its path; one that cannot be loaded is nil.
func TestPresenceResources(t *testing.T) {
	req := require.New(t)
	loads := 0
	var asUser uint64
	pr := newPresenceResources(context.Background(), map[string]presenceLoader{
		types.ProjectPolicyResourceType: func(ctx context.Context, ids []uint64) (rbac.Resource, error) {
			loads++
			asUser = auth.GetIdentityFromContext(ctx).Identity()
			if ids[0] == 9 {
				return nil, errors.New("not found")
			}
			return &types.ProjectPolicy{ID: ids[0], ProjectID: 5}, nil
		},
	})

	pr.as = func() auth.Identifiable { return auth.Authenticated(42) }

	res := pr.get("corteza::system:project-policy/7")
	req.Equal(&types.ProjectPolicy{ID: 7, ProjectID: 5}, res)
	req.Equal(uint64(42), asUser)
	pr.get("corteza::system:project-policy/7")
	req.Equal(1, loads)

	req.Nil(pr.get("corteza::system:project-policy/9"))
	req.Equal(rbacPath("corteza::compose:module/1/2"), pr.get("corteza::compose:module/1/2"))

	pr.ttl = 0
	pr.get("corteza::system:project-policy/7")
	req.Equal(3, loads)
}
