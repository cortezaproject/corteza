package codegen

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An action without a title is listed under one spelled from its resource and
// action names; a title in the yaml wins.
func TestActionNormalize_Titles(t *testing.T) {
	d := &actionsDef{
		Resource: "system:project-runtime-enforcement",
		Actions:  []*actionDef{{Action: "searchSensitive"}, {Action: "trigger", Title: "Reply Withheld"}},
	}
	require.NoError(t, actionNormalize(d))
	require.Equal(t, "Project Runtime Enforcement Actions", d.Title)
	require.Equal(t, "Search Sensitive Project Runtime Enforcement", d.Actions[0].Title)
	require.Equal(t, "Reply Withheld", d.Actions[1].Title)

	d = &actionsDef{Resource: "compose:record", Title: "Record Actions"}
	require.NoError(t, actionNormalize(d))
	require.Equal(t, "Record Actions", d.Title)
}
