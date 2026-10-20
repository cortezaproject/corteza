package app

import (
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
)

type (
	liveChangeSender interface {
		SendToWatchers(resource, kind string, payload interface{}, exceptUserID uint64) error
	}

	// liveChange is what a session with a resource open hears when somebody
	// else writes it: enough to say who, what and when, and to decide whether
	// to reload.
	liveChange struct {
		Resource string    `json:"resource"`
		Action   string    `json:"action"`
		ActorID  uint64    `json:"actorID,string"`
		AgentID  uint64    `json:"agentID,string,omitempty"`
		At       time.Time `json:"at"`
	}
)

// The actions that change what a screen shows of a resource.
var liveChangeActions = map[string]bool{
	"update":   true,
	"delete":   true,
	"undelete": true,
}

const liveChangeKind = "resource.changed"

// liveChangeListener turns successful writes recorded in an action log into
// websocket notices for the sessions that have the written resource open,
// except the actor's own.
func liveChangeListener(ws liveChangeSender) func(*actionlog.Action) {
	return func(a *actionlog.Action) {
		if a == nil || a.Resource == "" || a.Error != "" || !liveChangeActions[a.Action] {
			return
		}
		at := a.Timestamp
		if at.IsZero() {
			at = time.Now()
		}
		_ = ws.SendToWatchers(a.Resource, liveChangeKind, liveChange{
			Resource: a.Resource,
			Action:   a.Action,
			ActorID:  a.ActorID,
			AgentID:  a.AgentID,
			At:       at,
		}, a.ActorID)
	}
}
