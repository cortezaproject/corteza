package types

import (
	"encoding/json"
	"slices"
)

// The outcomes of a DPIA process's GDPR Art. 35 screening, stored as its
// result. Empty is "not yet settled".
const (
	DpiaOutOfScope  = "out-of-scope"
	DpiaExempt      = "exempt"
	DpiaRequired    = "required"
	DpiaRecommended = "recommended"
	DpiaNotRequired = "not-required"
)

// DpiaResults are the values a result may hold.
var DpiaResults = []string{
	"",
	DpiaOutOfScope,
	DpiaExempt,
	DpiaRequired,
	DpiaRecommended,
	DpiaNotRequired,
}

// DpiaLawfulBases are the GDPR Art. 6(1) points a basis may name; empty is
// not yet chosen.
var DpiaLawfulBases = []string{"", "a", "b", "c", "d", "e", "f"}

// The options of each screening step, by the step's key.
var (
	// Categories of personal data processed.
	DpiaPdCatsOptions = []string{"identity", "ids", "location", "financial", "employment", "media", "behaviour", "children", "special", "criminal", "none"}
	// Art. 35(3) cases that always need a DPIA.
	DpiaMandOptions = []string{"a", "b", "c", "none"}
	// Whether the processing is on the supervisory authority's Art. 35(4) list.
	DpiaListOptions = []string{"yes", "no"}
	// The nine criteria of WP29 WP248 rev.01, endorsed by the EDPB.
	DpiaCritOptions = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "none"}
	// Grounds that lift a DPIA that would otherwise be required.
	DpiaExemptOptions = []string{"list5", "law", "similar", "none"}
	// The grounds that still lift a DPIA an Art. 35(3) case or the
	// authority's list requires: a law already assessed (Art. 35(10)) and an
	// assessment already covering similar processing (Art. 35(1)).
	DpiaExemptHardOptions = []string{"law", "similar", "none"}
)

// ParseProjectDpiaClassification reads the answers a request carries as JSON.
func ParseProjectDpiaClassification(ss []string) (p *ProjectDpiaClassification, err error) {
	p = &ProjectDpiaClassification{}
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), p)
}

// Valid is whether every answer is one of its step's options.
func (c *ProjectDpiaClassification) Valid() bool {
	if c == nil {
		return true
	}

	all := func(vv []string, opts []string) bool {
		for _, v := range vv {
			if !slices.Contains(opts, v) {
				return false
			}
		}
		return true
	}
	one := func(v string, opts []string) bool {
		return v == "" || slices.Contains(opts, v)
	}

	return all(c.PdCats, DpiaPdCatsOptions) &&
		all(c.Mand, DpiaMandOptions) &&
		one(c.List, DpiaListOptions) &&
		all(c.Crit, DpiaCritOptions) &&
		one(c.Exempt, DpiaExemptOptions)
}

// screening is what the answers settle: no personal data processed, a DPIA
// always needed (Art. 35(3) or the authority's list), how many WP248 criteria
// apply, whether the criteria require one, whether an exemption lifts it, and
// whether every step that still applies is answered.
func (c *ProjectDpiaClassification) screening() (out, hardReq bool, nCrit int, req, exempt, complete bool) {
	out = len(c.PdCats) > 0 && !picksBeyondNone(c.PdCats)
	hardReq = picksBeyondNone(c.Mand) || c.List == "yes"
	for _, v := range c.Crit {
		if v != "none" {
			nCrit++
		}
	}
	req = hardReq || nCrit >= 2
	exempt = req && c.Exempt != "" && c.Exempt != "none" && (!hardReq || slices.Contains(DpiaExemptHardOptions, c.Exempt))

	// A step stops applying once an earlier answer settles it: no personal
	// data skips the rest, and the exemption is asked only when a DPIA is
	// required.
	complete = len(c.PdCats) > 0
	if !out {
		complete = complete && len(c.Mand) > 0 && c.List != "" && len(c.Crit) > 0
		if req {
			complete = complete && c.Exempt != ""
		}
	}
	return
}

// Result works out the outcome the answers reach, the first rule that
// matches deciding; empty while the answers do not yet settle it.
func (c *ProjectDpiaClassification) Result() string {
	if c == nil {
		return ""
	}

	out, _, nCrit, req, exempt, complete := c.screening()

	switch {
	case out:
		return DpiaOutOfScope
	case exempt:
		return DpiaExempt
	case req:
		return DpiaRequired
	case complete && nCrit == 1:
		return DpiaRecommended
	case complete:
		return DpiaNotRequired
	}
	return ""
}
