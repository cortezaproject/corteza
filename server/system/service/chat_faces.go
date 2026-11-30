package service

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// chatFaces draws agents as they are now, looking each one up once.
type chatFaces struct {
	svc  *chat
	byID map[uint64]*types.ChatAgentFace
	// by the agent ID a room's answer resolves from, "" for the shipped one
	rooms map[string]*types.ChatAgentFace
}

func (svc *chat) faces() *chatFaces {
	return &chatFaces{svc: svc, byID: map[uint64]*types.ChatAgentFace{}, rooms: map[string]*types.ChatAgentFace{}}
}

// chatAgentFace is how agent a is drawn.
func chatAgentFace(a *types.Agent) *types.ChatAgentFace {
	if a == nil {
		return nil
	}
	return &types.ChatAgentFace{System: a.Meta.System, Icon: a.Meta.Icon, Color: a.Meta.Color}
}

// of is the face of agent id; none when it is gone.
func (f *chatFaces) of(ctx context.Context, id string) *types.ChatAgentFace {
	agentID, _ := strconv.ParseUint(id, 10, 64)
	if agentID == 0 {
		return nil
	}
	if face, ok := f.byID[agentID]; ok {
		return face
	}
	a, err := store.LookupAgentByID(ctx, f.svc.store, agentID)
	if err != nil || a.DeletedAt != nil {
		a = nil
	}
	f.byID[agentID] = chatAgentFace(a)
	return f.byID[agentID]
}

// message is m with its assistant's face as it is now; m itself when it is
// nobody's answer or its agent is gone.
func (f *chatFaces) message(ctx context.Context, m *types.ChatMessage) *types.ChatMessage {
	if m == nil || m.Meta.Assistant == nil {
		return m
	}
	face := f.of(ctx, m.Meta.Assistant.AgentID)
	if face == nil {
		return m
	}
	m = m.Clone()
	m.Meta.Assistant.System, m.Meta.Assistant.Icon, m.Meta.Assistant.Color = face.System, face.Icon, face.Color
	return m
}

// room is the face of the agent that answers @Human in r; none while no
// agent can.
func (f *chatFaces) room(ctx context.Context, r *types.ChatRoom) *types.ChatAgentFace {
	key := f.svc.roomAgentID(r)
	if face, ok := f.rooms[key]; ok {
		return face
	}
	f.rooms[key] = chatAgentFace(f.svc.roomAgent(ctx, r))
	return f.rooms[key]
}
