package rbac

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/id"
)

type (
	// CeilingError is a refusal of the role ceiling: the role holds an
	// operation the caller does not, or bypasses checks the caller does not
	CeilingError struct {
		RoleID    uint64
		Bypass    bool
		Resource  string
		Operation string

		// UserID is the person acted on, when the ceiling guards an action on
		// a user rather than a membership change
		UserID uint64
	}

	// UserRoles answers the roles a person holds: their own, and those of
	// the user group branch they are in
	UserRoles func(ctx context.Context, userID uint64) ([]uint64, error)

	ceilingKey struct {
		user    uint64
		roles   string
		version uint64
		role    uint64
	}

	ceilingMemo struct {
		mu      sync.Mutex
		entries map[ceilingKey]ceilingMemoEntry
	}

	ceilingMemoEntry struct {
		err *CeilingError
		at  time.Time
	}
)

// ceilingMemoTTL bounds how long an answer outlives a change the rules
// version does not see, such as the caller moving to another user group
const (
	ceilingMemoTTL  = 10 * time.Second
	ceilingMemoSize = 4096
)

var (
	userRoles UserRoles
	memo      = &ceilingMemo{entries: map[ceilingKey]ceilingMemoEntry{}}
)

// SetUserRoles registers how the roles of a person acted on are found
func SetUserRoles(fn UserRoles) {
	userRoles = fn
}

func (e *CeilingError) Error() string {
	switch {
	case e.UserID != 0 && e.Bypass:
		return fmt.Sprintf(
			"refused: user %d holds role %d, which bypasses permission checks, and only someone holding such a role may act on them. Nothing was changed",
			e.UserID, e.RoleID,
		)
	case e.UserID != 0:
		return fmt.Sprintf(
			"refused: user %d holds role %d, which grants %q on %s, and you do not hold it yourself; you may act only on people whose roles give nothing you lack. Nothing was changed",
			e.UserID, e.RoleID, e.Operation, e.Resource,
		)
	case e.Bypass:
		return fmt.Sprintf(
			"refused: role %d bypasses permission checks, and only someone holding such a role may change who holds it. Nothing was changed",
			e.RoleID,
		)
	default:
		return fmt.Sprintf(
			"refused: role %d grants %q on %s, and you do not hold it yourself; a role can be given or taken only by someone who holds everything it grants. Nothing was changed",
			e.RoleID, e.Operation, e.Resource,
		)
	}
}

// EnforceRoleCeiling refuses giving or taking roles the caller could not
// have granted rule by rule: every allow rule of each role must be one the
// caller can pass on, and a role that bypasses permission checks needs a
// caller holding one. Roles a check never counts (unknown, archived,
// contextual, closed) are skipped
func EnforceRoleCeiling(ctx context.Context, roleIDs ...uint64) error {
	return enforceRoleCeiling(ContextToSession(ctx), roleIDs...)
}

func enforceRoleCeiling(ses Session, roleIDs ...uint64) error {
	svc := Global()
	if svc == nil || holdsBypass(ses) {
		return nil
	}

	for _, roleID := range roleIDs {
		if err := svc.roleCeiling(ses, roleID); err != nil {
			return err
		}
	}

	return nil
}

// EnforceUserCeiling refuses acting on a person whose roles give something the
// caller lacks. Acting on oneself is never refused
func EnforceUserCeiling(ctx context.Context, userID uint64) error {
	return enforceUserCeiling(ContextToSession(ctx), userID)
}

func enforceUserCeiling(ses Session, userID uint64) error {
	if Global() == nil || userRoles == nil || userID == 0 {
		return nil
	}

	if ses.Identity() == userID || holdsBypass(ses) {
		return nil
	}

	ctx := ses.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	rr, err := userRoles(ctx, userID)
	if err != nil {
		return err
	}

	if err = enforceRoleCeiling(ses, rr...); err != nil {
		if ce, ok := err.(*CeilingError); ok {
			ce.UserID = userID
		}
		return err
	}

	return nil
}

// BranchRolesOfUser returns the plain roles the user holds through their user
// group and every group below it, the ones a permission check counts
func (svc *service) BranchRolesOfUser(userID uint64) []uint64 {
	nn, err := svc.orgTree.MemberBranch(id.MustNumID(userID))
	if err != nil {
		return nil
	}

	return svc.plainRolesOf(nn)
}

// BranchRolesOfGroup returns the plain roles a member of the group would hold
// through it: its own and those of every group below it
func (svc *service) BranchRolesOfGroup(groupID uint64) []uint64 {
	return svc.plainRolesOf(svc.orgTree.GroupBranch(id.MustNumID(groupID)))
}

func (svc *service) plainRolesOf(nn []*groupNode) (out []uint64) {
	svc.l.RLock()
	defer svc.l.RUnlock()

	seen := map[uint64]bool{}
	for _, n := range nn {
		for _, r := range n.roles {
			if svc.plain[r.Num()] && !seen[r.Num()] {
				seen[r.Num()] = true
				out = append(out, r.Num())
			}
		}
	}

	return
}

func (svc *service) roleCeiling(ses Session, roleID uint64) error {
	kind, known := svc.roleKind(roleID)
	if !known {
		return nil
	}

	switch kind {
	case BypassRole:
		return &CeilingError{RoleID: roleID, Bypass: true}
	case CommonRole:
	default:
		// contextual, authenticated and anonymous roles have no members to give
		return nil
	}

	key := ceilingKey{user: ses.Identity(), roles: rolesKey(ses.Roles()), version: svc.RulesVersion(), role: roleID}
	if refused, ok := memo.get(key); ok {
		if refused == nil {
			return nil
		}
		return refused
	}

	var refused *CeilingError
	for _, r := range svc.FindRulesByRoleID(roleID) {
		if r.Access != Allow {
			continue
		}

		if !svc.canPassOn(ses, r.Resource, r.Operation) {
			refused = &CeilingError{RoleID: roleID, Resource: r.Resource, Operation: r.Operation}
			break
		}
	}

	memo.put(key, refused)
	if refused == nil {
		return nil
	}

	// a copy, so a caller annotating it does not change the memo
	c := *refused
	return &c
}

// canPassOn is CanPassOn for a given session
func (svc *service) canPassOn(ses Session, resource, operation string) bool {
	res := NewResource(resource)
	if svc.Can(ses, operation, res) {
		return true
	}

	return svc.Trace(ses, operation, res).Access == Allow
}

func (svc *service) roleKind(roleID uint64) (roleKind, bool) {
	svc.l.RLock()
	defer svc.l.RUnlock()

	for _, r := range svc.roles {
		if r.id == roleID {
			return r.kind, true
		}
	}

	return 0, false
}

func holdsBypass(ses Session) bool {
	for _, r := range ses.Roles() {
		if isBypassRole(r) {
			return true
		}
	}

	return false
}

func rolesKey(rr []uint64) string {
	var b strings.Builder
	for _, r := range rr {
		fmt.Fprintf(&b, "%d,", r)
	}
	return b.String()
}

func (m *ceilingMemo) get(k ceilingKey) (*CeilingError, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	e, ok := m.entries[k]
	if !ok || time.Since(e.at) > ceilingMemoTTL {
		return nil, false
	}

	if e.err == nil {
		return nil, true
	}

	c := *e.err
	return &c, true
}

func (m *ceilingMemo) put(k ceilingKey, err *CeilingError) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.entries) >= ceilingMemoSize {
		m.entries = map[ceilingKey]ceilingMemoEntry{}
	}

	m.entries[k] = ceilingMemoEntry{err: err, at: time.Now()}
}
