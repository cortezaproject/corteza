package runtime

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

// LiveRuns are the agent runs going on in this process, by conversation. A run
// belongs to the person who started it: only they follow it, list it or stop
// it. A run outlives the connection that started it; Stop is what ends it.
type LiveRuns struct {
	mu     sync.Mutex
	byConv map[uint64]*LiveRun
	all    map[*LiveRun]struct{}

	// OnChange hears a run with a conversation start ("started") and end
	// ("finished"), for telling the person's other screens.
	OnChange func(userID uint64, run LiveRunInfo, state string)
}

// LiveRun is one run in progress: what it has sent so far, so a screen that
// joins late sees it from the start, and how to stop it.
type LiveRun struct {
	userID, agentID uint64
	startedAt       time.Time
	cancel          context.CancelFunc

	mu             sync.Mutex
	conversationID uint64
	events         []LiveEvent
	changed        chan struct{}
	finished       bool
	stopped        bool
}

// LiveEvent is one server-sent event of a run: "conversation", "delta",
// "tool", then "done", "error" or "stopped".
type LiveEvent struct {
	Event string
	Data  any
}

// LiveRunInfo is a run as a list of them shows it.
type LiveRunInfo struct {
	ConversationID uint64    `json:"conversationID,string"`
	AgentID        uint64    `json:"agentID,string"`
	StartedAt      time.Time `json:"startedAt"`
}

// ErrConversationBusy is a second run asked for on a conversation that already
// has one going.
var ErrConversationBusy = errors.New("this conversation already has a run going")

func NewLiveRuns() *LiveRuns {
	return &LiveRuns{byConv: map[uint64]*LiveRun{}, all: map[*LiveRun]struct{}{}}
}

// Begin registers a run before it starts. conversationID is 0 for a new
// conversation, which Bind names once the run has one.
func (l *LiveRuns) Begin(userID, agentID, conversationID uint64, cancel context.CancelFunc) (*LiveRun, error) {
	run := &LiveRun{
		userID:    userID,
		agentID:   agentID,
		startedAt: time.Now(),
		cancel:    cancel,
		changed:   make(chan struct{}),
	}

	l.mu.Lock()
	if conversationID != 0 {
		if _, busy := l.byConv[conversationID]; busy {
			l.mu.Unlock()
			return nil, ErrConversationBusy
		}
		run.conversationID = conversationID
		l.byConv[conversationID] = run
	}
	l.all[run] = struct{}{}
	l.mu.Unlock()

	if conversationID != 0 {
		l.changed(run, "started")
	}
	return run, nil
}

// Bind names the conversation a run started without one.
func (l *LiveRuns) Bind(run *LiveRun, conversationID uint64) {
	run.mu.Lock()
	known := run.conversationID != 0
	run.conversationID = conversationID
	run.mu.Unlock()
	if known {
		return
	}

	l.mu.Lock()
	l.byConv[conversationID] = run
	l.mu.Unlock()
	l.changed(run, "started")
}

// Finish takes a run off the list once its last event is published.
func (l *LiveRuns) Finish(run *LiveRun) {
	run.mu.Lock()
	run.finished = true
	conv := run.conversationID
	close(run.changed)
	run.mu.Unlock()

	l.mu.Lock()
	delete(l.all, run)
	if l.byConv[conv] == run {
		delete(l.byConv, conv)
	}
	l.mu.Unlock()

	if conv != 0 {
		l.changed(run, "finished")
	}
}

// Find is the run going on in a conversation, if the person started it.
func (l *LiveRuns) Find(conversationID, userID uint64) *LiveRun {
	l.mu.Lock()
	defer l.mu.Unlock()
	run := l.byConv[conversationID]
	if run == nil || run.userID != userID {
		return nil
	}
	return run
}

// Stop ends the run going on in a conversation; false when there is none of
// the person's.
func (l *LiveRuns) Stop(conversationID, userID uint64) bool {
	run := l.Find(conversationID, userID)
	if run == nil {
		return false
	}
	run.mu.Lock()
	run.stopped = true
	run.mu.Unlock()
	run.cancel()
	return true
}

// Running lists the person's runs that have a conversation, oldest first.
func (l *LiveRuns) Running(userID uint64) []LiveRunInfo {
	l.mu.Lock()
	out := []LiveRunInfo{}
	for _, run := range l.byConv {
		if run.userID == userID {
			out = append(out, run.Info())
		}
	}
	l.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.Before(out[j].StartedAt) })
	return out
}

func (l *LiveRuns) changed(run *LiveRun, state string) {
	if l.OnChange != nil {
		l.OnChange(run.userID, run.Info(), state)
	}
}

func (run *LiveRun) Info() LiveRunInfo {
	run.mu.Lock()
	defer run.mu.Unlock()
	return LiveRunInfo{ConversationID: run.conversationID, AgentID: run.agentID, StartedAt: run.startedAt}
}

// Stopped says the run was ended by Stop rather than finishing.
func (run *LiveRun) Stopped() bool {
	run.mu.Lock()
	defer run.mu.Unlock()
	return run.stopped
}

// Publish adds an event to the run and wakes everyone following it.
func (run *LiveRun) Publish(event string, data any) {
	run.mu.Lock()
	defer run.mu.Unlock()
	if run.finished {
		return
	}
	run.events = append(run.events, LiveEvent{Event: event, Data: data})
	close(run.changed)
	run.changed = make(chan struct{})
}

// Follow sends every event of the run, from its first, until the run ends or
// ctx is done. A follower going away leaves the run running.
func (run *LiveRun) Follow(ctx context.Context, send func(LiveEvent)) {
	next := 0
	for {
		run.mu.Lock()
		pending := run.events[next:]
		next = len(run.events)
		wait, finished := run.changed, run.finished
		run.mu.Unlock()

		for _, e := range pending {
			send(e)
		}
		if finished {
			return
		}

		select {
		case <-wait:
		case <-ctx.Done():
			return
		}
	}
}
