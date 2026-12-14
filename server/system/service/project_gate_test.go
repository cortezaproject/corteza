package service

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// gatePeople are members holding every role a default gate set needs, plus a
// builder to raise requests.
type gatePeople struct {
	builder, exec, gov, dpo, owner uint64
}

func seedGatePeople(t *testing.T, s store.Storer, rootID uint64) gatePeople {
	t.Helper()
	p := gatePeople{builder: nextID(), exec: nextID(), gov: nextID(), dpo: nextID(), owner: nextID()}
	seedProjectMember(t, s, rootID, p.builder, types.ProjectMemberRoleBuilder)
	seedProjectMember(t, s, rootID, p.exec, types.ProjectMemberRoleExecutiveAuthority)
	seedProjectMember(t, s, rootID, p.gov, types.ProjectMemberRoleGovernanceOwner)
	seedProjectMember(t, s, rootID, p.dpo, types.ProjectMemberRoleDataProtectionOfficer)
	seedProjectMember(t, s, rootID, p.owner, types.ProjectMemberRoleProjectOwner)
	return p
}

// signGate raises gate as the builder and has every signer who can sign it do
// so. Returns the request as it stands afterwards.
func signGate(t *testing.T, svc *project, draftID uint64, p gatePeople, gate string) *types.ProjectApproval {
	t.Helper()

	view, err := svc.RaiseGateRequest(asUser(p.builder), draftID, gate, "ready", "")
	require.NoError(t, err)
	r := gateOf(view, gate).Request

	for _, signer := range []uint64{p.exec, p.gov, p.dpo} {
		view, err = svc.SignGateRequest(asUser(signer), draftID, r.ID, "reviewed")
		if err != nil {
			require.ErrorContains(t, err, "none of your project roles signs this gate")
			continue
		}
		if gateOf(view, gate).State == types.GateStateSigned {
			break
		}
	}

	return gateOf(view, gate).Request
}

func gateOf(v *types.ProjectGateView, key string) *types.ProjectGate {
	for _, g := range v.Gates {
		if g.Key == key {
			return g
		}
	}
	return nil
}

// approveDraft signs every gate on a draft, with the members the default gate
// set needs.
func approveDraft(t *testing.T, svc *project, s store.Storer, draft *types.Project) {
	t.Helper()

	p := seedGatePeople(t, s, draft.RootProjectID())
	view, err := svc.Gates(context.Background(), draft.ID)
	require.NoError(t, err)

	for _, g := range view.Gates {
		r := signGate(t, svc, draft.ID, p, g.Key)
		require.Equal(t, types.GateRequestSigned, r.Status, "gate %s", g.Key)
	}

	view, err = svc.Gates(context.Background(), draft.ID)
	require.NoError(t, err)
	require.True(t, view.Ready)
}

func newGateDraft(t *testing.T, handle string) (*project, store.Storer, *types.Project, gatePeople) {
	t.Helper()
	svc, s := newTestProjectRevisionService(t)
	root := seedRevisionProject(t, s, handle)
	draft, err := svc.CreateRevision(context.Background(), root.ID)
	require.NoError(t, err)
	return svc, s, draft, seedGatePeople(t, s, root.ID)
}

// TestDefaultGateSetIsSignableOutOfTheBox — the default role matrices grant
// approval wherever the gate catalogue names a signatory, so a project on
// defaults can sign every gate.
func TestDefaultGateSetIsSignableOutOfTheBox(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-defaults")

	view, err := svc.Gates(context.Background(), draft.ID)
	require.NoError(t, err)
	require.Equal(t,
		[]string{"setup", "context", "build", "govern", "manage", "comply"},
		gateKeys(view))
	require.False(t, view.Ready)

	for _, key := range gateKeys(view) {
		r := signGate(t, svc, draft.ID, p, key)
		require.Equal(t, types.GateRequestSigned, r.Status, "gate %s", key)
	}

	view, err = svc.Gates(context.Background(), draft.ID)
	require.NoError(t, err)
	require.True(t, view.Ready)

	ctxGate := gateOf(view, "context")
	require.Equal(t, []types.ProjectMemberRole{
		types.ProjectMemberRoleGovernanceOwner, types.ProjectMemberRoleDataProtectionOfficer,
	}, ctxGate.Signatories)
	require.Len(t, ctxGate.Request.Signatures, 2, "the DPO signs Context on the default matrix")
}

// TestApprovalsInboxNeedsManageApprovals — a member whose roles hide Manage ›
// Approvals by the live version's matrices is refused the inbox, even for a
// gate they sign; edit or grant there shows it again.
func TestApprovalsInboxNeedsManageApprovals(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-hidden-inbox")
	x := useProjectAccess(t, s)
	ctx := context.Background()

	_, err := svc.RaiseGateRequest(asUser(p.gov), draft.ID, "context", "policies drafted", "")
	require.NoError(t, err)
	_, err = svc.Approvals(asUser(p.dpo), draft.ID, false)
	require.NoError(t, err, "on the default matrix the DPO reads the inbox")

	live, err := loadProject(ctx, s, draft.ParentRevisionID)
	require.NoError(t, err)
	dpo := types.ProjectMemberRoleDataProtectionOfficer.DefaultMatrix()
	dpo[types.ProjectStageManage] = []types.ProjectCapability{}
	live.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{types.ProjectMemberRoleDataProtectionOfficer: dpo}
	require.NoError(t, store.UpdateProject(ctx, s, live))
	x.forget()

	_, err = svc.Approvals(asUser(p.dpo), draft.ID, false)
	require.ErrorContains(t, err, "not allowed to read", "hidden by the live version's matrix")

	dpo["manage.approvals"] = []types.ProjectCapability{types.ProjectCapabilityGrant}
	require.NoError(t, store.UpdateProject(ctx, s, live))
	x.forget()
	_, err = svc.Approvals(asUser(p.dpo), draft.ID, false)
	require.NoError(t, err, "grant includes read")
}

// TestGatesAreReadWhereTheirStageIs — a reader of Setup › Approval gates or
// anyone who may raise or sign a gate sees every gate; anyone else sees the
// gates on what their roles read, and nothing when that is none.
func TestGatesAreReadWhereTheirStageIs(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-hidden")
	x := useProjectAccess(t, s)
	ctx := context.Background()

	_, err := svc.Gates(asUser(p.builder), draft.ID)
	require.NoError(t, err, "on the default matrix a builder reads them")

	readOnly := []types.ProjectCapability{types.ProjectCapabilityRead}
	m := types.ProjectRoleMatrix{
		types.ProjectStageSetup:   {},
		types.ProjectStageContext: {},
		types.ProjectStageBuild:   readOnly,
		types.ProjectStageGovern:  {},
		types.ProjectStageManage:  {},
		types.ProjectStageComply:  {},
	}
	draft.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{types.ProjectMemberRoleBuilder: m}
	require.NoError(t, store.UpdateProject(ctx, s, draft))
	x.forget()
	view, err := svc.Gates(asUser(p.builder), draft.ID)
	require.NoError(t, err, "a reader of Build reads its gate")
	require.Equal(t, []string{"build"}, gateKeys(view), "and only the gates on what it reads")

	m[types.ProjectStageBuild] = []types.ProjectCapability{}
	m["build.dataLayer"] = readOnly
	draft.Config.Gates = &types.ProjectGates{Keys: []string{"build", "build.dataLayer", "build.agents"}}
	require.NoError(t, store.UpdateProject(ctx, s, draft))
	x.forget()
	view, err = svc.Gates(asUser(p.builder), draft.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"build", "build.dataLayer"}, gateKeys(view), "a section's reader reads its stage's gate and its own, not a sibling's")

	m["build.dataLayer"] = []types.ProjectCapability{}
	require.NoError(t, store.UpdateProject(ctx, s, draft))
	x.forget()
	_, err = svc.Gates(asUser(p.builder), draft.ID)
	require.ErrorContains(t, err, "not allowed to read", "no gated stage read and no gate to act on")

	m[types.ProjectStageManage] = []types.ProjectCapability{types.ProjectCapabilityRead, types.ProjectCapabilityRequest}
	draft.Config.Gates = nil
	require.NoError(t, store.UpdateProject(ctx, s, draft))
	x.forget()
	view, err = svc.Gates(asUser(p.builder), draft.ID)
	require.NoError(t, err, "who may raise a gate reads them")
	require.Len(t, view.Gates, len(types.ProjectStages), "every one of them")

	m[types.ProjectStageManage] = []types.ProjectCapability{}
	m["setup.gates"] = readOnly
	require.NoError(t, store.UpdateProject(ctx, s, draft))
	x.forget()
	view, err = svc.Gates(asUser(p.builder), draft.ID)
	require.NoError(t, err, "and so does a reader of Approval gates")
	require.Len(t, view.Gates, len(types.ProjectStages))
}

func gateKeys(v *types.ProjectGateView) []string {
	out := make([]string, len(v.Gates))
	for i, g := range v.Gates {
		out[i] = g.Key
	}
	return out
}

// TestPublishRequiresEveryGateSigned — one unsigned gate holds the version
// back, and a first publish is no exception.
func TestPublishRequiresEveryGateSigned(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	ctx := context.Background()

	root := seedRevisionProject(t, s, "gates-publish")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)
	p := seedGatePeople(t, s, root.ID)

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.ErrorContains(t, err, "every approval gate")

	view, err := svc.Gates(ctx, draft.ID)
	require.NoError(t, err)
	for _, key := range gateKeys(view) {
		if key != types.GateRequiredKey {
			signGate(t, svc, draft.ID, p, key)
		}
	}

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.ErrorContains(t, err, "every approval gate", "the conformity gate is still unsigned")

	signGate(t, svc, draft.ID, p, types.GateRequiredKey)
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)
}

func TestFirstPublishNeedsItsGatesSigned(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	nsID := nextID()
	require.NoError(t, store.CreateComposeNamespace(ctx, s, &composeTypes.Namespace{
		ID: nsID, Slug: "ns-gates-first", Name: "namespace",
	}))
	draft := &types.Project{
		ID:     nextID(),
		Handle: "gates-first",
		Status: types.ProjectStatusDraft,
		Config: types.ProjectConfig{NamespaceID: nsID},
	}
	require.NoError(t, store.CreateProject(ctx, s, draft))

	_, err := svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true})
	require.Error(t, err, "a first publish is still a publish")

	approveDraft(t, svc, s, draft)

	live, err := svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true})
	require.NoError(t, err)
	require.Equal(t, types.ProjectStatusActive, live.Status)
}

// TestGateRequesterNeverSigns — the person who asked cannot answer, whatever
// they hold; organisation owners included.
func TestGateRequesterNeverSigns(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-two-people")
	bypassRoleID := withBypassRole(t)
	admin := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID(), bypassRoleID))
	otherAdmin := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID(), bypassRoleID))
	_ = s

	view, err := svc.RaiseGateRequest(asUser(p.gov), draft.ID, "govern", "mine", "")
	require.NoError(t, err)
	r := gateOf(view, "govern").Request

	_, err = svc.SignGateRequest(asUser(p.gov), draft.ID, r.ID, "also mine")
	require.ErrorContains(t, err, "cannot sign it")
	_, err = svc.SendBackGateRequest(asUser(p.gov), draft.ID, r.ID, "still mine")
	require.ErrorContains(t, err, "cannot sign it")

	view, err = svc.RaiseGateRequest(admin, draft.ID, "comply", "admin asks", "")
	require.NoError(t, err)
	r = gateOf(view, "comply").Request

	_, err = svc.SignGateRequest(admin, draft.ID, r.ID, "admin signs")
	require.ErrorContains(t, err, "cannot sign it", "organisation owners keep the two-person rule")

	// Another organisation owner holds every role, so one signature fills the
	// whole gate.
	view, err = svc.SignGateRequest(otherAdmin, draft.ID, r.ID, "reviewed")
	require.NoError(t, err)
	require.Equal(t, types.GateStateSigned, gateOf(view, "comply").State)
	require.Len(t, gateOf(view, "comply").Request.Signatures, 3)
}

// TestGateSignerNeedsTheRoleAndGrant — a signature counts only from somebody
// holding one of the gate's named roles, with Grant approval on its area in
// the project's own matrix.
func TestGateSignerNeedsTheRoleAndGrant(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-signer")

	// Governance owner is named on Setup; take its grant there away.
	_, err := svc.UpdateRole(asUser(p.owner), draft.ID, types.ProjectMemberRoleGovernanceOwner, types.ProjectRoleMatrix{
		"setup":  {types.ProjectCapabilityRead},
		"comply": {types.ProjectCapabilityGrant},
	}, nil)
	require.NoError(t, err)

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "", "")
	require.NoError(t, err)
	r := gateOf(view, "setup").Request

	_, err = svc.SignGateRequest(asUser(p.owner), draft.ID, r.ID, "x")
	require.ErrorContains(t, err, "none of your project roles", "project owner is not a Setup signatory")
	_, err = svc.SignGateRequest(asUser(nextID()), draft.ID, r.ID, "x")
	require.ErrorContains(t, err, "none of your project roles", "a non-member holds no role")

	_, err = svc.SignGateRequest(asUser(p.gov), draft.ID, r.ID, "x")
	require.ErrorContains(t, err, "none of your project roles", "holding the role without grant is not enough")

	view, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "x")
	require.NoError(t, err)
	require.Equal(t, types.GateStateAwaiting, gateOf(view, "setup").State, "one of two named roles")
}

// TestGateSignatureFillsEveryRoleTheSignerHolds — a person holding two named
// roles signs once for both.
func TestGateSignatureFillsEveryRoleTheSignerHolds(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-many-roles")

	both := nextID()
	seedProjectMember(t, s, draft.RootProjectID(), both, types.ProjectMemberRoleExecutiveAuthority)
	seedProjectMember(t, s, draft.RootProjectID(), both, types.ProjectMemberRoleGovernanceOwner)

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "comply", "", "")
	require.NoError(t, err)
	r := gateOf(view, "comply").Request

	view, err = svc.SignGateRequest(asUser(both), draft.ID, r.ID, "both of mine")
	require.NoError(t, err)
	g := gateOf(view, "comply")
	require.Len(t, g.Request.Signatures, 2)
	require.Equal(t, types.GateStateAwaiting, g.State, "the DPO has not signed")

	_, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "again")
	require.ErrorContains(t, err, "none of your project roles", "a signed role cannot be signed twice")

	view, err = svc.SignGateRequest(asUser(p.dpo), draft.ID, r.ID, "fine")
	require.NoError(t, err)
	require.Equal(t, types.GateStateSigned, gateOf(view, "comply").State)
}

func TestGateQuorum(t *testing.T) {
	for _, tc := range []struct {
		quorum  string
		signers int
	}{
		{types.GateQuorumOne, 1},
		{types.GateQuorumTwo, 2},
		{types.GateQuorumAll, 3},
	} {
		t.Run(tc.quorum, func(t *testing.T) {
			svc, _, draft, p := newGateDraft(t, "gates-quorum-"+tc.quorum)

			_, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
				Keys: []string{"comply"}, Quorum: tc.quorum,
			})
			require.NoError(t, err)

			view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "comply", "", "")
			require.NoError(t, err)
			r := gateOf(view, "comply").Request
			require.Equal(t, tc.signers, gateOf(view, "comply").Needed)

			for i, signer := range []uint64{p.exec, p.gov, p.dpo}[:tc.signers] {
				view, err = svc.SignGateRequest(asUser(signer), draft.ID, r.ID, "ok")
				require.NoError(t, err)
				want := types.GateStateAwaiting
				if i == tc.signers-1 {
					want = types.GateStateSigned
				}
				require.Equal(t, want, gateOf(view, "comply").State, "after %d signatures", i+1)
			}
		})
	}
}

// TestGateSetIsTheDraftsOwn — written on the draft, validated, with comply
// always in it, and only by someone who may edit Setup's gates.
func TestGateSetIsTheDraftsOwn(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-set")
	ctx := context.Background()

	_, err := svc.UpdateGates(asUser(p.builder), draft.ID, types.ProjectGates{Keys: []string{"build"}})
	require.ErrorContains(t, err, "not allowed to set the approval gates", "builder reads Setup only")

	view, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys: []string{"govern", "setup", "govern"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"setup", "govern", "comply"}, gateKeys(view), "ordered, deduplicated, comply added")
	require.Equal(t, types.GateQuorumAll, view.Settings.Quorum)
	require.Equal(t, []types.ProjectMemberRole{
		types.ProjectMemberRoleGovernanceOwner, types.ProjectMemberRoleExecutiveAuthority,
	}, gateOf(view, "govern").Signatories)

	for _, bad := range []types.ProjectGates{
		{Keys: []string{"build.nope"}},
		{Keys: []string{"publish"}},
		{Keys: []string{"setup"}, Quorum: "most"},
		{Keys: []string{"setup"}, Lapse: "soon"},
		{Keys: []string{"setup"}, Evidence: "photo"},
		{Keys: []string{"setup"}, Signatory: types.ProjectMemberRoleOrganisationOwner},
		{Keys: []string{"setup"}, Requester: "intern"},
	} {
		_, err = svc.UpdateGates(asUser(p.owner), draft.ID, bad)
		require.ErrorContains(t, err, "invalid approval gates", "%+v", bad)
	}

	// One named signatory takes over every gate.
	view, err = svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys: []string{"setup"}, Signatory: types.ProjectMemberRoleExecutiveAuthority,
	})
	require.NoError(t, err)
	for _, g := range view.Gates {
		require.Equal(t, []types.ProjectMemberRole{types.ProjectMemberRoleExecutiveAuthority}, g.Signatories)
	}

	// A client cannot slip a gate set in through the generic update.
	upd, err := loadProject(ctx, s, draft.ID)
	require.NoError(t, err)
	upd.Config.Gates = &types.ProjectGates{Keys: []string{"comply"}, Quorum: types.GateQuorumOne}
	_, err = svc.Update(ctx, upd)
	require.NoError(t, err)
	view, err = svc.Gates(ctx, draft.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"setup", "comply"}, gateKeys(view))
	require.Equal(t, types.GateQuorumAll, view.Settings.Quorum)
}

func TestGatesChangeOnlyOnADraft(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-live")
	ctx := context.Background()

	live, err := loadProject(ctx, s, draft.ParentRevisionID)
	require.NoError(t, err)

	_, err = svc.UpdateGates(asUser(p.owner), live.ID, types.ProjectGates{Keys: []string{"comply"}})
	require.Error(t, err)
	_, err = svc.RaiseGateRequest(asUser(p.builder), live.ID, "comply", "", "")
	require.Error(t, err)

	_, err = svc.Gates(ctx, live.ID)
	require.NoError(t, err, "a live version's gates can still be read")
}

func TestGateRequesterSetting(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-requester")

	_, err := svc.RaiseGateRequest(asUser(p.exec), draft.ID, "setup", "", "")
	require.ErrorContains(t, err, "not allowed to request", "executive authority holds request nowhere")

	_, err = svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys: []string{"setup"}, Requester: types.ProjectMemberRoleGovernanceOwner,
	})
	require.NoError(t, err)

	_, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "", "")
	require.ErrorContains(t, err, "not allowed to request", "only the named role may raise")
	_, err = svc.RaiseGateRequest(asUser(p.gov), draft.ID, "setup", "", "")
	require.NoError(t, err)

	_, err = svc.RaiseGateRequest(asUser(p.gov), draft.ID, "govern", "", "")
	require.ErrorContains(t, err, "does not carry that gate")
}

func TestGateRequestsDoNotPileUp(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-one-open")
	log := &recordingActionlog{}
	svc.actionlog = log

	_, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "first", "")
	require.NoError(t, err)

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "first, reworded", "")
	require.NoError(t, err)
	require.Len(t, view.Requests, 1, "raising over one's own open request rewrites its note")
	require.Equal(t, "first, reworded", view.Requests[0].Note)
	require.Equal(t, []string{"raiseGateRequest", "editGateRequest"}, log.names())
	edit := log.recorded[1].Delta[0]
	require.Equal(t, []any{"first"}, edit.Old, "the edit keeps the note it replaced")
	require.Equal(t, []any{"first, reworded"}, edit.New)

	_, err = svc.RaiseGateRequest(asUser(p.gov), draft.ID, "setup", "mine too", "")
	require.ErrorContains(t, err, "already has an open request")

	signGate(t, svc, draft.ID, p, "context")
	_, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "context", "again", "")
	require.ErrorContains(t, err, "already signed")
}

func TestGateEvidence(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-evidence")
	ctx := context.Background()

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "", "")
	require.NoError(t, err)
	r := gateOf(view, "setup").Request

	_, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "  ")
	require.ErrorContains(t, err, "a note is required", "the default records a note at sign-off")

	_, err = svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys: []string{"setup"}, Evidence: types.GateEvidenceNone,
	})
	require.NoError(t, err)

	// The gate set moved the fingerprint, so the open request has to be raised again.
	_, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "x")
	require.ErrorContains(t, err, "changed after this request was raised")

	view, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "", "")
	require.NoError(t, err)
	r = gateOf(view, "setup").Request
	view, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "dropped")
	require.NoError(t, err)
	require.Empty(t, gateOf(view, "setup").Request.Signatures[0].Note)

	stored, err := loadProject(ctx, s, draft.ID)
	require.NoError(t, err)
	require.Len(t, stored.Approvals.Requests, 2, "the retired request stays on the record")
	require.Equal(t, types.GateRequestLapsed, stored.Approvals.Requests[0].Status, "retired as lapsed, not as somebody's send-back")
}

func TestGateSendBack(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-send-back")

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "govern", "", "")
	require.NoError(t, err)
	r := gateOf(view, "govern").Request

	_, err = svc.SendBackGateRequest(asUser(p.gov), draft.ID, r.ID, "")
	require.ErrorContains(t, err, "a note is required")
	_, err = svc.SendBackGateRequest(asUser(p.owner), draft.ID, r.ID, "no")
	require.ErrorContains(t, err, "none of your project roles", "only someone who could sign may send back")

	view, err = svc.SendBackGateRequest(asUser(p.gov), draft.ID, r.ID, "scenario 3 has no control")
	require.NoError(t, err)
	g := gateOf(view, "govern")
	require.Equal(t, types.GateStateSentBack, g.State)
	require.Equal(t, p.gov, g.Request.SentBackBy)

	_, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "x")
	require.ErrorContains(t, err, "no longer open")

	view, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "govern", "control added", "")
	require.NoError(t, err)
	require.Equal(t, types.GateStateAwaiting, gateOf(view, "govern").State)
}

// countingRecordSvc reports a record total the test can move. It stands in for
// ordinary use of the LIVE project: records piling up in the parent is the one
// thing the deployment plan reads that nobody publishing has touched.
type countingRecordSvc struct {
	fakeProjectPublishDeps
	total uint
}

func (c *countingRecordSvc) Search(context.Context, composeTypes.RecordFilter) (composeTypes.RecordSet, composeTypes.RecordFilter, error) {
	return nil, composeTypes.RecordFilter{Paging: filter.Paging{Total: c.total}}, nil
}

// TestSignOffLapsesWhenTheDraftChanges — editing the draft retires its
// signatures, the Context registers and the role matrices included; using the
// live parent does not.
func TestSignOffLapsesWhenTheDraftChanges(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	records := &countingRecordSvc{}
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = records
	ctx := context.Background()

	root := seedRevisionProject(t, s, "gates-lapse")
	require.NoError(t, store.CreateComposeModule(ctx, s, &composeTypes.Module{
		ID: nextID(), NamespaceID: root.Config.NamespaceID, ProjectID: root.ID, Handle: "customers", Name: "Customers",
	}))

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)
	dropped, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draft.Config.NamespaceID})
	require.NoError(t, err)
	require.NoError(t, store.DeleteComposeModule(ctx, s, dropped[0]))

	records.total = 2
	p := seedGatePeople(t, s, root.ID)
	_, err = svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{Keys: []string{"comply"}})
	require.NoError(t, err)
	signGate(t, svc, draft.ID, p, "comply")

	state := func() string {
		view, err := svc.Gates(ctx, draft.ID)
		require.NoError(t, err)
		return gateOf(view, "comply").State
	}
	require.Equal(t, types.GateStateSigned, state())

	records.total = 4171
	require.Equal(t, types.GateStateSigned, state(), "records arriving in the LIVE parent do not retire a sign-off")

	require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{
		ID: nextID(), ProjectID: draft.ID, Title: "Acceptable use",
	}))
	require.Equal(t, types.GateStateLapsed, state(), "a policy on the draft is part of what was signed")

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.ErrorContains(t, err, "every approval gate")

	signGate(t, svc, draft.ID, p, "comply")
	require.Equal(t, types.GateStateSigned, state(), "raising again after a lapse is the way out")

	_, err = svc.UpdateRole(asUser(p.owner), draft.ID, types.ProjectMemberRoleBuilder, types.ProjectRoleMatrix{
		"build": {types.ProjectCapabilityRead, types.ProjectCapabilityRequest},
	}, nil)
	require.NoError(t, err)
	require.Equal(t, types.GateStateLapsed, state(), "who may do what is part of what was signed")

	signGate(t, svc, draft.ID, p, "comply")
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)
}

func TestSignOffLapseSettings(t *testing.T) {
	ctx := context.Background()

	for _, tc := range []struct {
		lapse          string
		afterEdit, old string
	}{
		{types.GateLapseChange, types.GateStateLapsed, types.GateStateSigned},
		{types.GateLapseNever, types.GateStateSigned, types.GateStateSigned},
		{types.GateLapse90d, types.GateStateSigned, types.GateStateLapsed},
	} {
		t.Run(tc.lapse, func(t *testing.T) {
			svc, s, draft, p := newGateDraft(t, "gates-lapse-"+tc.lapse)

			_, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
				Keys: []string{"comply"}, Lapse: tc.lapse,
			})
			require.NoError(t, err)
			signGate(t, svc, draft.ID, p, "comply")

			require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{
				ID: nextID(), ProjectID: draft.ID, Title: "Edited after sign-off",
			}))
			view, err := svc.Gates(ctx, draft.ID)
			require.NoError(t, err)
			require.Equal(t, tc.afterEdit, gateOf(view, "comply").State, "after an edit")

			stored, err := loadProject(ctx, s, draft.ID)
			require.NoError(t, err)
			signedAt := time.Now().Add(-91 * 24 * time.Hour)
			stored.Approvals.Requests[0].SignedAt = &signedAt
			stored.Approvals.Requests[0].Fingerprint, err = svc.versionFingerprint(ctx, stored)
			require.NoError(t, err)
			require.NoError(t, store.UpdateProject(ctx, s, stored))

			view, err = svc.Gates(ctx, draft.ID)
			require.NoError(t, err)
			require.Equal(t, tc.old, gateOf(view, "comply").State, "91 days after signing")
		})
	}
}

// TestBranchKeepsTheGatesNotTheSignOffs — a new draft carries its parent's
// gate set and starts with nothing signed.
func TestBranchKeepsTheGatesNotTheSignOffs(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-branch")
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	ctx := context.Background()
	_ = s

	_, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{Keys: []string{"govern"}})
	require.NoError(t, err)
	signGate(t, svc, draft.ID, p, "govern")
	signGate(t, svc, draft.ID, p, "comply")
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	next, err := svc.CreateRevision(ctx, draft.ID)
	require.NoError(t, err)
	view, err := svc.Gates(ctx, next.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"govern", "comply"}, gateKeys(view))
	require.Empty(t, view.Requests)
	require.False(t, view.Ready)
}

// TestGateTransitionsAreLogged — the action log is the history of who asked,
// who signed and who sent back.
func TestGateTransitionsAreLogged(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-log")
	log := &recordingActionlog{}
	svc.actionlog = log

	_, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{Keys: []string{"comply"}, Quorum: types.GateQuorumOne})
	require.NoError(t, err)
	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "comply", "please", "")
	require.NoError(t, err)
	_, err = svc.SendBackGateRequest(asUser(p.gov), draft.ID, gateOf(view, "comply").Request.ID, "not yet")
	require.NoError(t, err)
	view, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "comply", "fixed", "")
	require.NoError(t, err)
	_, err = svc.SignGateRequest(asUser(p.gov), draft.ID, gateOf(view, "comply").Request.ID, "good")
	require.NoError(t, err)

	require.Equal(t,
		[]string{"updateGates", "raiseGateRequest", "sendBackGateRequest", "raiseGateRequest", "signGateRequest"},
		log.names())
}

// TestApprovalsInboxShowsWhatTheCallerMaySee — requests the caller raised or
// that name a role they hold; organisation owners see all; every version of
// the chain on request, an unanswerable one closed.
func TestApprovalsInboxShowsWhatTheCallerMaySee(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-inbox")
	useProjectAccess(t, s)
	ctx := context.Background()
	admin := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID(), withBypassRole(t)))

	_, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "access set", "")
	require.NoError(t, err)
	_, err = svc.RaiseGateRequest(asUser(p.gov), draft.ID, "context", "policies drafted", "")
	require.NoError(t, err)

	gates := func(ctx context.Context, all bool) []string {
		items, err := svc.Approvals(ctx, draft.ID, all)
		require.NoError(t, err)
		out := make([]string, len(items))
		for i, it := range items {
			out[i] = it.Gate + ":" + it.State
		}
		return out
	}

	require.Equal(t, []string{"setup:open"}, gates(asUser(p.builder), false), "the builder raised Setup and signs nothing")
	require.ElementsMatch(t, []string{"setup:open", "context:open"}, gates(asUser(p.gov), false), "raised Context, signs Setup")
	require.Equal(t, []string{"context:open"}, gates(asUser(p.dpo), false), "the DPO signs Context only")
	require.Empty(t, gates(asUser(p.owner), false), "the project owner neither raised nor signs either")
	require.Len(t, gates(admin, false), 2, "organisation owners see everything")

	// The live parent carries an open request from before it was published:
	// nothing can answer it now.
	live, err := loadProject(ctx, s, draft.ParentRevisionID)
	require.NoError(t, err)
	live.Approvals.Requests = []*types.ProjectApproval{{
		ID: "old", Gate: "comply", Status: types.GateRequestOpen, RequestedBy: p.builder, RequestedAt: now(),
	}}
	require.NoError(t, store.UpdateProject(ctx, s, live))

	require.Equal(t, []string{"setup:open"}, gates(asUser(p.builder), false), "one version unless asked")
	all, err := svc.Approvals(asUser(p.builder), draft.ID, true)
	require.NoError(t, err)
	require.Len(t, all, 2)
	byGate := map[string]*types.ProjectApprovalItem{}
	for _, it := range all {
		byGate[it.Gate] = it
	}
	require.Equal(t, types.GateRequestClosed, byGate["comply"].State)
	require.Equal(t, live.ID, byGate["comply"].VersionID)
	require.Equal(t, draft.ID, byGate["setup"].VersionID)

	// A change elsewhere leaves a gate's open request as it stands; a change
	// to the gate's own area leaves it unanswerable.
	require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{ID: nextID(), ProjectID: draft.ID, Title: "New"}))
	require.Equal(t, []string{"setup:open"}, gates(asUser(p.builder), false), "a policy is Context's, not Setup's")
	addCdn := func(name string) {
		require.NoError(t, store.CreateProjectCdn(ctx, s, &types.ProjectCdn{
			ID: nextID(), ProjectID: draft.ID, Name: name, Status: types.CdnStatusAwaiting,
			Meta: types.ProjectCdnMeta{Hosts: []string{"https://" + name + ".example"}},
		}))
	}
	addCdn("first")
	require.Equal(t, []string{"setup:lapsed"}, gates(asUser(p.builder), false))

	// Raising again retires the lapsed request; a signature that a later
	// change outdates lapses with it, in the inbox as on the gate.
	signGate(t, svc, draft.ID, p, "setup")
	require.Equal(t, []string{"setup:signed", "setup:lapsed"}, gates(asUser(p.builder), false))
	addCdn("second")
	require.Equal(t, []string{"setup:lapsed", "setup:lapsed"}, gates(asUser(p.builder), false))
	view, err := svc.Gates(ctx, draft.ID)
	require.NoError(t, err)
	require.Equal(t, types.GateStateLapsed, gateOf(view, "setup").State)
}

// TestDeskApprovalsSpanTheCallersProjects — the Service Desk's inbox holds the
// requests of every project the caller reads, each item naming its chain,
// and none of a project they are no member of.
func TestDeskApprovalsSpanTheCallersProjects(t *testing.T) {
	svc, s, alpha, p := newGateDraft(t, "desk-inbox-alpha")
	useProjectAccess(t, s)
	ctx := context.Background()

	beta := seedRevisionProject(t, s, "desk-inbox-beta")
	betaDraft, err := svc.CreateRevision(ctx, beta.ID)
	require.NoError(t, err)
	seedProjectMember(t, s, beta.ID, p.gov, types.ProjectMemberRoleGovernanceOwner)

	gamma := seedRevisionProject(t, s, "desk-inbox-gamma")
	gammaDraft, err := svc.CreateRevision(ctx, gamma.ID)
	require.NoError(t, err)
	q := seedGatePeople(t, s, gamma.ID)

	_, err = svc.RaiseGateRequest(asUser(p.gov), alpha.ID, "context", "alpha drafted", "")
	require.NoError(t, err)
	_, err = svc.RaiseGateRequest(asUser(p.gov), betaDraft.ID, "context", "beta drafted", "")
	require.NoError(t, err)
	_, err = svc.RaiseGateRequest(asUser(q.gov), gammaDraft.ID, "context", "gamma drafted", "")
	require.NoError(t, err)

	items, err := svc.DeskApprovals(asUser(p.gov))
	require.NoError(t, err)
	got := map[uint64]uint64{}
	for _, it := range items {
		got[it.ProjectID] = it.VersionID
	}
	require.Equal(t, map[uint64]uint64{alpha.RootProjectID(): alpha.ID, beta.ID: betaDraft.ID}, got)
}

func TestSignOffCoversTheDraftsCdns(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "gates-cdn")
	fp := func() string {
		stored, err := loadProject(ctx, s, root.ID)
		require.NoError(t, err)
		f, err := svc.versionFingerprint(ctx, stored)
		require.NoError(t, err)
		return f
	}

	before := fp()
	require.NoError(t, store.CreateProjectCdn(ctx, s, &types.ProjectCdn{
		ID: nextID(), ProjectID: root.ID, Name: "jsDelivr", Status: types.CdnStatusAwaiting,
		Meta: types.ProjectCdnMeta{Hosts: []string{"https://cdn.jsdelivr.net"}},
	}))
	withCdn := fp()
	require.NotEqual(t, before, withCdn, "a CDN on the draft is part of what was signed")

	root.Config.CdnjsOff = true
	require.NoError(t, store.UpdateProject(ctx, s, root))
	require.NotEqual(t, withCdn, fp(), "switching cdnjs off is part of what was signed")
}

// TestGateChangeTypes — a request is a normal or an emergency change, decided
// by the desk's target for its type from when it was raised. An emergency is
// signed by the gate's own roles and quorum like any other; a target changed
// afterwards applies to requests raised after it; the requester may switch
// the type of their own open request, which is recorded and moves the
// decision.
func TestGateChangeTypes(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-change-types")
	log := &recordingActionlog{}
	svc.actionlog = log

	defer func(cur *types.AppSettings, clock func() *time.Time) { CurrentSettings, now = cur, clock }(CurrentSettings, now)
	CurrentSettings = &types.AppSettings{}
	at := time.Now().Truncate(time.Second)
	now = func() *time.Time { v := at; return &v }

	_, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "", "standard")
	require.ErrorContains(t, err, "normal or an emergency change")

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "", "")
	require.NoError(t, err)
	normal := gateOf(view, "setup").Request
	require.Equal(t, types.ChangeTypeNormal, normal.ChangeType, "empty is normal")
	require.WithinDuration(t, at.Add(3*24*time.Hour), *normal.DecideBy, 0, "a normal change: 3 days by default")

	view, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "comply", "", types.ChangeTypeEmergency)
	require.NoError(t, err)
	emergency := gateOf(view, "comply").Request
	require.Equal(t, types.ChangeTypeEmergency, emergency.ChangeType)
	require.WithinDuration(t, at.Add(4*time.Hour), *emergency.DecideBy, 0, "an emergency: 4 hours by default")
	require.Equal(t, 3, gateOf(view, "comply").Needed, "an emergency needs every signature the gate needs")

	view, err = svc.SignGateRequest(asUser(p.exec), draft.ID, emergency.ID, "ok")
	require.NoError(t, err)
	require.Equal(t, types.GateStateAwaiting, gateOf(view, "comply").State, "one signature does not decide an emergency")

	CurrentSettings.Desk.Approvals = types.DeskApprovalSettings{EmergencyHours: 2, NormalDays: 5}
	view, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "govern", "", types.ChangeTypeEmergency)
	require.NoError(t, err)
	require.WithinDuration(t, at.Add(2*time.Hour), *gateOf(view, "govern").Request.DecideBy, 0, "a new target applies to requests raised after it")
	require.WithinDuration(t, at.Add(4*time.Hour), *gateOf(view, "comply").Request.DecideBy, 0, "an open request keeps its decision")

	later := at.Add(time.Hour)
	now = func() *time.Time { v := later; return &v }
	view, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "now urgent", types.ChangeTypeEmergency)
	require.NoError(t, err)
	switched := gateOf(view, "setup").Request
	require.Equal(t, normal.ID, switched.ID, "the requester's own open request is edited")
	require.Equal(t, types.ChangeTypeEmergency, switched.ChangeType)
	require.WithinDuration(t, at.Add(2*time.Hour), *switched.DecideBy, 0, "counted from when it was raised")
	edit := log.recorded[len(log.recorded)-1]
	require.Equal(t, "editGateRequest", edit.Action)
	require.Len(t, edit.Delta, 2)
	require.Equal(t, "changeType", edit.Delta[1].Key)
	require.Equal(t, []any{types.ChangeTypeNormal}, edit.Delta[1].Old)
	require.Equal(t, []any{types.ChangeTypeEmergency}, edit.Delta[1].New)
}

// TestWaitingOnCallerReadsEachProjectsRoles — a gate request waits on a person
// while a role it names that they hold on its project has not signed, never on
// the one who raised it; an organisation owner holds every role.
func TestWaitingOnCallerReadsEachProjectsRoles(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-waiting-on")
	bypassRoleID := withBypassRole(t)
	admin := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID(), bypassRoleID))
	_ = s

	view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, "setup", "ready", "")
	require.NoError(t, err)
	r := gateOf(view, "setup").Request

	waiting := func(ctx context.Context) []string {
		t.Helper()
		items, err := svc.Approvals(admin, draft.RootProjectID(), true)
		require.NoError(t, err)
		got, err := svc.WaitingOnCaller(ctx, items)
		require.NoError(t, err)
		ids := []string{}
		for _, i := range got {
			ids = append(ids, i.ID)
		}
		return ids
	}

	require.Equal(t, []string{r.ID}, waiting(asUser(p.exec)), "a signatory role they hold")
	require.Equal(t, []string{r.ID}, waiting(asUser(p.gov)))
	require.Empty(t, waiting(asUser(p.builder)), "not on the one who raised it")
	require.Empty(t, waiting(asUser(p.dpo)), "the DPO does not sign Setup")
	require.Empty(t, waiting(asUser(nextID())), "a non-member holds no role")
	require.Equal(t, []string{r.ID}, waiting(admin), "an organisation owner holds every role")

	_, err = svc.SignGateRequest(asUser(p.exec), draft.ID, r.ID, "fine")
	require.NoError(t, err)
	require.Empty(t, waiting(asUser(p.exec)), "their role has signed")
	require.Equal(t, []string{r.ID}, waiting(asUser(p.gov)), "the other role still waits")
}

// TestSectionGatesLapseWithTheirOwnArea — a gate is held to the part of the
// version it covers: an edit in Context leaves Build and its Data Layer gate
// signed, a new module lapses both, and the conformity gate covers it all.
func TestSectionGatesLapseWithTheirOwnArea(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-areas")
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = &countingRecordSvc{}
	ctx := context.Background()

	// The DPO signs the Data Layer gate on its default matrix.
	_, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys: []string{"context", "build", "build.dataLayer"},
	})
	require.NoError(t, err)

	for _, key := range []string{"context", "build", "build.dataLayer", "comply"} {
		require.Equal(t, types.GateRequestSigned, signGate(t, svc, draft.ID, p, key).Status, "gate %s", key)
	}

	states := func() map[string]string {
		view, err := svc.Gates(ctx, draft.ID)
		require.NoError(t, err)
		out := map[string]string{}
		for _, g := range view.Gates {
			out[g.Key] = g.State
		}
		return out
	}

	require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{
		ID: nextID(), ProjectID: draft.ID, Title: "Acceptable use",
	}))
	require.Equal(t, map[string]string{
		"context":         types.GateStateLapsed,
		"build":           types.GateStateSigned,
		"build.dataLayer": types.GateStateSigned,
		"comply":          types.GateStateLapsed,
	}, states(), "a policy is Context's")

	signGate(t, svc, draft.ID, p, "context")
	signGate(t, svc, draft.ID, p, "comply")
	require.NoError(t, store.CreateComposeModule(ctx, s, &composeTypes.Module{
		ID: nextID(), NamespaceID: draft.Config.NamespaceID, ProjectID: draft.ID, Handle: "leads", Name: "Leads",
	}))
	require.Equal(t, map[string]string{
		"context":         types.GateStateSigned,
		"build":           types.GateStateLapsed,
		"build.dataLayer": types.GateStateLapsed,
		"comply":          types.GateStateLapsed,
	}, states(), "a module is the Data Layer's, and so Build's")
}

// TestSectionGateSignerNeedsGrantOnTheSection — Grant approval on a section
// lets a role sign that section's gate and nothing more of its stage.
func TestSectionGateSignerNeedsGrantOnTheSection(t *testing.T) {
	svc, _, draft, p := newGateDraft(t, "gates-section-grant")

	_, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys:      []string{"build", "build.dataLayer"},
		Signatory: types.ProjectMemberRoleDataProtectionOfficer,
	})
	require.NoError(t, err)

	sign := func(key string) error {
		view, err := svc.RaiseGateRequest(asUser(p.builder), draft.ID, key, "", "")
		require.NoError(t, err)
		_, err = svc.SignGateRequest(asUser(p.dpo), draft.ID, gateOf(view, key).Request.ID, "seen")
		return err
	}

	_, err = svc.UpdateRole(asUser(p.owner), draft.ID, types.ProjectMemberRoleDataProtectionOfficer, types.ProjectRoleMatrix{
		"build": {types.ProjectCapabilityRead},
	}, nil)
	require.NoError(t, err)
	require.ErrorContains(t, sign("build.dataLayer"), "none of your project roles", "reading Build grants nothing")

	_, err = svc.UpdateRole(asUser(p.owner), draft.ID, types.ProjectMemberRoleDataProtectionOfficer, types.ProjectRoleMatrix{
		"build":           {types.ProjectCapabilityRead},
		"build.dataLayer": {types.ProjectCapabilityRead, types.ProjectCapabilityGrant},
	}, nil)
	require.NoError(t, err)

	require.ErrorContains(t, sign("build"), "none of your project roles", "Grant on one section is not Grant on the stage")

	view, err := svc.Gates(context.Background(), draft.ID)
	require.NoError(t, err)
	r := gateOf(view, "build.dataLayer").Request
	view, err = svc.SignGateRequest(asUser(p.dpo), draft.ID, r.ID, "seen")
	require.NoError(t, err)
	require.Equal(t, types.GateStateSigned, gateOf(view, "build.dataLayer").State)
}

// TestRequestsRaisedBeforeAreasKeepTheWholeVersion — a request stored without
// a fingerprint scope is held to the whole version, so an upgrade neither
// lapses its sign-off nor narrows what it covers.
func TestRequestsRaisedBeforeAreasKeepTheWholeVersion(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-legacy")
	ctx := context.Background()

	signGate(t, svc, draft.ID, p, "setup")

	stored, err := loadProject(ctx, s, draft.ID)
	require.NoError(t, err)
	r := stored.Approvals.Latest("setup")
	require.Equal(t, types.GateFingerprintScopeGate, r.FingerprintScope)
	r.FingerprintScope = ""
	r.Fingerprint, err = svc.versionFingerprint(ctx, stored)
	require.NoError(t, err)
	require.NoError(t, store.UpdateProject(ctx, s, stored))

	view, err := svc.Gates(ctx, draft.ID)
	require.NoError(t, err)
	require.Equal(t, types.GateStateSigned, gateOf(view, "setup").State, "signed before the upgrade, signed after")

	require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{
		ID: nextID(), ProjectID: draft.ID, Title: "Outside Setup",
	}))
	view, err = svc.Gates(ctx, draft.ID)
	require.NoError(t, err)
	require.Equal(t, types.GateStateLapsed, gateOf(view, "setup").State, "it still covers the whole version")
}

// TestSectionGatesInTheViewAndInbox — a section gate is listed after its
// stage with the stage and section named, its signatories from the
// catalogue, and its requests reach the approvals inbox.
func TestSectionGatesInTheViewAndInbox(t *testing.T) {
	svc, s, draft, p := newGateDraft(t, "gates-section-view")
	useProjectAccess(t, s)

	view, err := svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{
		Keys: []string{"build.agents", "build", "context.policies"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"context.policies", "build", "build.agents", "comply"}, gateKeys(view))

	agents := gateOf(view, "build.agents")
	require.Equal(t, "build", agents.Stage)
	require.Equal(t, "agents", agents.Section)
	require.Equal(t, []types.ProjectMemberRole{types.ProjectMemberRoleGovernanceOwner}, agents.Signatories)
	require.Empty(t, gateOf(view, "build").Section)

	_, err = svc.RaiseGateRequest(asUser(p.builder), draft.ID, "build.agents", "agent may write", "")
	require.NoError(t, err)
	items, err := svc.Approvals(asUser(p.gov), draft.ID, false)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "build.agents", items[0].Gate)
	require.Equal(t, types.GateRequestOpen, items[0].State)
}

// TestSignOffLapsesWhenContentChanges — a gate holds the content it was signed
// against: a resource changed inside the draft lapses the gates over its area,
// while a save that changes nothing, or a change elsewhere, leaves them signed.
func TestSignOffLapsesWhenContentChanges(t *testing.T) {
	type draftState struct {
		svc   *project
		s     store.Storer
		draft *types.Project
		field *composeTypes.ModuleField
		wf    *automationTypes.Workflow
		agent *types.Agent
	}

	signed := func(t *testing.T, gates ...string) *draftState {
		t.Helper()
		ctx := context.Background()
		svc, s := newTestProjectRevisionService(t)
		root := seedRevisionProject(t, s, "gates-content-"+strconv.FormatUint(nextID(), 10))
		draft, err := svc.CreateRevision(ctx, root.ID)
		require.NoError(t, err)

		mod := &composeTypes.Module{ID: nextID(), NamespaceID: draft.Config.NamespaceID, ProjectID: draft.ID, Handle: "visits", Name: "Visits"}
		require.NoError(t, store.CreateComposeModule(ctx, s, mod))
		field := &composeTypes.ModuleField{ID: nextID(), ModuleID: mod.ID, NamespaceID: mod.NamespaceID, Name: "email", Kind: "Email", Label: "Email"}
		require.NoError(t, store.CreateComposeModuleField(ctx, s, field))
		wf := &automationTypes.Workflow{ID: nextID(), ProjectID: draft.ID, Handle: "confirm", Meta: &automationTypes.WorkflowMeta{Name: "Confirm"},
			Steps: automationTypes.WorkflowStepSet{{ID: 1, Kind: "function", Ref: "emailSend"}}}
		require.NoError(t, store.CreateAutomationWorkflow(ctx, s, wf))
		agent := &types.Agent{ID: nextID(), ProjectID: draft.ID, Handle: "triage", Behavior: types.AgentBehavior{SystemPrompt: "Sort the requests."}}
		require.NoError(t, store.CreateAgent(ctx, s, agent))

		p := seedGatePeople(t, s, root.ID)
		_, err = svc.UpdateGates(asUser(p.owner), draft.ID, types.ProjectGates{Keys: gates})
		require.NoError(t, err)
		for _, g := range gates {
			signGate(t, svc, draft.ID, p, g)
		}
		return &draftState{svc: svc, s: s, draft: draft, field: field, wf: wf, agent: agent}
	}

	states := func(t *testing.T, d *draftState) map[string]string {
		t.Helper()
		view, err := d.svc.Gates(context.Background(), d.draft.ID)
		require.NoError(t, err)
		out := map[string]string{}
		for _, g := range view.Gates {
			out[g.Key] = g.State
		}
		return out
	}

	now := func() *time.Time { n := time.Now().Add(time.Minute); return &n }

	cases := []struct {
		name   string
		change func(t *testing.T, d *draftState)
		lapsed []string
	}{
		{
			name: "a field made required and relabelled",
			change: func(t *testing.T, d *draftState) {
				d.field.Required, d.field.Label = true, "Contact e-mail"
				require.NoError(t, store.UpdateComposeModuleField(context.Background(), d.s, d.field))
			},
			lapsed: []string{"build"},
		},
		{
			name: "an AI system added",
			change: func(t *testing.T, d *draftState) {
				require.NoError(t, store.CreateProjectAiSystem(context.Background(), d.s, &types.ProjectAiSystem{
					ID: nextID(), ProjectID: d.draft.ID, Handle: "decision-notifier", RiskClass: "high",
				}))
			},
			lapsed: []string{"govern"},
		},
		{
			name: "a workflow step pointed elsewhere",
			change: func(t *testing.T, d *draftState) {
				d.wf.Steps[0].Ref = "httpRequestSend"
				require.NoError(t, store.UpdateAutomationWorkflow(context.Background(), d.s, d.wf))
			},
			lapsed: []string{"build"},
		},
		{
			name: "an agent's prompt rewritten",
			change: func(t *testing.T, d *draftState) {
				d.agent.Behavior.SystemPrompt = "Close every request."
				require.NoError(t, store.UpdateAgent(context.Background(), d.s, d.agent))
			},
			lapsed: []string{"build"},
		},
		{
			name: "the quality management text edited",
			change: func(t *testing.T, d *draftState) {
				ctx := context.Background()
				draft, err := store.LookupProjectByID(ctx, d.s, d.draft.ID)
				require.NoError(t, err)
				draft.Meta.Qms = "Art. 17 procedures, revised."
				draft.Meta.QmsUpdatedAt = now()
				require.NoError(t, store.UpdateProject(ctx, d.s, draft))
			},
			lapsed: []string{"setup"},
		},
		{
			name: "saves that change nothing",
			change: func(t *testing.T, d *draftState) {
				ctx := context.Background()
				d.field.UpdatedAt = now()
				require.NoError(t, store.UpdateComposeModuleField(ctx, d.s, d.field))
				d.wf.UpdatedAt = now()
				require.NoError(t, store.UpdateAutomationWorkflow(ctx, d.s, d.wf))
				d.agent.Revision++
				d.agent.UpdatedAt = now()
				require.NoError(t, store.UpdateAgent(ctx, d.s, d.agent))
			},
		},
	}

	gates := []string{"setup", "build", "govern"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := signed(t, gates...)
			for _, g := range gates {
				require.Equal(t, types.GateStateSigned, states(t, d)[g], "gate %s before the change", g)
			}

			tc.change(t, d)

			got := states(t, d)
			for _, g := range gates {
				want := types.GateStateSigned
				if slices.Contains(tc.lapsed, g) {
					want = types.GateStateLapsed
				}
				require.Equal(t, want, got[g], "gate %s", g)
			}
		})
	}
}
