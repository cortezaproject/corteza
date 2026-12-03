package service

import (
	"context"
	"testing"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// projectWithGuardedParts is a draft with every part ProjectAsRead may leave out set.
func projectWithGuardedParts() *types.Project {
	return &types.Project{
		ID:     nextID(),
		Handle: "guarded",
		Status: types.ProjectStatusDraft,
		Meta:   types.ProjectMeta{Short: "Guarded"},
		Config: types.ProjectConfig{
			Gates: &types.ProjectGates{Keys: []string{"setup", "comply"}, Quorum: "one"},
			ResourceManagement: types.ProjectResourceManagement{
				AI:          &types.ProjectAIProviders{Providers: []string{"1"}, Default: "1"},
				Infra:       &types.ProjectInfrastructure{Entries: []*types.ProjectInfrastructureEntry{{ID: "1", Name: "EU"}}},
				Connections: []*types.ProjectPermittedConnection{{ID: "1"}},
			},
			CdnjsOff: true,
		},
		Approvals: types.ProjectApprovals{Requests: []*types.ProjectApproval{{ID: "r1", Gate: "setup"}}},
	}
}

// TestProjectAsRead_LeavesOutWhatTheSectionsGuard — a member reads the gate
// set and approval requests, permitted connectors, AI providers, declared
// infrastructure and the cdnjs switch only through a section that reads each;
// a non-member and an organisation owner read them all, and the project
// handed in is never changed.
func TestProjectAsRead_LeavesOutWhatTheSectionsGuard(t *testing.T) {
	p := projectWithGuardedParts()

	var (
		none, gates, conns, agents, infra, cdn, outsider = nextID(), nextID(), nextID(), nextID(), nextID(), nextID(), nextID()
	)
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{
			Members: []uint64{none, gates, conns, agents, infra, cdn},
			SectionReaders: map[string][]uint64{
				"setup.gates":          {gates},
				"build.connections":    {conns},
				"build.agents":         {agents},
				"setup.infraProviders": {infra},
				"setup.cdn":            {cdn},
			},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	as := func(id uint64, roles ...uint64) *types.Project {
		return ProjectAsRead(a.SetIdentityToContext(context.Background(), a.Authenticated(id, roles...)), p)
	}

	type seen struct{ gates, approvals, conns, ai, infra, cdnjsOff bool }
	of := func(r *types.Project) seen {
		return seen{
			gates:     r.Config.Gates != nil,
			approvals: len(r.Approvals.Requests) > 0,
			conns:     r.Config.ResourceManagement.Connections != nil,
			ai:        r.Config.ResourceManagement.AI != nil,
			infra:     r.Config.ResourceManagement.Infra != nil,
			cdnjsOff:  r.Config.CdnjsOff,
		}
	}
	all := seen{true, true, true, true, true, true}

	require.Equal(t, seen{}, of(as(none)), "a member reading none of the sections")
	require.Equal(t, seen{gates: true, approvals: true}, of(as(gates)), "Setup › Approval gates")
	require.Equal(t, seen{conns: true}, of(as(conns)), "Build › Connections")
	require.Equal(t, seen{ai: true}, of(as(agents)), "Build › Agents")
	require.Equal(t, seen{infra: true}, of(as(infra)), "Setup › Infrastructure Providers")
	require.Equal(t, seen{cdnjsOff: true}, of(as(cdn)), "Setup › Content Delivery Networks")
	require.Equal(t, all, of(as(outsider)), "a non-member, whose own permissions answer")
	require.Equal(t, all, of(as(none, withBypassRole(t))), "an organisation owner")

	require.Same(t, p, as(outsider), "nothing left out returns the project itself")
	require.Equal(t, all, of(p), "the project handed in keeps every part")
	require.Equal(t, "Guarded", as(none).Meta.Short, "the rest of the project is kept")
}

// TestProjectUpdate_KeepsWhatThePayloadLeftOut — saving a project whose
// payload came back without the guarded parts keeps the stored ones.
func TestProjectUpdate_KeepsWhatThePayloadLeftOut(t *testing.T) {
	svc, _ := newTestProjectRevisionService(t)
	stored := projectWithGuardedParts()

	member := nextID()
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{Members: []uint64{member}}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(member))

	upd := ProjectAsRead(ctx, stored.Clone())
	require.Nil(t, upd.Config.Gates, "the payload left the gates out")

	res := stored.Clone()
	require.NoError(t, svc.beforeUpdate(ctx, upd, res))
	res.Config = upd.Config

	require.Equal(t, stored.Config.Gates, res.Config.Gates)
	require.Equal(t, stored.Config.ResourceManagement, res.Config.ResourceManagement)
	require.Equal(t, stored.Config.CdnjsOff, res.Config.CdnjsOff)
	require.Equal(t, stored.Approvals, res.Approvals, "approvals are not written by an update")
}
