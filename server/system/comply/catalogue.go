// Package comply is what a compliance report asks and where a project
// answers it: each regime's catalogue of obligations, and the sources that
// read an answer out of the project's own records.
package comply

import (
	"embed"
	"encoding/json"
	"fmt"

	"github.com/crusttech/human/server/system/types"
)

type (
	// Regime is a body of law a project reports under.
	Regime struct {
		Key string `json:"key"`
		// The console section its submissions are worked in.
		Section string `json:"section"`
		// What its submissions are numbered under ("DRAFT-0003").
		RefPrefix string `json:"refPrefix"`
		// Its name in a report's heading ("EU AI Act").
		Name string `json:"name"`
		// What a report calls each status and its facts under this regime.
		StatusWords map[string]string `json:"statusWords"`
		Labels      Labels            `json:"labels"`
		// Who its obligations answer to, where a regime names one per
		// obligation (the UK's regulators); empty otherwise.
		Regulators  []Regulator   `json:"regulators,omitempty"`
		Obligations []*Obligation `json:"obligations"`
	}

	// Regulator is one body an obligation can answer to.
	Regulator struct {
		// What an obligation names it by ("ICO").
		Key  string `json:"key"`
		Name string `json:"name"`
		// What it oversees, in a line.
		Remit string `json:"remit"`
	}

	// Labels name an obligation's facts in a report.
	Labels struct {
		Recipient string `json:"recipient"`
		Channel   string `json:"channel"`
		Cadence   string `json:"cadence"`
		Due       string `json:"due"`
	}

	// Obligation is one report a regime can require, with the sections and
	// rows it asks for.
	Obligation struct {
		Key  string `json:"key"`
		Icon string `json:"icon"`
		// Hex colour of its icon tile.
		Color string `json:"color"`
		Name  string `json:"name"`
		// The provisions it answers ("Art. 11 · Annex IV").
		Art string `json:"art"`
		// Who owes it: Provider, Deployer, or both.
		Role string `json:"role"`
		// The risk tier it applies at.
		Risk string `json:"risk"`
		// The principle it serves and the regulator that would ask for it,
		// with what brings a project in scope; the UK's only.
		Principle string `json:"principle,omitempty"`
		Regulator string `json:"regulator,omitempty"`
		Trigger   string `json:"trigger,omitempty"`
		Channel   string `json:"channel"`
		Recipient string `json:"recipient"`
		Cadence   string `json:"cadence"`
		Blurb     string `json:"blurb"`

		Sections []Section `json:"sections"`

		// Renamed are the rows that moved or were reworded, so a regenerated
		// report keeps the answers written against their old place.
		Renamed []Rename `json:"renamed,omitempty"`
	}

	// Rename is a row's place before and after it moved or was reworded.
	Rename struct {
		From RowPlace `json:"from"`
		To   RowPlace `json:"to"`
	}

	// RowPlace is a row by its section title and requirement.
	RowPlace struct {
		Section     string `json:"section"`
		Requirement string `json:"requirement"`
	}

	Section struct {
		Title    string `json:"title"`
		LegalRef string `json:"legalRef"`
		Rows     []Row  `json:"rows"`
	}

	// Row is one requirement and where a project answers it.
	Row struct {
		Requirement string `json:"requirement"`
		// The console place that answers it; empty when nothing can.
		Where string `json:"where,omitempty"`
		Area  string `json:"area,omitempty"`
		// The source that reads the answer; empty when only a person can
		// give it.
		Source string `json:"source,omitempty"`
		// What an answer looks like, for the person writing one.
		Example string `json:"example,omitempty"`
	}
)

//go:embed catalogue/*.json
var catalogues embed.FS

var regimes = map[string]*Regime{
	types.ComplyRegimeEuAiAct: {
		Key: types.ComplyRegimeEuAiAct, Section: types.ComplyRegimes[types.ComplyRegimeEuAiAct], RefPrefix: "DRAFT",
		Name: "EU AI Act",
		StatusWords: map[string]string{
			types.SubmissionAuto: "Auto-drafted", types.SubmissionDraft: "Draft", types.SubmissionReview: "In review",
			types.SubmissionSubmitted: "Submitted", types.SubmissionAck: "Acknowledged", types.SubmissionOverdue: "Overdue",
		},
		Labels: Labels{Recipient: "Addressed to", Channel: "Channel", Cadence: "Reporting cadence", Due: "Deadline"},
	},
	types.ComplyRegimeIso42001: {
		Key: types.ComplyRegimeIso42001, Section: types.ComplyRegimes[types.ComplyRegimeIso42001], RefPrefix: "AIMS",
		Name: "ISO/IEC 42001",
		StatusWords: map[string]string{
			types.SubmissionAuto: "Auto-drafted", types.SubmissionDraft: "Draft", types.SubmissionReview: "In review",
			types.SubmissionSubmitted: "Approved", types.SubmissionAck: "Audited", types.SubmissionOverdue: "Overdue",
		},
		Labels: Labels{Recipient: "Retained for", Channel: "Held as", Cadence: "Review cadence", Due: "Next due"},
	},
	types.ComplyRegimeGdpr: {
		Key: types.ComplyRegimeGdpr, Section: types.ComplyRegimes[types.ComplyRegimeGdpr], RefPrefix: "GDPR",
		Name: "GDPR",
		StatusWords: map[string]string{
			types.SubmissionAuto: "Auto-drafted", types.SubmissionDraft: "Draft", types.SubmissionReview: "In review",
			types.SubmissionSubmitted: "Filed", types.SubmissionAck: "Closed", types.SubmissionOverdue: "Overdue",
		},
		Labels: Labels{Recipient: "Addressed to", Channel: "Held as", Cadence: "Review cadence", Due: "Deadline"},
	},
	types.ComplyRegimeUk: {
		Key: types.ComplyRegimeUk, Section: types.ComplyRegimes[types.ComplyRegimeUk], RefPrefix: "UK",
		Name: "United Kingdom",
		StatusWords: map[string]string{
			types.SubmissionAuto: "Auto-drafted", types.SubmissionDraft: "Draft", types.SubmissionReview: "In review",
			types.SubmissionSubmitted: "Evidenced", types.SubmissionAck: "Assured", types.SubmissionOverdue: "Overdue",
		},
		Labels: Labels{Recipient: "Answers to", Channel: "Held as", Cadence: "Review cadence", Due: "Next due"},
		Regulators: []Regulator{
			{"ICO", "Information Commissioner’s Office", "Personal data anywhere in training, prompts, retrieval, outputs or monitoring; automated decisions with legal or similarly significant effects."},
			{"EHRC", "Equality and Human Rights Commission, courts and tribunals", "Recruitment, workplace, credit, insurance, pricing or eligibility decisions that touch a protected characteristic."},
			{"FCA/PRA", "Financial Conduct Authority and Prudential Regulation Authority", "AI used in regulated financial services — Consumer Duty, operational resilience, outsourcing, model risk and record-keeping."},
			{"CMA, Trading Standards", "Competition and Markets Authority and Trading Standards", "Consumer-facing AI, personalisation, recommendations, claims and pricing — no misleading claims or unfair outcomes."},
			{"Ofcom", "Office of Communications", "Online platforms, user-generated content, recommender systems and harmful-content risk under the Online Safety Act."},
			{"MHRA", "Medicines and Healthcare products Regulatory Agency", "Medical, diagnostic or clinical decision-support function — software as a medical device."},
			{"Product/safety authority", "Office for Product Safety and Standards (OPSS) for product safety; HSE for workplace health and safety", "Product and physical-system safety, sector safety, health-and-safety and negligence duties."},
			{"Public authority / ICO", "Commissioning public authority with the ICO", "Public-sector deployment — public-law duties, equality and data protection, procurement and central-government AI controls."},
			{"Cross-regulator", "Whichever regulator opens the file first", "Governance evidence every UK regulator asks for before anything else: who is accountable, what is deployed, what the risks are."},
		},
	},
}

func init() {
	for key, r := range regimes {
		raw, err := catalogues.ReadFile("catalogue/" + key + ".json")
		if err != nil {
			panic(fmt.Errorf("comply: %s has no catalogue: %w", key, err))
		}
		if err = json.Unmarshal(raw, &r.Obligations); err != nil {
			panic(fmt.Errorf("comply: %s catalogue: %w", key, err))
		}
	}
}

// Lookup is the regime under key.
func Lookup(key string) (*Regime, bool) {
	r, ok := regimes[key]
	return r, ok
}

// Obligation is the regime's obligation under key.
func (r *Regime) Obligation(key string) (*Obligation, bool) {
	for _, o := range r.Obligations {
		if o.Key == key {
			return o, true
		}
	}
	return nil, false
}

// Rows counts the obligation's rows, and those a source can answer.
func (o *Obligation) Rows() (total, sourced int) {
	for _, s := range o.Sections {
		for _, r := range s.Rows {
			total++
			if r.Source != "" {
				sourced++
			}
		}
	}
	return
}

// Generate is the obligation's report as f answers it: each sourced row read
// from the project, each other row left for a person. A row whose area reads
// refuses is left for a person too; nil reads every area.
func (o *Obligation) Generate(f *Facts, reads func(area string) bool) []types.ProjectSubmissionSection {
	out := make([]types.ProjectSubmissionSection, 0, len(o.Sections))
	for _, s := range o.Sections {
		sec := types.ProjectSubmissionSection{Title: s.Title, LegalRef: s.LegalRef, Rows: make([]types.ProjectSubmissionRow, 0, len(s.Rows))}
		for _, r := range s.Rows {
			row := types.ProjectSubmissionRow{Requirement: r.Requirement, Where: r.Where, Area: r.Area}
			if reads == nil || reads(r.Area) {
				row.Sourced = Resolve(r.Source, f)
			}
			sec.Rows = append(sec.Rows, row)
		}
		out = append(out, sec)
	}
	return out
}

// Carry moves what people wrote and accepted on prev onto next, row by row:
// a regenerated report keeps every human answer, following the rows o says
// were renamed since. o may be nil.
func Carry(o *Obligation, prev, next []types.ProjectSubmissionSection) {
	type key struct{ section, requirement string }
	moved := map[key]key{}
	if o != nil {
		for _, rn := range o.Renamed {
			moved[key{rn.From.Section, rn.From.Requirement}] = key{rn.To.Section, rn.To.Requirement}
		}
	}
	written := map[key]types.ProjectSubmissionRow{}
	for _, s := range prev {
		for _, r := range s.Rows {
			if r.Written == "" && r.AcceptedAt == nil {
				continue
			}
			k := key{s.Title, r.Requirement}
			if to, ok := moved[k]; ok {
				// An answer already at the new place is its own and stays.
				if _, own := written[to]; !own {
					written[to] = r
				}
				continue
			}
			written[k] = r
		}
	}
	for i := range next {
		for j := range next[i].Rows {
			r := &next[i].Rows[j]
			if w, ok := written[key{next[i].Title, r.Requirement}]; ok {
				r.Written, r.AcceptedBy, r.AcceptedAt = w.Written, w.AcceptedBy, w.AcceptedAt
			}
		}
	}
}
