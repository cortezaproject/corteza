package comply

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// Every regime's catalogue loads, keys its rows by requirement, and points
// each sourced row at a known source and a console section.
func TestCatalogues(t *testing.T) {
	for _, c := range []struct {
		regime, section                string
		obligations, rows, sourcedRows int
	}{
		{types.ComplyRegimeEuAiAct, "comply.euAiAct", 18, 189, 111},
		{types.ComplyRegimeIso42001, "comply.iso42001", 16, 100, 82},
		{types.ComplyRegimeGdpr, "comply.gdpr", 22, 203, 124},
		{types.ComplyRegimeNistAiRmf, "comply.nistAiRmf", 21, 91, 56},
	} {
		t.Run(c.regime, func(t *testing.T) {
			req := require.New(t)
			r, ok := Lookup(c.regime)
			req.True(ok)
			req.Equal(c.section, r.Section)
			req.Contains(types.ProjectSubmissionSections, r.Section)
			req.Len(r.Obligations, c.obligations)

			var total, sourced int
			for _, o := range r.Obligations {
				req.NotEmpty(o.Name, o.Key)
				got, ok := r.Obligation(o.Key)
				req.True(ok)
				req.Same(o, got)

				n, s := o.Rows()
				total += n
				sourced += s
				for _, sec := range o.Sections {
					var reqs []string
					for _, row := range sec.Rows {
						req.NotContains(reqs, row.Requirement, "%s / %s: a regenerated report carries answers by requirement", o.Key, sec.Title)
						reqs = append(reqs, row.Requirement)

						if row.Source == "" {
							req.Empty(row.Where+row.Area, "%s / %s: nothing answers it, so it names no place", o.Key, row.Requirement)
							continue
						}
						req.True(Known(row.Source), "%s / %s: unknown source %q", o.Key, row.Requirement, row.Source)
						req.NotEmpty(row.Where, "%s / %s", o.Key, row.Requirement)
						req.True(knownArea(row.Area), "%s / %s: unknown area %q", o.Key, row.Requirement, row.Area)
					}
				}
			}
			req.Equal(c.rows, total)
			req.Equal(c.sourcedRows, sourced)

			_, ok = r.Obligation("nope")
			req.False(ok)
		})
	}
}

// Each regime names itself, every status and an obligation's facts in its
// own words, and numbers its submissions under its own prefix.
func TestRegimeWords(t *testing.T) {
	req := require.New(t)
	req.Len(regimes, len(types.ComplyRegimes))
	prefixes := map[string]bool{}
	for key, r := range regimes {
		req.NotEmpty(r.Name, key)
		req.NotEmpty(r.RefPrefix, key)
		req.False(prefixes[r.RefPrefix], "%s shares its ref prefix", key)
		prefixes[r.RefPrefix] = true
		for _, st := range types.SubmissionStatuses {
			req.NotEmpty(r.StatusWords[st], "%s: %s", key, st)
		}
		req.NotContains([]string{r.Labels.Recipient, r.Labels.Channel, r.Labels.Cadence, r.Labels.Due}, "", key)
	}
	iso, _ := Lookup(types.ComplyRegimeIso42001)
	req.Equal("AIMS", iso.RefPrefix)
	req.Equal("Approved", iso.StatusWords[types.SubmissionSubmitted])
	req.Equal("Audited", iso.StatusWords[types.SubmissionAck])
	req.Equal("Retained for", iso.Labels.Recipient)
	gdpr, _ := Lookup(types.ComplyRegimeGdpr)
	req.Equal("GDPR", gdpr.RefPrefix)
	req.Equal("Filed", gdpr.StatusWords[types.SubmissionSubmitted])
	req.Equal("Closed", gdpr.StatusWords[types.SubmissionAck])
	nist, _ := Lookup(types.ComplyRegimeNistAiRmf)
	req.Equal("RMF", nist.RefPrefix)
	req.Equal("Documented", nist.StatusWords[types.SubmissionSubmitted])
	req.Equal("Verified", nist.StatusWords[types.SubmissionAck])
	req.Equal("Shown to", nist.Labels.Recipient)
	_, ok := Lookup("uk")
	req.False(ok, "the United Kingdom is no regime")
}

// knownArea tells whether area is a console section a row can open.
func knownArea(area string) bool {
	if area == "publish.changelog" {
		return true
	}
	stage, section, ok := strings.Cut(area, ".")
	return ok && slices.Contains(types.ProjectStageSections[stage], section)
}

func TestEverySourceReadsOnlyWhatTheProjectHolds(t *testing.T) {
	full, empty := fullFacts(), &Facts{}
	for key := range sources {
		require.NotEmpty(t, Resolve(key, full), "%s answers from a project that holds it", key)
		require.Empty(t, Resolve(key, empty), "%s answers nothing from a project that holds nothing", key)
	}
	require.Empty(t, Resolve("nope", full))
	require.Empty(t, Resolve("aiSystem.purpose", nil))
}

func TestSources(t *testing.T) {
	f := fullFacts()
	cases := map[string]string{
		"aiSystem.name":           "credit-screen — Screens loan applications",
		"aiSystem.purpose":        "Flags loan applications for a human decision",
		"aiSystem.riskClass":      "High-risk",
		"aiSystem.version":        "Screens loan applications on v2 (draft)",
		"aiSystem.annex3":         "Annex III point 5 — access to essential private and public services and benefits",
		"aiSystem.role":           "Provider and deployer",
		"aiSystem.transp":         "The system interacts directly with people (Art. 50(1))",
		"aiSystem.prohibited.a":   "Not engaged — the classification found no Art. 5 practice",
		"aiSystem.oversight":      "Measures: A reviewer confirms every refusal. Who oversees: Credit desk. Competence: Trained on the model card.",
		"riskScenarios":           "1 risk scenario: Unfair refusal (high)",
		"riskScenarios.rights":    "Equality before the law and non discrimination",
		"policies.acceptableUse":  "1 policy: Acceptable use (v3, published)",
		"incidents":               "1 incident, 1 resolved: INC-0004 Wrong refusal",
		"tasks":                   "1 task, 0 resolved: TSK-0003 Retrain threshold",
		"changeLog":               "v1 published, opened 3 Mar 2026; v2 draft, opened 1 Oct 2026",
		"publish.status":          "v2 is draft",
		"incident":                "INC-0004 · Wrong refusal",
		"incident.raisedAt":       "2 Oct 2026",
		"activity":                "412 events in the event log from 1 Oct 2026 to 31 Oct 2026",
		"submissions":             "2 submissions: 1 auto-drafted and 1 submitted",
		"submissions.eu_ai_act":   "2 submissions: 1 auto-drafted and 1 submitted",
		"submissions.iso_42001":   "1 submission: 1 approved",
		"submissions.gdpr":        "1 submission: 1 closed",
		"submissions.nist_ai_rmf": "1 submission: 1 verified",
		"privacyRequests":         "3 privacy requests, 1 resolved: PRV-0005 Access to my file, PRV-0007 Complaint about a refusal and PRV-0006 Exported list",
		"complaints":              "1 complaint, 0 acknowledged within 30 days: PRV-0007 Complaint about a refusal",
		"breaches":                "1 breach, 1 notifiable: PRV-0006 Exported list",
		"members":                 "2 members: Marta Kowalska (Governance owner) and Ana Novak (Builder)",
		"users":                   "40 end-users",
	}
	for key, want := range cases {
		require.Equal(t, want, Resolve(key, f), key)
	}
}

func TestProhibitedPracticeScreening(t *testing.T) {
	f := fullFacts()
	f.AiSystem.Meta.Classification.Prohib = []string{"c"}
	require.Equal(t, "Engaged — the classification selected Art. 5(1)(c), social scoring", Resolve("aiSystem.prohibited.c", f))
	require.Equal(t, "Not engaged — the classification did not select Art. 5(1)(a), subliminal, manipulative or deceptive techniques", Resolve("aiSystem.prohibited.a", f))
	f.AiSystem.Meta.Classification.Prohib = []string{"ba"}
	require.Equal(t, "Engaged — the classification selected Art. 5(1)(ba), generating realistic intimate or sexually explicit images, video or audio of an identifiable person without consent", Resolve("aiSystem.prohibited.ba", f))
	require.Equal(t, "Not engaged — the classification did not select Art. 5(1)(b), exploiting vulnerabilities of age, disability or social or economic situation", Resolve("aiSystem.prohibited.b", f), "a two-letter point is not read as its first letter")
	f.AiSystem.Meta.Classification.Prohib = nil
	require.Empty(t, Resolve("aiSystem.prohibited.c", f), "an unscreened point needs a human")
}

func TestSourcesKeepToTheAiSystem(t *testing.T) {
	f := fullFacts()
	f.Scenarios = append(f.Scenarios, &types.ProjectFriaScenario{Title: "Other system's", Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{99}}})
	f.Requests = append(f.Requests, &types.ProjectRequest{Type: types.ProjectRequestIncident, RefNo: 9, AiSystemID: 99, Title: "Other system's"})
	require.NotContains(t, Resolve("riskScenarios", f), "Other system's")
	require.NotContains(t, Resolve("incidents", f), "Other system's")

	f.AiSystem = nil
	require.Contains(t, Resolve("riskScenarios", f), "Other system's", "a report on no AI system reads every scenario")
}

func TestLongListsAreCut(t *testing.T) {
	f := &Facts{}
	for i := range 11 {
		f.Pages = append(f.Pages, Named{Name: string(rune('A' + i))})
	}
	require.Equal(t, "11 pages: A, B, C, D, E, F, G, H and 3 more", Resolve("pages", f))
}

func TestGenerateAndCarry(t *testing.T) {
	req := require.New(t)
	r, _ := Lookup(types.ComplyRegimeEuAiAct)
	o, _ := r.Obligation("annex4")

	secs := o.Generate(fullFacts(), nil)
	req.Len(secs, len(o.Sections))
	first := secs[0].Rows[0]
	req.Equal("Intended purpose", first.Requirement)
	req.Equal("Flags loan applications for a human decision", first.Sourced)
	req.Equal("govern.aiSystems", first.Area)

	human := findRow(secs, "Forms in which the system is placed on the market")
	req.Empty(human.Sourced)
	req.Empty(human.Where)
	at := time.Now()
	human.Written, human.AcceptedBy, human.AcceptedAt = "Self-hosted", 7, &at

	next := o.Generate(&Facts{}, nil)
	Carry(o, secs, next)
	req.Empty(next[0].Rows[0].Sourced, "regenerating reads the project again")
	carried := findRow(next, "Forms in which the system is placed on the market")
	req.Equal("Self-hosted", carried.Written)
	req.Equal(uint64(7), carried.AcceptedBy)
	req.Equal(&at, carried.AcceptedAt)
}

// A row that moved or was reworded keeps the answer written against its old
// place; an answer already written at the new place is not overwritten.
func TestCarryFollowsRenamedRows(t *testing.T) {
	req := require.New(t)
	r, _ := Lookup(types.ComplyRegimeEuAiAct)
	o, _ := r.Obligation("annex4")
	at := time.Now()
	prev := []types.ProjectSubmissionSection{
		{Title: "3 · Monitoring, functioning and control", Rows: []types.ProjectSubmissionRow{
			{Requirement: "Cybersecurity measures in place", Written: "MFA everywhere", AcceptedBy: 7, AcceptedAt: &at},
		}},
		{Title: "6 · Standards and conformity", Rows: []types.ProjectSubmissionRow{
			{Requirement: "Harmonised standards applied", Written: "None in full"},
		}},
		{Title: "4 · Risk management system", Rows: []types.ProjectSubmissionRow{
			{Requirement: "Residual risk statement", Written: "Carried"},
		}},
		{Title: "5 · Risk management system", Rows: []types.ProjectSubmissionRow{
			{Requirement: "Residual risk statement", Written: "Own"},
		}},
	}
	next := o.Generate(&Facts{}, nil)
	Carry(o, prev, next)

	cyber := findSectionRow(next, "2(h) · Cybersecurity measures", "Cybersecurity measures in place")
	req.Equal("MFA everywhere", cyber.Written)
	req.Equal(uint64(7), cyber.AcceptedBy)
	req.Equal("None in full", findSectionRow(next, "7 · Standards applied", "Harmonised standards applied").Written)
	req.Equal("Own", findSectionRow(next, "5 · Risk management system", "Residual risk statement").Written)

	Carry(nil, prev, next)
}

// Every rename names a row the catalogue no longer has and one it has.
func TestRenamesPointAtRows(t *testing.T) {
	for _, regime := range []string{types.ComplyRegimeEuAiAct, types.ComplyRegimeGdpr, types.ComplyRegimeIso42001, types.ComplyRegimeNistAiRmf} {
		r, _ := Lookup(regime)
		for _, o := range r.Obligations {
			has := map[RowPlace]bool{}
			for _, s := range o.Sections {
				for _, row := range s.Rows {
					has[RowPlace{s.Title, row.Requirement}] = true
				}
			}
			for _, rn := range o.Renamed {
				require.False(t, has[rn.From], "%s: %v is still a row", o.Key, rn.From)
				require.True(t, has[rn.To], "%s: %v is no row", o.Key, rn.To)
			}
		}
	}
}

func TestGenerateLeavesUnreadAreasToAPerson(t *testing.T) {
	r, _ := Lookup(types.ComplyRegimeEuAiAct)
	o, _ := r.Obligation("annex4")
	secs := o.Generate(fullFacts(), func(area string) bool { return area != "govern.aiSystems" })
	purpose := findRow(secs, "Intended purpose")
	require.Empty(t, purpose.Sourced, "a section the person generating cannot read answers nothing")
	require.Equal(t, "Govern › AI Systems", purpose.Where)
	require.NotEmpty(t, findRow(secs, "Versions and how they differ").Sourced)
}

func findRow(secs []types.ProjectSubmissionSection, requirement string) *types.ProjectSubmissionRow {
	for i := range secs {
		for j := range secs[i].Rows {
			if secs[i].Rows[j].Requirement == requirement {
				return &secs[i].Rows[j]
			}
		}
	}
	return nil
}

func findSectionRow(secs []types.ProjectSubmissionSection, section, requirement string) *types.ProjectSubmissionRow {
	for i := range secs {
		if secs[i].Title != section {
			continue
		}
		for j := range secs[i].Rows {
			if secs[i].Rows[j].Requirement == requirement {
				return &secs[i].Rows[j]
			}
		}
	}
	return &types.ProjectSubmissionRow{}
}

func TestWording(t *testing.T) {
	require.Equal(t, "equality before the law", words("equalityBeforeTheLaw"))
	require.Equal(t, "older persons", words("older_persons"))
	require.Equal(t, "A, B and C", listText([]string{"A", "B", "C"}, 0))
	require.Equal(t, "Basis: x. Result: y.", labelled("Basis", "x.", "Result", "y", "Empty", " "))
}

func fullFacts() *Facts {
	d := func(y int, m time.Month, dd int) time.Time { return time.Date(y, m, dd, 9, 0, 0, 0, time.UTC) }
	from, to := d(2026, 10, 1), d(2026, 10, 31)
	sys := &types.ProjectAiSystem{
		ID:        1,
		Handle:    "credit-screen",
		RiskClass: types.AiSystemHigh,
		Meta: types.ProjectAiSystemMeta{
			Short:           "Screens loan applications",
			IntendedPurpose: "Flags loan applications for a **human** decision",
			Classification: &types.ProjectAiSystemClassification{
				AI: "yes", Excl: "no", Prohib: []string{"none"}, Annex1: "no", Annex3: "5",
				Profiling: "yes", Transp: []string{"1"}, Role: "both",
			},
			Oversight: &types.ProjectAiSystemOversight{Measures: "A reviewer confirms every refusal.", Who: "Credit desk", Competence: "Trained on the model card"},
			Transparency: &types.ProjectAiSystemTransparency{
				Provider: "Acme B.V.", Characteristics: "Gradient-boosted scorer", Risks: "Bias against thin files",
				Metrics: "AUC 0.81", InputData: "Application form fields", Logs: "Kept 12 months",
				Disclosure: "Shown on the form", Marking: "Not applicable",
			},
		},
	}
	incident := &types.ProjectRequest{Type: types.ProjectRequestIncident, RefNo: 4, AiSystemID: 1, Title: "Wrong refusal", Status: types.ProjectRequestStatusResolved, CreatedAt: d(2026, 10, 2), Meta: types.ProjectRequestMeta{Resolution: "Threshold corrected"}}
	return &Facts{
		Version: &types.Project{Revision: 1, Status: types.ProjectStatusDraft, CreatedAt: d(2026, 10, 1)},
		Versions: []*types.Project{
			{Revision: 0, Status: types.ProjectStatusPublished, CreatedAt: d(2026, 3, 3)},
			{Revision: 1, Status: types.ProjectStatusDraft, CreatedAt: d(2026, 10, 1)},
		},
		AiSystem: sys,
		Scenarios: []*types.ProjectFriaScenario{{Title: "Unfair refusal", Severity: "high", Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{1},
			ImpactedParties: []string{"applicants"}, VulnerableGroups: []string{"olderPersons"},
			Rights: []string{"equalityBeforeTheLaw", "nonDiscrimination"}, HarmVectors: []string{"biasedOutcome"},
		}}},
		Policies: []*types.ProjectPolicy{
			{Title: "Acceptable use", Category: "use-conduct", Version: "3", Status: "published"},
			{Title: "Data retention", Category: "data", Status: "draft"},
		},
		MonitoringRules: []*types.ProjectMonitoringRule{{Name: "Refusal spike", Status: "active"}},
		SensitiveData:   []*types.ProjectSensitiveData{{Name: "Income", Category: "financial", Level: "high"}},
		Knowledge:       []*types.ProjectKnowledgeRegister{{Name: "Lending manual", IntendedUse: "Grounding answers"}},
		Dpias:           []*types.ProjectDpia{{Name: "Credit screening", Basis: "Contract", Result: "Proceed with measures"}},
		Requests: []*types.ProjectRequest{
			incident,
			{Type: types.ProjectRequestReview, RefNo: 1, Title: "Quarterly review"},
			{Type: types.ProjectRequestTask, RefNo: 2, AiSystemID: 99, Title: "Other system's task"},
			{Type: types.ProjectRequestTask, RefNo: 3, Title: "Retrain threshold"},
			{Type: types.ProjectRequestPrivacy, RefNo: 5, Title: "Access to my file"},
			{Type: types.ProjectRequestPrivacy, RefNo: 7, Title: "Complaint about a refusal", Meta: types.ProjectRequestMeta{
				Fields: map[string]string{"privacy_request_type": "complaint"},
			}},
			{Type: types.ProjectRequestPrivacy, RefNo: 6, Title: "Exported list", Status: types.ProjectRequestStatusResolved, Meta: types.ProjectRequestMeta{
				Fields: map[string]string{"privacy_request_type": "breach_assessment", types.BreachNotificationField: "yes"},
			}},
		},
		Incident: incident,
		Regime:   types.ComplyRegimeEuAiAct,
		Submissions: []*types.ProjectSubmission{
			{Regime: types.ComplyRegimeEuAiAct, Status: types.SubmissionAuto},
			{Regime: types.ComplyRegimeEuAiAct, Status: types.SubmissionSubmitted},
			{Regime: types.ComplyRegimeIso42001, Status: types.SubmissionSubmitted},
			{Regime: types.ComplyRegimeGdpr, Status: types.SubmissionAck},
			{Regime: types.ComplyRegimeNistAiRmf, Status: types.SubmissionAck},
		},
		Members:     []Named{{Kind: "Governance owner", Name: "Marta Kowalska"}, {Kind: "Builder", Name: "Ana Novak"}},
		Resources:   []Named{{Kind: "claude-sonnet-5-5", Name: "Anthropic"}},
		Automations: []Named{{Kind: "Workflow", Name: "Escalate refusal"}},
		DataLayer:   []Named{{Kind: "Module", Name: "Application"}},
		Connections: []Named{{Kind: "PostgreSQL", Name: "Customer master"}},
		Pages:       []Named{{Name: "Review queue"}},
		Roles:       []Named{{Name: "Credit officer"}},
		Permissions: []Named{{Kind: "rules on 4 resources", Name: "Credit officer"}},
		Users:       40,
		Activity:    Activity{Events: 412, From: &from, To: &to},
	}
}

// Every NIST area files under one of the four functions or the profiles,
// and each core area cites the function it evidences.
func TestNistAreasFileUnderAFunction(t *testing.T) {
	r, ok := Lookup(types.ComplyRegimeNistAiRmf)
	require.True(t, ok)

	count := map[string]int{}
	for _, o := range r.Obligations {
		count[o.Role]++
		if o.Role != "Profile" {
			require.True(t, strings.HasPrefix(o.Art, strings.ToUpper(o.Role)+" "), "%s cites %q", o.Key, o.Art)
		}
	}
	require.Equal(t, map[string]int{"Govern": 6, "Map": 5, "Measure": 4, "Manage": 4, "Profile": 2}, count)
}
