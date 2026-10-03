package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// guardedProject is a project version with its own namespace, module, agent
// and TAQ, and one role of its own.
type guardedProject struct {
	project *types.Project
	ns      *composeTypes.Namespace
	module  uint64
	agent   uint64
	taq     uint64
	role    *types.Role
}

func seedGuardedProject(t *testing.T, s store.Storer, status types.ProjectStatus) guardedProject {
	t.Helper()
	ctx := context.Background()

	p := &types.Project{ID: nextID(), Handle: fmt.Sprintf("guarded-%d", nextID()), Status: status}
	ns := &composeTypes.Namespace{ID: nextID(), ProjectID: p.ID, Slug: fmt.Sprintf("ns-%d", nextID()), Name: "ns"}
	p.Config.NamespaceID = ns.ID
	require.NoError(t, store.CreateComposeNamespace(ctx, s, ns))
	require.NoError(t, store.CreateProject(ctx, s, p))

	mod := seedCloneModule(t, s, p.ID, ns.ID, "orders", "Orders")
	taq := seedCloneTAQ(t, s, p.ID, fmt.Sprintf("taq_%d", nextID()))

	agent := &types.Agent{ID: nextID(), ProjectID: p.ID, Handle: fmt.Sprintf("agent_%d", nextID()), Status: "active", CreatedAt: time.Now()}
	require.NoError(t, store.CreateAgent(ctx, s, agent))

	return guardedProject{
		project: p,
		ns:      ns,
		module:  mod.ID,
		agent:   agent.ID,
		taq:     taq.ID,
		role:    seedRoleIn(t, s, p.ID),
	}
}

func newGuardStore(t *testing.T) store.Storer {
	t.Helper()
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	return s
}

func errType(err error) string {
	var e *errors.Error
	if errors.As(err, &e) {
		if v, ok := e.MetaValue("type"); ok {
			return fmt.Sprint(v)
		}
	}
	return ""
}

func allow(roleID uint64, res, op string) *rbac.Rule {
	return &rbac.Rule{RoleID: roleID, Resource: res, Operation: op, Access: rbac.Allow}
}

// TL;DR: a project role's rules name its own version's resources or global
// ones, and are written only while that version is a draft.
func TestProjectRuleGuard(t *testing.T) {
	var (
		ctx   = context.Background()
		s     = newGuardStore(t)
		guard = projectRuleGuard(s)

		mine   = seedGuardedProject(t, s, types.ProjectStatusDraft)
		theirs = seedGuardedProject(t, s, types.ProjectStatusDraft)
		live   = seedGuardedProject(t, s, types.ProjectStatusActive)

		global = seedTestRole(t, s, &types.Role{Handle: fmt.Sprintf("global_%d", nextID()), Name: "Global"})
		role   = mine.role.ID
	)

	moduleOf := func(p guardedProject) string {
		return composeTypes.ModuleRbacResource(p.ns.ID, p.module)
	}

	t.Run("the draft's own resources and global ones are accepted", func(t *testing.T) {
		require.NoError(t, guard(ctx,
			allow(role, composeTypes.NamespaceRbacResource(mine.ns.ID), "read"),
			allow(role, moduleOf(mine), "records.search"),
			allow(role, composeTypes.RecordRbacResource(mine.ns.ID, mine.module, 0), "read"),
			allow(role, composeTypes.ModuleFieldRbacResource(mine.ns.ID, mine.module, 0), "record.value.read"),
			allow(role, types.AgentRbacResource(mine.agent), "read"),
			allow(role, automationTypes.NgAutomationRbacResource(mine.taq), "execute"),
			allow(role, types.ApplicationRbacResource(nextID()), "access"),
			allow(role, composeTypes.ComponentRbacResource(), "namespaces.search"),
			&rbac.Rule{RoleID: role, Resource: moduleOf(mine), Operation: "delete", Access: rbac.Deny},
		))
	})

	refusals := map[string]*rbac.Rule{
		"another project's module":      allow(role, moduleOf(theirs), "read"),
		"another project's agent":       allow(role, types.AgentRbacResource(theirs.agent), "read"),
		"another project's TAQ":         allow(role, automationTypes.NgAutomationRbacResource(theirs.taq), "execute"),
		"every namespace's records":     allow(role, composeTypes.RecordRbacResource(0, 0, 0), "read"),
		"every agent":                   allow(role, types.AgentRbacResource(0), "read"),
		"a namespace that is not there": allow(role, composeTypes.NamespaceRbacResource(nextID()), "read"),
		"a deny on another project":     {RoleID: role, Resource: moduleOf(theirs), Operation: "read", Access: rbac.Deny},
	}
	for name, rule := range refusals {
		t.Run("refuses "+name, func(t *testing.T) {
			err := guard(ctx, allow(role, moduleOf(mine), "read"), rule)
			require.Error(t, err)
			require.Equal(t, "ruleOutsideProject", errType(err))
		})
	}

	t.Run("a rule outside the project can still be removed", func(t *testing.T) {
		require.NoError(t, guard(ctx,
			&rbac.Rule{RoleID: role, Resource: moduleOf(theirs), Operation: "read", Access: rbac.Inherit},
		))
	})

	t.Run("a published version's role takes no rule writes", func(t *testing.T) {
		for _, access := range []rbac.Access{rbac.Allow, rbac.Deny, rbac.Inherit} {
			err := guard(ctx, &rbac.Rule{RoleID: live.role.ID, Resource: moduleOf(live), Operation: "read", Access: access})
			require.Error(t, err, access.String())
			require.Equal(t, "projectLocked", errType(err), access.String())
		}
	})

	t.Run("global roles and unknown roles are not its business", func(t *testing.T) {
		require.NoError(t, guard(ctx,
			allow(global.ID, moduleOf(theirs), "read"),
			allow(global.ID, composeTypes.RecordRbacResource(0, 0, 0), "read"),
			allow(nextID(), moduleOf(theirs), "read"),
		))
	})
}

// The guard sits in every component's Grant, so the REST rule PATCH, the MCP
// permission tools and anything else that writes rules hit it.
func TestProjectRuleGuard_RunsInGrant(t *testing.T) {
	var (
		ctx  = context.Background()
		s    = newGuardStore(t)
		rb   = rbac.NewService(zap.NewNop(), nil)
		ac   = &accessControl{rbac: rb}
		mine = seedGuardedProject(t, s, types.ProjectStatusDraft)
		live = seedGuardedProject(t, s, types.ProjectStatusActive)

		granter = nextID()
	)

	prevGlobal := rbac.Global()
	rbac.SetGlobal(nil)
	rbac.SetRuleGuard(projectRuleGuard(s))
	t.Cleanup(func() {
		rbac.SetGlobal(prevGlobal)
		rbac.SetRuleGuard(nil)
	})

	rb.UpdateRoles(rbac.CommonRole.Make(granter, "granter"))
	require.NoError(t, rb.Grant(ctx, allow(granter, types.ComponentRbacResource(), "grant")))

	caller := &types.User{ID: nextID()}
	caller.SetRoles(granter)
	ctx = a.SetIdentityToContext(ctx, caller)

	require.NoError(t, ac.Grant(ctx, allow(mine.role.ID, types.AgentRbacResource(mine.agent), "read")))

	err := ac.Grant(ctx, allow(live.role.ID, types.AgentRbacResource(live.agent), "read"))
	require.Equal(t, "projectLocked", errType(err))

	err = ac.Grant(ctx, allow(mine.role.ID, types.AgentRbacResource(live.agent), "read"))
	require.Equal(t, "ruleOutsideProject", errType(err))

	_, ok := ruleIn(rb.FindRulesByRoleID(live.role.ID), types.AgentRbacResource(live.agent))
	require.False(t, ok, "a refused rule is not written")
}

func ruleIn(rr rbac.RuleSet, resource string) (*rbac.Rule, bool) {
	for _, r := range rr {
		if r.Resource == resource {
			return r, true
		}
	}
	return nil, false
}

// Cloning rules onto a project role is a rule write like any other.
func TestRole_CloneRulesRunsTheRuleGuard(t *testing.T) {
	svc, _, s, ctx := newRoleTestService(t)

	mine := seedGuardedProject(t, s, types.ProjectStatusDraft)
	theirs := seedGuardedProject(t, s, types.ProjectStatusDraft)

	rbac.SetRuleGuard(projectRuleGuard(s))
	t.Cleanup(func() { rbac.SetRuleGuard(nil) })

	require.NoError(t, store.CreateRbacRule(ctx, s,
		allow(theirs.role.ID, types.AgentRbacResource(theirs.agent), "read"),
	))

	err := svc.onCloneRules(ctx, &roleActionProps{}, theirs.role.ID, mine.role.ID)
	require.Equal(t, "ruleOutsideProject", errType(err))
}

// TL;DR: the roles a branch copies, and their rules, are live in RBAC as soon
// as the draft exists — before any other role changes.
func TestCreateRevision_CopiedRolesAreLiveInRBAC(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	var (
		rb   = rbac.NewService(zap.NewNop(), s)
		eb   = eventbus.New()
		none = map[string]bool{}
	)

	prevGlobal, prevBus, prevStore := rbac.Global(), eventbus.Service(), DefaultStore
	rbac.SetGlobal(rb)
	eventbus.Set(eb)
	DefaultStore = s
	t.Cleanup(func() {
		rbac.SetGlobal(prevGlobal)
		eventbus.Set(prevBus)
		DefaultStore = prevStore
	})

	// what initRoles wires at boot
	eb.Register(
		func(ctx context.Context, _ eventbus.Event) error {
			return UpdateRbacRoles(ctx, zap.NewNop(), rb, none, none, none)
		},
		eventbus.For("system:role"),
		eventbus.On("afterUpdate", "afterCreate", "afterDelete"),
	)

	parent := seedRevisionProject(t, s, fmt.Sprintf("live-roles-%d", nextID()))
	agent := &types.Agent{ID: nextID(), ProjectID: parent.ID, Handle: fmt.Sprintf("agent_%d", nextID()), Status: "active", CreatedAt: time.Now()}
	require.NoError(t, store.CreateAgent(ctx, s, agent))

	role := seedRoleIn(t, s, parent.ID, func(r *types.Role) { r.Handle = projectRoleHandle(parent.ID, "end_user") })
	require.NoError(t, store.CreateRbacRule(ctx, s, allow(role.ID, types.AgentRbacResource(agent.ID), "read")))
	require.NoError(t, UpdateRbacRoles(ctx, zap.NewNop(), rb, none, none, none))
	rb.Reload(ctx)

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	copied, err := store.LookupRoleByProjectIDHandle(ctx, s, rev.ID, projectRoleHandle(rev.ID, "end_user"))
	require.NoError(t, err)
	copiedAgent := loadCopiedAgent(t, s, rev.ID)

	traced := func() rbac.Access {
		ses := rbac.ParamsToSession(ctx, 0, copied.ID)
		return rb.Trace(ses, "read", rbac.NewResource(types.AgentRbacResource(copiedAgent.ID))).Access
	}

	require.Eventually(t, func() bool { return traced() == rbac.Allow }, 5*time.Second, 20*time.Millisecond,
		"the copied role's rule on the copied agent is evaluated (got %s)", traced())
}
