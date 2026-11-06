package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func classOf(r ProjectRequest) []string {
	return []string{r.Meta.Impact, r.Meta.Urgency, r.Priority}
}

func TestPriorityMatrix(t *testing.T) {
	m := DefaultPriorityMatrix
	require.Equal(t, "critical", m.Priority("high", "high"))
	require.Equal(t, "high", m.Priority("medium", "high"))
	require.Equal(t, "low", m.Priority("low", "low"))
	require.Empty(t, m.Priority("huge", "high"))

	require.True(t, m.Valid())
	require.False(t, PriorityMatrix{{0, 2, 3}, {2, 3, 4}, {3, 4, 4}}.Valid())
	require.False(t, PriorityMatrix{{1, 2, 3}, {2, 3, 5}, {3, 4, 4}}.Valid())

	for _, p := range ProjectRequestPriorities {
		i, u, ok := m.ClassFor(p)
		require.True(t, ok, p)
		require.Equal(t, p, m.Priority(i, u), p)
	}

	// A table where high × medium is P1: high is found in the next cell that gives it.
	steep := PriorityMatrix{{1, 1, 2}, {2, 3, 4}, {3, 4, 4}}
	i, u, ok := steep.ClassFor("high")
	require.True(t, ok)
	require.Equal(t, []string{"high", "low"}, []string{i, u})
	_, _, ok = PriorityMatrix{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}.ClassFor("low")
	require.False(t, ok, "no cell gives it")
}

func TestLegacyClass(t *testing.T) {
	for _, c := range []struct {
		name           string
		fields         map[string]string
		priority, want string
	}{
		{"both fields", map[string]string{"impact": "widespread", "urgency": "low"}, "low", "high low"},
		{"no fields: the pair the priority stands for", nil, "high", "high medium"},
		{"impact only: the urgency that keeps the priority", map[string]string{"impact": "multiple_users"}, "high", "medium high"},
		{"impact only: the nearest when none keeps it", map[string]string{"impact": "single_user"}, "critical", "low high"},
		{"no user impact is low", map[string]string{"impact": "no_user_impact"}, "low", "low medium"},
		{"urgency only: the impact that keeps the priority", map[string]string{"urgency": "low"}, "medium", "high low"},
	} {
		i, u := LegacyClass(c.fields, c.priority)
		require.Equal(t, c.want, i+" "+u, c.name)
	}
}

func TestProjectRequest_Classify(t *testing.T) {
	m := DefaultPriorityMatrix

	t.Run("a new request", func(t *testing.T) {
		r := ProjectRequest{Meta: ProjectRequestMeta{Impact: "medium", Urgency: "high"}, Priority: "low"}
		r.Classify(nil, m)
		require.Equal(t, []string{"medium", "high", "high"}, classOf(r), "the priority is what impact and urgency give")

		r = ProjectRequest{Priority: "critical"}
		r.Classify(nil, m)
		require.Equal(t, []string{"high", "high", "critical"}, classOf(r), "a priority alone gets the pair that gives it")

		r = ProjectRequest{}
		r.Classify(nil, m)
		require.Equal(t, []string{"medium", "medium", "medium"}, classOf(r))

		r = ProjectRequest{Meta: ProjectRequestMeta{Urgency: "high"}}
		r.Classify(nil, m)
		require.Equal(t, []string{"medium", "high", "high"}, classOf(r), "a missing level is medium")

		r = ProjectRequest{Meta: ProjectRequestMeta{Fields: map[string]string{"impact": "widespread", "urgency": "high", "severity": "major"}}}
		r.Classify(nil, m)
		require.Equal(t, []string{"high", "high", "critical"}, classOf(r), "an incident's impact and urgency fields")
		require.Equal(t, map[string]string{"severity": "major"}, r.Meta.Fields, "leave its fields")

		r = ProjectRequest{Meta: ProjectRequestMeta{Fields: map[string]string{"impact": "huge"}}}
		r.Classify(nil, m)
		require.Equal(t, "huge", r.Meta.Fields["impact"], "a value that is no impact stays, to be refused")

		r = ProjectRequest{Priority: "urgent"}
		r.Classify(nil, m)
		require.Equal(t, "urgent", r.Priority, "a priority that is none stays, to be refused")
	})

	t.Run("a saved request", func(t *testing.T) {
		old := &ProjectRequest{Meta: ProjectRequestMeta{Impact: "medium", Urgency: "medium"}, Priority: "medium"}

		r := ProjectRequest{Meta: ProjectRequestMeta{Impact: "high", Urgency: "medium"}, Priority: "medium"}
		r.Classify(old, m)
		require.Equal(t, []string{"high", "medium", "high"}, classOf(r), "a new impact gives a new priority")

		r = ProjectRequest{Meta: ProjectRequestMeta{Impact: "medium", Urgency: "medium"}, Priority: "critical"}
		r.Classify(old, m)
		require.Equal(t, []string{"high", "high", "critical"}, classOf(r), "a priority alone gets the pair that gives it")

		r = ProjectRequest{Priority: "medium"}
		r.Classify(old, m)
		require.Equal(t, []string{"medium", "medium", "medium"}, classOf(r), "what is not sent is kept")

		steep := PriorityMatrix{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}
		r = ProjectRequest{Meta: ProjectRequestMeta{Impact: "medium", Urgency: "medium"}, Priority: "medium"}
		r.Classify(old, steep)
		require.Equal(t, "medium", r.Priority, "a changed table leaves the priority it has")

		r = ProjectRequest{Meta: ProjectRequestMeta{Impact: "low", Urgency: "medium"}, Priority: "medium"}
		r.Classify(old, steep)
		require.Equal(t, "critical", r.Priority, "until it is reclassified")

		unclassified := &ProjectRequest{Meta: ProjectRequestMeta{Fields: map[string]string{"impact": "multiple_users"}}, Priority: "high"}
		r = ProjectRequest{Meta: ProjectRequestMeta{Fields: map[string]string{"impact": "multiple_users"}}, Priority: "high"}
		r.Classify(unclassified, m)
		require.Equal(t, []string{"medium", "high", "high"}, classOf(r), "one saved before it had a class keeps its priority")
	})
}

func TestProjectMonitoringRuleAction_Classify(t *testing.T) {
	a := ProjectMonitoringRuleAction{Impact: "low", Urgency: "high", Priority: "critical"}
	a.Classify(DefaultPriorityMatrix)
	require.Equal(t, []string{"low", "high", "medium"}, []string{a.Impact, a.Urgency, a.Priority})

	a = ProjectMonitoringRuleAction{Priority: "high"}
	a.Classify(DefaultPriorityMatrix)
	require.Equal(t, []string{"high", "medium", "high"}, []string{a.Impact, a.Urgency, a.Priority})
}
