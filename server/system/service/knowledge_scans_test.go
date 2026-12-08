package service

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// scanFixture is a knowledge base in a draft project that permits Claude, an
// agent on Claude that searches it, and a fake provider that reads scans in
// place rather than in the background.
type scanFixture struct {
	*knowledgeFixture
	kb     *types.KnowledgeBase
	agent  *types.Agent
	claude *types.LlmProvider
	model  *fakeTranscriber
	usage  *memoryUsage
}

func newScanFixture(t *testing.T) *scanFixture {
	t.Helper()
	f := &scanFixture{knowledgeFixture: newKnowledgeFixture(t), model: &fakeTranscriber{}, usage: &memoryUsage{}}
	f.svc.scans = scanReader{llm: f.model, usage: f.usage}
	f.svc.background = func(fn func()) { fn() }

	f.kb = f.knowledgeFixture.kb(t, types.ProjectStatusDraft)
	f.claude = f.provider(t, "Claude")
	f.permit(t, f.claude)
	f.agent = f.newAgent(t, f.claude.ID, "claude-x")
	return f
}

// provider seeds a provider and removes it after the test: the store is
// shared across the package.
func (f *scanFixture) provider(t *testing.T, name string) *types.LlmProvider {
	t.Helper()
	p := seedLlmProvider(t, f.s, name, "active", 0)
	t.Cleanup(func() { require.NoError(t, store.DeleteLlmProviderByID(f.ctx, f.s, p.ID)) })
	return p
}

func (f *scanFixture) permit(t *testing.T, pp ...*types.LlmProvider) {
	t.Helper()
	p, err := store.LookupProjectByID(f.ctx, f.s, f.kb.ProjectID)
	require.NoError(t, err)
	p.Config.ResourceManagement.AI = &types.ProjectAIProviders{Providers: providerIDs(pp...)}
	require.NoError(t, store.UpdateProject(f.ctx, f.s, p))
}

func (f *scanFixture) newAgent(t *testing.T, providerID uint64, model string) *types.Agent {
	t.Helper()
	ag := &types.Agent{ID: nextID(), ProjectID: f.kb.ProjectID, Handle: "helper" + strconv.FormatUint(nextID(), 10), CreatedAt: *now()}
	ag.Meta.Short = "Helper"
	ag.Execution.Model.LLMProviderID = providerID
	ag.Execution.Model.Model = model
	ag.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{f.kb.ID}
	require.NoError(t, store.CreateAgent(f.ctx, f.s, ag))
	return ag
}

func (f *scanFixture) add(t *testing.T, name string, data []byte, reader KnowledgeReader) *types.KnowledgeSource {
	t.Helper()
	src, _ := f.svc.AddFile(f.ctx, f.kb.ID, name, "", int64(len(data)), bytes.NewReader(data), reader)
	require.NotNil(t, src)
	return f.stored(t, src.ID)
}

func (f *scanFixture) stored(t *testing.T, id uint64) *types.KnowledgeSource {
	t.Helper()
	src, err := store.LookupKnowledgeSourceByID(f.ctx, f.s, id)
	require.NoError(t, err)
	return src
}

func picturePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.Black)
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

// TL;DR: a scan added from an agent's editor is read by that agent's provider
// and model: only its empty pages go out, the passages keep their pages, and
// the calls are recorded against the project and the agent.
func TestKnowledgeScans_TheAgentsProviderReads(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)

	src := f.add(t, "service-sheet.pdf", scanPDF("", "Typed intro", ""), KnowledgeReader{AgentID: f.agent.ID})
	r.Equal(types.KnowledgeSourceStatusReady, src.Status, src.Error)
	r.Equal(&types.KnowledgeSourceScan{Pages: 2, PagesRead: 2, ReadBy: "Claude", AgentID: f.agent.ID}, src.Scan)

	r.Equal(1, f.model.count())
	r.Len(f.model.calls[0], 2, "only the two empty pages are shown")
	r.Equal(f.claude.ID, f.model.configs[0].ProviderID)
	r.Equal("claude-x", f.model.configs[0].Model)

	r.Len(f.usage.used, 1)
	u := f.usage.used[0]
	r.Equal(types.LlmUsageKindTranscription, u.Kind)
	r.Equal(f.kb.ProjectID, u.ProjectID)
	r.Equal(f.agent.ID, u.AgentID)

	hits, err := f.svc.Search(f.ctx, []uint64{f.kb.ID}, "transcript page", 5)
	r.NoError(err)
	r.NotEmpty(hits)
	refs := map[string]bool{}
	for _, h := range hits {
		refs[h.Ref] = true
	}
	r.True(refs["p. 1"] || refs["p. 3"], "a transcribed page keeps its page: %v", refs)

	_, err = f.svc.Refresh(f.ctx, f.kb.ID, src.ID, KnowledgeReader{AgentID: f.agent.ID})
	r.NoError(err)
	r.Equal(1, f.model.count(), "reading an unchanged file again sends nothing")
}

// TL;DR: a picture is read too, and gets one passage.
func TestKnowledgeScans_APictureIsRead(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)

	src := f.add(t, "whiteboard.png", picturePNG(t), KnowledgeReader{AgentID: f.agent.ID})
	r.Equal(types.KnowledgeSourceStatusReady, src.Status, src.Error)
	r.Equal(1, src.Passages)
	r.Equal(1, src.Scan.Pages)
	r.Equal(1, f.model.count())
}

// TL;DR: an agent naming no provider has the default provider read, when the
// project permits it; with no provider to use, the file fails saying what to
// do, and a provider that refuses is named in the failure.
func TestKnowledgeScans_WhichProviderReads(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)
	unnamed := f.newAgent(t, 0, "")

	src := f.add(t, "scan.pdf", scanPDF(""), KnowledgeReader{AgentID: unnamed.ID})
	r.Equal(types.KnowledgeSourceStatusFailed, src.Status)
	r.Contains(src.Error, "choose one under Model & limits", "no default provider")
	r.Zero(f.model.count())

	def := f.provider(t, "Mistral AI")
	def.Config.Default = true
	r.NoError(store.UpdateLlmProvider(f.ctx, f.s, def))

	src = f.add(t, "scan.pdf", scanPDF(""), KnowledgeReader{AgentID: unnamed.ID})
	r.Equal(types.KnowledgeSourceStatusFailed, src.Status, "the project does not permit the default")
	r.Contains(src.Error, "choose one under Model & limits")

	f.permit(t, f.claude, def)
	src = f.add(t, "scan.pdf", scanPDF(""), KnowledgeReader{AgentID: unnamed.ID})
	r.Equal(types.KnowledgeSourceStatusReady, src.Status, src.Error)
	r.Equal("Mistral AI", src.Scan.ReadBy)
	r.Equal(def.ID, f.model.configs[0].ProviderID)

	f.model.refuse = true
	src = f.add(t, "scan.pdf", scanPDF("", ""), KnowledgeReader{AgentID: f.agent.ID})
	r.Equal(types.KnowledgeSourceStatusFailed, src.Status)
	r.Equal("Claude could not read the scanned pages. Read it again to try once more.", src.Error)
}

// TL;DR: the agent named must exist, be readable by the caller and belong to
// the knowledge base's project; nothing is stored otherwise.
func TestKnowledgeScans_TheAgentIsChecked(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)
	data := scanPDF("")

	_, err := f.svc.AddFile(f.ctx, f.kb.ID, "scan.pdf", "", int64(len(data)), bytes.NewReader(data), KnowledgeReader{AgentID: nextID()})
	r.Error(err)

	f.access.hiddenAgents[f.agent.ID] = true
	_, err = f.svc.AddFile(f.ctx, f.kb.ID, "scan.pdf", "", int64(len(data)), bytes.NewReader(data), KnowledgeReader{AgentID: f.agent.ID})
	r.Error(err)
	delete(f.access.hiddenAgents, f.agent.ID)

	other := &types.Agent{ID: nextID(), ProjectID: seedAgentProject(t, f.s, types.ProjectStatusDraft).ID, Handle: "elsewhere", CreatedAt: *now()}
	r.NoError(store.CreateAgent(f.ctx, f.s, other))
	_, err = f.svc.AddFile(f.ctx, f.kb.ID, "scan.pdf", "", int64(len(data)), bytes.NewReader(data), KnowledgeReader{AgentID: other.ID})
	r.Error(err)

	set, _, err := f.svc.Sources(f.ctx, f.kb.ID, filter.Paging{})
	r.NoError(err)
	r.Empty(set)
}

// TL;DR: a long scan is read up to its first 100 scanned pages and says how
// many it has.
func TestKnowledgeScans_ALongScanStopsAtTheCap(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)

	src := f.add(t, "manual.pdf", scanPDF(make([]string, 105)...), KnowledgeReader{AgentID: f.agent.ID})
	r.Equal(types.KnowledgeSourceStatusReady, src.Status, src.Error)
	r.Equal(105, src.Scan.Pages)
	r.Equal(100, src.Scan.PagesRead)
	r.Equal(20, f.model.count())
}

// TL;DR: without an agent (the MCP tools) a scan is not read: a file that is
// all scans or a picture fails saying where scans are read, and a PDF that
// mixes text and scans keeps its text pages.
func TestKnowledgeScans_WithoutAnAgentNothingIsRead(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)

	src := f.add(t, "scan.pdf", scanPDF("", ""), KnowledgeReader{})
	r.Equal(types.KnowledgeSourceStatusFailed, src.Status)
	r.Contains(src.Error, "added from an agent's editor")

	src = f.add(t, "photo.png", picturePNG(t), KnowledgeReader{})
	r.Equal(types.KnowledgeSourceStatusFailed, src.Status)
	r.Contains(src.Error, "added from an agent's editor")

	src = f.add(t, "mixed.pdf", scanPDF("Typed page", ""), KnowledgeReader{})
	r.Equal(types.KnowledgeSourceStatusReady, src.Status)
	r.Nil(src.Scan)
	r.Zero(f.model.count())
}

// TL;DR: a scan added for an agent not saved yet waits, and the agent's save
// has its provider read it.
func TestKnowledgeScans_ScansWaitForTheFirstSave(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)

	src := f.add(t, "scan.pdf", scanPDF("", ""), KnowledgeReader{New: true})
	r.Equal(types.KnowledgeSourceStatusWaiting, src.Status)
	r.Equal(2, src.Scan.Pages)
	r.Zero(f.model.count())

	f.svc.ReadWaiting(f.ctx, f.agent)
	src = f.stored(t, src.ID)
	r.Equal(types.KnowledgeSourceStatusReady, src.Status, src.Error)
	r.Equal(f.agent.ID, src.Scan.AgentID)
	r.Equal(1, f.model.count())

	t.Run("creating and saving an agent reads what waits", func(t *testing.T) {
		prev := DefaultKnowledge
		DefaultKnowledge = f.svc
		t.Cleanup(func() { DefaultKnowledge = prev })
		withAgentToolRegistry(t)
		withTAQService(t, f.s)
		agents := &agent{store: f.s, ac: permissiveAgentAccess{}}

		first := f.add(t, "first.pdf", scanPDF(""), KnowledgeReader{New: true})
		ag := &types.Agent{ProjectID: f.kb.ProjectID, Meta: types.AgentMeta{Short: "New helper"}}
		ag.Execution.Model.LLMProviderID = f.claude.ID
		ag.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{f.kb.ID}
		created, err := agents.Create(f.ctx, ag)
		require.NoError(t, err)
		require.Equal(t, types.KnowledgeSourceStatusReady, f.stored(t, first.ID).Status, "the first save reads it")

		second := f.add(t, "second.pdf", scanPDF(""), KnowledgeReader{New: true})
		upd := created.Clone()
		upd.Meta.Short = "Renamed helper"
		_, err = agents.Update(f.ctx, upd)
		require.NoError(t, err)
		require.Equal(t, types.KnowledgeSourceStatusReady, f.stored(t, second.ID).Status, "a later save reads what still waits")
	})
}

// TL;DR: a scan being read when the server stopped is marked failed on the
// next start, saying to read it again.
func TestKnowledgeScans_AStoppedReadFails(t *testing.T) {
	f := newScanFixture(t)
	r := require.New(t)
	f.svc.background = func(func()) {}

	reading := f.add(t, "scan.pdf", scanPDF(""), KnowledgeReader{AgentID: f.agent.ID})
	r.Equal(types.KnowledgeSourceStatusPending, reading.Status)
	waiting := f.add(t, "wait.pdf", scanPDF(""), KnowledgeReader{New: true})

	r.NoError(f.svc.StopUnfinishedReads(f.ctx))
	got := f.stored(t, reading.ID)
	r.Equal(types.KnowledgeSourceStatusFailed, got.Status)
	r.Equal("Reading stopped before it finished. Read it again.", got.Error)
	r.Equal(types.KnowledgeSourceStatusWaiting, f.stored(t, waiting.ID).Status, "a scan that waits keeps waiting")

	_, err := f.svc.Refresh(f.ctx, f.kb.ID, reading.ID, KnowledgeReader{AgentID: f.agent.ID})
	r.NoError(err)
	r.Equal(types.KnowledgeSourceStatusPending, f.stored(t, reading.ID).Status, "read it again starts over")
}
