package rbac

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/sentry"
	"go.uber.org/zap"
)

type (
	service struct {
		l      *sync.RWMutex
		logger *zap.Logger

		//  service will flush values on TRUE or just reload on FALSE
		f chan bool

		rules   RuleSet
		indexed *ruleIndex

		// version changes whenever the rules do
		version uint64

		roles []*Role

		// plain roles by ID, the only ones a user group's roles count as
		plain map[uint64]bool

		orgTree *orgTree

		store rbacRulesStore

		// userResolver fills `user` in contextual role expressions
		userResolver UserResolver
		userCache    *userCache
	}

	// RuleFilter is a dummy struct to satisfy store codegen
	RuleFilter struct {
		Limit uint
	}

	RoleSettings struct {
		Bypass        []uint64
		Authenticated []uint64
		Anonymous     []uint64
	}
)

var (
	// Global RBAC service
	gRBAC *service
)

const (
	watchInterval      = time.Hour
	debugWatchInterval = time.Minute * 5

	RuleResourceType = "corteza::generic:rbac-rule"
)

// Global returns global RBAC service
func Global() *service {
	return gRBAC
}

// SetGlobal re-sets global service
func SetGlobal(svc *service) {
	gRBAC = svc
}

// NewService initializes service{} struct
//
// service{} struct preloads, checks, grants and flushes privileges to and from store
// It acts as a caching layer
func NewService(logger *zap.Logger, s rbacRulesStore) (svc *service) {
	svc = &service{
		l: &sync.RWMutex{},
		f: make(chan bool),

		store:     s,
		userCache: newUserCache(),
	}

	if logger != nil {
		svc.logger = logger.Named("rbac")
	}

	return
}

// SetUserResolver registers what loads a user's properties for the `user`
// variable of contextual role expressions
func (svc *service) SetUserResolver(fn UserResolver) {
	svc.userResolver = fn
}

// InvalidateUser drops a user's cached properties, so the next contextual
// role check reads them again
func (svc *service) InvalidateUser(userID uint64) {
	svc.userCache.delete(userID)
}

func (svc *service) resolveUser() UserResolver {
	return svc.userCache.resolver(svc.userResolver)
}

// @todo consider a more graceful update
func (svc *service) UpdateUserGroups(gm ...GroupMembers) (err error) {
	svc.orgTree, err = OrgTree(
		svc.logger.Named("org tree"),
		gm...,
	)
	return
}

// Can function performs permission check for roles in context
//
// First extracts roles from context, then
// use Check() to test against permission rules and
// iterate over all fallback functions
//
// System user is always allowed to do everything
func (svc *service) Can(ses Session, op string, res Resource) bool {
	return svc.Check(ses, op, res) == Allow
}

// Check verifies if role has access to perform an operation on a resource
//
// See RuleSet's Check() func for details
func (svc *service) Check(ses Session, op string, res Resource) (userAccess Access) {
	if !svc.checkValidity(ses, op, res) {
		return Inherit
	}

	sesRoles := getSessionRoles(ses, res, svc.roles, svc.resolveUser())

	// @todo probably move this somewhere
	if member(sesRoles, BypassRole) {
		return Allow
	}

	userAccess = check(svc.indexed, sesRoles, op, res.RbacResource(), nil)

	return svc.mergeAccess(svc.memberBranchAccess(ses, op, res, userAccess), userAccess)
}

// CheckWithoutContextRoles checks access as Check does, leaving out the
// contextual roles: what remains applies to every resource of a kind alike,
// whoever owns or created it
func (svc *service) CheckWithoutContextRoles(ses Session, op string, res Resource) Access {
	if !svc.checkValidity(ses, op, res) {
		return Inherit
	}

	sesRoles := getSessionRoles(ses, res, svc.roles, svc.resolveUser())

	if member(sesRoles, BypassRole) {
		return Allow
	}

	sesRoles[ContextRole] = nil

	userAccess := check(svc.indexed, sesRoles, op, res.RbacResource(), nil)

	return svc.mergeAccess(svc.memberBranchAccess(ses, op, res, userAccess), userAccess)
}

func (svc *service) checkValidity(ses Session, op string, res Resource) bool {
	// prevent use of wildcard resources for checking permissions
	if hasWildcards(res.RbacResource()) {
		return false
	}

	return true
}

// memberBranchAccess is the access the user groups give, looked up only when
// the user's own roles leave it to them: mergeAccess uses it for nothing else.
// A session without a user, an anonymous visitor's, has no groups
func (svc *service) memberBranchAccess(ses Session, op string, res Resource, userAccess Access) Access {
	if userAccess != Inherit || ses.Identity() == 0 {
		return Inherit
	}

	return svc.checkMemberBranch(ses, op, res)
}

func (svc *service) checkMemberBranch(ses Session, op string, res Resource) Access {
	mm, err := svc.orgTree.MemberBranch(id.MustNumID(ses.Identity()))
	if err != nil {
		return Deny
	}

	return svc.evalSubBranch(mm, op, res.RbacResource())
}

// @note being ery explicit with branches for the sake of clarity
func (svc *service) mergeAccess(treeAccess, userAccess Access) Access {
	if userAccess == Deny {
		return Deny
	}

	if userAccess == Allow {
		return Allow
	}

	// @note userAccess will always be Inherit here; adding a little guard
	// just in case we ever expand this
	if userAccess != Inherit {
		panic("new edge case; to address")
	}

	if treeAccess == Allow {
		return Allow
	}

	if treeAccess == Deny {
		return Deny
	}

	return Inherit
}

// evalSubBranch allows when any of the groups does; a branch holds a few
// groups and every permission check walks it, so they are checked in turn
// rather than each in a goroutine of its own
func (svc *service) evalSubBranch(nn []*groupNode, op, res string) (a Access) {
	for _, n := range nn {
		if svc.evalNode(n, op, res) == Allow {
			return Allow
		}
	}

	return Inherit
}

// evalNode is the access a group's roles give. Only plain roles that exist
// count: an archived or deleted role grants nothing, a contextual role already
// applies wherever its condition holds, and a bypass, authenticated or
// anonymous role held through a group grants nothing
func (svc *service) evalNode(n *groupNode, op, res string) (a Access) {
	held := make(map[uint64]bool, len(n.roles))
	for _, r := range n.roles {
		if svc.plain[r.Num()] {
			held[r.Num()] = true
		}
	}

	return check(svc.indexed, partRoles{
		CommonRole: held,
	}, op, res, nil)
}

// func (svc *service) grabCtxRoles(ses Session, res Resource)

// Trace weighs a session's access as Check does and records every step of
// it, the user groups included
func (svc *service) Trace(ses Session, op string, res Resource) *Trace {
	var (
		t = new(Trace)
	)

	if hasWildcards(res.RbacResource()) {
		// a special case for when user has contextual roles
		// AND trace is done on a resource with wildcards
		ctxRolesDebug := partRoles{ContextRole: make(map[uint64]bool)}
		for _, memberOf := range ses.Roles() {
			for _, role := range svc.roles {
				if role.kind != ContextRole {
					continue
				}

				if role.id != memberOf {
					continue
				}

				// member of contextual role
				//
				// this is a tricky situation:
				// when doing regular check this is an unlikely scenario since
				// check can not be done on a resource with wildcards
				//
				// all contextual roles we're members off will be collected
				ctxRolesDebug[ContextRole][memberOf] = true

			}
		}

		if len(ctxRolesDebug[ContextRole]) > 0 {
			// session has at least one contextual role
			// and since we're checking this on a wildcard resource
			// there is no need to procede with RBAC check
			baseTraceInfo(t, res.RbacResource(), op, ctxRolesDebug)
			resolve(t, Inherit, unknownContext)
			return t
		}
	}

	return svc.explain(ses, op, res)
}

// Grant appends and/or overwrites internal rules slice
//
// All rules with Inherit are removed
func (svc *service) Grant(ctx context.Context, rules ...*Rule) (err error) {
	svc.l.Lock()
	defer svc.l.Unlock()

	for _, r := range rules {
		svc.logger.Debug(r.Access.String() + " " + r.Operation + " on " + r.Resource + " to " + strconv.FormatUint(r.RoleID, 10))
	}

	svc.grant(rules...)
	return svc.flush(ctx)
}

func (svc *service) grant(rules ...*Rule) {
	svc.rules = merge(svc.rules, rules...)
	svc.version++

	// The granted rules go into the index in place, which is what rebuilding
	// it from every rule would give; removed (Inherit) rules leave it once the
	// flush drops them
	if svc.indexed == nil {
		svc.indexed = buildRuleIndex(svc.rules)
		return
	}

	for _, r := range rules {
		c := *r
		svc.indexed.add(&c)
	}
}

// Watch reloads RBAC rules in intervals and on request
func (svc *service) Watch(ctx context.Context) {
	go func() {
		defer sentry.Recover()

		var ticker = time.NewTicker(watchInterval)
		var debugTicker = time.NewTicker(debugWatchInterval)

		defer ticker.Stop()
		defer debugTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				svc.Reload(ctx)
			case <-svc.f:
				svc.Reload(ctx)
			case <-debugTicker.C:
				// @todo truncate and bind to a level
				// svc.LogDebug(ctx)
			}
		}
	}()

	svc.logger.Debug("watcher initialized")
}

func (svc *service) AddGroupRole(group id.ID, roles ...id.ID) (err error) {
	return svc.orgTree.AddGroupRole(group, roles...)
}

func (svc *service) RemoveGroupRole(group id.ID, roles ...id.ID) (err error) {
	return svc.orgTree.RemoveGroupRole(group, roles...)
}

func (svc *service) AssignGroupMembers(group id.ID, members ...id.ID) (err error) {
	return svc.orgTree.AssignGroupMembers(group, members...)
}

func (svc *service) RemoveGroupMembers(group id.ID, members ...id.ID) (err error) {
	return svc.orgTree.RemoveGroupMembers(group, members...)
}

func (svc *service) AddNode(id id.ID, handle string, paths ...GroupNodePath) (err error) {
	return svc.orgTree.AddNode(id, handle, paths...)
}

func (svc *service) UpdateNode(id id.ID, handle string, paths ...GroupNodePath) (err error) {
	return svc.orgTree.UpdateNode(id, handle, paths...)
}
func (svc *service) RemoveNode(id id.ID) (err error) {
	return svc.orgTree.RemoveNode(id)
}

// FindRulesByRoleID returns all RBAC rules that belong to a role
//
// The rules are copies. The set they come from is the service's cache, read
// under the lock by every permission check, and a caller holding the originals
// could write to it from outside.
func (svc *service) FindRulesByRoleID(roleID uint64) (rr RuleSet) {
	svc.l.RLock()
	defer svc.l.RUnlock()

	for _, r := range ruleByRole(svc.rules, roleID) {
		var c = *r
		rr = append(rr, &c)
	}

	return
}

// RulesVersion changes whenever the rules do; read it before the rules to
// cache something derived from them
func (svc *service) RulesVersion() uint64 {
	svc.l.RLock()
	defer svc.l.RUnlock()
	return svc.version
}

// Rules returns every RBAC rule the service holds
//
// Copies, for the same reason FindRulesByRoleID returns them: the set is the
// cache every permission check reads, and a rule flipped to Inherit through a
// returned pointer is deleted from the store by the next flush.
func (svc *service) Rules() (rr RuleSet) {
	svc.l.RLock()
	defer svc.l.RUnlock()

	rr = make(RuleSet, 0, len(svc.rules))
	for _, r := range svc.rules {
		var c = *r
		rr = append(rr, &c)
	}

	return
}

// ApplicableRoles returns IDs of roles whose rules can take part in a check
// for the session: its own roles, roles of the user groups it is a member of
// and every contextual role, since those depend on the checked resource
func (svc *service) ApplicableRoles(ses Session) map[uint64]bool {
	out := make(map[uint64]bool)
	for _, r := range ses.Roles() {
		out[r] = true
	}

	svc.l.RLock()
	for _, r := range svc.roles {
		if r.kind == ContextRole {
			out[r.id] = true
		}
	}
	svc.l.RUnlock()

	// not being a member of any group is not an error here
	nn, _ := svc.orgTree.MemberBranch(id.MustNumID(ses.Identity()))
	for _, n := range nn {
		for _, r := range n.roles {
			out[r.Num()] = true
		}
	}

	return out
}

// Reload store rules
func (svc *service) Reload(ctx context.Context) {
	svc.l.Lock()
	defer svc.l.Unlock()
	svc.reloadRules(ctx)
}

// Clear removes all access control rules
func (svc *service) Clear() {
	svc.l.Lock()
	defer svc.l.Unlock()
	svc.rules = RuleSet{}
	svc.indexed = &ruleIndex{}
	svc.version++
}

func (svc *service) reloadRules(ctx context.Context) {
	rr, _, err := svc.store.SearchRbacRules(ctx, RuleFilter{})
	svc.logger.Debug(
		"reloading rules",
		zap.Error(err),
		zap.Int("before", len(svc.rules)),
		zap.Int("after", len(rr)),
	)

	if err == nil {
		svc.setRules(rr)
	}
}

func (svc *service) setRules(rr RuleSet) {
	svc.rules = rr
	svc.indexed = buildRuleIndex(rr)
	svc.version++
}

// UpdateRoles updates RBAC roles
//
// Warning: this REPLACES all existing roles that are recognized by RBAC subsystem
func (svc *service) UpdateRoles(rr ...*Role) {
	svc.l.Lock()
	defer svc.l.Unlock()

	stats := statRoles(rr...)
	svc.logger.Debug(
		"updating roles",
		zap.Int("before", len(svc.roles)),
		zap.Int("after", len(rr)),
		zap.Int("bypass", stats[BypassRole]),
		zap.Int("context", stats[ContextRole]),
		zap.Int("common", stats[CommonRole]),
		zap.Int("authenticated", stats[AuthenticatedRole]),
		zap.Int("anonymous", stats[AnonymousRole]),
	)
	svc.roles = rr

	svc.plain = make(map[uint64]bool, len(rr))
	for _, r := range rr {
		if r.kind == CommonRole {
			svc.plain[r.id] = true
		}
	}
}

// flush pushes all changed rules to the store (if service is configured with one)
func (svc *service) flush(ctx context.Context) (err error) {
	if svc.store == nil {
		svc.logger.Debug("rule flushing disabled (no store)")
		return
	}

	deletable, updatable, final := flushable(svc.rules)

	err = svc.store.DeleteRbacRule(ctx, deletable...)
	if err != nil {
		return
	}

	err = svc.store.UpsertRbacRule(ctx, updatable...)
	if err != nil {
		return
	}

	clear(final)
	svc.rules = final

	if len(deletable) > 0 {
		// drop the removed rules from the index as well
		svc.indexed = buildRuleIndex(final)
	}
	svc.logger.Debug(
		"flushed rules",
		zap.Int("deleted", len(deletable)),
		zap.Int("updated", len(updatable)),
		zap.Int("final", len(final)),
	)

	return
}

// SignificantRoles returns two list of significant roles.
//
// See sigRoles on rules for more details
func (svc *service) SignificantRoles(res Resource, op string) (aRR, dRR []uint64) {
	svc.l.Lock()
	defer svc.l.Unlock()

	return svc.rules.sigRoles(res.RbacResource(), op)
}

// CloneRulesByRoleID clone all rules of a Role S to a specific Role T by removing its existing rules
func (svc *service) CloneRulesByRoleID(ctx context.Context, fromRoleID uint64, toRoleID ...uint64) (err error) {
	var (
		updatedRules RuleSet
	)

	// Make sure rules of fromRoleID stays intact
	rr := svc.FindRulesByRoleID(fromRoleID)

	for _, roleID := range toRoleID {
		// Remove existing rules
		existingRules := svc.FindRulesByRoleID(roleID)
		for _, rule := range existingRules {
			// Make sure to remove existing rules
			rule.Access = Inherit
		}
		updatedRules = append(updatedRules, existingRules...)

		// Clone rules from role S to role T
		for _, rule := range rr {
			// Make sure everything is properly set
			r := *rule
			r.RoleID = roleID
			updatedRules = append(updatedRules, &r)
		}
	}

	return svc.Grant(ctx, updatedRules...)
}

func (svc *service) LogDebug(ctx context.Context) {
	svc.orgTree.mu.RLock()
	defer svc.orgTree.mu.RUnlock()

	nodes := make([]map[string]any, 0, 4)
	for _, n := range svc.orgTree.root.inline() {
		nodes = append(nodes, n.format())
	}

	children := make(map[string]string, 4)
	for u, g := range svc.orgTree.memberGroupIndex {
		children[u.Value()] = g.id.Value()
	}

	svc.logger.Debug("internal org tree state", zap.Any("nodes", nodes), zap.Any("role membership", children))
}
