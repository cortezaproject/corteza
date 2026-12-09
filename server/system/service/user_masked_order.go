package service

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
)

// maskableUserColumns are the user columns masking hides, by the operation
// that reveals them
var maskableUserColumns = map[string]string{
	"email": "email.unmask",
	"name":  "name.unmask",
}

// unmaskDenyRule is a rule denying op on users: on one user, or on every user
// when userID is 0
type unmaskDenyRule struct {
	roleID uint64
	userID uint64
}

// unmaskDenies keeps the unmask deny rules by operation, rebuilt only when the
// rules change
var unmaskDenies struct {
	mux     sync.Mutex
	src     any
	version uint64
	byOp    map[string][]unmaskDenyRule
}

type unmaskRuleSource interface {
	CheckWithoutContextRoles(rbac.Session, string, rbac.Resource) rbac.Access
	ApplicableRoles(rbac.Session) map[uint64]bool
	RulesVersion() uint64
	Rules() rbac.RuleSet
}

// unmaskRules finds the rule source under the checkers wrapping it
func unmaskRules(c any) (unmaskRuleSource, bool) {
	for c != nil {
		if src, ok := c.(unmaskRuleSource); ok {
			return src, true
		}

		w, ok := c.(interface{ Unwrap() rbac.Checker })
		if !ok {
			return nil, false
		}
		c = w.Unwrap()
	}

	return nil, false
}

func indexUnmaskDenies(rr rbac.RuleSet) map[string][]unmaskDenyRule {
	out := make(map[string][]unmaskDenyRule)
	for _, r := range rr {
		if r.Access != rbac.Deny || rbac.ResourceType(r.Resource) != types.UserResourceType {
			continue
		}

		userID, _ := strconv.ParseUint(r.Resource[strings.LastIndex(r.Resource, "/")+1:], 10, 64)
		out[r.Operation] = append(out[r.Operation], unmaskDenyRule{roleID: r.RoleID, userID: userID})
	}

	return out
}

// UnmasksEveryUser tells whether op (email.unmask, name.unmask) is allowed to
// the caller on every user alike: role-wide without the contextual roles, and
// still on each user a rule denies it to one of the caller's own roles. A deny
// held by a contextual or group role depends on the user it meets, so it
// counts as a user the caller cannot unmask.
func (svc accessControl) UnmasksEveryUser(ctx context.Context, op string) bool {
	src, ok := unmaskRules(svc.rbac)
	if !ok {
		return false
	}

	var (
		ses   = rbac.ContextToSession(ctx)
		self  = ses.Identity()
		probe = &types.User{ID: searchProbeID}
	)

	if src.CheckWithoutContextRoles(ses, op, probe) != rbac.Allow {
		return false
	}

	own := make(map[uint64]bool)
	for _, r := range ses.Roles() {
		own[r] = true
	}

	applicable := src.ApplicableRoles(ses)
	for _, d := range unmaskDenyRules(src)[op] {
		switch {
		case !applicable[d.roleID]:
			continue
		case !own[d.roleID]:
			return false
		case d.userID == 0 || d.userID == self:
			continue
		case src.CheckWithoutContextRoles(ses, op, &types.User{ID: d.userID}) != rbac.Allow:
			return false
		}
	}

	return true
}

func unmaskDenyRules(src unmaskRuleSource) map[string][]unmaskDenyRule {
	// version first: rules read after it are at least as new
	version := src.RulesVersion()

	unmaskDenies.mux.Lock()
	defer unmaskDenies.mux.Unlock()

	if unmaskDenies.src != src || unmaskDenies.version != version || unmaskDenies.byOp == nil {
		unmaskDenies.byOp = indexUnmaskDenies(src.Rules())
		unmaskDenies.src, unmaskDenies.version = src, version
	}

	return unmaskDenies.byOp
}

// guardMaskedOrder keeps a user search from ordering or paging by a value
// masked from the caller, since the order would reveal it: a sort on a masked
// column becomes a sort by handle, and a page cursor keyed on one is refused
// (the server never hands such a caller one).
func (svc user) guardMaskedOrder(ctx context.Context, sort filter.SortExprSet, cur *filter.PagingCursor) (filter.SortExprSet, error) {
	var idents []string
	for _, s := range sort {
		idents = append(idents, s.Columns()...)
	}
	if cur != nil {
		idents = append(idents, cur.Keys()...)
		for _, cc := range cur.KK() {
			idents = append(idents, cc...)
		}
	}

	var (
		masked = make(map[string]bool, len(maskableUserColumns))
		mask   = map[string]bool{
			"email": svc.services.settings.Privacy.Mask.Email,
			"name":  svc.services.settings.Privacy.Mask.Name,
		}
	)

	for _, ident := range idents {
		col := strings.ToLower(ident)
		if op, has := maskableUserColumns[col]; has && mask[col] {
			if _, done := masked[col]; !done {
				masked[col] = !svc.ac.UnmasksEveryUser(ctx, op)
			}
		}
	}

	if !masked["email"] && !masked["name"] {
		return sort, nil
	}

	if cur != nil {
		for _, ident := range cur.Keys() {
			if masked[strings.ToLower(ident)] {
				return nil, UserErrNotAllowedToPageByMaskedField()
			}
		}
		for _, cc := range cur.KK() {
			for _, ident := range cc {
				if masked[strings.ToLower(ident)] {
					return nil, UserErrNotAllowedToPageByMaskedField()
				}
			}
		}
	}

	var (
		out  = make(filter.SortExprSet, 0, len(sort))
		seen = make(map[string]bool)
	)

	for _, s := range sort {
		e := s
		for _, col := range s.Columns() {
			if masked[strings.ToLower(col)] {
				e = &filter.SortExpr{Column: "handle", Descending: s.Descending}
				break
			}
		}

		if e.Column != "" {
			key := strings.ToLower(e.Column)
			if seen[key] {
				continue
			}
			seen[key] = true
		}

		out = append(out, e)
	}

	return out, nil
}
