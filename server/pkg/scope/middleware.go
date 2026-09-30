package scope

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/go-chi/jwtauth"
)

// Capabilities is the runtime capability set attached to context for a
// project-scoped request. Handlers read it to enforce per-operation capability
// checks.
type Capabilities struct {
	CanRead            bool
	CanWrite           bool
	CanRequestApproval bool
	CanGrantApproval   bool
}

type projectCtxKey struct{}

// SetCapabilitiesToContext stores resolved project capabilities in ctx.
func SetCapabilitiesToContext(ctx context.Context, c Capabilities) context.Context {
	return context.WithValue(ctx, projectCtxKey{}, c)
}

// GetCapabilitiesFromContext returns the capabilities stored in ctx.
// Zero-value (no capabilities) when unset.
func GetCapabilitiesFromContext(ctx context.Context) Capabilities {
	if c, ok := ctx.Value(projectCtxKey{}).(Capabilities); ok {
		return c
	}
	return Capabilities{}
}

// Capability identifies a single project capability for context enforcement.
type Capability uint8

const (
	CapRead Capability = iota
	CapWrite
	CapRequestApproval
	CapGrantApproval
)

// Has reports whether c grants the given capability.
func (c Capabilities) Has(cap Capability) bool {
	switch cap {
	case CapRead:
		return c.CanRead
	case CapWrite:
		return c.CanWrite
	case CapRequestApproval:
		return c.CanRequestApproval
	case CapGrantApproval:
		return c.CanGrantApproval
	}
	return false
}

// RequireTenantMembership returns nil when the request is operating within a
// known tenant scope. Tenant 0 is the mocked single-tenant and is always
// considered active; when real multi-tenancy lands this function is the single
// place to add the membership-record lookup.
func RequireTenantMembership(ctx context.Context) error {
	if GetScopeFromContext(ctx).TenantID == 0 {
		// Tenant 0 = mocked global tenant or no scope set (bootstrap/migration
		// paths). Both cases are permitted until multi-tenancy is active.
		// TODO(multi-tenancy): verify TenantMembership record for sc.TenantID.
		return nil
	}
	return nil
}

// RequireCapability returns nil when the capabilities on ctx grant cap, otherwise
// an Unauthorized error. Handlers and services call this to enforce the specific
// capability an operation needs. Middleware only resolves and stores caps; it
// does not enforce them.
//
// When the request is not inside a project scope (ProjectID == 0 on the context
// scope) the check is skipped — system-level and bootstrap paths have no project
// scope and must not be blocked by a zero-capability context.
func RequireCapability(ctx context.Context, cap Capability) error {
	if GetScopeFromContext(ctx).ProjectID == 0 {
		return nil
	}
	if GetCapabilitiesFromContext(ctx).Has(cap) {
		return nil
	}
	return errors.Unauthorized("insufficient project capability")
}

// TenantValidator reports whether a tenant is active. Injected to avoid an
// import cycle. The middleware caches results to avoid hitting it per request.
type TenantValidator interface {
	IsActive(ctx context.Context, tenantID uint64) (bool, error)
}

// tenantStatusCache is a tiny TTL cache keyed by tenantID.
type tenantStatusCache struct {
	ttl time.Duration
	mu  sync.RWMutex
	m   map[uint64]tenantStatusEntry
}

type tenantStatusEntry struct {
	active  bool
	expires time.Time
}

func newTenantStatusCache(ttl time.Duration) *tenantStatusCache {
	return &tenantStatusCache{ttl: ttl, m: make(map[uint64]tenantStatusEntry)}
}

func (c *tenantStatusCache) get(tenantID uint64) (active, ok bool) {
	c.mu.RLock()
	e, found := c.m[tenantID]
	c.mu.RUnlock()
	if !found || time.Now().After(e.expires) {
		return false, false
	}
	return e.active, true
}

func (c *tenantStatusCache) set(tenantID uint64, active bool) {
	c.mu.Lock()
	c.m[tenantID] = tenantStatusEntry{active: active, expires: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

// TenantScopeMiddleware extracts the tenant from the token, validates it, and
// sets the tenant on the request scope.
//
// validator may be nil, in which case tenants are assumed active.
//
// TODO(multi-tenancy): tenant is mocked to 0 system-wide. TenantFromToken
// returns 0 for current tokens, which is treated as the single active tenant.
func TenantScopeMiddleware(validator TenantValidator) func(http.Handler) http.Handler {
	cache := newTenantStatusCache(30 * time.Second)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			token, _, _ := jwtauth.FromContext(ctx)
			tenantID := auth.TenantFromToken(token)

			// Validate tenant is active (cached). Tenant 0 is the mocked
			// system tenant and is always considered active.
			if tenantID != 0 && validator != nil {
				active, ok := cache.get(tenantID)
				if !ok {
					var err error
					if active, err = validator.IsActive(ctx, tenantID); err != nil {
						errors.ProperlyServeHTTP(w, r, err, false)
						return
					}
					cache.set(tenantID, active)
				}
				if !active {
					errors.ProperlyServeHTTP(w, r, errors.Unauthorized("tenant is not active"), false)
					return
				}
			}

			ctx = SetScopeToContext(ctx, Scope{TenantID: tenantID})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
