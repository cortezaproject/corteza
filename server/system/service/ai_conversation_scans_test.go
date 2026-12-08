package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/store"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
)

// fakeTranscriber answers each page it is shown with "Transcript of page N.",
// a picture with "Whiteboard: ship on 4 May.", or refuses when told to.
type fakeTranscriber struct {
	mu      sync.Mutex
	calls   [][]llm.Image
	configs []agenticRuntime.LLMConfig
	refuse  bool
}

var askedPages = regexp.MustCompile(`These are pages ([\d, ]+) of`)

func (f *fakeTranscriber) Transcribe(_ context.Context, config agenticRuntime.LLMConfig, system, instruction string, images []llm.Image) (*agenticRuntime.LLMResponse, error) {
	f.mu.Lock()
	f.calls = append(f.calls, images)
	f.configs = append(f.configs, config)
	f.mu.Unlock()
	if f.refuse {
		return nil, llm.ErrNotTranscribed
	}
	resp := &agenticRuntime.LLMResponse{ProviderID: 7, Model: "model-x", Usage: agenticRuntime.Usage{InputTokens: 1600 * len(images), OutputTokens: 300}}
	m := askedPages.FindStringSubmatch(instruction)
	if m == nil {
		resp.Text = "Whiteboard: ship on 4 May."
		return resp, nil
	}
	var b strings.Builder
	for _, n := range strings.Split(m[1], ", ") {
		fmt.Fprintf(&b, "=== Page %s ===\nTranscript of page %s.\n\n", n, n)
	}
	resp.Text = b.String()
	return resp, nil
}

func (f *fakeTranscriber) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

type memoryUsage struct {
	mu   sync.Mutex
	used []*types.LlmUsage
}

func (m *memoryUsage) Record(_ context.Context, u *types.LlmUsage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.used = append(m.used, u)
	return nil
}

// scanPDF builds a PDF whose pages are text, or a scanned picture where the
// text is "".
func scanPDF(pages ...string) []byte {
	var objs []string
	add := func(body string) int {
		objs = append(objs, body)
		return len(objs)
	}
	catalog, tree := add(""), add("")
	font := add("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	img := add("<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n\x80\nendstream")
	res := fmt.Sprintf("<< /Font << /F1 %d 0 R >> /XObject << /Im1 %d 0 R >> >>", font, img)
	kids := make([]string, len(pages))
	for i, text := range pages {
		page := add("")
		stream := "q 612 0 0 792 0 0 cm /Im1 Do Q"
		if text != "" {
			stream = fmt.Sprintf("BT /F1 12 Tf 72 720 Td (%s) Tj ET", text)
		}
		body := add(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
		objs[page-1] = fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 612 792] /Resources %s /Contents %d 0 R >>", tree, res, body)
		kids[i] = fmt.Sprintf("%d 0 R", page)
	}
	objs[catalog-1] = fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", tree)
	objs[tree-1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages))

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, body := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, catalog, xref)
	return buf.Bytes()
}

// newScanTest is the files service of newAiFilesTest with a fake provider, a
// usage log and an action log to look into; the agent reads scans when on.
func newScanTest(t *testing.T, readScans bool) (svc *aiConversationFiles, ag *types.Agent, ctx context.Context, model *fakeTranscriber, usage *memoryUsage, log *memoryActionlog) {
	t.Helper()
	svc, ag, as, ana, _ := newAiFilesTest(t)
	fs, err := plain.NewWithAfero(afero.NewMemMapFs(), "test")
	require.NoError(t, err)
	log = &memoryActionlog{}
	svc.files = &attachment{actionlog: log, files: fs, store: svc.store, logger: zap.NewNop()}
	model, usage = &fakeTranscriber{}, &memoryUsage{}
	svc.scans = scanReader{llm: model, usage: usage}
	ag.Meta.ReadScans = &readScans
	require.NoError(t, store.UpdateAgent(context.Background(), svc.store, ag))
	return svc, ag, as(ana), model, usage, log
}

func uploadBytes(svc *aiConversationFiles, ctx context.Context, agentID uint64, name string, data []byte) (*AiConversationUpload, error) {
	return svc.Upload(ctx, agentID, name, int64(len(data)), bytes.NewReader(data))
}

// TL;DR: with the switch off a scan and a picture are refused as today, and
// the provider is never called.
func TestScans_SwitchOffRefusesAsToday(t *testing.T) {
	svc, ag, ctx, model, _, _ := newScanTest(t, false)
	r := require.New(t)

	_, err := uploadBytes(svc, ctx, ag.ID, "Activated_Carbon.pdf", scanPDF("", ""))
	r.ErrorIs(err, AiConversationErrFileNoText())
	_, err = uploadBytes(svc, ctx, ag.ID, "whiteboard.png", chatPNG(t))
	r.ErrorIs(err, AiConversationErrFileUnreadable())
	r.Zero(model.count())

	t.Run("on, but files off", func(t *testing.T) {
		svc, ag, ctx, model, _, _ := newScanTest(t, true)
		off := false
		ag.Meta.AcceptFiles = &off
		require.NoError(t, store.UpdateAgent(context.Background(), svc.store, ag))
		_, err := uploadBytes(svc, ctx, ag.ID, "scan.pdf", scanPDF(""))
		require.ErrorIs(t, err, AiConversationErrFilesOff())
		require.Zero(t, model.count())
	})
}

// TL;DR: with the switch on, a picture is transcribed once, at upload; the
// file keeps the transcript, sending reads it back without a second call, and
// the call is recorded against the agent as a transcription.
func TestScans_APictureIsTranscribedOnceAtUpload(t *testing.T) {
	svc, ag, ctx, model, usage, log := newScanTest(t, true)
	r := require.New(t)

	up, err := uploadBytes(svc, ctx, ag.ID, "whiteboard.png", chatPNG(t))
	r.NoError(err)
	r.Equal(1, up.Pages)
	r.Equal(1, up.PagesRead)
	r.Equal(1, model.count())
	r.Len(model.calls[0], 1)
	r.Equal("image/jpeg", model.calls[0][0].MediaType)

	for range 2 {
		files, err := svc.Read(ctx, ag.ID, []uint64{up.AttachmentID})
		r.NoError(err)
		r.Equal("Whiteboard: ship on 4 May.", files[0].Text)
		r.False(files[0].Cut)
	}
	r.Equal(1, model.count(), "sending does not transcribe again")

	r.Len(usage.used, 1)
	r.Equal(types.LlmUsageKindTranscription, usage.used[0].Kind)
	r.Equal(ag.ID, usage.used[0].AgentID)
	r.Equal(uint64(7), usage.used[0].LlmProviderID)
	r.Equal(1600, usage.used[0].InputTokens)

	att, err := store.LookupAttachmentByID(context.Background(), svc.store, up.AttachmentID)
	r.NoError(err)
	r.NotNil(att.Meta.Transcript, "the store keeps the transcript")
	raw, err := json.Marshal(att)
	r.NoError(err)
	r.NotContains(string(raw), "ship on 4 May", "the transcript never goes out as JSON")
	for _, a := range log.actions {
		raw, err := json.Marshal(a.Meta)
		r.NoError(err)
		r.NotContains(string(raw), "ship on 4 May", "nor into the action log")
	}
}

// TL;DR: in a PDF with text, only the pages without any are transcribed, and
// each page stays where it is.
// Example: a typed contract whose second page is the scanned signed page.
func TestScans_AMixedPDFHasItsEmptyPagesTranscribed(t *testing.T) {
	svc, ag, ctx, model, _, _ := newScanTest(t, true)
	r := require.New(t)

	up, err := uploadBytes(svc, ctx, ag.ID, "contract.pdf", scanPDF("Signed contract", "", "Annex"))
	r.NoError(err)
	r.Equal(3, up.Pages)
	r.Equal(3, up.PagesRead)
	r.Equal(1, model.count())
	r.Len(model.calls[0], 1, "only the scanned page is shown")

	files, err := svc.Read(ctx, ag.ID, []uint64{up.AttachmentID})
	r.NoError(err)
	r.Equal("[p. 1]\nSigned contract\n\n[p. 2 · scanned]\nTranscript of page 2.\n\n[p. 3]\nAnnex", files[0].Text)

	plain, err := uploadBytes(svc, ctx, ag.ID, "typed.pdf", scanPDF("All typed"))
	r.NoError(err)
	r.Zero(plain.Pages, "a PDF with text on every page is read as it is")
	r.Equal(1, model.count())
}

// TL;DR: a long scan is transcribed up to its first 20 scanned pages, five
// pages to a call; its text stops there and says it was cut.
func TestScans_ALongScanStopsAtTheCap(t *testing.T) {
	svc, ag, ctx, model, usage, _ := newScanTest(t, true)
	r := require.New(t)

	up, err := uploadBytes(svc, ctx, ag.ID, "minutes.pdf", scanPDF(make([]string, 25)...))
	r.NoError(err)
	r.Equal(25, up.Pages)
	r.Equal(20, up.PagesRead)
	r.Equal(4, model.count())
	for _, call := range model.calls {
		r.LessOrEqual(len(call), scanPagesPerCall)
	}
	r.Len(usage.used, 4)

	files, err := svc.Read(ctx, ag.ID, []uint64{up.AttachmentID})
	r.NoError(err)
	r.True(files[0].Cut)
	r.Contains(files[0].Text, "[p. 20 · scanned]\nTranscript of page 20.")
	r.NotContains(files[0].Text, "p. 21")
}

// TL;DR: a scan the provider will not transcribe is refused as one that
// could not be scanned, and nothing is stored.
func TestScans_ARefusalCouldNotBeScanned(t *testing.T) {
	svc, ag, ctx, model, usage, _ := newScanTest(t, true)
	model.refuse = true
	r := require.New(t)
	stored := func() int {
		set, _, err := store.SearchAttachments(context.Background(), svc.store, types.AttachmentFilter{Kind: types.AttachmentKindAiConversation})
		r.NoError(err)
		return len(set)
	}
	before := stored()

	_, err := uploadBytes(svc, ctx, ag.ID, "scan.pdf", scanPDF(""))
	r.ErrorIs(err, AiConversationErrFileNoText())
	r.Empty(usage.used)
	r.Equal(before, stored(), "nothing is stored")
}

func TestSplitPages(t *testing.T) {
	r := require.New(t)
	r.Equal(map[int]string{2: "Two.", 4: "Four."},
		splitPages("=== Page 3 ===\nTwo.\n=== Page 5 ===\nFour.\n", []int{2, 4}))
	r.Equal(map[int]string{2: "No markers at all."},
		splitPages("No markers at all.", []int{2, 4}), "unmarked text goes to the first page")
	r.Equal(map[int]string{2: "Two."},
		splitPages("=== Page 3 ===\nTwo.\n=== Page 9 ===\nNot asked.", []int{2}), "a page not asked for is dropped")
}

// TL;DR: @Human in a room reads a picture its agent's provider transcribes
// the first time it is asked about it; the file keeps the transcript, so the
// next ask makes no call. With the switch off the picture is unread.
func TestScans_TheRoomAssistantTranscribesOnce(t *testing.T) {
	svc, run, log, _, as, room, shipped, ana, _, _ := newChatAssistantTest(t)
	withChatFiles(t, svc, log)
	chatAgentTakesFiles(t, svc, shipped, true)
	model, usage := &fakeTranscriber{}, &memoryUsage{}
	svc.scans = scanReader{llm: model, usage: usage}
	r := require.New(t)

	board := chatTestFile(t, svc, as(ana), room.ID, "whiteboard.png", chatPNG(t))
	sent, err := svc.Post(as(ana), room.ID, "<p>"+chatHumanChip+" what does the board say?</p>", board)
	r.NoError(err)
	chatAnswers(t, svc, as(ana), room.ID)
	r.Len(run.runs, 1)
	r.Empty(run.runs[0].files, "switch off: the picture is not read")
	r.Zero(model.count())

	on := true
	shipped.Meta.ReadScans = &on
	r.NoError(store.UpdateAgent(context.Background(), svc.store, shipped))
	for i := range 2 {
		_, err = svc.Reply(as(ana), room.ID, sent.ID, "<p>"+chatHumanChip+" and now?</p>")
		r.NoError(err)
		chatAnswers(t, svc, as(ana), room.ID)
		r.Len(run.runs[1+i].files, 1)
		r.Equal("Whiteboard: ship on 4 May.", run.runs[1+i].files[0].Text)
	}
	r.Equal(1, model.count(), "the second ask reads the kept transcript")
	r.Len(usage.used, 1)
	r.Equal(room.ID, usage.used[0].ChatRoomID)
}

// TL;DR: a shipped agent, the room's @Human among them, can be switched to
// read scans like it can to take files.
func TestScans_AShippedAgentCanBeSwitchedToReadScans(t *testing.T) {
	on := true
	shipped := &types.Agent{ID: 1}
	shipped.Meta.System = "assistant"
	upd := *shipped
	upd.Meta.AcceptFiles, upd.Meta.ReadScans = &on, &on

	out := lockedUpdate(shipped, &upd)
	require.True(t, AgentReadsScans(&out))
}
