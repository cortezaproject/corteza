package service

import (
	"bytes"
	"context"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// chatTestFile uploads a file to a room for Ana's next message.
func chatTestFile(t *testing.T, svc *chat, ctx context.Context, roomID uint64, name string, data []byte) uint64 {
	t.Helper()
	up, err := svc.Upload(ctx, roomID, name, int64(len(data)), bytes.NewReader(data))
	require.NoError(t, err)
	id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
	return id
}

func chatAgentTakesFiles(t *testing.T, svc *chat, ag *types.Agent, on bool) {
	t.Helper()
	ag.Meta.AcceptFiles = &on
	require.NoError(t, store.UpdateAgent(context.Background(), svc.store, ag))
}

// TL;DR: @Human reads the files on the message that calls it and on the one
// that message replies to, when its agent takes files.
// Example: Ana sends the notes and asks @Human about them; later she replies
// to the minutes with a question; both runs carry the file's text.
func TestChatAssistant_ReadsTheFilesItIsAskedAbout(t *testing.T) {
	svc, run, log, _, as, room, shipped, ana, _, _ := newChatAssistantTest(t)
	withChatFiles(t, svc, log)
	chatAgentTakesFiles(t, svc, shipped, true)
	r := require.New(t)

	notes := chatTestFile(t, svc, as(ana), room.ID, "notes.md", []byte("# Launch\n\nThe launch moves to 4 May."))
	_, err := svc.Post(as(ana), room.ID, "<p>"+chatHumanChip+" when is the launch?</p>", notes)
	r.NoError(err)
	chatAnswers(t, svc, as(ana), room.ID)
	r.Len(run.runs, 1)
	r.Len(run.runs[0].files, 1)
	r.Equal("notes.md", run.runs[0].files[0].Name)
	r.Contains(run.runs[0].files[0].Text, "The launch moves to 4 May.")

	minutes := chatTestFile(t, svc, as(ana), room.ID, "minutes.txt", []byte("Budget approved at 40k."))
	sent, err := svc.Post(as(ana), room.ID, "<p>minutes</p>", minutes)
	r.NoError(err)
	_, err = svc.Reply(as(ana), room.ID, sent.ID, "<p>"+chatHumanChip+" what budget was approved?</p>")
	r.NoError(err)
	chatAnswers(t, svc, as(ana), room.ID)
	r.Len(run.runs, 2)
	r.Len(run.runs[1].files, 1)
	r.Contains(run.runs[1].files[0].Text, "Budget approved at 40k.")
}

// TL;DR: when the room's agent takes no files, or a file has no text it can
// read, @Human is told which files it cannot read, by name, and gets none.
// Example: Ana sends notes and a picture; with files off neither is read,
// with files on the notes are and the picture is named as unread.
func TestChatAssistant_SaysWhichFilesItCannotRead(t *testing.T) {
	svc, run, log, _, as, room, shipped, ana, _, _ := newChatAssistantTest(t)
	withChatFiles(t, svc, log)
	r := require.New(t)

	ask := func() chatRun {
		notes := chatTestFile(t, svc, as(ana), room.ID, "notes.md", []byte("The launch moves to 4 May."))
		pic := chatTestFile(t, svc, as(ana), room.ID, "board.png", chatPNG(t))
		_, err := svc.Post(as(ana), room.ID, "<p>"+chatHumanChip+" what do these say?</p>", notes, pic)
		r.NoError(err)
		chatAnswers(t, svc, as(ana), room.ID)
		return run.runs[len(run.runs)-1]
	}

	chatAgentTakesFiles(t, svc, shipped, false)
	off := ask()
	r.Empty(off.files)
	r.Contains(off.input, "this agent does not take files")
	r.Contains(off.input, `"notes.md"`)
	r.Contains(off.input, `"board.png"`)

	chatAgentTakesFiles(t, svc, shipped, true)
	on := ask()
	r.Len(on.files, 1)
	r.Equal("notes.md", on.files[0].Name)
	r.Contains(on.input, `You cannot read these files the messages carry (an agent reads PDF`)
	r.Contains(on.input, `"board.png"`)
	r.NotContains(on.input, `"notes.md"`)
}
