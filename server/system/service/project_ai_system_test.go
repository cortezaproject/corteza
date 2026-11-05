package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func seedAiSystem(t *testing.T, s store.Storer, projectID uint64) *types.ProjectAiSystem {
	t.Helper()
	g := &types.ProjectAiSystem{ID: nextID(), ProjectID: projectID, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectAiSystem(context.Background(), s, g))
	return g
}

func seedAgent(t *testing.T, s store.Storer, projectID uint64) *types.Agent {
	t.Helper()
	a := &types.Agent{ID: nextID(), ProjectID: projectID, CreatedAt: time.Now()}
	a.Handle = "agent_" + strconv.FormatUint(a.ID, 10)
	require.NoError(t, store.CreateAgent(context.Background(), s, a))
	return a
}

// A published version's AI systems stay as they were published: none is
// created, changed or deleted there, and none gains or loses a resource.
func TestProjectAiSystemIsWrittenOnlyOnADraft(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	g := seedAiSystem(t, s, rev.ID)
	rev.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, s, rev))

	svc := &projectAiSystem{store: s}
	const locked = "the project is read-only — only draft projects can be modified; it has no open draft: the project owner creates a new revision in the console, and the change is made there"
	requireErrMessage(t, svc.beforeCreate(ctx, &types.ProjectAiSystem{ProjectID: rev.ID}), locked)
	requireErrMessage(t, svc.guard(ctx, g), locked)
	requireErrMessage(t, svc.onMemberAdd(ctx, &projectAiSystemActionProps{}, g.ID, resourceref.KindAgent+"/1"), locked)
	requireErrMessage(t, svc.onMemberRemove(ctx, &projectAiSystemActionProps{}, g.ID, resourceref.KindAgent+"/1"), locked)
}

func TestProjectAiSystem_RiskClassIsAnArt6Tier(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectAiSystem{store: s}

	requireErrMessage(t, svc.beforeCreate(ctx, &types.ProjectAiSystem{ProjectID: rev.ID, RiskClass: "severe"}), "invalid risk class")
	require.NoError(t, svc.beforeCreate(ctx, &types.ProjectAiSystem{ProjectID: rev.ID, RiskClass: "high"}))
	require.NoError(t, svc.beforeCreate(ctx, &types.ProjectAiSystem{ProjectID: rev.ID}))

	existing := seedAiSystem(t, s, rev.ID)
	requireErrMessage(t, svc.beforeUpdate(ctx, &types.ProjectAiSystem{ID: existing.ID, RiskClass: "severe"}, existing), "invalid risk class")
}

// An update takes the text it is sent, so a field emptied in the editor is
// cleared rather than kept.
func TestProjectAiSystem_UpdateClearsEmptiedText(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	existing := seedAiSystem(t, s, rev.ID)
	existing.Meta = types.ProjectAiSystemMeta{Short: "Reply drafter", Description: "d", IntendedPurpose: "p", ExpectedEndUsers: "u"}

	upd := &types.ProjectAiSystem{ID: existing.ID, Meta: types.ProjectAiSystemMeta{Short: "Reply drafter"}}
	require.NoError(t, (&projectAiSystem{store: s}).beforeUpdate(ctx, upd, existing))
	require.Equal(t, types.ProjectAiSystemMeta{Short: "Reply drafter"}, existing.Meta)
}

// An AI system is built only from its own project's resources, named as
// "<kind>/<id>" of a kind a system can include.
func TestProjectAiSystem_EntryMustBeThisProjectsResource(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	other, _ := seedGovernanceRevision(t, s)
	g := seedAiSystem(t, s, rev.ID)
	own := seedAgent(t, s, rev.ID)
	foreign := seedAgent(t, s, other.ID)
	svc := &projectAiSystem{store: s}

	require.NoError(t, svc.checkEntryRef(ctx, g, resourceref.KindAgent+"/"+strconv.FormatUint(own.ID, 10)))

	const refused = "resource is not part of this project"
	for _, ref := range []string{
		resourceref.KindAgent + "/" + strconv.FormatUint(foreign.ID, 10),
		resourceref.KindRole + "/" + strconv.FormatUint(own.ID, 10),
		resourceref.KindAgent + "/" + strconv.FormatUint(own.ID, 10) + "/1",
		resourceref.KindAgent,
		"",
	} {
		requireErrMessage(t, svc.checkEntryRef(ctx, g, ref), refused)
	}
}

// A copy repoints an entry at the draft's own resource, and reads the older
// "<kind>/<namespaceID>/<id>" spelling of a compose resource too.
func TestProjectClone_RemapsAiSystemEntries(t *testing.T) {
	c := &projectClone{ids: projectCloneIDs{}, owned: map[string]map[uint64]bool{}}
	c.ids.set(resourceref.KindComposeModule, 20, 120)
	c.ids.set(resourceref.KindAgent, 30, 130)

	for in, want := range map[string]string{
		resourceref.KindAgent + "/30":            resourceref.KindAgent + "/130",
		resourceref.KindComposeModule + "/20":    resourceref.KindComposeModule + "/120",
		resourceref.KindComposeModule + "/10/20": resourceref.KindComposeModule + "/120",
	} {
		got, ok := c.remapResourceRef(in)
		require.True(t, ok, in)
		require.Equal(t, want, got, in)
	}
}

// Every section a governance kind is written in has its editors indexed, or
// that kind's Dict names nobody and its section editors are refused.
func TestProjectSectionAreasCoverEveryGovernanceKind(t *testing.T) {
	for _, areas := range [][]string{
		types.ProjectPolicySections,
		types.ProjectSensitiveDataSections,
		types.ProjectRiskSections,
		types.ProjectAiSystemSections,
		types.ProjectKnowledgeRegisterSections,
		types.ProjectDpiaSections,
		types.ProjectCdnSections,
	} {
		for _, area := range areas {
			require.Contains(t, projectSectionAreas, area)
		}
	}
}

// Saved answers decide the risk class, whatever class is sent with them.
func TestProjectAiSystem_AnswersDecideTheRiskClass(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectAiSystem{store: s}

	prohibited := &types.ProjectAiSystemClassification{AI: "yes", Prohib: []string{"f"}}
	created := &types.ProjectAiSystem{ProjectID: rev.ID, RiskClass: "minimal", Meta: types.ProjectAiSystemMeta{Classification: prohibited}}
	require.NoError(t, svc.beforeCreate(ctx, created))
	require.Equal(t, types.AiSystemProhibited, created.RiskClass)

	existing := seedAiSystem(t, s, rev.ID)
	upd := &types.ProjectAiSystem{ID: existing.ID, RiskClass: "minimal", Meta: types.ProjectAiSystemMeta{
		Classification: &types.ProjectAiSystemClassification{AI: "no"},
	}}
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Equal(t, types.AiSystemOutOfScope, upd.RiskClass)
}
