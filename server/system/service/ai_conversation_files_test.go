package service

import (
	"bytes"
	"context"
	"strconv"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type runsAgents struct{ may bool }

func (r runsAgents) CanRunAgent(context.Context, *types.Agent) bool { return r.may }

// newAiFilesTest is the files service over an in-memory store and file store,
// with an agent that takes files and two people, Ana and Bor.
func newAiFilesTest(t *testing.T) (svc *aiConversationFiles, ag *types.Agent, as func(uint64) context.Context, ana, bor uint64) {
	t.Helper()
	ctx, s := newScenarioTestStore(t)
	fs, err := plain.NewWithAfero(afero.NewMemMapFs(), "test")
	require.NoError(t, err)
	svc = &aiConversationFiles{
		store: s,
		ac:    runsAgents{may: true},
		files: &attachment{actionlog: &memoryActionlog{}, files: fs, store: s, logger: zap.NewNop()},
	}
	on := true
	ag = &types.Agent{ID: nextID(), Handle: "files" + strconv.FormatUint(nextID(), 10), Status: "active", CreatedAt: *now()}
	ag.Meta.AcceptFiles = &on
	require.NoError(t, store.CreateAgent(ctx, s, ag))
	ana, bor = nextID(), nextID()
	as = func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	return
}

func upload(svc *aiConversationFiles, ctx context.Context, agentID uint64, name, text string) (*AiConversationUpload, error) {
	return svc.Upload(ctx, agentID, name, int64(len(text)), bytes.NewReader([]byte(text)))
}

// TL;DR: an agent takes a file only when it is switched on for files, the
// caller may run it, and the file has text an agent reads.
// Example: Ana sends notes to an agent with files off, then a spreadsheet, an
// empty file and a blank page; all are refused before anything is stored.
func TestAiFiles_UploadIsRefusedUnlessReadable(t *testing.T) {
	svc, ag, as, ana, _ := newAiFilesTest(t)
	r := require.New(t)

	_, err := upload(svc, as(ana), ag.ID, "budget.xlsx", "PK\x03\x04")
	r.ErrorIs(err, AiConversationErrFileUnreadable())
	_, err = upload(svc, as(ana), ag.ID, "empty.txt", "")
	r.ErrorIs(err, AiConversationErrFileEmpty())
	_, err = upload(svc, as(ana), ag.ID, "blank.md", "   \n\n ")
	r.ErrorIs(err, AiConversationErrFileNoText())

	off := false
	ag.Meta.AcceptFiles = &off
	r.NoError(store.UpdateAgent(context.Background(), svc.store, ag))
	_, err = upload(svc, as(ana), ag.ID, "notes.md", "The launch moves to 4 May.")
	r.ErrorIs(err, AiConversationErrFilesOff())

	ag.Meta.AcceptFiles = nil
	r.NoError(store.UpdateAgent(context.Background(), svc.store, ag))
	_, err = upload(svc, as(ana), ag.ID, "notes.md", "The launch moves to 4 May.")
	r.ErrorIs(err, AiConversationErrFilesOff(), "an agent never set takes no files")

	on := true
	ag.Meta.AcceptFiles = &on
	r.NoError(store.UpdateAgent(context.Background(), svc.store, ag))
	svc.ac = runsAgents{may: false}
	_, err = upload(svc, as(ana), ag.ID, "notes.md", "The launch moves to 4 May.")
	r.ErrorIs(err, AgentErrNotFound(), "only someone who may run the agent sends it files")

	set, _, err := store.SearchAttachments(context.Background(), svc.store, types.AttachmentFilter{Kind: types.AttachmentKindAiConversation})
	r.NoError(err)
	r.Empty(set, "nothing refused was stored")
}

// TL;DR: an upload is read into text for the message it is sent with, by the
// person who uploaded it only; it can be taken back until it is sent.
// Example: Ana uploads notes and sends them; Bor cannot send or discard Ana's
// upload, and once sent Ana cannot discard it either.
func TestAiFiles_AnUploadIsItsUploadersUntilSent(t *testing.T) {
	svc, ag, as, ana, bor := newAiFilesTest(t)
	r := require.New(t)

	up, err := upload(svc, as(ana), ag.ID, "notes.md", "# Launch\n\nThe launch moves to 4 May.")
	r.NoError(err)
	r.Equal("notes.md", up.Name)

	_, err = svc.Read(as(bor), ag.ID, []uint64{up.AttachmentID})
	r.ErrorIs(err, AiConversationErrFileNotFound())
	r.ErrorIs(svc.Discard(as(bor), ag.ID, up.AttachmentID), AiConversationErrFileNotFound())
	_, err = svc.Read(as(ana), nextID(), []uint64{up.AttachmentID})
	r.Error(err, "an upload goes to the agent it was uploaded to")

	files, err := svc.Read(as(ana), ag.ID, []uint64{up.AttachmentID})
	r.NoError(err)
	r.Len(files, 1)
	r.Equal("notes.md", files[0].Name)
	r.Contains(files[0].Text, "[Launch]")
	r.Contains(files[0].Text, "The launch moves to 4 May.")

	r.NoError(svc.Claim(as(ana), nextID(), files))
	r.ErrorIs(svc.Discard(as(ana), ag.ID, up.AttachmentID), AiConversationErrFileNotFound(), "a sent file stays")

	other, err := upload(svc, as(ana), ag.ID, "draft.txt", "Draft.")
	r.NoError(err)
	r.NoError(svc.Discard(as(ana), ag.ID, other.AttachmentID))
	_, err = svc.Read(as(ana), ag.ID, []uint64{other.AttachmentID})
	r.ErrorIs(err, AiConversationErrFileNotFound())

	ids := make([]uint64, AiConversationFilesMax+1)
	_, err = svc.Read(as(ana), ag.ID, ids)
	r.ErrorIs(err, AiConversationErrTooManyFiles())
}

// TL;DR: a file sent in a conversation is served to the person who started
// it, and only for a file the conversation holds.
// Example: Ana's conversation holds her notes; she downloads them, Bor gets
// nothing, and Ana cannot fetch another upload through that conversation.
func TestAiFiles_OnlyTheStarterOpensASentFile(t *testing.T) {
	svc, ag, as, ana, bor := newAiFilesTest(t)
	r := require.New(t)

	up, err := upload(svc, as(ana), ag.ID, "notes.md", "The launch moves to 4 May.")
	r.NoError(err)
	stray, err := upload(svc, as(ana), ag.ID, "stray.md", "Not sent.")
	r.NoError(err)
	files, err := svc.Read(as(ana), ag.ID, []uint64{up.AttachmentID})
	r.NoError(err)

	conv := &types.AiConversation{ID: nextID(), AgentID: ag.ID, CreatedAt: *now(), CreatedBy: ana,
		Messages: types.AiConversationMessages{{Role: "user", Content: "When?", Files: files}}}
	r.NoError(store.CreateAiConversation(context.Background(), svc.store, conv))

	att, fh, err := svc.Open(as(ana), conv.ID, up.AttachmentID)
	r.NoError(err)
	r.Equal("notes.md", att.Name)
	r.Equal([]byte("The launch moves to 4 May."), readAll(t, fh))

	_, _, err = svc.Open(as(bor), conv.ID, up.AttachmentID)
	r.ErrorIs(err, AiConversationErrFileNotFound())
	_, _, err = svc.Open(as(ana), conv.ID, stray.AttachmentID)
	r.ErrorIs(err, AiConversationErrFileNotFound())
}
