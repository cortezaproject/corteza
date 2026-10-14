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
