package runtime

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func eventNames(ee []LiveEvent) []string {
	out := make([]string, len(ee))
	for i, e := range ee {
		out[i] = e.Event
	}
	return out
}

// A screen that joins a run late sees it from its first event, then the rest
// as it happens, and stops when the run ends.
func TestLiveRuns_FollowerJoiningLateGetsEverything(t *testing.T) {
	runs := NewLiveRuns()
	run, err := runs.Begin(1, 2, 0, func() {})
	require.NoError(t, err)
	runs.Bind(run, 7)
	run.Publish("conversation", nil)
	run.Publish("delta", "a")

	got := make(chan []LiveEvent)
	go func() {
		var seen []LiveEvent
		run.Follow(context.Background(), func(e LiveEvent) { seen = append(seen, e) })
		got <- seen
	}()

	run.Publish("delta", "b")
	run.Publish("done", nil)
	runs.Finish(run)

	select {
	case seen := <-got:
		assert.Equal(t, []string{"conversation", "delta", "delta", "done"}, eventNames(seen))
	case <-time.After(time.Second):
		t.Fatal("the follower never saw the run end")
	}
}

// A follower going away leaves the run running.
func TestLiveRuns_FollowerLeavingDoesNotEndTheRun(t *testing.T) {
	runs := NewLiveRuns()
	cancelled := false
	run, _ := runs.Begin(1, 2, 7, func() { cancelled = true })

	ctx, leave := context.WithCancel(context.Background())
	leave()
	run.Follow(ctx, func(LiveEvent) {})

	assert.False(t, cancelled)
	assert.NotNil(t, runs.Find(7, 1), "still listed")
}

// A conversation runs one run at a time; once it ends another may start.
func TestLiveRuns_OneRunPerConversation(t *testing.T) {
	runs := NewLiveRuns()
	first, err := runs.Begin(1, 2, 7, func() {})
	require.NoError(t, err)

	_, err = runs.Begin(1, 2, 7, func() {})
	assert.ErrorIs(t, err, ErrConversationBusy)

	runs.Finish(first)
	_, err = runs.Begin(1, 2, 7, func() {})
	assert.NoError(t, err)
}

// Only the person who started a run finds, lists or stops it.
func TestLiveRuns_OnlyTheStarterSeesAndStops(t *testing.T) {
	runs := NewLiveRuns()
	ctx, cancel := context.WithCancel(context.Background())
	_, _ = runs.Begin(1, 2, 7, cancel)
	_, _ = runs.Begin(3, 2, 8, func() {})

	assert.Nil(t, runs.Find(7, 3))
	assert.False(t, runs.Stop(7, 3))
	assert.NoError(t, ctx.Err(), "someone else's stop does nothing")

	mine := runs.Running(1)
	require.Len(t, mine, 1)
	assert.Equal(t, uint64(7), mine[0].ConversationID)

	assert.True(t, runs.Stop(7, 1))
	assert.Error(t, ctx.Err(), "the starter's stop cancels the run")
	assert.True(t, runs.Find(7, 1).Stopped())
}

// The person's screens hear a run start once it has a conversation, and end.
func TestLiveRuns_TellsStartAndFinish(t *testing.T) {
	runs := NewLiveRuns()
	var heard []string
	runs.OnChange = func(userID uint64, run LiveRunInfo, state string) {
		heard = append(heard, state)
		assert.Equal(t, uint64(1), userID)
		assert.Equal(t, uint64(7), run.ConversationID)
	}

	run, _ := runs.Begin(1, 2, 0, func() {})
	assert.Empty(t, heard, "nothing to tell before it has a conversation")
	runs.Bind(run, 7)
	runs.Finish(run)

	assert.Equal(t, []string{"started", "finished"}, heard)
	assert.Empty(t, runs.Running(1))
}
