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
		RefPrefix   string        `json:"refPrefix"`
		Obligations []*Obligation `json:"obligations"`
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
		Risk      string `json:"risk"`
		Channel   string `json:"channel"`
		Recipient string `json:"recipient"`
		Cadence   string `json:"cadence"`
		Blurb     string `json:"blurb"`

		Sections []Section `json:"sections"`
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
	types.ComplyRegimeEuAiAct: {Key: types.ComplyRegimeEuAiAct, Section: types.ComplyRegimes[types.ComplyRegimeEuAiAct], RefPrefix: "DRAFT"},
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
// a regenerated report keeps every human answer.
func Carry(prev, next []types.ProjectSubmissionSection) {
	type key struct{ section, requirement string }
	written := map[key]types.ProjectSubmissionRow{}
	for _, s := range prev {
		for _, r := range s.Rows {
			if r.Written != "" || r.AcceptedAt != nil {
				written[key{s.Title, r.Requirement}] = r
			}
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
