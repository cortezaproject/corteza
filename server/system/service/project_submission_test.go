package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/renderer"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// submissionAC lets a caller edit the chain's Comply regime sections, or
// not; the component-wide create is never held.
type submissionAC struct{ edit bool }

func (submissionAC) CanCreateProjectSubmission(context.Context) bool  { return false }
func (submissionAC) CanSearchProjectSubmissions(context.Context) bool { return true }
func (submissionAC) CanReadProjectSubmission(context.Context, *types.ProjectSubmission) bool {
	return true
}
func (ac submissionAC) CanUpdateProjectSubmission(context.Context, *types.ProjectSubmission) bool {
	return ac.edit
}
func (ac submissionAC) CanDeleteProjectSubmission(context.Context, *types.ProjectSubmission) bool {
	return ac.edit
}
func (ac submissionAC) CanEditChainSection(_ context.Context, _ uint64, areas ...string) bool {
	return ac.edit && len(areas) == 1 && slices.Contains(types.ProjectSubmissionSections, areas[0])
}
func (submissionAC) CanReadProject(context.Context, *types.Project) bool { return true }

type noEventLog struct{}

func (noEventLog) EventLogCounts(context.Context, uint64, ProjectEventLogFilter) (*ProjectEventLogCounts, error) {
	return &ProjectEventLogCounts{}, nil
}

// htmlRenderer renders what it is given to HTML, as the PDF driver would
// before converting it.
type htmlRenderer struct{ html string }

func (r *htmlRenderer) Render(ctx context.Context, p *renderer.RendererPayload) (io.ReadSeeker, error) {
	p.TargetType = types.DocumentTypeHTML
	doc, err := renderer.Renderer(options.TemplateOpt{}).Render(ctx, p)
	if err != nil {
		return nil, err
	}
	b, _ := io.ReadAll(doc)
	r.html = string(b)
	return bytes.NewReader(b), nil
}

// failingRenderer is a PDF renderer that cannot be reached.
type failingRenderer struct{}

func (failingRenderer) Render(context.Context, *renderer.RendererPayload) (io.ReadSeeker, error) {
	return nil, errors.New("dial tcp 127.0.0.1:3124: connect: connection refused")
}

func newTestSubmissionService(t *testing.T) (*projectSubmission, *submissionAC, store.Storer, *types.Project, *types.Project, *types.ProjectAiSystem) {
	t.Helper()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	sys := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Handle: "credit-screen", Meta: types.ProjectAiSystemMeta{
		IntendedPurpose: "Flags loan applications for a human decision",
	}}
	require.NoError(t, store.CreateProjectAiSystem(context.Background(), s, sys))
	ac := &submissionAC{edit: true}
	return &projectSubmission{store: s, ac: ac, eventLog: noEventLog{}}, ac, s, root, rev, sys
}

func generateAnnex4(t *testing.T, svc *projectSubmission, rev *types.Project, sys *types.ProjectAiSystem) *types.ProjectSubmission {
	t.Helper()
	sub, err := svc.Generate(context.Background(), SubmissionGenerate{
		ProjectID: rev.ID, AiSystemID: sys.ID, Regime: types.ComplyRegimeEuAiAct, Obligation: "annex4", Scope: " Whole system ",
	})
	require.NoError(t, err)
	return sub
}

// A generated submission belongs to the chain, names the version and AI
// system it reports on, is numbered per chain and regime, and reads the
// project into its rows.
func TestProjectSubmission_Generate(t *testing.T) {
	ctx := context.Background()
	svc, ac, s, root, rev, sys := newTestSubmissionService(t)

	sub := generateAnnex4(t, svc, rev, sys)
	require.Equal(t, root.ID, sub.ProjectID, "filed under the chain root")
	require.Equal(t, rev.ID, sub.RevisionID)
	require.Equal(t, types.SubmissionAuto, sub.Status)
	require.Equal(t, "DRAFT-0001", sub.Ref("DRAFT"))
	require.Equal(t, "Whole system", sub.Meta.Scope)
	require.NotNil(t, sub.Meta.GeneratedAt)
	require.Equal(t, "Flags loan applications for a human decision", sub.Row("1 · General description", "Intended purpose").Sourced)
	require.Empty(t, sub.Row("1 · General description", "Forms in which the system is placed on the market").Sourced)
	c := sub.Coverage()
	require.Equal(t, 28, c.Total)
	require.Positive(t, c.Filled)

	second, err := svc.Generate(ctx, SubmissionGenerate{ProjectID: root.ID, RevisionID: rev.ID, Regime: types.ComplyRegimeEuAiAct, Obligation: "art5"})
	require.NoError(t, err)
	require.Equal(t, 2, second.RefNo, "numbered within the chain and regime")

	got, err := store.LookupProjectSubmissionByID(ctx, s, sub.ID)
	require.NoError(t, err)
	require.Equal(t, sub.Meta.Sections, got.Meta.Sections, "the report is stored as generated")

	other := &types.ProjectAiSystem{ID: nextID(), ProjectID: nextID(), Handle: "elsewhere"}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, other))
	for _, c := range []struct {
		in  SubmissionGenerate
		msg string
	}{
		{SubmissionGenerate{ProjectID: rev.ID, Regime: "ccpa", Obligation: "annex4"}, "the regime is not one this project can report under"},
		{SubmissionGenerate{ProjectID: rev.ID, Regime: types.ComplyRegimeEuAiAct, Obligation: "annex9"}, "the obligation is not one of the regime's"},
		{SubmissionGenerate{ProjectID: rev.ID, Regime: types.ComplyRegimeEuAiAct, Obligation: "annex4", AiSystemID: other.ID}, "the AI system must be one of the version's own"},
		{SubmissionGenerate{ProjectID: rev.ID, RevisionID: seedProjectOutsideChain(t, s), Regime: types.ComplyRegimeEuAiAct, Obligation: "annex4"}, "the version must be one of this project's own"},
	} {
		_, err = svc.Generate(ctx, c.in)
		requireErrMessage(t, err, c.msg)
	}

	ac.edit = false
	_, err = svc.Generate(ctx, SubmissionGenerate{ProjectID: rev.ID, Regime: types.ComplyRegimeEuAiAct, Obligation: "annex4"})
	requireErrMessage(t, err, "not allowed to generate submissions")
}

func seedProjectOutsideChain(t *testing.T, s store.Storer) uint64 {
	_, rev := seedRevisionChain(t, s)
	return rev.ID
}

// Regenerating reads the project again and keeps what people wrote and
// accepted; one in review goes back to auto-drafted.
func TestProjectSubmission_RegenerateKeepsWrittenAnswers(t *testing.T) {
	ctx := context.Background()
	svc, _, s, _, rev, sys := newTestSubmissionService(t)
	sub := generateAnnex4(t, svc, rev, sys)
	const sec, human = "1 · General description", "Forms in which the system is placed on the market"

	before := sub.Coverage().Filled
	sub, err := svc.Answer(ctx, sub.ID, sec, human, " Self-hosted ", true)
	require.NoError(t, err)
	require.Equal(t, "Self-hosted", sub.Row(sec, human).Written)
	require.NotNil(t, sub.Row(sec, human).AcceptedAt)
	require.Equal(t, before+1, sub.Coverage().Filled, "an accepted answer counts as filled")

	sub, err = svc.Advance(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, types.SubmissionReview, sub.Status)

	sys.Meta.IntendedPurpose = "Ranks loan applications"
	require.NoError(t, store.UpdateProjectAiSystem(ctx, s, sys))
	sub, err = svc.Regenerate(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, "Ranks loan applications", sub.Row(sec, "Intended purpose").Sourced)
	require.Equal(t, "Self-hosted", sub.Row(sec, human).Written)
	require.Equal(t, before+1, sub.Coverage().Filled)
	require.Equal(t, types.SubmissionAuto, sub.Status, "what was reviewed is no longer what it says")

	require.NoError(t, store.DeleteProjectAiSystemByID(ctx, s, sys.ID))
	sub, err = svc.Regenerate(ctx, sub.ID)
	require.NoError(t, err)
	require.Empty(t, sub.Row(sec, "Intended purpose").Sourced, "a deleted AI system answers nothing")
}

// An answer is accepted only with text; changing it without accepting again
// takes the acceptance back.
func TestProjectSubmission_Answer(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _, rev, sys := newTestSubmissionService(t)
	sub := generateAnnex4(t, svc, rev, sys)
	const sec, human = "1 · General description", "Forms in which the system is placed on the market"

	_, err := svc.Answer(ctx, sub.ID, sec, human, "  ", true)
	requireErrMessage(t, err, "an accepted answer needs some text")
	_, err = svc.Answer(ctx, sub.ID, sec, "No such requirement", "x", false)
	requireErrMessage(t, err, "the report has no such requirement")

	sub, err = svc.Answer(ctx, sub.ID, sec, human, "Self-hosted", false)
	require.NoError(t, err)
	require.Zero(t, sub.Row(sec, human).AcceptedBy, "written but not accepted")
	require.False(t, sub.Row(sec, human).Filled())

	sub, err = svc.Answer(ctx, sub.ID, sec, human, "Self-hosted", true)
	require.NoError(t, err)
	require.NotNil(t, sub.Row(sec, human).AcceptedAt)

	sub, err = svc.Answer(ctx, sub.ID, sec, human, "Self-hosted and SaaS", false)
	require.NoError(t, err)
	require.Nil(t, sub.Row(sec, human).AcceptedAt, "a changed answer needs accepting again")
}

// Status runs to review, submitted and acknowledged, stamping the dates;
// once sent, nothing it says changes.
func TestProjectSubmission_StatusAndSent(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _, rev, sys := newTestSubmissionService(t)
	sub := generateAnnex4(t, svc, rev, sys)

	var err error
	for _, want := range []string{types.SubmissionReview, types.SubmissionSubmitted} {
		sub, err = svc.Advance(ctx, sub.ID)
		require.NoError(t, err)
		require.Equal(t, want, sub.Status)
	}
	require.NotNil(t, sub.SubmittedAt)
	require.Nil(t, sub.AcknowledgedAt)

	const sent = "this submission has been filed and can no longer be changed"
	_, err = svc.Answer(ctx, sub.ID, "1 · General description", "Forms in which the system is placed on the market", "x", true)
	requireErrMessage(t, err, sent)
	_, err = svc.Regenerate(ctx, sub.ID)
	requireErrMessage(t, err, sent)
	_, err = svc.Update(ctx, &types.ProjectSubmission{ID: sub.ID})
	requireErrMessage(t, err, sent)
	requireErrMessage(t, svc.DeleteByID(ctx, sub.ID), sent)

	sub, err = svc.Advance(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, types.SubmissionAck, sub.Status)
	require.NotNil(t, sub.AcknowledgedAt)
	_, err = svc.Advance(ctx, sub.ID)
	requireErrMessage(t, err, "this submission has reached its last step")
}

// One past its due date before anyone took it into review reads as overdue,
// and is found as overdue; review moves it on.
func TestProjectSubmission_Overdue(t *testing.T) {
	ctx := context.Background()
	svc, _, _, root, rev, sys := newTestSubmissionService(t)
	sub := generateAnnex4(t, svc, rev, sys)
	past := time.Now().Add(-48 * time.Hour)
	_, err := svc.Update(ctx, &types.ProjectSubmission{ID: sub.ID, DueAt: &past, Meta: types.ProjectSubmissionMeta{Scope: "Whole system"}})
	require.NoError(t, err)

	sub, err = svc.FindByID(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, types.SubmissionOverdue, sub.Status)

	set, _, err := svc.Search(ctx, types.ProjectSubmissionFilter{ProjectID: rev.ID, Status: []string{types.SubmissionOverdue}})
	require.NoError(t, err)
	require.Len(t, set, 1)
	set, _, err = svc.Search(ctx, types.ProjectSubmissionFilter{ProjectID: root.ID, Status: []string{types.SubmissionAuto}})
	require.NoError(t, err)
	require.Empty(t, set, "an overdue one is not listed as auto-drafted")

	sub, err = svc.Advance(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, types.SubmissionReview, sub.Status)
}

// Export renders the report as it stands; without a PDF renderer it says so.
func TestProjectSubmission_Export(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _, rev, sys := newTestSubmissionService(t)
	sub := generateAnnex4(t, svc, rev, sys)

	_, err := svc.Export(ctx, sub.ID)
	requireErrMessage(t, err, "exporting a PDF needs the PDF renderer, which this server has not enabled")

	svc.renderer = renderer.Renderer(options.TemplateOpt{})
	_, err = svc.Export(ctx, sub.ID)
	requireErrMessage(t, err, "exporting a PDF needs the PDF renderer, which this server has not enabled")

	svc.renderer = failingRenderer{}
	_, err = svc.Export(ctx, sub.ID)
	requireErrMessage(t, err, "the PDF renderer did not produce the report; try again, and tell an administrator if it keeps failing")

	r := &htmlRenderer{}
	svc.renderer = r
	out, err := svc.Export(ctx, sub.ID)
	require.NoError(t, err)
	require.Equal(t, "DRAFT-0001.pdf", out.Filename)
	require.Contains(t, r.html, "Annex IV technical documentation")
	require.Contains(t, r.html, "Flags loan applications for a human decision")
	require.Contains(t, r.html, "Needs a human")
	require.Contains(t, r.html, "credit-screen · v2")
	require.Contains(t, r.html, "Addressed to")

	// An ISO/IEC 42001 record is numbered and worded as its own regime's.
	iso, err := svc.Generate(ctx, SubmissionGenerate{
		ProjectID: rev.ID, AiSystemID: sys.ID, Regime: types.ComplyRegimeIso42001, Obligation: "iso_scope",
	})
	require.NoError(t, err)
	out, err = svc.Export(ctx, iso.ID)
	require.NoError(t, err)
	require.Equal(t, "AIMS-0001.pdf", out.Filename)
	require.Contains(t, r.html, "ISO/IEC 42001 · AIMS-0001")
	require.Contains(t, r.html, "Retained for")
	require.NotContains(t, r.html, "Addressed to")
}

// A submission belongs to the chain: branching a version copies none, and
// the new draft's list is the chain's.
func TestProjectSubmission_NotCopiedOnBranch(t *testing.T) {
	ctx := context.Background()
	projects, s := newTestProjectRevisionService(t)
	parent := seedRevisionProject(t, s, "submission-branch-"+strconv.FormatUint(nextID(), 10))
	svc := &projectSubmission{store: s, ac: &submissionAC{edit: true}, eventLog: noEventLog{}}

	sub, err := svc.Generate(ctx, SubmissionGenerate{ProjectID: parent.ID, Regime: types.ComplyRegimeEuAiAct, Obligation: "art5"})
	require.NoError(t, err)

	draft, err := projects.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	all, _, err := store.SearchProjectSubmissions(ctx, s, types.ProjectSubmissionFilter{Deleted: filter.StateInclusive})
	require.NoError(t, err)
	var mine int
	for _, x := range all {
		if x.ProjectID == parent.ID {
			mine++
		}
	}
	require.Equal(t, 1, mine, "branching copied no submission")

	set, _, err := svc.Search(ctx, types.ProjectSubmissionFilter{ProjectID: draft.ID})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, sub.ID, set[0].ID)
	require.Equal(t, parent.ID, set[0].RevisionID, "it still reports on the version it was generated for")
}

// Resolving an incident as a serious incident opens its draft Art. 73 report
// once, for whoever resolved it, due by its case from when it was detected;
// "yes" without a case does not resolve, and "no", or a test incident, opens
// none.
func TestProjectSubmission_SeriousIncidentOpensItsReport(t *testing.T) {
	ctx := context.Background()
	subs, _, s, root, rev, sys := newTestSubmissionService(t)
	subs.ac = &submissionAC{edit: false}
	requests := &projectRequest{store: s, ac: &requestAC{edit: true}, submissions: subs}

	resolve := func(title string, fields map[string]string) (*types.ProjectRequest, error) {
		t.Helper()
		r, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: title, AiSystemID: sys.ID})
		require.NoError(t, err)
		upd := *r
		upd.Status, upd.Meta.Resolution = "resolved", "Threshold corrected"
		upd.Meta.Fields = fields
		return requests.Update(ctx, &upd)
	}
	raise := func(title string, fields map[string]string) *types.ProjectRequest {
		t.Helper()
		r, err := resolve(title, fields)
		require.NoError(t, err)
		return r
	}
	serious := func(kind string) map[string]string {
		return map[string]string{types.SeriousIncidentField: "yes", types.SeriousIncidentCaseField: kind}
	}
	reports := func(r *types.ProjectRequest) types.ProjectSubmissionSet {
		t.Helper()
		set, _, err := store.SearchProjectSubmissions(ctx, s, types.ProjectSubmissionFilter{ProjectID: root.ID, RequestID: r.ID})
		require.NoError(t, err)
		return set
	}

	other := raise("Wrong refusal", serious("other"))
	set := reports(other)
	require.Len(t, set, 1, "opened though the person resolving it cannot edit Comply")
	sub := set[0]
	require.Equal(t, "art73", sub.Obligation)
	require.Equal(t, types.SubmissionDraft, sub.Status)
	require.Equal(t, rev.ID, sub.RevisionID)
	require.Equal(t, sys.ID, sub.AiSystemID)
	require.Equal(t, "INC-0001 · Wrong refusal", sub.Meta.Scope)
	require.Equal(t, other.CreatedAt.Add(15*24*time.Hour), *sub.DueAt)
	require.Contains(t, sub.Meta.DueNote, "Art. 73(2)")
	require.Contains(t, sub.Meta.DueNote, "Art. 73(5)")
	require.Equal(t, "INC-0001 · Wrong refusal", sub.Row("The serious incident", "Incident record").Sourced)

	detected := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	died := serious("death")
	died["detected_at"] = detected.Format(time.RFC3339)
	death := reports(raise("Dosage advice", died))[0]
	require.Equal(t, detected.Add(10*24*time.Hour), *death.DueAt, "10 days from detection, not from when it was raised")
	require.Contains(t, death.Meta.DueNote, "Art. 73(4)")

	wide := raise("Grid controller tripped", serious("widespread"))
	widespread := reports(wide)[0]
	require.Equal(t, wide.CreatedAt.Add(2*24*time.Hour), *widespread.DueAt)
	require.Contains(t, widespread.Meta.DueNote, "Art. 73(3)")

	_, err := resolve("Case not named", map[string]string{types.SeriousIncidentField: "yes"})
	require.Error(t, err, "a serious incident names its Art. 73 case before it is resolved")

	reopened := *other
	reopened.Status = "assigned"
	r, err := requests.Update(ctx, &reopened)
	require.NoError(t, err)
	again := *r
	again.Status = "resolved"
	_, err = requests.Update(ctx, &again)
	require.NoError(t, err)
	require.Len(t, reports(other), 1, "resolving it again opens no second report")

	require.Empty(t, reports(raise("Slow reply", map[string]string{types.SeriousIncidentField: "no"})))

	test := *other
	test.ID, test.Test = nextID(), true
	got, err := subs.FileRegulatoryReport(ctx, &test)
	require.NoError(t, err)
	require.Nil(t, got, "a test incident files nothing")
}

// Resolving a breach assessment as notifiable under Art. 33 opens its draft
// GDPR breach record once, due 72 hours from becoming aware; "no", or
// another privacy request, opens none.
func TestProjectSubmission_BreachOpensItsRecord(t *testing.T) {
	ctx := context.Background()
	subs, _, s, root, rev, _ := newTestSubmissionService(t)
	subs.ac = &submissionAC{edit: false}
	requests := &projectRequest{store: s, ac: &requestAC{edit: true, areas: []string{"manage.privacy"}}, submissions: subs}

	raise := func(title, kind, art33 string) *types.ProjectRequest {
		t.Helper()
		r, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestPrivacy, Title: title,
			Meta: types.ProjectRequestMeta{Fields: map[string]string{"privacy_request_type": kind}}})
		require.NoError(t, err)
		upd := *r
		upd.Status, upd.Meta.Resolution = "resolved", "Access revoked and the list recalled"
		upd.Meta.Fields = map[string]string{"privacy_request_type": kind, types.BreachNotificationField: art33}
		if kind != "breach_assessment" {
			upd.Meta.Fields[types.PrivacyOutcomeField] = "fulfilled"
		}
		r, err = requests.Update(ctx, &upd)
		require.NoError(t, err)
		return r
	}
	reports := func(r *types.ProjectRequest) types.ProjectSubmissionSet {
		t.Helper()
		set, _, err := store.SearchProjectSubmissions(ctx, s, types.ProjectSubmissionFilter{ProjectID: root.ID, RequestID: r.ID})
		require.NoError(t, err)
		return set
	}

	breach := raise("Exported customer list", "breach_assessment", "yes")
	set := reports(breach)
	require.Len(t, set, 1, "opened though the person resolving it cannot edit Comply")
	rec := set[0]
	require.Equal(t, types.ComplyRegimeGdpr, rec.Regime)
	require.Equal(t, "gdpr_breach", rec.Obligation)
	require.Equal(t, types.SubmissionDraft, rec.Status)
	require.Equal(t, "GDPR-0001", rec.Ref("GDPR"))
	require.Equal(t, breach.CreatedAt.Add(72*time.Hour), *rec.DueAt)
	require.Equal(t, "PRV-0001 · Exported customer list", rec.Meta.Scope)
	require.Equal(t, "PRV-0001 · Exported customer list", rec.Row("The breach", "Incident record").Sourced)
	require.Equal(t, "Access revoked and the list recalled", rec.Row("Assessment and notification", "Measures taken and proposed").Sourced)

	require.Empty(t, reports(raise("Lost laptop, encrypted", "breach_assessment", "no")))

	received := time.Now().UTC().Add(-24 * time.Hour).Truncate(time.Second)
	late, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestPrivacy, Title: "Misaddressed letter",
		Meta: types.ProjectRequestMeta{Fields: map[string]string{"privacy_request_type": "breach_assessment", "received_at": received.Format(time.RFC3339)}}})
	require.NoError(t, err)
	upd := *late
	upd.Status, upd.Meta.Resolution = "resolved", "Recipient confirmed deletion"
	upd.Meta.Fields = map[string]string{"privacy_request_type": "breach_assessment", "received_at": received.Format(time.RFC3339), types.BreachNotificationField: "yes"}
	late, err = requests.Update(ctx, &upd)
	require.NoError(t, err)
	require.Equal(t, received.Add(72*time.Hour), *reports(late)[0].DueAt, "72 hours from becoming aware, not from when it was raised")
	require.Empty(t, reports(raise("Copy of my data", "access", "yes")), "only a breach assessment asks Art. 33")
}

// The event log names what an action was on by the words after its verb, so
// every submission action reads "<verb> <ref>".
func TestProjectSubmission_LogsNameTheRef(t *testing.T) {
	sub := &types.ProjectSubmission{ID: 7, Regime: types.ComplyRegimeEuAiAct, Obligation: "art4", RefNo: 3}
	props := (&projectSubmissionActionProps{}).setProjectSubmission(sub).setRef(refOf(sub)).setRequirement("Who is covered").setStatus("review")

	for _, a := range []*projectSubmissionAction{
		ProjectSubmissionActionLookup(props),
		ProjectSubmissionActionCreate(props),
		ProjectSubmissionActionRegenerate(props),
		ProjectSubmissionActionUpdate(props),
		ProjectSubmissionActionAnswer(props),
		ProjectSubmissionActionAdvance(props),
		ProjectSubmissionActionExport(props),
		ProjectSubmissionActionDelete(props),
	} {
		words := strings.Fields(a.ToAction().Description)
		require.Len(t, words, 2, a.action)
		require.Equal(t, "DRAFT-0003", words[1], a.action)
	}
}

// A serious incident about a system held only as its deployer is reported to
// its provider first, as its report's due note says (Art. 26(5)).
func TestProjectSubmission_DeployerReportsToProviderFirst(t *testing.T) {
	ctx := context.Background()
	subs, _, s, root, rev, _ := newTestSubmissionService(t)
	subs.ac = &submissionAC{edit: false}
	requests := &projectRequest{store: s, ac: &requestAC{edit: true}, submissions: subs}

	sys := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Handle: "bought-screener", RiskClass: types.AiSystemHigh,
		Meta: types.ProjectAiSystemMeta{Classification: &types.ProjectAiSystemClassification{Role: "deployer"}}}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, sys))

	r, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Wrong refusal", AiSystemID: sys.ID})
	require.NoError(t, err)
	upd := *r
	upd.Status, upd.Meta.Resolution = "resolved", "Supplier patched the threshold"
	upd.Meta.Fields = map[string]string{types.SeriousIncidentField: "yes", types.SeriousIncidentCaseField: "other"}
	_, err = requests.Update(ctx, &upd)
	require.NoError(t, err)

	set, _, err := store.SearchProjectSubmissions(ctx, s, types.ProjectSubmissionFilter{ProjectID: root.ID, RequestID: r.ID})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Contains(t, set[0].Meta.DueNote, "tell the provider first")
	require.Contains(t, set[0].Meta.DueNote, "Art. 26(5)")
}

// A record kept under a regime no longer built is never listed, read,
// exported or regenerated, and asking for it is a plain not-found.
func TestProjectSubmission_RetiredRegimeIsHidden(t *testing.T) {
	ctx := context.Background()
	svc, _, s, root, rev, sys := newTestSubmissionService(t)
	kept := generateAnnex4(t, svc, rev, sys)
	retired := generateAnnex4(t, svc, rev, sys)
	retired.Regime = "no_longer_built"
	require.NoError(t, store.UpdateProjectSubmission(ctx, s, retired))
	svc.renderer = &htmlRenderer{}

	set, _, err := svc.Search(ctx, types.ProjectSubmissionFilter{ProjectID: root.ID})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, kept.ID, set[0].ID)

	_, err = svc.FindByID(ctx, retired.ID)
	requireErrMessage(t, err, ProjectSubmissionErrNotFound().Error())
	_, err = svc.Export(ctx, retired.ID)
	requireErrMessage(t, err, ProjectSubmissionErrNotFound().Error())
	_, err = svc.Regenerate(ctx, retired.ID)
	requireErrMessage(t, err, ProjectSubmissionErrNotFound().Error())
}
