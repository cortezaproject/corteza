package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScopeSegments(t *testing.T) {
	segs := []ConstructSegment{{Sections: []ConstructSection{{Elements: []SectionElement{
		{Input: SectionElementInput{Argument: "configurationID", Options: []SelectItem{
			{Label: "A's", Value: "1", Scoped: true, ProjectID: 10},
			{Label: "B's", Value: "2", Scoped: true, ProjectID: 20},
			{Label: "global", Value: "3", Scoped: true},
		}}},
		{Input: SectionElementInput{Argument: "method", Options: []SelectItem{{Label: "GET", Value: "GET"}}}},
	}}}}}

	labels := func(ss []ConstructSegment, el int) (out []string) {
		for _, o := range ss[0].Sections[0].Elements[el].Input.Options {
			out = append(out, o.Label)
		}
		return
	}

	require.Equal(t, []string{"A's"}, labels(ScopeSegments(segs, 10), 0), "a project sees only its own")
	require.Equal(t, []string{"global"}, labels(ScopeSegments(segs, 0), 0), "outside projects, only the ones outside projects")
	require.Equal(t, []string{"GET"}, labels(ScopeSegments(segs, 10), 1), "unscoped options stay")
	require.Len(t, segs[0].Sections[0].Elements[0].Input.Options, 3, "the library's own segments are left alone")
}
