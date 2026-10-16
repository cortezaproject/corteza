package types

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// The cases are shared with the webapp's copy of the rules, so the two cannot
// reach different results for the same answers.
func TestProjectDpiaClassification_Result(t *testing.T) {
	raw, err := os.ReadFile("testdata/dpia_classification_cases.json")
	require.NoError(t, err)

	var cases []struct {
		Name    string                    `json:"name"`
		Answers ProjectDpiaClassification `json:"answers"`
		Result  string                    `json:"result"`
	}
	require.NoError(t, json.Unmarshal(raw, &cases))
	require.NotEmpty(t, cases)

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			answers := c.Answers
			require.True(t, answers.Valid())
			require.Equal(t, c.Result, answers.Result())
		})
	}

	var none *ProjectDpiaClassification
	require.Equal(t, "", none.Result())
	require.True(t, none.Valid())
}

func TestProjectDpiaClassification_Valid(t *testing.T) {
	for name, c := range map[string]ProjectDpiaClassification{
		"category":  {PdCats: []string{"health"}},
		"case":      {Mand: []string{"d"}},
		"list":      {List: "maybe"},
		"criterion": {Crit: []string{"10"}},
		"exemption": {Exempt: "consent"},
	} {
		require.False(t, c.Valid(), name)
	}
}
