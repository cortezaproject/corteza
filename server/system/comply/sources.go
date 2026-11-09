package comply

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/crusttech/human/server/system/types"
)

type (
	// Facts is what a report is read from: the project records the person
	// generating it may read. A register they may not read is left empty,
	// and the rows it would answer are left for a person.
	Facts struct {
		// The version reported on, and every version of its chain, oldest
		// first.
		Version  *types.Project
		Versions []*types.Project
		// The AI system reported on; nil for none.
		AiSystem *types.ProjectAiSystem

		Scenarios       []*types.ProjectFriaScenario
		Policies        []*types.ProjectPolicy
		MonitoringRules []*types.ProjectMonitoringRule
		SensitiveData   []*types.ProjectSensitiveData
		Knowledge       []*types.ProjectKnowledgeRegister
		Dpias           []*types.ProjectDpia
		// The chain's Manage requests, test ones left out.
		Requests []*types.ProjectRequest
		// The request that opened the report; nil when made by hand.
		Incident *types.ProjectRequest
		// The regime reported under, and the chain's other submissions
		// under every regime.
		Regime      string
		Submissions []*types.ProjectSubmission

		// Names of what the version is built from, each with its kind
		// ("TAQ", "Workflow", "Agent").
		Members     []Named
		Resources   []Named
		Automations []Named
		DataLayer   []Named
		Connections []Named
		Pages       []Named
		Roles       []Named
		// The end-user roles with rules, each with what its rules reach.
		Permissions []Named
		Users       int

		Activity Activity
	}

	Named struct{ Kind, Name string }

	// Activity is the event log over the period reported on.
	Activity struct {
		Events   int
		From, To *time.Time
	}

	// source reads one answer from f, empty when f holds none.
	source func(f *Facts) string
)

// Resolve is source key's answer from f; empty for an unknown key, or when
// the project holds nothing to answer with.
func Resolve(key string, f *Facts) string {
	if s, ok := sources[key]; ok && f != nil {
		return strings.TrimSpace(unmark.Replace(s(f)))
	}
	return ""
}

// unmark drops the bold markers of the Markdown a register's prose may hold:
// a report states it as plain text.
var unmark = strings.NewReplacer("**", "", "__", "")

// Known tells whether key names a source.
func Known(key string) bool {
	_, ok := sources[key]
	return ok
}

var sources = map[string]source{
	"aiSystem.name":          aiSystem(func(s *types.ProjectAiSystem) string { return joinNonEmpty(" — ", s.Handle, s.Meta.Short) }),
	"aiSystem.purpose":       aiSystem(func(s *types.ProjectAiSystem) string { return s.Meta.IntendedPurpose }),
	"aiSystem.riskClass":     aiSystem(riskClassText),
	"aiSystem.version":       aiSystemVersion,
	"aiSystem.annex3":        classification(annex3Text),
	"aiSystem.profiling":     classification(profilingText),
	"aiSystem.role":          classification(func(c *types.ProjectAiSystemClassification) string { return roleWords[c.Role] }),
	"aiSystem.transp":        classification(transpText),
	"aiSystem.oversight":     oversight(oversightText),
	"aiSystem.oversight.who": oversight(func(o *types.ProjectAiSystemOversight) string { return o.Who }),
	"aiSystem.oversight.competence": oversight(func(o *types.ProjectAiSystemOversight) string {
		return o.Competence
	}),
	"aiSystem.transparency.characteristics": transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Characteristics }),
	"aiSystem.transparency.disclosure":      transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Disclosure }),
	"aiSystem.transparency.inputData":       transparency(func(t *types.ProjectAiSystemTransparency) string { return t.InputData }),
	"aiSystem.transparency.logs":            transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Logs }),
	"aiSystem.transparency.marking":         transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Marking }),
	"aiSystem.transparency.metrics":         transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Metrics }),
	"aiSystem.transparency.provider":        transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Provider }),
	"aiSystem.transparency.risks":           transparency(func(t *types.ProjectAiSystemTransparency) string { return t.Risks }),

	"riskScenarios":            scenariosText,
	"riskScenarios.parties":    scenarioTerms(func(m types.ProjectFriaScenarioMeta) []string { return m.ImpactedParties }),
	"riskScenarios.vulnerable": scenarioTerms(func(m types.ProjectFriaScenarioMeta) []string { return m.VulnerableGroups }),
	"riskScenarios.rights":     scenarioTerms(func(m types.ProjectFriaScenarioMeta) []string { return m.Rights }),
	"riskScenarios.harms":      scenarioTerms(func(m types.ProjectFriaScenarioMeta) []string { return m.HarmVectors }),

	"policies":               func(f *Facts) string { return policiesText(f.Policies) },
	"policies.acceptableUse": acceptableUseText,
	"monitoringRules":        monitoringText,
	"dataGovernance":         dataGovernanceText,
	"dpia":                   dpiaText,
	"changeLog":              changeLogText,
	"publish.status":         publishText,

	"members":     named(func(f *Facts) []Named { return f.Members }, "member", "members"),
	"resources":   named(func(f *Facts) []Named { return f.Resources }, "AI resource", "AI resources"),
	"automations": named(func(f *Facts) []Named { return f.Automations }, "automation", "automations"),
	"dataLayer":   named(func(f *Facts) []Named { return f.DataLayer }, "module", "modules"),
	"connections": named(func(f *Facts) []Named { return f.Connections }, "connection", "connections"),
	"pages":       named(func(f *Facts) []Named { return f.Pages }, "page", "pages"),
	"roles":       named(func(f *Facts) []Named { return f.Roles }, "end-user role", "end-user roles"),
	"permissions": named(func(f *Facts) []Named { return f.Permissions }, "end-user role with rules", "end-user roles with rules"),
	"users":       func(f *Facts) string { return countText(f.Users, "end-user", "end-users") },

	"incidents":       requestsText(types.ProjectRequestIncident, "incident", "incidents"),
	"privacyRequests": requestsText(types.ProjectRequestPrivacy, "privacy request", "privacy requests"),
	"complaints":      complaintsText,
	"breaches":        breachesText,
	"reviews":         requestsText(types.ProjectRequestReview, "review", "reviews"),
	"tasks":           requestsText(types.ProjectRequestTask, "task", "tasks"),
	"incident": func(f *Facts) string {
		if f.Incident == nil {
			return ""
		}
		return f.Incident.Ref() + " · " + f.Incident.Title
	},
	"incident.raisedAt": func(f *Facts) string {
		if f.Incident == nil {
			return ""
		}
		return day(f.Incident.CreatedAt)
	},
	"incident.resolution": func(f *Facts) string {
		if f.Incident == nil {
			return ""
		}
		return f.Incident.Meta.Resolution
	},

	"activity": activityText,
	// The report's own regime, or another by its key ("submissions.eu_ai_act").
	"submissions": func(f *Facts) string { return submissionsText(f, f.Regime) },
}

func init() {
	for _, p := range types.AiSystemProhibOptions {
		if p != "none" {
			sources["aiSystem.prohibited."+p] = classification(prohibitedText(p))
		}
	}
	for key := range regimes {
		sources["submissions."+key] = func(f *Facts) string { return submissionsText(f, key) }
	}
}

// The AI system sources.

func aiSystem(read func(*types.ProjectAiSystem) string) source {
	return func(f *Facts) string {
		if f.AiSystem == nil {
			return ""
		}
		return read(f.AiSystem)
	}
}

func classification(read func(*types.ProjectAiSystemClassification) string) source {
	return aiSystem(func(s *types.ProjectAiSystem) string {
		if s.Meta.Classification == nil {
			return ""
		}
		return read(s.Meta.Classification)
	})
}

func oversight(read func(*types.ProjectAiSystemOversight) string) source {
	return aiSystem(func(s *types.ProjectAiSystem) string {
		if s.Meta.Oversight == nil {
			return ""
		}
		return read(s.Meta.Oversight)
	})
}

func transparency(read func(*types.ProjectAiSystemTransparency) string) source {
	return aiSystem(func(s *types.ProjectAiSystem) string {
		if s.Meta.Transparency == nil {
			return ""
		}
		return read(s.Meta.Transparency)
	})
}

var riskClassWords = map[string]string{
	types.AiSystemOutOfScope: "Out of scope of the Act",
	types.AiSystemProhibited: "Prohibited (Art. 5)",
	types.AiSystemHigh:       "High-risk",
	types.AiSystemNotHigh:    "Not high-risk under the Art. 6(3) derogation",
	types.AiSystemLimited:    "Limited risk (Art. 50)",
	types.AiSystemMinimal:    "Minimal risk",
}

func riskClassText(s *types.ProjectAiSystem) string {
	rc := s.RiskClass
	if rc == "" {
		rc = s.Meta.Classification.RiskClass()
	}
	return riskClassWords[rc]
}

func aiSystemVersion(f *Facts) string {
	if f.AiSystem == nil || f.Version == nil {
		return ""
	}
	return fmt.Sprintf("%s on %s (%s)", firstSet(f.AiSystem.Meta.Short, f.AiSystem.Handle), VersionName(f.Version), f.Version.Status)
}

var annex3Words = map[string]string{
	"1": "biometrics",
	"2": "critical infrastructure",
	"3": "education and vocational training",
	"4": "employment, workers' management and access to self-employment",
	"5": "access to essential private and public services and benefits",
	"6": "law enforcement",
	"7": "migration, asylum and border control",
	"8": "administration of justice and democratic processes",
}

func annex3Text(c *types.ProjectAiSystemClassification) string {
	switch {
	case c.Annex1 == "yes":
		return "Annex I applies: the system is a safety component of, or is, a product under Union harmonisation law (Art. 6(1))"
	case c.Annex3 == "none":
		return "No Annex III point is engaged"
	case annex3Words[c.Annex3] != "":
		return fmt.Sprintf("Annex III point %s — %s", c.Annex3, annex3Words[c.Annex3])
	}
	return ""
}

func profilingText(c *types.ProjectAiSystemClassification) string {
	switch c.Profiling {
	case "yes":
		return "Yes — the system profiles natural persons, so the Art. 6(3) derogation is not available"
	case "no":
		return "No — the system does not profile natural persons"
	}
	return ""
}

var roleWords = map[string]string{
	"provider": "Provider",
	"deployer": "Deployer",
	"both":     "Provider and deployer",
}

var transpWords = map[string]string{
	"1": "interacts directly with people (Art. 50(1))",
	"2": "generates synthetic audio, image, video or text (Art. 50(2))",
	"3": "recognises emotions or categorises people biometrically (Art. 50(3))",
	"4": "generates or manipulates deep fakes or public-interest text (Art. 50(4))",
}

func transpText(c *types.ProjectAiSystemClassification) string {
	if slices.Contains(c.Transp, "none") {
		return "None of the Art. 50 uses applies"
	}
	var uses []string
	for _, k := range []string{"1", "2", "3", "4"} {
		if slices.Contains(c.Transp, k) {
			uses = append(uses, transpWords[k])
		}
	}
	if len(uses) == 0 {
		return ""
	}
	return "The system " + listText(uses, 0)
}

var prohibitedWords = map[string]string{
	"a":  "subliminal, manipulative or deceptive techniques",
	"b":  "exploiting vulnerabilities of age, disability or social or economic situation",
	"ba": "generating realistic intimate or sexually explicit images, video or audio of an identifiable person without consent",
	"bb": "generating or manipulating child sexual abuse material",
	"c":  "social scoring",
	"d":  "predicting criminal offending from profiling alone",
	"e":  "untargeted scraping of facial images",
	"f":  "emotion inference in the workplace or education, other than for medical or safety reasons",
	"g":  "biometric categorisation inferring race, opinions, union membership, beliefs, sex life or orientation",
	"h":  "real-time remote biometric identification in public spaces for law enforcement",
}

// prohibitedText answers whether Art. 5(1) point p is engaged, from the
// classification's screening of every point.
func prohibitedText(p string) func(*types.ProjectAiSystemClassification) string {
	return func(c *types.ProjectAiSystemClassification) string {
		ref := fmt.Sprintf("Art. 5(1)(%s), %s", p, prohibitedWords[p])
		switch {
		case len(c.Prohib) == 0:
			return ""
		case slices.Contains(c.Prohib, p):
			return "Engaged — the classification selected " + ref
		case slices.Contains(c.Prohib, "none"):
			return "Not engaged — the classification found no Art. 5 practice"
		}
		return "Not engaged — the classification did not select " + ref
	}
}

func oversightText(o *types.ProjectAiSystemOversight) string {
	return labelled(
		"Measures", o.Measures,
		"Who oversees", o.Who,
		"Competence", o.Competence,
		"Interpreting the output", o.Interpret,
		"Stopping the system", o.Stop,
		"Overriding the output", o.Override,
		"Automation bias", o.Bias,
		"Two-person check", o.TwoPerson,
	)
}

// The registers.

// scenariosOf are f's risk scenarios about its AI system, all when it names
// none.
func scenariosOf(f *Facts) []*types.ProjectFriaScenario {
	if f.AiSystem == nil {
		return f.Scenarios
	}
	var out []*types.ProjectFriaScenario
	for _, s := range f.Scenarios {
		if s.AiSystemID == 0 || s.AiSystemID == f.AiSystem.ID {
			out = append(out, s)
		}
	}
	return out
}

func scenariosText(f *Facts) string {
	ss := scenariosOf(f)
	names := make([]string, 0, len(ss))
	for _, s := range ss {
		names = append(names, joinNonEmpty(" ", s.Title, paren(s.Severity)))
	}
	return countedList(names, "risk scenario", "risk scenarios")
}

func scenarioTerms(read func(types.ProjectFriaScenarioMeta) []string) source {
	return func(f *Facts) string {
		var terms []string
		for _, s := range scenariosOf(f) {
			for _, t := range read(s.Meta) {
				if w := words(t); w != "" && !slices.Contains(terms, w) {
					terms = append(terms, w)
				}
			}
		}
		return sentence(listText(terms, 0))
	}
}

func policiesText(pp []*types.ProjectPolicy) string {
	names := make([]string, 0, len(pp))
	for _, p := range pp {
		names = append(names, joinNonEmpty(" ", p.Title, paren(joinNonEmpty(", ", versionOf(p.Version), p.Status))))
	}
	return countedList(names, "policy", "policies")
}

func acceptableUseText(f *Facts) string {
	var pp []*types.ProjectPolicy
	for _, p := range f.Policies {
		if p.Category == "use-conduct" {
			pp = append(pp, p)
		}
	}
	return policiesText(pp)
}

func monitoringText(f *Facts) string {
	names := make([]string, 0, len(f.MonitoringRules))
	for _, r := range f.MonitoringRules {
		names = append(names, joinNonEmpty(" ", r.Name, paren(r.Status)))
	}
	return countedList(names, "monitoring rule", "monitoring rules")
}

func dataGovernanceText(f *Facts) string {
	data := make([]string, 0, len(f.SensitiveData))
	for _, d := range f.SensitiveData {
		data = append(data, joinNonEmpty(" ", d.Name, paren(joinNonEmpty(", ", d.Category, d.Level))))
	}
	know := make([]string, 0, len(f.Knowledge))
	for _, k := range f.Knowledge {
		know = append(know, joinNonEmpty(" ", k.Name, paren(k.IntendedUse)))
	}
	return joinNonEmpty(". ",
		countedList(data, "sensitive data entry", "sensitive data entries"),
		countedList(know, "knowledge register", "knowledge registers"),
	)
}

func dpiaText(f *Facts) string {
	out := make([]string, 0, len(f.Dpias))
	for _, d := range f.Dpias {
		out = append(out, joinNonEmpty(" — ", d.Name, labelled("basis", d.Basis, "result", d.Result)))
	}
	return countedList(out, "DPIA", "DPIAs")
}

func changeLogText(f *Facts) string {
	out := make([]string, 0, len(f.Versions))
	for _, v := range f.Versions {
		out = append(out, fmt.Sprintf("%s %s, opened %s", VersionName(v), v.Status, day(v.CreatedAt)))
	}
	return strings.Join(out, "; ")
}

func publishText(f *Facts) string {
	if f.Version == nil {
		return ""
	}
	return fmt.Sprintf("%s is %s", VersionName(f.Version), f.Version.Status)
}

func named(read func(*Facts) []Named, one, many string) source {
	return func(f *Facts) string {
		nn := read(f)
		out := make([]string, 0, len(nn))
		for _, n := range nn {
			out = append(out, joinNonEmpty(" ", n.Name, paren(n.Kind)))
		}
		return countedList(out, one, many)
	}
}

// requestsText is the requests of type kind about f's AI system, all when it
// names none.
func requestsText(kind, one, many string) source {
	return func(f *Facts) string {
		var (
			refs     []string
			resolved int
		)
		for _, r := range f.Requests {
			if r.Type != kind || (f.AiSystem != nil && r.AiSystemID != 0 && r.AiSystemID != f.AiSystem.ID) {
				continue
			}
			refs = append(refs, r.Ref()+" "+r.Title)
			if r.Status == types.ProjectRequestStatusResolved || r.Status == types.ProjectRequestStatusClosed {
				resolved++
			}
		}
		if len(refs) == 0 {
			return ""
		}
		return fmt.Sprintf("%s, %d resolved: %s", countText(len(refs), one, many), resolved, listText(refs, maxListed))
	}
}

// complaintsText is the chain's data protection complaints, with how many
// were acknowledged within the 30 days UK DPA 2018 s.164A allows.
func complaintsText(f *Facts) string {
	var refs []string
	inTime := 0
	for _, r := range f.Requests {
		if r.Type != types.ProjectRequestPrivacy || r.Meta.Fields["privacy_request_type"] != "complaint" {
			continue
		}
		refs = append(refs, r.Ref()+" "+r.Title)
		if r.RespondedAt != nil && !r.RespondedAt.After(r.AwareAt().Add(time.Duration(types.ComplaintAckMins)*time.Minute)) {
			inTime++
		}
	}
	if len(refs) == 0 {
		return ""
	}
	return fmt.Sprintf("%s, %d acknowledged within 30 days: %s", countText(len(refs), "complaint", "complaints"), inTime, listText(refs, maxListed))
}

// breachesText is the chain's breach assessments, each with whether it had to
// be notified under Art. 33.
func breachesText(f *Facts) string {
	var refs []string
	notified := 0
	for _, r := range f.Requests {
		if !r.IsBreachAssessment() {
			continue
		}
		refs = append(refs, r.Ref()+" "+r.Title)
		if r.Meta.Fields[types.BreachNotificationField] == "yes" {
			notified++
		}
	}
	if len(refs) == 0 {
		return ""
	}
	return fmt.Sprintf("%s, %d notifiable: %s", countText(len(refs), "breach", "breaches"), notified, listText(refs, maxListed))
}

func activityText(f *Facts) string {
	a := f.Activity
	if a.Events == 0 {
		return ""
	}
	out := countText(a.Events, "event", "events") + " in the event log"
	if a.From != nil && a.To != nil {
		out += fmt.Sprintf(" from %s to %s", day(*a.From), day(*a.To))
	}
	return out
}

func submissionsText(f *Facts, regime string) string {
	r, ok := regimes[regime]
	if !ok {
		return ""
	}
	by := map[string]int{}
	n := 0
	for _, s := range f.Submissions {
		if s.Regime == regime {
			by[s.Status]++
			n++
		}
	}
	if n == 0 {
		return ""
	}
	var parts []string
	for _, st := range types.SubmissionStatuses {
		if by[st] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", by[st], strings.ToLower(r.StatusWords[st])))
		}
	}
	return countText(n, "submission", "submissions") + ": " + listText(parts, 0)
}

// Wording.

// maxListed is how many names a list shows before "and n more".
const maxListed = 8

// VersionName is how the console names version p: the root is v1.
func VersionName(p *types.Project) string { return fmt.Sprintf("v%d", p.Revision+1) }

func versionOf(v string) string {
	if v == "" {
		return ""
	}
	return "v" + strings.TrimPrefix(v, "v")
}

func day(t time.Time) string { return t.Format("2 Jan 2006") }

func paren(s string) string {
	if s == "" {
		return ""
	}
	return "(" + s + ")"
}

func countText(n int, one, many string) string {
	if n == 0 {
		return ""
	}
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// countedList is "3 policies: A, B and C", empty for none.
func countedList(names []string, one, many string) string {
	if len(names) == 0 {
		return ""
	}
	return countText(len(names), one, many) + ": " + listText(names, maxListed)
}

// listText is "A, B and C", the first max of them and "n more" when max is
// set.
func listText(items []string, max int) string {
	if max > 0 && len(items) > max {
		items = append(items[:max:max], fmt.Sprintf("%d more", len(items)-max))
	}
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// firstSet is the first of ss with text.
func firstSet(ss ...string) string {
	for _, s := range ss {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}
	return ""
}

func joinNonEmpty(sep string, ss ...string) string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, sep)
}

// labelled is "Label: value. Label: value." over the pairs with a value.
func labelled(pairs ...string) string {
	var out []string
	for i := 0; i+1 < len(pairs); i += 2 {
		if v := strings.TrimSpace(pairs[i+1]); v != "" {
			out = append(out, pairs[i]+": "+strings.TrimSuffix(v, "."))
		}
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, ". ") + "."
}

func sentence(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// words spells a taxonomy key ("equalityBeforeTheLaw") as words ("equality
// before the law").
func words(key string) string {
	var b strings.Builder
	for i, r := range key {
		switch {
		case r == '_' || r == '-':
			b.WriteRune(' ')
		case unicode.IsUpper(r) && i > 0:
			b.WriteRune(' ')
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
