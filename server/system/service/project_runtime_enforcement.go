package service

import (
	"context"
	"strconv"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_runtime_enforcement.gen.go from system/project_runtime_enforcement.cue;
// this file holds the constructor, the service contract, the hooks the
// generated CRUD calls, and what the agent runtime reads and records.

type (
	ProjectRuntimeEnforcementService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectRuntimeEnforcement, error)
		Search(ctx context.Context, f types.ProjectRuntimeEnforcementFilter) (types.ProjectRuntimeEnforcementSet, types.ProjectRuntimeEnforcementFilter, error)
		Create(ctx context.Context, s *types.ProjectRuntimeEnforcement) (*types.ProjectRuntimeEnforcement, error)
		Update(ctx context.Context, s *types.ProjectRuntimeEnforcement) (*types.ProjectRuntimeEnforcement, error)
		DeleteByID(ctx context.Context, id uint64) error

		// Fires counts the logged hits of each enforcement of a version.
		Fires(ctx context.Context, projectID uint64) (map[uint64]int, error)
	}
)

// The kinds an enforcement may check: those that hold agentic conversations.
var projectRuntimeEnforcementKinds = map[string]bool{
	resourceref.KindAgent:   true,
	resourceref.KindChatbot: true,
}

func ProjectRuntimeEnforcement() *projectRuntimeEnforcement {
	return &projectRuntimeEnforcement{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's enforcements as they were published.
func (svc *projectRuntimeEnforcement) guard(ctx context.Context, res *types.ProjectRuntimeEnforcement) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project and checks the
// references; an enforcement is drafted over several sittings, so none of
// them is required.
func (svc *projectRuntimeEnforcement) beforeCreate(ctx context.Context, new *types.ProjectRuntimeEnforcement) error {
	if new.ProjectID == 0 {
		return ProjectRuntimeEnforcementErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	normalizeRuntimeEnforcement(new)
	if err = svc.check(ctx, p, new); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale, so an emptied list clears.
// The generated Update copies the plain columns afterwards.
func (svc *projectRuntimeEnforcement) beforeUpdate(ctx context.Context, upd, existing *types.ProjectRuntimeEnforcement) error {
	p, err := loadProject(ctx, svc.store, existing.ProjectID)
	if err != nil {
		return err
	}

	normalizeRuntimeEnforcement(upd)
	if err = svc.check(ctx, p, upd); err != nil {
		return err
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectRuntimeEnforcement) beforeDelete(ctx context.Context, res *types.ProjectRuntimeEnforcement) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// normalizeRuntimeEnforcement fills the defaults of an empty choice and drops
// blank and repeated terms.
func normalizeRuntimeEnforcement(r *types.ProjectRuntimeEnforcement) {
	if r.Status == "" {
		r.Status = types.RuntimeEnforcementDraft
	}
	if r.Action == "" {
		r.Action = types.RuntimeEnforcementBlock
	}
	if r.Matching == "" {
		r.Matching = types.RuntimeEnforcementStem
	}

	seen := map[string]bool{}
	terms := make([]string, 0, len(r.Meta.Terms))
	for _, t := range r.Meta.Terms {
		t = strings.TrimSpace(t)
		if k := strings.ToLower(t); t != "" && !seen[k] {
			seen[k] = true
			terms = append(terms, t)
		}
	}
	r.Meta.Terms = terms
}

// check requires each reference, when set, to be one of the version's own,
// and the checked agent or chatbot to be part of the chosen AI system.
func (svc *projectRuntimeEnforcement) check(ctx context.Context, p *types.Project, r *types.ProjectRuntimeEnforcement) error {
	switch r.Status {
	case types.RuntimeEnforcementActive, types.RuntimeEnforcementDraft, types.RuntimeEnforcementPaused:
	default:
		return ProjectRuntimeEnforcementErrInvalidValue()
	}
	switch r.Action {
	case types.RuntimeEnforcementBlock, types.RuntimeEnforcementRephrase:
	default:
		return ProjectRuntimeEnforcementErrInvalidValue()
	}
	switch r.Matching {
	case types.RuntimeEnforcementStem, types.RuntimeEnforcementExact:
	default:
		return ProjectRuntimeEnforcementErrInvalidValue()
	}

	if r.OwnerID != 0 {
		ok, err := isProjectMember(ctx, svc.store, p, r.OwnerID)
		if err != nil {
			return err
		}
		if !ok {
			return ProjectRuntimeEnforcementErrOwnerNotMember()
		}
	}

	if r.AiSystemID != 0 {
		sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, r.AiSystemID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if sys == nil || sys.DeletedAt != nil || sys.ProjectID != p.ID {
			return ProjectRuntimeEnforcementErrAiSystemNotInProject()
		}
	}

	if r.RiskScenarioID != 0 {
		scn, err := store.LookupProjectFriaScenarioByID(ctx, svc.store, r.RiskScenarioID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if scn == nil || scn.DeletedAt != nil || scn.ProjectID != p.ID {
			return ProjectRuntimeEnforcementErrRiskScenarioNotInProject()
		}
	}

	if r.ResourceRef != "" {
		kind, _, _ := strings.Cut(r.ResourceRef, "/")
		if !projectRuntimeEnforcementKinds[kind] || r.AiSystemID == 0 {
			return ProjectRuntimeEnforcementErrResourceNotInAiSystem()
		}
		e, err := store.LookupProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx, svc.store, r.AiSystemID, r.ResourceRef)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if e == nil {
			return ProjectRuntimeEnforcementErrResourceNotInAiSystem()
		}
	}

	if r.Status == types.RuntimeEnforcementActive {
		return checkRuntimeEnforcementActive(r)
	}
	return nil
}

// checkRuntimeEnforcementActive holds an active enforcement to what checking
// needs: the agent or chatbot it checks and at least one term.
func checkRuntimeEnforcementActive(r *types.ProjectRuntimeEnforcement) error {
	if r.ResourceRef == "" {
		return ProjectRuntimeEnforcementErrMissingResource()
	}
	if len(r.Meta.Terms) == 0 {
		return ProjectRuntimeEnforcementErrMissingTerms()
	}
	return nil
}

// detachRuntimeEnforcements clears a reference that is going away from every
// enforcement of the version that holds it; the enforcements stay, and an
// active one left checking nothing returns to draft. clear reports whether it
// changed the row.
func detachRuntimeEnforcements(ctx context.Context, s store.Storer, projectID uint64, clear func(*types.ProjectRuntimeEnforcement) bool) error {
	set, _, err := store.SearchProjectRuntimeEnforcements(ctx, s, types.ProjectRuntimeEnforcementFilter{ProjectID: projectID})
	if err != nil {
		return err
	}
	for _, r := range set {
		if !clear(r) {
			continue
		}
		if r.Status == types.RuntimeEnforcementActive && checkRuntimeEnforcementActive(r) != nil {
			r.Status = types.RuntimeEnforcementDraft
		}
		r.UpdatedAt = now()
		r.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		if err = store.UpdateProjectRuntimeEnforcement(ctx, s, r); err != nil {
			return err
		}
	}
	return nil
}

// Fires counts the logged hits of each enforcement of a version.
func (svc *projectRuntimeEnforcement) Fires(ctx context.Context, projectID uint64) (map[uint64]int, error) {
	return countFires(ctx, svc.actionlog, projectID, "trigger", types.ProjectRuntimeEnforcementResourceType)
}

// Active lists the active enforcements that check a run of agent, started by
// the chatbot chatbotID or by none (0). It reads the store directly: the run
// is checked whoever started it.
func (svc *projectRuntimeEnforcement) Active(ctx context.Context, agent *types.Agent, chatbotID uint64) (types.ProjectRuntimeEnforcementSet, error) {
	if agent == nil || agent.ProjectID == 0 {
		return nil, nil
	}

	refs := map[string]bool{resourceref.KindAgent + "/" + strconv.FormatUint(agent.ID, 10): true}
	if chatbotID != 0 {
		refs[resourceref.KindChatbot+"/"+strconv.FormatUint(chatbotID, 10)] = true
	}

	set, _, err := store.SearchProjectRuntimeEnforcements(ctx, svc.store, types.ProjectRuntimeEnforcementFilter{
		ProjectID: agent.ProjectID,
		Status:    types.RuntimeEnforcementActive,
	})
	if err != nil {
		return nil, err
	}

	var out types.ProjectRuntimeEnforcementSet
	for _, r := range set {
		if refs[r.ResourceRef] && len(r.Meta.Terms) > 0 {
			out = append(out, r)
		}
	}
	return out, nil
}

// Triggered records one hit under the enforcement it belongs to.
func (svc *projectRuntimeEnforcement) Triggered(ctx context.Context, hit agenticRuntime.EnforcementHit) {
	_ = svc.recordAction(ctx, &projectRuntimeEnforcementActionProps{
		projectRuntimeEnforcement: hit.Enforcement,
		agent:                     hit.Agent,
		aiSystemID:                hit.Enforcement.AiSystemID,
		conversationID:            hit.ConversationID,
		terms:                     strings.Join(hit.Terms, ", "),
		outcome:                   hit.Outcome,
	}, ProjectRuntimeEnforcementActionTrigger, nil)
}
