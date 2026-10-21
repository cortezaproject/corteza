package types

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// The cases are shared with the webapp's copy of the rules
// (client/web/unify/src/sections/project/config/aiClassification.test.js),
// so the two cannot reach different results for the same answers.
func TestProjectAiSystemClassification_RiskClass(t *testing.T) {
	raw, err := os.ReadFile("testdata/ai_classification_cases.json")
	require.NoError(t, err)

	var cases []struct {
		Name      string                        `json:"name"`
		Answers   ProjectAiSystemClassification `json:"answers"`
		RiskClass string                        `json:"riskClass"`
	}
	require.NoError(t, json.Unmarshal(raw, &cases))
	require.NotEmpty(t, cases)

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			answers := c.Answers
			require.Equal(t, c.RiskClass, answers.RiskClass())
		})
	}

	var none *ProjectAiSystemClassification
	require.Equal(t, "", none.RiskClass())
}

func TestProjectAiSystemClassification_Unanswered(t *testing.T) {
	cases := []struct {
		name    string
		answers *ProjectAiSystemClassification
		want    []string
	}{
		{"nothing answered", nil,
			[]string{"ai", "excl", "prohib", "annex1", "annex3", "transp", "role"}},
		{"limited before the Annex questions",
			&ProjectAiSystemClassification{AI: "yes", Transp: []string{"1"}, Role: "deployer"},
			[]string{"excl", "prohib", "annex1", "annex3"}},
		{"out of scope settles the rest", &ProjectAiSystemClassification{AI: "no"}, []string{}},
		{"Annex I leaves the Annex III questions",
			&ProjectAiSystemClassification{AI: "yes", Excl: "no", Prohib: []string{"none"}, Annex1: "yes"},
			[]string{"transp", "role"}},
		{"an Annex III area asks about profiling and the derogation",
			&ProjectAiSystemClassification{AI: "yes", Excl: "no", Prohib: []string{"none"}, Annex1: "no", Annex3: "4"},
			[]string{"profiling", "derog", "transp", "role"}},
		{"a prohibited practice leaves only the role",
			&ProjectAiSystemClassification{AI: "yes", Excl: "no", Prohib: []string{"a"}},
			[]string{"role"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, c.answers.Unanswered())
		})
	}
}
