package app

import (
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type liveChangeCall struct {
	resource, kind string
	payload        liveChange
	except         uint64
}

type liveChangeRecorder struct{ calls []liveChangeCall }

func (r *liveChangeRecorder) Names(ids []uint64) map[string]string {
	return map[string]string{"100": "Ana"}
}

func (r *liveChangeRecorder) SendToWatchers(resource, kind string, payload interface{}, except uint64) error {
	r.calls = append(r.calls, liveChangeCall{resource, kind, payload.(liveChange), except})
	return nil
}

func TestLiveChangeListener(t *testing.T) {
	req := require.New(t)
	ws := &liveChangeRecorder{}
	listen := liveChangeListener(ws)
	at := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)

	// A successful update reaches the watchers, addressed around the actor.
	listen(&actionlog.Action{Resource: "corteza::compose:module/1/2", Action: "update", ActorID: 100, AgentID: 7, Timestamp: at})
	req.Len(ws.calls, 1)
	req.Equal("corteza::compose:module/1/2", ws.calls[0].resource)
	req.Equal("resource.changed", ws.calls[0].kind)
	req.Equal(uint64(100), ws.calls[0].except)
	req.Equal(liveChange{Resource: "corteza::compose:module/1/2", Action: "update", ActorID: 100, ActorName: "Ana", AgentID: 7, At: at}, ws.calls[0].payload)

	// A failed write, a read, and an action without a resource say nothing.
	listen(&actionlog.Action{Resource: "corteza::compose:module/1/2", Action: "update", ActorID: 100, Error: "stale"})
	listen(&actionlog.Action{Resource: "corteza::compose:module/1/2", Action: "lookup", ActorID: 100})
	listen(&actionlog.Action{Action: "update", ActorID: 100})
	listen(nil)
	req.Len(ws.calls, 1)

	// Deletes and restores count as changes too.
	listen(&actionlog.Action{Resource: "r", Action: "delete", ActorID: 1, Timestamp: at})
	listen(&actionlog.Action{Resource: "r", Action: "undelete", ActorID: 1, Timestamp: at})
	req.Len(ws.calls, 3)
}

// A person is named by name, else handle; their email never leaves the server
// this way.
func TestUserDisplayName(t *testing.T) {
	req := require.New(t)
	req.Equal("Ana", userDisplayName(&types.User{Name: "Ana", Handle: "ana", Email: "ana@x.dev"}))
	req.Equal("ana", userDisplayName(&types.User{Handle: "ana", Email: "ana@x.dev"}))
	req.Equal("", userDisplayName(&types.User{Email: "ana@x.dev"}))
}
