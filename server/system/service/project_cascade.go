package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
)

// A project is deleted and restored as a whole: every version of its chain,
// and everything those versions own — the namespace and its modules, fields,
// pages, layouts and charts, the roles, agents, chatbots, knowledge bases,
// automations, custom apps and user groups, and the policies, registers, risk records,
// members and Manage requests. Deleting stamps one time on everything not yet
// deleted; restoring clears it from exactly what carries that time, so what
// was deleted before stays deleted. Records stay in their modules.

// chainCascade is what one delete or restore of a chain changed, for what
// has to follow once it is committed.
type chainCascade struct {
	versions types.ProjectSet
	roles    types.RoleSet
	groups   types.UserGroupSet

	// released are the members of the chain's user groups put back in the
	// default group, defaultGroup, before the groups were deleted.
	released     []uint64
	defaultGroup uint64
}

// stampDeleted sets `at` on each item not yet deleted when deleting (at is
// set), or clears it from each item deleted at `was` when restoring (at is
// nil), and writes each item it changed.
func stampDeleted[T any](items []T, deletedAt func(T) **time.Time, update func(T) error, at, was *time.Time) (changed []T, err error) {
	for _, it := range items {
		p := deletedAt(it)
		switch {
		case at != nil && *p == nil:
			*p = at
		case at == nil && *p != nil && was != nil && sameSecond(**p, *was):
			*p = nil
		default:
			continue
		}

		if err = update(it); err != nil {
			return nil, err
		}
		changed = append(changed, it)
	}

	return changed, nil
}

// sameSecond compares times at the precision every store keeps.
func sameSecond(a, b time.Time) bool {
	return a.Truncate(time.Second).Equal(b.Truncate(time.Second))
}

// cascadeChain deletes (at set) or restores (at nil, was the time the chain
// was deleted at) every version of the chain and what each owns.
func cascadeChain(ctx context.Context, s store.Storer, rootID uint64, at, was *time.Time) (out chainCascade, err error) {
	versions, _, err := store.SearchProjects(ctx, s, types.ProjectFilter{
		RootProjectID: rootID,
		Deleted:       filter.StateInclusive,
		Archived:      filter.StateInclusive,
	})
	if err != nil {
		return out, err
	}

	if root, e := store.LookupProjectByID(ctx, s, rootID); e == nil && versions.FindByID(root.ID) == nil {
		versions = append(types.ProjectSet{root}, versions...)
	}

	// Namespaces linked to a version besides the one in its config. The
	// namespace store filter does not narrow by project, so they are matched
	// here.
	allNs, _, err := store.SearchComposeNamespaces(ctx, s, composeTypes.NamespaceFilter{Deleted: filter.StateInclusive})
	if err != nil {
		return out, err
	}
	linked := map[uint64][]uint64{}
	for _, ns := range allNs {
		if ns.ProjectID != 0 {
			linked[ns.ProjectID] = append(linked[ns.ProjectID], ns.ID)
		}
	}

	for _, v := range versions {
		if err = cascadeVersion(ctx, s, v, linked[v.ID], at, was, &out); err != nil {
			return out, err
		}
	}

	out.versions, err = stampDeleted(versions,
		func(p *types.Project) **time.Time { return &p.DeletedAt },
		func(p *types.Project) error { return store.UpdateProject(ctx, s, p) },
		at, was,
	)

	return out, err
}

func cascadeVersion(ctx context.Context, s store.Storer, v *types.Project, linkedNs []uint64, at, was *time.Time, out *chainCascade) error {
	id := v.ID
	all := filter.StateInclusive

	// The version's namespace, and any other namespace linked to the version.
	nsIDs := []uint64{v.Config.NamespaceID}
	for _, nsID := range linkedNs {
		if nsID != v.Config.NamespaceID {
			nsIDs = append(nsIDs, nsID)
		}
	}
	for _, nsID := range nsIDs {
		if err := cascadeNamespace(ctx, s, nsID, at, was); err != nil {
			return err
		}
	}

	roles, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: id, Deleted: all, Archived: all})
	if err != nil {
		return err
	}
	changedRoles, err := stampDeleted(roles,
		func(r *types.Role) **time.Time { return &r.DeletedAt },
		func(r *types.Role) error { return store.UpdateRole(ctx, s, r) },
		at, was,
	)
	if err != nil {
		return err
	}
	out.roles = append(out.roles, changedRoles...)

	groups, _, err := store.SearchUserGroups(ctx, s, types.UserGroupFilter{ProjectID: id, Deleted: all, Archived: all})
	if err != nil {
		return err
	}
	changedGroups, err := stampDeleted(groups,
		func(g *types.UserGroup) **time.Time { return &g.DeletedAt },
		func(g *types.UserGroup) error { return store.UpdateUserGroup(ctx, s, g) },
		at, was,
	)
	if err != nil {
		return err
	}
	out.groups = append(out.groups, changedGroups...)

	steps := []func() error{
		func() error {
			set, _, err := store.SearchAgents(ctx, s, types.AgentFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.Agent) **time.Time { return &x.DeletedAt },
				func(x *types.Agent) error { return store.UpdateAgent(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.Chatbot) **time.Time { return &x.DeletedAt },
				func(x *types.Chatbot) error { return store.UpdateChatbot(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchKnowledgeBases(ctx, s, types.KnowledgeBaseFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.KnowledgeBase) **time.Time { return &x.DeletedAt },
				func(x *types.KnowledgeBase) error { return store.UpdateKnowledgeBase(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.Application) **time.Time { return &x.DeletedAt },
				func(x *types.Application) error { return store.UpdateApplication(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{ProjectID: id, Deleted: all, Disabled: all})
			return stamp(set, err, func(x *automationTypes.NgAutomation) **time.Time { return &x.DeletedAt },
				func(x *automationTypes.NgAutomation) error { return store.UpdateAutomationNgAutomation(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{ProjectID: id, Deleted: all, Disabled: all, SubWorkflow: all})
			return stamp(set, err, func(x *automationTypes.Workflow) **time.Time { return &x.DeletedAt },
				func(x *automationTypes.Workflow) error { return store.UpdateAutomationWorkflow(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{ProjectID: id, Deleted: all, Disabled: all})
			return stamp(set, err, func(x *automationTypes.Trigger) **time.Time { return &x.DeletedAt },
				func(x *automationTypes.Trigger) error { return store.UpdateAutomationTrigger(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectPolicys(ctx, s, types.ProjectPolicyFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectPolicy) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectPolicy) error { return store.UpdateProjectPolicy(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectSensitiveDatas(ctx, s, types.ProjectSensitiveDataFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectSensitiveData) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectSensitiveData) error { return store.UpdateProjectSensitiveData(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectDpias(ctx, s, types.ProjectDpiaFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectDpia) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectDpia) error { return store.UpdateProjectDpia(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectExternalForms(ctx, s, types.ProjectExternalFormFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectExternalForm) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectExternalForm) error { return store.UpdateProjectExternalForm(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectPwas(ctx, s, types.ProjectPwaFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectPwa) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectPwa) error { return store.UpdateProjectPwa(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectCdns(ctx, s, types.ProjectCdnFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectCdn) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectCdn) error { return store.UpdateProjectCdn(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectKnowledgeRegisters(ctx, s, types.ProjectKnowledgeRegisterFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectKnowledgeRegister) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectKnowledgeRegister) error { return store.UpdateProjectKnowledgeRegister(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectRuntimeEnforcements(ctx, s, types.ProjectRuntimeEnforcementFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectRuntimeEnforcement) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectRuntimeEnforcement) error {
					return store.UpdateProjectRuntimeEnforcement(ctx, s, x)
				}, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectMonitoringRules(ctx, s, types.ProjectMonitoringRuleFilter{ProjectID: id, Deleted: all})
			invalidateMonitoringRules()
			return stamp(set, err, func(x *types.ProjectMonitoringRule) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectMonitoringRule) error {
					return store.UpdateProjectMonitoringRule(ctx, s, x)
				}, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectRiskFrameworks(ctx, s, types.ProjectRiskFrameworkFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectRiskFramework) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectRiskFramework) error { return store.UpdateProjectRiskFramework(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectFriaScenarios(ctx, s, types.ProjectFriaScenarioFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectFriaScenario) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectFriaScenario) error { return store.UpdateProjectFriaScenario(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectAiSystems(ctx, s, types.ProjectAiSystemFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectAiSystem) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectAiSystem) error { return store.UpdateProjectAiSystem(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectMembers(ctx, s, types.ProjectMemberFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.ProjectMember) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectMember) error { return store.UpdateProjectMember(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{ProjectID: id, Deleted: all, Test: filter.StateInclusive})
			return stamp(set, err, func(x *types.ProjectRequest) **time.Time { return &x.DeletedAt },
				func(x *types.ProjectRequest) error { return store.UpdateProjectRequest(ctx, s, x) }, at, was)
		},
		func() error {
			set, _, err := store.SearchAuthClients(ctx, s, types.AuthClientFilter{ProjectID: id, Deleted: all})
			return stamp(set, err, func(x *types.AuthClient) **time.Time { return &x.DeletedAt },
				func(x *types.AuthClient) error { return store.UpdateAuthClient(ctx, s, x) }, at, was)
		},
	}

	for _, step := range steps {
		if err = step(); err != nil {
			return err
		}
	}

	return nil
}

// stamp is stampDeleted over a search result, passing its error on.
func stamp[T any](items []T, err error, deletedAt func(T) **time.Time, update func(T) error, at, was *time.Time) error {
	if err != nil {
		return err
	}
	_, err = stampDeleted(items, deletedAt, update, at, was)
	return err
}

// cascadeNamespace deletes or restores a version's namespace and what it
// holds besides its records.
func cascadeNamespace(ctx context.Context, s store.Storer, namespaceID uint64, at, was *time.Time) error {
	if namespaceID == 0 {
		return nil
	}

	ns, err := store.LookupComposeNamespaceByID(ctx, s, namespaceID)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	all := filter.StateInclusive

	mm, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: ns.ID, Deleted: all})
	if err != nil {
		return err
	}
	if len(mm) > 0 {
		ff, _, err := store.SearchComposeModuleFields(ctx, s, composeTypes.ModuleFieldFilter{ModuleID: mm.IDs(), Deleted: all})
		if err = stamp(ff, err, func(x *composeTypes.ModuleField) **time.Time { return &x.DeletedAt },
			func(x *composeTypes.ModuleField) error { return store.UpdateComposeModuleField(ctx, s, x) }, at, was); err != nil {
			return err
		}
	}
	if err = stamp(mm, nil, func(x *composeTypes.Module) **time.Time { return &x.DeletedAt },
		func(x *composeTypes.Module) error { return store.UpdateComposeModule(ctx, s, x) }, at, was); err != nil {
		return err
	}

	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{NamespaceID: ns.ID, Deleted: all})
	if err = stamp(pp, err, func(x *composeTypes.Page) **time.Time { return &x.DeletedAt },
		func(x *composeTypes.Page) error { return store.UpdateComposePage(ctx, s, x) }, at, was); err != nil {
		return err
	}

	ll, _, err := store.SearchComposePageLayouts(ctx, s, composeTypes.PageLayoutFilter{NamespaceID: ns.ID, Deleted: all})
	if err = stamp(ll, err, func(x *composeTypes.PageLayout) **time.Time { return &x.DeletedAt },
		func(x *composeTypes.PageLayout) error { return store.UpdateComposePageLayout(ctx, s, x) }, at, was); err != nil {
		return err
	}

	cc, _, err := store.SearchComposeCharts(ctx, s, composeTypes.ChartFilter{NamespaceID: ns.ID, Deleted: all})
	if err = stamp(cc, err, func(x *composeTypes.Chart) **time.Time { return &x.DeletedAt },
		func(x *composeTypes.Chart) error { return store.UpdateComposeChart(ctx, s, x) }, at, was); err != nil {
		return err
	}

	return stamp(composeTypes.NamespaceSet{ns}, nil, func(x *composeTypes.Namespace) **time.Time { return &x.DeletedAt },
		func(x *composeTypes.Namespace) error { return store.UpdateComposeNamespace(ctx, s, x) }, at, was)
}

// afterChainCascade brings what runs outside the store in line with a
// committed delete or restore: the RBAC role registry and the automations'
// triggers.
func afterChainCascade(ctx context.Context, c chainCascade) {
	for _, r := range c.roles {
		if r.DeletedAt != nil {
			eventbus.Service().Dispatch(ctx, event.RoleAfterDelete(nil, r))
		} else {
			eventbus.Service().Dispatch(ctx, event.RoleAfterUpdate(r, r))
		}
	}

	if g := rbac.Global(); g != nil {
		log := logger.Default()

		if len(c.released) > 0 {
			mm := make([]id.ID, len(c.released))
			for i, u := range c.released {
				mm[i] = id.MustNumID(u)
			}
			if err := g.AssignGroupMembers(id.MustNumID(c.defaultGroup), mm...); err != nil {
				log.Warn("project's user group members not moved in the org tree", zap.Error(err))
			}
		}

		var gone, back types.UserGroupSet
		for _, ug := range c.groups {
			if ug.DeletedAt != nil {
				gone = append(gone, ug)
			} else {
				back = append(back, ug)
			}
		}

		// The tree refuses to remove a group above another, so each pass
		// removes what has nothing under it left.
		for len(gone) > 0 {
			var refused types.UserGroupSet
			var errs []error
			for _, ug := range gone {
				if err := g.RemoveNode(id.MustNumID(ug.ID)); err != nil {
					refused, errs = append(refused, ug), append(errs, err)
				}
			}

			if len(refused) == len(gone) {
				for i, ug := range refused {
					log.Warn("deleted project's user group left in the org tree", zap.Uint64("userGroupID", ug.ID), zap.Error(errs[i]))
				}
				break
			}
			gone = refused
		}

		// A group goes back after the group it sits under, when both are
		// restored.
		added := map[uint64]bool{}
		waits := func(ug *types.UserGroup) bool {
			if ug.Config == nil {
				return false
			}
			for _, p := range ug.Config.Paths {
				if !added[p.SelfID] && back.FindByID(p.SelfID) != nil {
					return true
				}
			}
			return false
		}

		for len(back) > 0 {
			var later types.UserGroupSet
			for _, ug := range back {
				if waits(ug) {
					later = append(later, ug)
					continue
				}

				pp := []rbac.GroupNodePath{}
				if ug.Config != nil {
					for _, p := range ug.Config.Paths {
						pp = append(pp, rbac.GroupNodePath{SelfID: id.MustNumID(p.SelfID), Name: p.Name})
					}
				}
				if err := g.AddNode(id.MustNumID(ug.ID), ug.Handle, pp...); err != nil {
					log.Warn("restored project's user group not added to the org tree", zap.Uint64("userGroupID", ug.ID), zap.Error(err))
				}
				added[ug.ID] = true
			}

			if len(later) == len(back) {
				for _, ug := range later {
					log.Warn("restored project's user group not added to the org tree: its groups form a loop", zap.Uint64("userGroupID", ug.ID))
				}
				break
			}
			back = later
		}
	}

	ids := c.versions.IDs()
	syncProjectTAQs(ctx, ids...)
	syncProjectWorkflows(ctx, ids...)
}
