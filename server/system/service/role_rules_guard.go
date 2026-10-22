package service

import (
	"context"
	"fmt"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Compose kinds whose first path segment is the namespace that owns them.
var namespacedRuleKinds = map[string]bool{
	composeTypes.NamespaceResourceType:      true,
	composeTypes.ModuleResourceType:         true,
	composeTypes.ModuleFieldResourceType:    true,
	composeTypes.RecordResourceType:         true,
	composeTypes.RecordRevisionResourceType: true,
	composeTypes.PageResourceType:           true,
	composeTypes.PageLayoutResourceType:     true,
	composeTypes.ChartResourceType:          true,
}

// Kinds a project owns that the guard has no owner lookup for; a project role
// may not be granted or denied anything on them.
var unresolvedProjectRuleKinds = map[string]bool{
	types.AiConversationResourceType:              true,
	types.ChatbotSessionResourceType:              true,
	types.ChatbotSessionStepResourceType:          true,
	types.ChatbotSessionHandoffResourceType:       true,
	types.ProjectMemberResourceType:               true,
	types.ProjectAiSystemResourceType:             true,
	types.ProjectAiSystemEntryResourceType:        true,
	types.ProjectFriaScenarioResourceType:         true,
	types.ProjectPolicyResourceType:               true,
	types.ProjectSensitiveDataResourceType:        true,
	types.ProjectDpiaResourceType:                 true,
	types.ProjectRiskFrameworkResourceType:        true,
	types.ProjectRequestResourceType:              true,
	types.ProjectIncidentResourceType:             true,
	types.ProjectFeatureResourceType:              true,
	types.ProjectPrivacyResourceType:              true,
	types.ProjectPrivacyNoticeResourceType:        true,
	types.ProjectPrivacyNoticeVersionResourceType: true,
	types.ProjectTaskResourceType:                 true,
	types.ProjectReviewResourceType:               true,
	types.ProjectBacklogItemResourceType:          true,
}

// ruleOwner is the project a rule's resource belongs to. A global resource
// (shared by every project, or a component) has scoped false.
type ruleOwner struct {
	scoped    bool
	projectID uint64
}

// projectRuleGuard is the rbac.RuleGuard for project roles. A role of a
// project version that is not a draft takes no rule writes at all; on a draft
// an allow or deny must name the version's own resources or global ones, never
// another project's and never every resource of a kind projects own. Removing
// a rule (inherit) is always possible on a draft.
func projectRuleGuard(s store.Storer) rbac.RuleGuard {
	return func(ctx context.Context, rules ...*rbac.Rule) error {
		var (
			roles    = make(map[uint64]*types.Role)
			writable = make(map[uint64]error)
		)

		for _, r := range rules {
			if r == nil {
				continue
			}

			role, seen := roles[r.RoleID]
			if !seen {
				var err error
				role, err = store.LookupRoleByID(ctx, s, r.RoleID)
				if errors.IsNotFound(err) {
					role, err = nil, nil
				}
				if err != nil {
					return err
				}
				roles[r.RoleID] = role
			}

			if role == nil || role.ProjectID == 0 {
				continue
			}

			lock, seen := writable[role.ProjectID]
			if !seen {
				lock = guardProjectWritable(ctx, s, role.ProjectID)
				writable[role.ProjectID] = lock
			}
			if lock != nil {
				return lock
			}

			if r.Access == rbac.Inherit {
				continue
			}

			owner, err := ruleResourceOwner(ctx, s, r.Resource)
			if err != nil {
				return err
			}

			if owner.scoped && owner.projectID != role.ProjectID {
				return projectRuleOutsideErr(r)
			}
		}

		return nil
	}
}

// ruleResourceOwner resolves the project a rule resource belongs to. A
// wildcard where the owner's ID goes, or an owner that does not exist, reads
// as scoped to no project.
func ruleResourceOwner(ctx context.Context, s store.Storer, resource string) (out ruleOwner, err error) {
	var (
		kind   = rbac.ResourceType(resource)
		_, ids = rbac.ParseResourceID(resource)
		first  uint64
	)

	if len(ids) > 0 {
		first = ids[0]
	}

	lookup := func(fn func() (uint64, error)) (ruleOwner, error) {
		if first == 0 {
			return ruleOwner{scoped: true}, nil
		}

		pid, err := fn()
		if errors.IsNotFound(err) {
			return ruleOwner{scoped: true}, nil
		}

		return ruleOwner{scoped: true, projectID: pid}, err
	}

	switch {
	case namespacedRuleKinds[kind]:
		return lookup(func() (uint64, error) {
			ns, err := store.LookupComposeNamespaceByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return ns.ProjectID, nil
		})

	case kind == types.AgentResourceType:
		return lookup(func() (uint64, error) {
			a, err := store.LookupAgentByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return a.ProjectID, nil
		})

	case kind == types.ChatbotResourceType:
		return lookup(func() (uint64, error) {
			c, err := store.LookupChatbotByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return c.ProjectID, nil
		})

	case kind == types.KnowledgeBaseResourceType:
		return lookup(func() (uint64, error) {
			kb, err := store.LookupKnowledgeBaseByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return kb.ProjectID, nil
		})

	case kind == types.ConfiguredConnectionResourceType:
		return lookup(func() (uint64, error) {
			c, err := store.LookupConfiguredConnectionByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return c.ProjectID, nil
		})

	case kind == types.RoleResourceType:
		return lookup(func() (uint64, error) {
			r, err := store.LookupRoleByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return r.ProjectID, nil
		})

	case kind == types.ApplicationResourceType:
		// Applications are global unless a custom one is linked to a
		// project version.
		if first == 0 {
			return ruleOwner{scoped: true}, nil
		}
		app, err := store.LookupApplicationByID(ctx, s, first)
		if errors.IsNotFound(err) {
			return ruleOwner{}, nil
		}
		if err != nil {
			return ruleOwner{}, err
		}
		if app.ProjectID == 0 {
			return ruleOwner{}, nil
		}
		return ruleOwner{scoped: true, projectID: app.ProjectID}, nil

	case kind == types.ProjectResourceType:
		return lookup(func() (uint64, error) { return first, nil })

	case kind == automationTypes.WorkflowResourceType:
		return lookup(func() (uint64, error) {
			wf, err := store.LookupAutomationWorkflowByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return wf.ProjectID, nil
		})

	case kind == automationTypes.NgAutomationResourceType:
		return lookup(func() (uint64, error) {
			a, err := store.LookupAutomationNgAutomationByID(ctx, s, first)
			if err != nil {
				return 0, err
			}
			return a.ProjectID, nil
		})

	case unresolvedProjectRuleKinds[kind]:
		return ruleOwner{scoped: true}, nil
	}

	return ruleOwner{}, nil
}

func projectRuleOutsideErr(r *rbac.Rule) error {
	return errors.New(
		errors.KindInternal,
		fmt.Sprintf("a project role's permissions can only name its own project version's resources, or resources every project shares; %s is outside it", r.Resource),
		errors.Meta("type", "ruleOutsideProject"),
		errors.Meta("resource", "system:role"),
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.ruleOutsideProject"),
	)
}
