package agentic

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/promotion"
)

func TestPromotionCompareListsWhatNeedsAttention(t *testing.T) {
	changed := commands.ImportItem{Kind: "module", Handle: "crm/deal", Action: "update", Changes: []commands.ImportChange{{Field: "name", Here: "a", File: "b"}}}
	matched := commands.ImportItem{Kind: "role", Handle: "Reviewers", Action: "update", MatchedByName: true, Ref: "role:9"}
	plan := &promotion.Plan{
		LeftoversCompared: true,
		Items: []commands.ImportItem{
			{Kind: "namespace", Handle: "crm", Action: "update"},
			{Kind: "module", Handle: "crm/account", Action: "update"},
			changed,
			{Kind: "page", Handle: "crm/new", Action: "create"},
			{Kind: "workflow", Handle: "wf", Action: "refuse", Reason: "no"},
			matched,
			{Kind: "project", Handle: "desk", Action: "create"},
			{Kind: "role", Handle: "super-admin", Action: "skip"},
		},
		Refusals:  []string{"r"},
		Leftovers: []string{"module crm/old"},
	}

	c := compareOf(42, plan)
	require.Equal(t, "42", c.SessionID)
	require.Equal(t, map[string]int{"update": 4, "create": 2, "refuse": 1, "skip": 1}, c.Counts)
	require.Equal(t, 2, c.Unchanged, "an update that changes nothing is only counted")
	require.Equal(t, []commands.ImportItem{changed}, c.Changed)
	require.Len(t, c.Created, 1)
	require.Len(t, c.Refused, 1)
	require.Equal(t, []commands.ImportItem{matched}, c.NameMatches, "a match by name is listed whatever it would do")
	require.Len(t, c.Projects, 1)
	require.Equal(t, []string{"module crm/old"}, c.Leftovers)
}

func TestPromotionCompareSaysASelectionIsNotComparedForLeftovers(t *testing.T) {
	c := compareOf(1, &promotion.Plan{LeftoversCompared: true, Leftovers: []string{}})
	require.NotNil(t, c.Leftovers)
	require.Empty(t, c.LeftoversNotCompared)

	c = compareOf(1, &promotion.Plan{Leftovers: []string{}})
	require.Nil(t, c.Leftovers, "no leftovers is not the same as none compared")
	require.Contains(t, c.LeftoversNotCompared, "not compared")
}

func TestPromotionCompareListsLeftoversOfANamespaceChosenWhole(t *testing.T) {
	c := compareOf(1, &promotion.Plan{
		Leftovers:           []string{"module crm/old"},
		LeftoversComparedIn: []string{"crm"},
	})
	require.Equal(t, []string{"module crm/old"}, c.Leftovers)
	require.Contains(t, c.LeftoversNotCompared, "compared only in namespace crm")
	require.Contains(t, c.LeftoversNotCompared, "anywhere else")
}
