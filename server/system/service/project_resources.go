package service

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// --- AI providers and infrastructure ---
//
// A version permits the LLM providers its agents may run on and names the one
// a new agent starts on (Setup › AI Providers), and declares the
// infrastructure it runs on and where its backups are held (Setup ›
// Infrastructure Providers). Both are the version's
// Config.ResourceManagement, copied when a version is branched, and written by
// these endpoints alone.

const (
	infrastructureEntriesMax = 50
	infrastructureNameMax    = 200
)

// aiProviderSections read the permit list: Setup's own section, and Build ›
// Agents, whose pickers offer only what it permits.
var aiProviderSections = []string{"setup.aiProviders", "build.agents"}

// ListAiProviders is every active LLM provider the project can reach, each
// marked with whether the project permits it, whether it is the default and
// how many of the version's agents run on it. A permit whose provider is gone
// or inactive is listed as missing.
func (svc *project) ListAiProviders(ctx context.Context, projectID uint64) (types.ProjectAIProviderSet, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !ReadsProjectSection(ctx, p.ID, aiProviderSections...) {
		return nil, ProjectErrNotAllowedToRead()
	}

	return svc.projectAiProviders(ctx, p)
}

// SetAiProviders replaces the providers the project permits and its default.
// It takes Edit on Setup › AI Providers and a draft; a new permit takes an
// active provider, a permit the project already holds stays whether or not
// its provider is still active, a provider an agent of the version runs on
// cannot be withdrawn, and the default is one of the permitted.
func (svc *project) SetAiProviders(ctx context.Context, projectID uint64, providerIDs []string, dflt string) (types.ProjectAIProviderSet, error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	set, err := func() (types.ProjectAIProviderSet, error) {
		p, err := svc.readableProject(ctx, projectID)
		if err != nil {
			return nil, err
		}
		aProps.setProject(p)

		acc, err := svc.callerAccess(ctx, p)
		if err != nil {
			return nil, err
		}
		if !acc.Can(types.ProjectStageSetup+".aiProviders", types.ProjectCapabilityEdit) {
			return nil, ProjectErrNotAllowedToEditAiProviders(aProps)
		}

		if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
			return nil, err
		}

		active, err := reachableLlmProviders(ctx, svc.store, p)
		if err != nil {
			return nil, err
		}

		held := map[string]bool{}
		for _, id := range permittedAiProviders(p) {
			held[id] = true
		}

		permits := make([]string, 0, len(providerIDs))
		keep := map[string]bool{}
		for _, id := range providerIDs {
			id = strings.TrimSpace(id)
			if id == "" || keep[id] {
				continue
			}
			if !held[id] && active[id] == nil {
				return nil, ProjectErrAiProviderNotFound(aProps)
			}
			permits = append(permits, id)
			keep[id] = true
		}

		used, err := agentsPerProvider(ctx, svc.store, p.ID)
		if err != nil {
			return nil, err
		}
		for id := range held {
			if used[id] > 0 && !keep[id] {
				return nil, ProjectErrAiProviderInUse(aProps)
			}
		}

		dflt = strings.TrimSpace(dflt)
		if dflt != "" && !keep[dflt] {
			return nil, ProjectErrAiDefaultNotPermitted(aProps)
		}

		p.Config.ResourceManagement.AI = &types.ProjectAIProviders{Providers: permits, Default: dflt}
		p.UpdatedAt = now()
		if err = store.UpdateProject(ctx, svc.store, p); err != nil {
			return nil, err
		}

		return svc.projectAiProviders(ctx, p)
	}()

	return set, svc.recordAction(ctx, aProps, ProjectActionUpdate, err)
}

func (svc *project) projectAiProviders(ctx context.Context, p *types.Project) (types.ProjectAIProviderSet, error) {
	active, err := reachableLlmProviders(ctx, svc.store, p)
	if err != nil {
		return nil, err
	}

	used, err := agentsPerProvider(ctx, svc.store, p.ID)
	if err != nil {
		return nil, err
	}

	permitted := map[string]bool{}
	for _, id := range permittedAiProviders(p) {
		permitted[id] = true
	}
	dflt := ""
	if p.Config.ResourceManagement.AI != nil {
		dflt = p.Config.ResourceManagement.AI.Default
	}

	out := make(types.ProjectAIProviderSet, 0, len(active)+len(permitted))
	for id, lp := range active {
		out = append(out, &types.ProjectAIProvider{
			ID:          id,
			Handle:      lp.Handle,
			Name:        llmProviderName(lp),
			Provider:    lp.Provider,
			Model:       lp.Config.Model,
			Description: lp.Meta.Description,
			Icon:        lp.Meta.Icon,
			Color:       lp.Meta.Color,
			Permitted:   permitted[id],
			Default:     id == dflt,
			Agents:      used[id],
		})
	}
	for id := range permitted {
		if active[id] != nil {
			continue
		}
		out = append(out, &types.ProjectAIProvider{
			ID:        id,
			Name:      id,
			Permitted: true,
			Default:   id == dflt,
			Agents:    used[id],
			Missing:   true,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})

	return out, nil
}

// permittedAiProviders are the IDs of the providers the version permits.
func permittedAiProviders(p *types.Project) []string {
	if p == nil || p.Config.ResourceManagement.AI == nil {
		return nil
	}
	return p.Config.ResourceManagement.AI.Providers
}

// aiProviderPermitted reports whether an agent of version projectID may run
// on provider providerID.
func aiProviderPermitted(ctx context.Context, s store.Projects, projectID, providerID uint64) (bool, error) {
	p, err := store.LookupProjectByID(ctx, s, projectID)
	if err != nil {
		return false, err
	}

	want := strconv.FormatUint(providerID, 10)
	for _, id := range permittedAiProviders(p) {
		if id == want {
			return true, nil
		}
	}
	return false, nil
}

// reachableLlmProviders are the active LLM providers outside projects or of
// this project's chain, by ID.
func reachableLlmProviders(ctx context.Context, s store.LlmProviders, p *types.Project) (map[string]*types.LlmProvider, error) {
	set, _, err := store.SearchLlmProviders(ctx, s, types.LlmProviderFilter{
		Status:  "active",
		Deleted: filter.StateExcluded,
	})
	if err != nil {
		return nil, err
	}

	out := make(map[string]*types.LlmProvider, len(set))
	for _, lp := range set {
		if lp.ProjectID != 0 && lp.ProjectID != p.ID && lp.ProjectID != p.RootProjectID() {
			continue
		}
		out[strconv.FormatUint(lp.ID, 10)] = lp
	}
	return out, nil
}

// agentsPerProvider counts the version's live agents per provider ID.
func agentsPerProvider(ctx context.Context, s store.Agents, projectID uint64) (map[string]int, error) {
	set, _, err := store.SearchAgents(ctx, s, types.AgentFilter{
		ProjectID: projectID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return nil, err
	}

	out := map[string]int{}
	for _, ag := range set {
		if id := ag.Execution.Model.LLMProviderID; id != 0 {
			out[strconv.FormatUint(id, 10)]++
		}
	}
	return out, nil
}

func llmProviderName(lp *types.LlmProvider) string {
	if lp.Meta.Short != "" {
		return lp.Meta.Short
	}
	return lp.Handle
}

// GetInfrastructure is what the version declares about its infrastructure.
func (svc *project) GetInfrastructure(ctx context.Context, projectID uint64) (*types.ProjectInfrastructure, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !ReadsProjectSection(ctx, p.ID, "setup.infraProviders") {
		return nil, ProjectErrNotAllowedToRead()
	}

	return projectInfrastructure(p), nil
}

// SetInfrastructure replaces what the version declares about its
// infrastructure. It takes Edit on Setup › Infrastructure Providers and a
// draft. An entry without an ID gets one; backup locations name entries.
func (svc *project) SetInfrastructure(ctx context.Context, projectID uint64, entries types.ProjectInfrastructureEntrySet, backup bool, backupAt []string) (*types.ProjectInfrastructure, error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	out, err := func() (*types.ProjectInfrastructure, error) {
		p, err := svc.readableProject(ctx, projectID)
		if err != nil {
			return nil, err
		}
		aProps.setProject(p)

		acc, err := svc.callerAccess(ctx, p)
		if err != nil {
			return nil, err
		}
		if !acc.Can(types.ProjectStageSetup+".infraProviders", types.ProjectCapabilityEdit) {
			return nil, ProjectErrNotAllowedToEditInfrastructure(aProps)
		}

		if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
			return nil, err
		}

		infra, ok := normalizeInfrastructure(entries, backup, backupAt)
		if !ok {
			return nil, ProjectErrInvalidInfrastructure(aProps)
		}

		p.Config.ResourceManagement.Infra = infra
		p.UpdatedAt = now()
		if err = store.UpdateProject(ctx, svc.store, p); err != nil {
			return nil, err
		}

		return projectInfrastructure(p), nil
	}()

	return out, svc.recordAction(ctx, aProps, ProjectActionUpdate, err)
}

// normalizeInfrastructure trims the names and failover targets, gives new
// entries an ID and keeps only backup locations that name an entry. A blank,
// overlong or repeated name, or an overlong failover target, is refused.
func normalizeInfrastructure(entries types.ProjectInfrastructureEntrySet, backup bool, backupAt []string) (*types.ProjectInfrastructure, bool) {
	if len(entries) > infrastructureEntriesMax {
		return nil, false
	}

	out := &types.ProjectInfrastructure{
		Entries:  make([]*types.ProjectInfrastructureEntry, 0, len(entries)),
		Backup:   backup,
		BackupAt: []string{},
	}
	names := map[string]bool{}
	ids := map[string]bool{}
	for _, e := range entries {
		if e == nil {
			continue
		}
		name := strings.TrimSpace(e.Name)
		key := strings.ToLower(name)
		if name == "" || len([]rune(name)) > infrastructureNameMax || names[key] {
			return nil, false
		}
		names[key] = true

		id := strings.TrimSpace(e.ID)
		if id == "" || ids[id] {
			id = strconv.FormatUint(nextID(), 10)
		}
		ids[id] = true

		failover := strings.TrimSpace(e.Failover)
		if len([]rune(failover)) > infrastructureNameMax {
			return nil, false
		}

		out.Entries = append(out.Entries, &types.ProjectInfrastructureEntry{
			ID: id, Name: name, Production: e.Production, SelfHosted: e.SelfHosted, Failover: failover,
		})
	}

	seen := map[string]bool{}
	for _, id := range backupAt {
		if ids[id] && !seen[id] {
			out.BackupAt = append(out.BackupAt, id)
			seen[id] = true
		}
	}

	return out, true
}

func projectInfrastructure(p *types.Project) *types.ProjectInfrastructure {
	if p.Config.ResourceManagement.Infra == nil {
		return &types.ProjectInfrastructure{Entries: []*types.ProjectInfrastructureEntry{}, BackupAt: []string{}}
	}
	return p.Config.ResourceManagement.Infra
}
