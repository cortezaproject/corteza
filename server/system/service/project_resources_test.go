package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func seedLlmProvider(t *testing.T, s store.Storer, name, status string, projectID uint64) *types.LlmProvider {
	t.Helper()
	id := nextID()
	lp := &types.LlmProvider{ID: id, Handle: fmt.Sprintf("%s_%d", strings.ToLower(name), id), Status: status,
		Provider: "anthropic", ProjectID: projectID, CreatedAt: *now(), Meta: types.LLMProviderMeta{Short: name, Description: name + " notes"}}
	require.NoError(t, store.CreateLlmProvider(context.Background(), s, lp))
	return lp
}

func providerIDs(pp ...*types.LlmProvider) (out []string) {
	for _, p := range pp {
		out = append(out, strconv.FormatUint(p.ID, 10))
	}
	return
}

// TL;DR: the project owner permits the LLM providers a draft's agents may run
// on and names the default; a builder reads the list, nobody withdraws a
// provider an agent still runs on, and a published version is read-only.
func TestProject_SetAiProviders(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &project{store: s, ac: permissiveProjectAccess{}}

	claude := seedLlmProvider(t, s, "Claude", "active", 0)
	mistral := seedLlmProvider(t, s, "Mistral", "active", 0)
	off := seedLlmProvider(t, s, "Retired", "inactive", 0)

	draft := seedConnectorProject(t, s, types.ProjectStatusDraft)
	elsewhere := seedLlmProvider(t, s, "Elsewhere", "active", nextID())
	owner, builder := nextID(), nextID()
	seedProjectMember(t, s, draft.ID, owner, types.ProjectMemberRoleProjectOwner)
	seedProjectMember(t, s, draft.ID, builder, types.ProjectMemberRoleBuilder)

	permitted := func(set types.ProjectAIProviderSet) (out []string) {
		for _, p := range set {
			if p.Permitted {
				out = append(out, p.Name)
			}
		}
		return
	}

	set, err := svc.SetAiProviders(asUser(owner), draft.ID, providerIDs(claude, claude, mistral), providerIDs(mistral)[0])
	require.NoError(t, err, "the project owner permits providers")
	require.Equal(t, []string{"Claude", "Mistral"}, permitted(set), "each once, however often it is named")

	t.Run("a builder reads the list, without other projects' providers", func(t *testing.T) {
		set, err := svc.ListAiProviders(asUser(builder), draft.ID)
		require.NoError(t, err)

		var names []string
		for _, p := range set {
			names = append(names, p.Name)
			require.Equal(t, p.Name == "Mistral", p.Default, "the default is marked")
			require.Equal(t, p.Name+" notes", p.Description, "with the provider's own description")
		}
		require.Contains(t, names, "Claude")
		require.NotContains(t, names, elsewhere.Meta.Short)
		require.NotContains(t, names, off.Meta.Short, "an inactive provider is not offered")
	})

	t.Run("a builder may not change the permits", func(t *testing.T) {
		_, err := svc.SetAiProviders(asUser(builder), draft.ID, providerIDs(claude), "")
		require.Equal(t, "notAllowedToEditAiProviders", errType(err))
	})

	t.Run("an inactive or unknown provider is refused", func(t *testing.T) {
		_, err := svc.SetAiProviders(asUser(owner), draft.ID, providerIDs(claude, off), "")
		require.Equal(t, "aiProviderNotFound", errType(err))

		_, err = svc.SetAiProviders(asUser(owner), draft.ID, providerIDs(claude, elsewhere), "")
		require.Equal(t, "aiProviderNotFound", errType(err))
	})

	t.Run("the default must be permitted", func(t *testing.T) {
		_, err := svc.SetAiProviders(asUser(owner), draft.ID, providerIDs(claude), providerIDs(mistral)[0])
		require.Equal(t, "aiDefaultNotPermitted", errType(err))
	})

	t.Run("a plain project update keeps the permits", func(t *testing.T) {
		p, err := loadProject(ctx, s, draft.ID)
		require.NoError(t, err)
		upd := p.Clone()
		upd.Config.ResourceManagement.AI = nil
		require.NoError(t, svc.beforeUpdate(ctx, upd, p))
		require.NotNil(t, upd.Config.ResourceManagement.AI)
		require.Len(t, upd.Config.ResourceManagement.AI.Providers, 2)
	})

	t.Run("a provider an agent runs on cannot be withdrawn", func(t *testing.T) {
		ag := &types.Agent{ID: nextID(), ProjectID: draft.ID, Handle: fmt.Sprintf("ag_%d", nextID()), CreatedAt: *now()}
		ag.Execution.Model.LLMProviderID = claude.ID
		require.NoError(t, store.CreateAgent(ctx, s, ag))

		_, err := svc.SetAiProviders(asUser(owner), draft.ID, providerIDs(mistral), "")
		require.Equal(t, "aiProviderInUse", errType(err))

		set, err := svc.ListAiProviders(asUser(owner), draft.ID)
		require.NoError(t, err)
		for _, p := range set {
			if p.Name == "Claude" {
				require.Equal(t, 1, p.Agents)
			}
		}
	})

	t.Run("a published version refuses a change", func(t *testing.T) {
		live := seedConnectorProject(t, s, types.ProjectStatusActive)
		seedProjectMember(t, s, live.ID, owner, types.ProjectMemberRoleProjectOwner)
		_, err := svc.SetAiProviders(asUser(owner), live.ID, providerIDs(claude), "")
		require.ErrorContains(t, err, "only draft projects can be modified")
	})
}

// TL;DR: the project owner declares a draft's infrastructure; names are
// trimmed and unique, new entries get an ID, backup locations name entries.
func TestProject_SetInfrastructure(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &project{store: s, ac: permissiveProjectAccess{}}

	draft := seedConnectorProject(t, s, types.ProjectStatusDraft)
	owner, builder := nextID(), nextID()
	seedProjectMember(t, s, draft.ID, owner, types.ProjectMemberRoleProjectOwner)
	seedProjectMember(t, s, draft.ID, builder, types.ProjectMemberRoleBuilder)

	got, err := svc.GetInfrastructure(asUser(owner), draft.ID)
	require.NoError(t, err)
	require.Empty(t, got.Entries, "nothing is declared until somebody declares it")

	got, err = svc.SetInfrastructure(asUser(owner), draft.ID, types.ProjectInfrastructureEntrySet{
		{Name: "  Hetzner — Helsinki ", Production: true}, {Name: "AWS — eu-central-1"},
	}, true, []string{"nope"})
	require.NoError(t, err)
	require.Len(t, got.Entries, 2)
	require.Equal(t, "Hetzner — Helsinki", got.Entries[0].Name)
	require.NotEmpty(t, got.Entries[0].ID)
	require.True(t, got.Entries[0].Production)
	require.False(t, got.Entries[1].Production)
	require.True(t, got.Backup)
	require.Empty(t, got.BackupAt, "a backup location names an entry")

	hetzner := got.Entries[0].ID
	got, err = svc.SetInfrastructure(asUser(owner), draft.ID, got.Entries, true, []string{hetzner, hetzner})
	require.NoError(t, err)
	require.Equal(t, hetzner, got.Entries[0].ID, "an entry keeps its ID")
	require.Equal(t, []string{hetzner}, got.BackupAt)

	t.Run("an entry keeps how it is hosted and its failover target", func(t *testing.T) {
		got, err := svc.SetInfrastructure(asUser(owner), draft.ID, types.ProjectInfrastructureEntrySet{
			{ID: hetzner, Name: "Hetzner — Helsinki", Production: true, SelfHosted: true, Failover: "  Falkenstein "},
			{Name: "AWS — eu-central-1"},
		}, true, []string{hetzner})
		require.NoError(t, err)
		require.True(t, got.Entries[0].SelfHosted)
		require.Equal(t, "Falkenstein", got.Entries[0].Failover)
		require.False(t, got.Entries[1].SelfHosted, "an entry is managed unless declared self-hosted")
		require.Empty(t, got.Entries[1].Failover)

		_, err = svc.SetInfrastructure(asUser(owner), draft.ID, types.ProjectInfrastructureEntrySet{
			{Name: "OVH", Failover: strings.Repeat("x", infrastructureNameMax+1)},
		}, false, nil)
		require.Equal(t, "invalidInfrastructure", errType(err), "an overlong failover target is refused")
	})

	t.Run("a blank, repeated or overlong name is refused", func(t *testing.T) {
		for _, entries := range []types.ProjectInfrastructureEntrySet{
			{{Name: "  "}},
			{{Name: "OVH"}, {Name: "ovh "}},
			{{Name: strings.Repeat("x", infrastructureNameMax+1)}},
		} {
			_, err := svc.SetInfrastructure(asUser(owner), draft.ID, entries, false, nil)
			require.Equal(t, "invalidInfrastructure", errType(err))
		}
	})

	t.Run("a builder reads but may not change it", func(t *testing.T) {
		_, err := svc.SetInfrastructure(asUser(builder), draft.ID, nil, false, nil)
		require.Equal(t, "notAllowedToEditInfrastructure", errType(err))
	})

	t.Run("a plain project update keeps the declaration", func(t *testing.T) {
		p, err := loadProject(ctx, s, draft.ID)
		require.NoError(t, err)
		upd := p.Clone()
		upd.Config.ResourceManagement.Infra = nil
		require.NoError(t, svc.beforeUpdate(ctx, upd, p))
		require.Len(t, upd.Config.ResourceManagement.Infra.Entries, 2)
	})

	t.Run("a published version refuses a change", func(t *testing.T) {
		live := seedConnectorProject(t, s, types.ProjectStatusActive)
		seedProjectMember(t, s, live.ID, owner, types.ProjectMemberRoleProjectOwner)
		_, err := svc.SetInfrastructure(asUser(owner), live.ID, nil, false, nil)
		require.ErrorContains(t, err, "only draft projects can be modified")
	})
}

// TL;DR: a project agent saves only with a provider its project permits; an
// agent naming none, or outside projects, is not checked.
func TestAgent_ProviderPermittedInProject(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}

	claude := seedLlmProvider(t, s, "Claude", "active", 0)
	mistral := seedLlmProvider(t, s, "Mistral", "active", 0)

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	draft.Config.ResourceManagement.AI = &types.ProjectAIProviders{Providers: providerIDs(claude)}
	require.NoError(t, store.UpdateProject(ctx, s, draft))

	on := func(projectID, providerID uint64) *types.Agent {
		a := &types.Agent{ProjectID: projectID, Handle: fmt.Sprintf("ag_%d", nextID()), Meta: types.AgentMeta{Short: "Agent"}}
		a.Execution.Model.LLMProviderID = providerID
		return a
	}

	mine, err := svc.Create(ctx, on(draft.ID, claude.ID))
	require.NoError(t, err, "a permitted provider is accepted")

	_, err = svc.Create(ctx, on(draft.ID, mistral.ID))
	require.Equal(t, "providerNotPermittedInProject", errType(err), "an unpermitted provider is refused on create")

	upd := mine.Clone()
	upd.Execution.Model.LLMProviderID = mistral.ID
	_, err = svc.Update(ctx, upd)
	require.Equal(t, "providerNotPermittedInProject", errType(err), "and on update")

	_, err = svc.Create(ctx, on(draft.ID, 0))
	require.NoError(t, err, "an agent naming no provider is not checked")

	_, err = svc.Create(ctx, on(0, mistral.ID))
	require.NoError(t, err, "an agent outside projects is not checked")
}
