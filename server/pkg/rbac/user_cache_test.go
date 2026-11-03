package rbac

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A contextual role's check sees the session user's properties as `user`.
func Test_getSessionRolesUser(t *testing.T) {
	var (
		req  = require.New(t)
		tres = NewResource("testResource")
		seen interface{}
		role = &Role{id: 9, kind: ContextRole, crtypes: map[string]bool{tres.RbacResource(): true}, check: func(scope map[string]interface{}) bool {
			seen = scope["user"]
			return true
		}}
		resolve = func(userID uint64) map[string]interface{} {
			return map[string]interface{}{"email": "bob@example.com", "id": userID}
		}
	)

	out := getSessionRoles(&session{id: 42}, tres, []*Role{role}, resolve)
	req.Equal(map[string]interface{}{"email": "bob@example.com", "id": uint64(42)}, seen)
	req.True(out[ContextRole][9])
}

// The user is looked up once per check, and only when a contextual role is
// about to be evaluated.
func Test_getSessionRolesUserLazy(t *testing.T) {
	var (
		req     = require.New(t)
		tres    = NewResource("testResource")
		calls   int
		resolve = func(uint64) map[string]interface{} {
			calls++
			return map[string]interface{}{}
		}
		ctxRole = func(id uint64, types ...string) *Role {
			crtypes := map[string]bool{}
			for _, t := range types {
				crtypes[t] = true
			}
			return &Role{id: id, kind: ContextRole, crtypes: crtypes, check: func(map[string]interface{}) bool { return true }}
		}
	)

	getSessionRoles(&session{id: 42, rr: []uint64{1}}, tres, []*Role{{id: 1, kind: CommonRole}}, resolve)
	req.Equal(0, calls, "no contextual role")

	getSessionRoles(&session{id: 42}, tres, []*Role{ctxRole(2, "otherResource")}, resolve)
	req.Equal(0, calls, "contextual role of another resource type")

	getSessionRoles(&session{id: 0}, tres, []*Role{ctxRole(3, tres.RbacResource())}, resolve)
	req.Equal(0, calls, "anonymous session")

	getSessionRoles(&session{id: 42}, tres, []*Role{ctxRole(4, tres.RbacResource()), ctxRole(5, tres.RbacResource())}, resolve)
	req.Equal(1, calls, "two contextual roles share one lookup")
}

// A user that cannot be resolved leaves `user` out of the scope.
func Test_getSessionRolesUserMissing(t *testing.T) {
	var (
		req  = require.New(t)
		tres = NewResource("testResource")
		has  bool
		role = &Role{id: 9, kind: ContextRole, crtypes: map[string]bool{tres.RbacResource(): true}, check: func(scope map[string]interface{}) bool {
			_, has = scope["user"]
			return false
		}}
	)

	getSessionRoles(&session{id: 42}, tres, []*Role{role}, func(uint64) map[string]interface{} { return nil })
	req.False(has)
}

func Test_userCache(t *testing.T) {
	var (
		req     = require.New(t)
		clock   = time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
		c       = newUserCache()
		calls   int
		resolve = c.resolver(func(userID uint64) map[string]interface{} {
			calls++
			return map[string]interface{}{"calls": calls}
		})
	)

	c.now = func() time.Time { return clock }

	req.Equal(1, resolve(7)["calls"])
	req.Equal(1, resolve(7)["calls"], "served from the cache")

	clock = clock.Add(userCacheTTL - time.Second)
	req.Equal(1, resolve(7)["calls"], "still fresh")

	clock = clock.Add(time.Second)
	req.Equal(2, resolve(7)["calls"], "expired after the TTL")

	c.delete(7)
	req.Equal(3, resolve(7)["calls"], "looked up again once invalidated")
}

func Test_userCacheBounded(t *testing.T) {
	c := newUserCache()
	for i := uint64(0); i < userCacheMaxSize; i++ {
		c.store(i, nil)
	}

	c.store(userCacheMaxSize, nil)
	require.Len(t, c.entries, 1)
}

// InvalidateUser makes a service's next check read the user again.
func Test_serviceInvalidateUser(t *testing.T) {
	var (
		req   = require.New(t)
		svc   = NewService(nil, nil)
		calls int
	)

	svc.SetUserResolver(func(uint64) map[string]interface{} {
		calls++
		return map[string]interface{}{}
	})

	svc.resolveUser()(7)
	svc.resolveUser()(7)
	req.Equal(1, calls)

	svc.InvalidateUser(7)
	svc.resolveUser()(7)
	req.Equal(2, calls)
}
