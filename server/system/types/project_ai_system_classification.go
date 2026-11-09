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

// The answers each classification question takes, as the console offers them.
var (
	AiSystemYesNoOptions  = []string{"yes", "no"}
	AiSystemProhibOptions = []string{"a", "b", "ba", "bb", "c", "d", "e", "f", "g", "h", "none"}
	AiSystemAnnex3Options = []string{"1", "2", "3", "4", "5", "6", "7", "8", "none"}
	AiSystemDerogOptions  = []string{"a", "b", "c", "d", "none"}
	AiSystemTranspOptions = []string{"1", "2", "3", "4", "none"}
	AiSystemRoleOptions   = []string{"provider", "deployer", "both"}
)

// AiSystemRiskClasses are the values a risk class may hold.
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

// classificationQuestion is one classification question by its answer key:
// whether it still applies to the answers and whether it is answered.
type classificationQuestion struct {
	key               string
	applies, answered bool
}

// questions are the classification questions in the order the console asks
// them. A question stops applying once an earlier answer settles it: outside
// the Act, a prohibited practice, or already high-risk under Annex I.
func (c *ProjectAiSystemClassification) questions() []classificationQuestion {
	out := c.AI == "no" || c.Excl == "yes"
	prohib := picksBeyondNone(c.Prohib)
	hrPath := !out && !prohib
	annex3 := c.Annex3 != "" && c.Annex3 != "none"

	return []classificationQuestion{
		{"ai", true, c.AI != ""},
		{"excl", c.AI != "no", c.Excl != ""},
		{"prohib", !out, len(c.Prohib) > 0},
		{"annex1", hrPath, c.Annex1 != ""},
		{"annex3", hrPath && c.Annex1 != "yes", c.Annex3 != ""},
		{"profiling", hrPath && c.Annex1 != "yes" && annex3, c.Profiling != ""},
		{"derog", hrPath && c.Annex1 != "yes" && annex3 && c.Profiling != "yes", c.Derog != ""},
		{"transp", !out && !prohib, len(c.Transp) > 0},
		{"role", !out, c.Role != ""},
	}
}

// steps reports how many classification questions still apply to these
// answers and how many of those are answered.
func (c *ProjectAiSystemClassification) steps() (live, done int) {
	for _, q := range c.questions() {
		if q.applies {
			live++
			if q.answered {
				done++
			}
		}
	}
	return
}

// Unanswered lists, by answer key, the questions that still apply to these
// answers and have no answer, in the order the console asks them.
func (c *ProjectAiSystemClassification) Unanswered() []string {
	if c == nil {
		c = &ProjectAiSystemClassification{}
	}
	out := []string{}
	for _, q := range c.questions() {
		if q.applies && !q.answered {
			out = append(out, q.key)
		}
	}
	return out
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
