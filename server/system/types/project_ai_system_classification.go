package types

import (
	"encoding/json"
	"slices"
)

// The outcomes of an AI system's EU AI Act classification, stored as its risk
// class. Empty is "not yet classified".
const (
	AiSystemOutOfScope = "out-of-scope"
	AiSystemProhibited = "prohibited"
	AiSystemHigh       = "high"
	AiSystemNotHigh    = "not-high"
	AiSystemLimited    = "limited"
	AiSystemMinimal    = "minimal"
)

// AiSystemRiskClasses are the values a risk class may hold.
// The answers each classification question takes, as the console offers them.
var (
	AiSystemYesNoOptions  = []string{"yes", "no"}
	AiSystemProhibOptions = []string{"a", "b", "c", "d", "e", "f", "g", "h", "none"}
	AiSystemAnnex3Options = []string{"1", "2", "3", "4", "5", "6", "7", "8", "none"}
	AiSystemDerogOptions  = []string{"a", "b", "c", "d", "none"}
	AiSystemTranspOptions = []string{"1", "2", "3", "4", "none"}
	AiSystemRoleOptions   = []string{"provider", "deployer", "both"}
)

var AiSystemRiskClasses = []string{
	"",
	AiSystemOutOfScope,
	AiSystemProhibited,
	AiSystemHigh,
	AiSystemNotHigh,
	AiSystemLimited,
	AiSystemMinimal,
}

// ParseProjectAiSystemClassification reads the answers a request carries as
// JSON.
func ParseProjectAiSystemClassification(ss []string) (p *ProjectAiSystemClassification, err error) {
	p = &ProjectAiSystemClassification{}
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), p)
}

// picksBeyondNone is whether a multi-choice answer holds anything but "none".
func picksBeyondNone(vv []string) bool {
	return slices.ContainsFunc(vv, func(v string) bool { return v != "none" })
}

// steps reports how many classification steps still apply to these answers
// and how many of those are answered. A step stops applying once an earlier
// answer settles it: outside the Act, a prohibited practice, or already
// high-risk under Annex I.
func (c *ProjectAiSystemClassification) steps() (live, done int) {
	out := c.AI == "no" || c.Excl == "yes"
	prohib := picksBeyondNone(c.Prohib)
	hrPath := !out && !prohib
	annex3 := c.Annex3 != "" && c.Annex3 != "none"

	count := func(applies bool, answered bool) {
		if !applies {
			return
		}
		live++
		if answered {
			done++
		}
	}

	count(true, c.AI != "")
	count(c.AI != "no", c.Excl != "")
	count(!out, len(c.Prohib) > 0)
	count(hrPath, c.Annex1 != "")
	count(hrPath && c.Annex1 != "yes", c.Annex3 != "")
	count(hrPath && c.Annex1 != "yes" && annex3, c.Profiling != "")
	count(hrPath && c.Annex1 != "yes" && annex3 && c.Profiling != "yes", c.Derog != "")
	count(!out && !prohib, len(c.Transp) > 0)
	count(!out, c.Role != "")
	return
}

// RiskClass works out the classification the answers reach, the first rule
// that matches deciding; empty while the answers do not yet settle it.
func (c *ProjectAiSystemClassification) RiskClass() string {
	if c == nil {
		return ""
	}

	annex3 := c.Annex3 != "" && c.Annex3 != "none"

	switch {
	case c.AI == "no", c.Excl == "yes":
		return AiSystemOutOfScope
	case picksBeyondNone(c.Prohib):
		return AiSystemProhibited
	case c.Annex1 == "yes":
		return AiSystemHigh
	case annex3 && (c.Profiling == "yes" || c.Derog == "none"):
		return AiSystemHigh
	case annex3 && c.Derog != "":
		return AiSystemNotHigh
	case picksBeyondNone(c.Transp):
		return AiSystemLimited
	}

	if live, done := c.steps(); done == live {
		return AiSystemMinimal
	}
	return ""
}
