package agentic

import (
	"testing"

	"github.com/stretchr/testify/require"

	cmpTypes "github.com/crusttech/human/server/compose/types"
)

func TestKnowledgeQuery(t *testing.T) {
	fields := []*cmpTypes.ModuleField{{Name: "notes"}, {Name: "title"}}

	require.Equal(t,
		"notes LIKE '%kettle%' OR notes LIKE '%14%' OR title LIKE '%kettle%' OR title LIKE '%14%'",
		knowledgeQuery(fields, []string{"kettle", "14"}))

	require.Equal(t, "notes LIKE '%ok%' OR title LIKE '%ok%'",
		knowledgeQuery(fields, []string{"x' OR 1=1 --", "50%", "a_b", `c\d`, "ok"}),
		"a word that would need escaping is left out")

	require.Empty(t, knowledgeQuery(nil, []string{"kettle"}))
}
