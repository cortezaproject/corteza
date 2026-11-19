package service

import (
	"context"
	"math"
	"regexp"
	"strings"
	"sync"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// searchScoper narrows a search of a project-owned kind to the projects
	// the caller works on, when doing so changes nothing in what is found
	searchScoper struct {
		rbac searchScopeRBAC
		// every role, to tell which contextual roles look at the item itself
		roles func(context.Context) (types.RoleSet, error)
		// versions of every project a user is a member or an end-user of
		worksOn func(userID uint64) ([]uint64, bool)

		mu      sync.Mutex
		version uint64
		loaded  bool
		escapes map[string]bool
	}

	searchScopeRBAC interface {
		CheckWithoutContextRoles(rbac.Session, string, rbac.Resource) rbac.Access
		RulesVersion() uint64
		Rules() rbac.RuleSet
	}
)

// searchProbeID stands for any item of a kind where a check needs an ID that
// no rule names
const searchProbeID = math.MaxUint64

var (
	defaultSearchScope *searchScoper

	searchRoleResourceRef = regexp.MustCompile(`resource\.(\w+)`)
)

func newSearchScoper() *searchScoper {
	return &searchScoper{
		rbac: rbac.Global(),
		roles: func(ctx context.Context) (types.RoleSet, error) {
			rr, _, err := store.SearchRoles(ctx, DefaultStore, types.RoleFilter{})
			return rr, err
		},
		worksOn: func(userID uint64) ([]uint64, bool) {
			return defaultProjectAccess.versionsWorkedOn(userID)
		},
	}
}

// projectScopedRoleExpr reports whether a contextual role's expression reads
// nothing of the resource but its project's lists of people
func projectScopedRoleExpr(expr string) bool {
	refs := searchRoleResourceRef.FindAllStringSubmatch(expr, -1)
	if len(refs) == 0 {
		return false
	}
	for _, ref := range refs {
		if !strings.HasPrefix(ref[1], "project") {
			return false
		}
	}
	return true
}

// escapesProjects answers whether some rule lets an item of resType be read
// outside the caller's projects: an allow on one item by its ID, or one held
// by a contextual role that looks at the item (its creator, its owner). True
// when that cannot be worked out. The answer is kept per version of the rules.
func (sc *searchScoper) escapesProjects(ctx context.Context, resType string) bool {
	version := sc.rbac.RulesVersion()

	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.loaded && sc.version == version {
		return sc.escapes[resType]
	}

	roles, err := sc.roles(ctx)
	if err != nil {
		return true
	}
	itemRole := make(map[uint64]bool)
	for _, r := range roles {
		if r.Meta != nil && r.Meta.Context != nil && r.Meta.Context.Expr != "" && !projectScopedRoleExpr(r.Meta.Context.Expr) {
			itemRole[r.ID] = true
		}
	}

	escapes := make(map[string]bool)
	for _, rule := range sc.rbac.Rules() {
		if rule.Operation != "read" || rule.Access != rbac.Allow {
			continue
		}
		if itemRole[rule.RoleID] || !strings.HasSuffix(rule.Resource, "*") {
			escapes[rbac.ResourceType(rule.Resource)] = true
		}
	}

	sc.version, sc.loaded, sc.escapes = version, true, escapes
	return escapes[resType]
}

// scope answers the projects to search a kind in, and whether to narrow to
// them at all. It narrows only when the caller's own roles do not read the
// kind and no rule reads an item outside its project's people. probe is any
// item of the kind, carrying searchProbeID.
func (sc *searchScoper) scope(ctx context.Context, probe rbac.Resource) (projectIDs []uint64, narrowed bool) {
	if sc == nil {
		return nil, false
	}

	ident := a.GetIdentityFromContext(ctx)
	if ident == nil || ident.Identity() == 0 {
		return nil, false
	}
	if sc.rbac.CheckWithoutContextRoles(rbac.ContextToSession(ctx), "read", probe) == rbac.Allow {
		return nil, false
	}
	if sc.escapesProjects(ctx, rbac.ResourceType(probe.RbacResource())) {
		return nil, false
	}
	return sc.worksOn(ident.Identity())
}
