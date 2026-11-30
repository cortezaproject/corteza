package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/systemagents"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: an answer, the quote of one and a room each carry the face of the
// agent that answers as it is now: the release's marker on the shipped
// assistant, else the agent's own icon and colour; an answer saved before
// faces were kept is read with one.
// Example: the shipped assistant answers Ana, and its answer, Bor's reply to
// it and the room all name human_assistant; the room switches to the release
// notes writer (briefcase, teal), whose answer and the room show that, and
// show a rocket once the writer picks one.
func TestChatAssistant_AnswersWearTheirAgentsFace(t *testing.T) {
	svc, _, _, wire, as, room, shipped, ana, bor, _ := newChatAssistantTest(t)
	r := require.New(t)
	ctx := context.Background()

	shipped.Meta.System = systemagents.AssistantHandle
	r.NoError(store.UpdateAgent(ctx, svc.store, shipped))
	writer := chatTestAgent(t, svc, "face_writer_"+strconv.FormatUint(nextID(), 10), "Release notes writer")
	writer.Meta.Icon, writer.Meta.Color = "pi pi-briefcase", "teal"
	r.NoError(store.UpdateAgent(ctx, svc.store, writer))

	_, err := svc.Post(as(ana), room.ID, "<p>"+chatHumanChip+" what is open?</p>")
	r.NoError(err)
	first := chatAnswers(t, svc, as(ana), room.ID)[0]
	r.Equal(systemagents.AssistantHandle, first.Meta.Assistant.System)

	v, err := svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.Equal(&types.ChatAgentFace{System: systemagents.AssistantHandle}, v.AssistantFace)

	// an answer saved without a face is read with its agent's
	saved, err := store.LookupChatMessageByID(ctx, svc.store, first.ID)
	r.NoError(err)
	saved.Meta.Assistant.System = ""
	r.NoError(store.UpdateChatMessage(ctx, svc.store, saved))
	r.Equal(systemagents.AssistantHandle, chatAnswers(t, svc, as(ana), room.ID)[0].Meta.Assistant.System)

	// a reply quotes the answer with its face, read and heard
	reply, err := svc.Reply(as(bor), room.ID, first.ID, "<p>thanks</p>")
	r.NoError(err)
	svc.assist.wg.Wait() // a reply to an answer calls on the assistant again
	heard := wire.heard[len(wire.heard)-1]
	for _, h := range wire.heard {
		if h.kind == chatEventMessage && h.payload.(map[string]any)["message"].(*types.ChatMessage).ID == reply.ID {
			heard = h
		}
	}
	r.Equal(&types.ChatAgentFace{System: systemagents.AssistantHandle}, heard.payload.(map[string]any)["quote"].(*types.ChatQuote).AssistantFace)
	mm, _, err := svc.Messages(as(ana), types.ChatMessageFilter{RoomID: room.ID})
	r.NoError(err)
	var quoted *types.ChatQuote
	for _, m := range mm {
		if m.ID == reply.ID {
			quoted = m.Quote
		}
	}
	r.NotNil(quoted)
	r.Equal(&types.ChatAgentFace{System: systemagents.AssistantHandle}, quoted.AssistantFace)

	// the room's own agent: its icon and colour, then the ones it picks next
	_, err = svc.SetRoomAssistant(as(ana), room.ID, writer.ID, false, 0)
	r.NoError(err)
	v, err = svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.Equal(&types.ChatAgentFace{Icon: "pi pi-briefcase", Color: "teal"}, v.AssistantFace)
	_, err = svc.Post(as(ana), room.ID, "<p>"+chatHumanChip+" draft the notes</p>")
	r.NoError(err)
	answers := chatAnswers(t, svc, as(ana), room.ID)
	second := answers[len(answers)-1]
	r.Equal("pi pi-briefcase", second.Meta.Assistant.Icon)
	r.Equal("teal", second.Meta.Assistant.Color)

	writer.Meta.Icon = "pi pi-send"
	r.NoError(store.UpdateAgent(ctx, svc.store, writer))
	answers = chatAnswers(t, svc, as(ana), room.ID)
	r.Equal("pi pi-send", answers[len(answers)-1].Meta.Assistant.Icon)
	v, err = svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.Equal("pi pi-send", v.AssistantFace.Icon)

	// an agent switched off answers nothing, and the room shows no face
	writer.Status = "inactive"
	r.NoError(store.UpdateAgent(ctx, svc.store, writer))
	v, err = svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.Nil(v.AssistantFace)
}
