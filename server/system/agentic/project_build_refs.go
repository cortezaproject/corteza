package agentic

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	autoService "github.com/crusttech/human/server/automation/service"
	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// Reference resolution for the project build tools whose resource carries a
// ProjectID. An ID is loaded and its project compared; a handle (or, for a
// role, a name) is looked up inside the project only, so the same handle in
// another project is never reached.

// owned is what a resolver needs of a loaded resource.
type owned struct {
	id, projectID uint64
}

// inProject resolves ref to the ID of a resource project owns. byName is tried
// in order for a non-numeric ref, each already narrowed to the project.
func inProject(kind string, projectID uint64, ref string, byID func(uint64) (owned, error), byName ...func(string) ([]owned, error)) (uint64, error) {
	if id, err := strconv.ParseUint(ref, 10, 64); err == nil && id > 0 {
		o, err := byID(id)
		if err != nil {
			return 0, toolkit.Errf(kind+" lookup", err)
		}
		return ownedBy(kind, o.id, o.projectID, projectID)
	}

	for _, find := range byName {
		set, err := find(ref)
		if err != nil {
			return 0, toolkit.Errf(kind+" lookup", err)
		}
		switch len(set) {
		case 0:
			continue
		case 1:
			return ownedBy(kind, set[0].id, set[0].projectID, projectID)
		default:
			return 0, fmt.Errorf("%q matches more than one %s in project %d; use the ID instead", ref, kind, projectID)
		}
	}

	return 0, fmt.Errorf("no %s %q in project %d", kind, ref, projectID)
}

func agentInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("agent", projectID, ref,
		func(id uint64) (owned, error) {
			a, err := sysService.DefaultAgent.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{a.ID, a.ProjectID}, nil
		},
		func(h string) ([]owned, error) {
			set, _, err := sysService.DefaultAgent.Search(ctx, sysTypes.AgentFilter{
				ProjectID: projectID, Handle: h, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, a := range set {
				out = append(out, owned{a.ID, a.ProjectID})
			}
			return out, err
		},
	)
}

func chatbotInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("chatbot", projectID, ref,
		func(id uint64) (owned, error) {
			c, err := sysService.DefaultChatbot.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{c.ID, c.ProjectID}, nil
		},
		func(h string) ([]owned, error) {
			set, _, err := sysService.DefaultChatbot.Search(ctx, sysTypes.ChatbotFilter{
				ProjectID: projectID, Handle: h, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, c := range set {
				out = append(out, owned{c.ID, c.ProjectID})
			}
			return out, err
		},
	)
}

// applicationInProject resolves an ID, or an exact name among the project's
// applications.
func applicationInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("application", projectID, ref,
		func(id uint64) (owned, error) {
			a, err := sysService.DefaultApplication.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{a.ID, a.ProjectID}, nil
		},
		func(name string) ([]owned, error) {
			set, _, err := sysService.DefaultApplication.Search(ctx, sysTypes.ApplicationFilter{
				ProjectID: projectID, Name: name, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, a := range set {
				out = append(out, owned{a.ID, a.ProjectID})
			}
			return out, err
		},
	)
}

// roleInProject mirrors FindByAny — ID, then handle, then name — and, like it,
// reaches archived and deleted roles, which unarchive and undelete act on. A
// handle may be given without its proj_<projectID>_ prefix, as it was created.
func roleInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	search := func(f sysTypes.RoleFilter) ([]owned, error) {
		f.ProjectID = projectID
		f.Deleted = filter.StateInclusive
		f.Archived = filter.StateInclusive
		f.Paging = filter.Paging{Limit: 2}
		set, _, err := sysService.DefaultRole.Search(ctx, f)
		out := make([]owned, 0, len(set))
		for _, r := range set {
			out = append(out, owned{r.ID, r.ProjectID})
		}
		return out, err
	}

	return inProject("role", projectID, ref,
		func(id uint64) (owned, error) {
			r, err := sysService.DefaultRole.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{r.ID, r.ProjectID}, nil
		},
		func(h string) ([]owned, error) { return search(sysTypes.RoleFilter{Handle: h}) },
		func(h string) ([]owned, error) {
			return search(sysTypes.RoleFilter{Handle: fmt.Sprintf("proj_%d_%s", projectID, h)})
		},
		func(n string) ([]owned, error) { return search(sysTypes.RoleFilter{Name: n}) },
	)
}

// userGroupInProject resolves an ID or a handle among the project's user
// groups, which belong to its chain's root and are shared by every version.
// It reaches archived and deleted groups, which undelete acts on.
func userGroupInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	p, err := findProject(ctx, projectID)
	if err != nil {
		return 0, toolkit.Errf("project lookup", err)
	}
	root := p.RootProjectID()

	return inProject("user group", root, ref,
		func(id uint64) (owned, error) {
			g, err := sysService.DefaultUserGroup.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{g.ID, g.ProjectID}, nil
		},
		func(h string) ([]owned, error) {
			set, _, err := sysService.DefaultUserGroup.Search(ctx, sysTypes.UserGroupFilter{
				ProjectID: root, Handle: h,
				Deleted: filter.StateInclusive, Archived: filter.StateInclusive,
				Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, g := range set {
				out = append(out, owned{g.ID, g.ProjectID})
			}
			return out, err
		},
	)
}

// taqInProject reaches disabled TAQs by handle, as the TAQ tools do.
func taqInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("TAQ", projectID, ref,
		func(id uint64) (owned, error) {
			t, err := autoService.DefaultNgAutomation.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{t.ID, t.ProjectID}, nil
		},
		func(h string) ([]owned, error) {
			set, _, err := autoService.DefaultNgAutomation.Search(ctx, autoTypes.NgAutomationFilter{
				ProjectID: projectID, Handle: h, Disabled: filter.StateInclusive, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, t := range set {
				out = append(out, owned{t.ID, t.ProjectID})
			}
			return out, err
		},
	)
}

// workflowInProject reaches disabled workflows and sub-workflows by handle, as
// the workflow tools do.
func workflowInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("workflow", projectID, ref,
		func(id uint64) (owned, error) {
			w, err := autoService.DefaultWorkflow.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{w.ID, w.ProjectID}, nil
		},
		func(h string) ([]owned, error) {
			set, _, err := autoService.DefaultWorkflow.Search(ctx, autoTypes.WorkflowFilter{
				ProjectID: projectID, Handle: h, Disabled: filter.StateInclusive,
				SubWorkflow: filter.StateInclusive, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, w := range set {
				out = append(out, owned{w.ID, w.ProjectID})
			}
			return out, err
		},
	)
}

// triggerInProject resolves a trigger ID; a trigger belongs to its workflow's
// project.
func triggerInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("trigger", projectID, ref,
		func(id uint64) (owned, error) {
			t, err := autoService.DefaultTrigger.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			if t.ProjectID == 0 && t.WorkflowID > 0 {
				w, err := autoService.DefaultWorkflow.FindByID(ctx, t.WorkflowID)
				if err != nil {
					return owned{}, err
				}
				return owned{t.ID, w.ProjectID}, nil
			}
			return owned{t.ID, t.ProjectID}, nil
		},
	)
}

// knowledgeBaseInProject resolves an ID, or a handle among the project's
// knowledge bases; deleted ones are reached only when deleted is inclusive.
func knowledgeBaseInProject(ctx context.Context, projectID uint64, ref string, deleted filter.State) (uint64, error) {
	return inProject("knowledge base", projectID, ref,
		func(id uint64) (owned, error) {
			kb, err := sysService.DefaultKnowledgeBase.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{kb.ID, kb.ProjectID}, nil
		},
		func(h string) ([]owned, error) {
			set, _, err := sysService.DefaultKnowledgeBase.Search(ctx, sysTypes.KnowledgeBaseFilter{
				ProjectID: projectID, Handle: h, Deleted: deleted, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, kb := range set {
				out = append(out, owned{kb.ID, kb.ProjectID})
			}
			return out, err
		},
	)
}

// labelInProject resolves a label among the project's own; a global label is
// not the project's to change.
func labelInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("label", projectID, ref,
		func(id uint64) (owned, error) {
			d, err := sysService.DefaultLabelDefinition.FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{d.ID, d.ProjectID}, nil
		},
		func(key string) ([]owned, error) {
			set, _, err := sysService.DefaultLabelDefinition.Search(ctx, sysTypes.LabelDefinitionFilter{
				ProjectID: projectID, Key: []string{key}, Paging: filter.Paging{Limit: 2},
			})
			out := make([]owned, 0, len(set))
			for _, d := range set {
				out = append(out, owned{d.ID, d.ProjectID})
			}
			return out, err
		},
	)
}

// configuredConnectionInProject resolves a connection among the project's own,
// by its ID or by its name.
func configuredConnectionInProject(ctx context.Context, projectID uint64, ref string) (uint64, error) {
	return inProject("connection", projectID, ref,
		func(id uint64) (owned, error) {
			cc, err := configuredConnectionService().FindByID(ctx, id)
			if err != nil {
				return owned{}, err
			}
			return owned{cc.ID, cc.ProjectID}, nil
		},
		func(name string) ([]owned, error) {
			set, _, err := configuredConnectionService().Search(ctx, sysTypes.ConfiguredConnectionFilter{
				ProjectID: projectID, Query: name,
			})
			out := make([]owned, 0, len(set))
			for _, cc := range set {
				if strings.EqualFold(cc.Name, name) {
					out = append(out, owned{cc.ID, cc.ProjectID})
				}
			}
			return out, err
		},
	)
}
