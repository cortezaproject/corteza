package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// memoryAttachments keeps knowledge files in memory.
type memoryAttachments struct {
	files   map[uint64][]byte
	meta    map[uint64]*types.Attachment
	deleted map[uint64]bool
}

func newMemoryAttachments() *memoryAttachments {
	return &memoryAttachments{files: map[uint64][]byte{}, meta: map[uint64]*types.Attachment{}, deleted: map[uint64]bool{}}
}

func (m *memoryAttachments) FindByID(_ context.Context, id uint64) (*types.Attachment, error) {
	if a, ok := m.meta[id]; ok {
		return a, nil
	}
	return nil, errors.New("no attachment")
}

func (m *memoryAttachments) CreateKnowledgeAttachment(_ context.Context, _ uint64, name string, _ int64, fh io.ReadSeeker) (*types.Attachment, error) {
	data, err := io.ReadAll(fh)
	if err != nil {
		return nil, err
	}
	a := &types.Attachment{ID: nextID(), Name: name, Kind: types.AttachmentKindKnowledge}
	m.files[a.ID], m.meta[a.ID] = data, a
	return a, nil
}

type nopCloser struct{ io.ReadSeeker }

func (nopCloser) Close() error { return nil }

func (m *memoryAttachments) OpenOriginal(a *types.Attachment) (io.ReadSeekCloser, error) {
	return nopCloser{bytes.NewReader(m.files[a.ID])}, nil
}

func (m *memoryAttachments) DeleteByID(_ context.Context, id uint64) error {
	m.deleted[id] = true
	return nil
}

// knowledgeAccess lets the caller read and change only the knowledge bases
// it names, and read every agent but the ones it hides.
type knowledgeAccess struct{ read, update, hiddenAgents map[uint64]bool }

func (a knowledgeAccess) CanReadAgent(_ context.Context, ag *types.Agent) bool {
	return !a.hiddenAgents[ag.ID]
}

func (a knowledgeAccess) CanReadKnowledgeBase(_ context.Context, kb *types.KnowledgeBase) bool {
	return a.read[kb.ID]
}
func (a knowledgeAccess) CanUpdateKnowledgeBase(_ context.Context, kb *types.KnowledgeBase) bool {
	return a.update[kb.ID]
}

// stubRecords answers a records search from a fixed list and remembers what
// it was asked.
type stubRecords struct {
	records []KnowledgeRecord
	asked   []string
}

func (r *stubRecords) SearchKnowledgeRecords(_ context.Context, namespaceID, moduleID uint64, fields, words []string, _ uint) ([]KnowledgeRecord, error) {
	r.asked = append(r.asked, fmt.Sprintf("%d/%d %v %v", namespaceID, moduleID, fields, words))
	var out []KnowledgeRecord
	for _, rec := range r.records {
		if rec.ModuleID == moduleID {
			out = append(out, rec)
		}
	}
	return out, nil
}

type knowledgeFixture struct {
	ctx    context.Context
	s      store.Storer
	svc    *knowledgeService
	att    *memoryAttachments
	recs   *stubRecords
	access knowledgeAccess
	pages  map[string]string
}

func newKnowledgeFixture(t *testing.T) *knowledgeFixture {
	t.Helper()
	ctx, s := newScenarioTestStore(t)
	f := &knowledgeFixture{
		ctx:    ctx,
		s:      s,
		att:    newMemoryAttachments(),
		recs:   &stubRecords{},
		access: knowledgeAccess{read: map[uint64]bool{}, update: map[uint64]bool{}, hiddenAgents: map[uint64]bool{}},
		pages:  map[string]string{},
	}
	f.svc = Knowledge(s, f.access, f.att)
	f.svc.SetRecordSearcher(f.recs)
	f.svc.fetch = func(_ context.Context, address string) ([]byte, string, error) {
		body, ok := f.pages[address]
		if !ok {
			return nil, "", KnowledgeBaseErrFetchFailed()
		}
		return []byte(body), "text/html", nil
	}
	return f
}

// kb stores a knowledge base in a project of the given status that the
// caller may read and change.
func (f *knowledgeFixture) kb(t *testing.T, status types.ProjectStatus) *types.KnowledgeBase {
	t.Helper()
	p := seedAgentProject(t, f.s, status)
	kb := &types.KnowledgeBase{ID: nextID(), ProjectID: p.ID, Title: "Handbook", CreatedAt: *now()}
	require.NoError(t, store.CreateKnowledgeBase(f.ctx, f.s, kb))
	f.access.read[kb.ID], f.access.update[kb.ID] = true, true
	return kb
}

func (f *knowledgeFixture) addFile(t *testing.T, kbID uint64, name, body string) (*types.KnowledgeSource, error) {
	t.Helper()
	return f.svc.AddFile(f.ctx, kbID, name, "", int64(len(body)), strings.NewReader(body), KnowledgeReader{})
}

func passageCount(t *testing.T, f *knowledgeFixture, sourceID uint64) int {
	t.Helper()
	pp, _, err := store.SearchKnowledgePassages(f.ctx, f.s, types.KnowledgePassageFilter{SourceID: []uint64{sourceID}})
	require.NoError(t, err)
	return len(pp)
}

const refundPolicy = "# Refund policy\n\n## Refunds\n\nRefunds are paid within 14 days of the return arriving.\n\n## Invoices\n\nOrders paid by invoice are credited to the account.\n"

// TL;DR: a file added to a knowledge base is split into passages that a
// search returns with the file's title and where in the file each sits.
func TestKnowledge_AddFileAndSearch(t *testing.T) {
	f := newKnowledgeFixture(t)
	kb := f.kb(t, types.ProjectStatusDraft)

	src, err := f.addFile(t, kb.ID, "refunds.md", refundPolicy)
	require.NoError(t, err)
	require.Equal(t, types.KnowledgeSourceStatusReady, src.Status)
	require.Equal(t, "refunds.md", src.Title)
	require.Equal(t, 2, src.Passages)
	require.Equal(t, 2, passageCount(t, f, src.ID))

	hits, err := f.svc.Search(f.ctx, []uint64{kb.ID}, "how long do refunds take", 5)
	require.NoError(t, err)
	require.NotEmpty(t, hits)
	require.Equal(t, KnowledgeHitFile, hits[0].Kind)
	require.Equal(t, "Refunds", hits[0].Ref)
	require.Equal(t, src.ID, hits[0].SourceID)
	require.Equal(t, src.AttachmentID, hits[0].AttachmentID)
	require.Contains(t, hits[0].Text, "14 days")

	t.Run("a source added later is found without a restart", func(t *testing.T) {
		_, err := f.addFile(t, kb.ID, "shipping.txt", "Parcels ship within two working days.")
		require.NoError(t, err)
		hits, err := f.svc.Search(f.ctx, []uint64{kb.ID}, "parcels ship", 5)
		require.NoError(t, err)
		require.NotEmpty(t, hits)
		require.Equal(t, "shipping.txt", hits[0].Title)
	})

	t.Run("sources list oldest first, a page at a time", func(t *testing.T) {
		first, out, err := f.svc.Sources(f.ctx, kb.ID, filter.Paging{Limit: 1})
		require.NoError(t, err)
		require.Len(t, first, 1)
		require.Equal(t, "refunds.md", first[0].Title)
		require.NotNil(t, out.NextPage)

		rest, _, err := f.svc.Sources(f.ctx, kb.ID, filter.Paging{Limit: 1, PageCursor: out.NextPage})
		require.NoError(t, err)
		require.Len(t, rest, 1)
		require.Equal(t, "shipping.txt", rest[0].Title)
	})
}

// TL;DR: a file that cannot be read is either refused before it is stored
// (wrong type, too large) or kept as failed with the reason, and never
// searched.
func TestKnowledge_FilesThatCannotBeRead(t *testing.T) {
	f := newKnowledgeFixture(t)
	kb := f.kb(t, types.ProjectStatusDraft)

	_, err := f.addFile(t, kb.ID, "slides.key", "keynote bytes")
	require.ErrorContains(t, err, "cannot be read")

	_, err = f.svc.AddFile(f.ctx, kb.ID, "huge.txt", "", KnowledgeFileMaxBytes+1, strings.NewReader("x"), KnowledgeReader{})
	require.ErrorContains(t, err, "too large")

	src, err := f.addFile(t, kb.ID, "empty.md", "   \n\n  ")
	require.ErrorContains(t, err, "no text")
	require.Equal(t, types.KnowledgeSourceStatusFailed, src.Status)
	require.Equal(t, "This file has no text to read; it may be a scan.", src.Error)

	set, _, err := f.svc.Sources(f.ctx, kb.ID, filter.Paging{})
	require.NoError(t, err)
	require.Len(t, set, 1, "only the failed file is kept; refused ones are not stored")
	require.Len(t, f.att.files, 1, "a refused file is not stored either")
}

// TL;DR: a web page is fetched, its title taken from the page, and a page
// that cannot be fetched is kept as failed; only web addresses are accepted.
func TestKnowledge_AddURL(t *testing.T) {
	f := newKnowledgeFixture(t)
	kb := f.kb(t, types.ProjectStatusDraft)
	f.pages["https://example.com/returns"] = `<html><head><title>Returns</title></head><body><nav>Menu</nav><h1>Returns</h1><p>Send items back within 30 days.</p></body></html>`

	src, err := f.svc.AddURL(f.ctx, kb.ID, " https://example.com/returns#top ", "", KnowledgeReader{})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/returns", src.URL)
	require.Equal(t, "Returns", src.Title)
	require.Equal(t, types.KnowledgeSourceStatusReady, src.Status)

	hits, err := f.svc.Search(f.ctx, []uint64{kb.ID}, "send back", 5)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	require.Equal(t, KnowledgeHitURL, hits[0].Kind)
	require.Equal(t, "https://example.com/returns", hits[0].URL)
	require.NotContains(t, hits[0].Text, "Menu")

	failed, err := f.svc.AddURL(f.ctx, kb.ID, "https://example.com/missing", "Missing", KnowledgeReader{})
	require.ErrorContains(t, err, "could not be fetched")
	require.Equal(t, types.KnowledgeSourceStatusFailed, failed.Status)

	for _, bad := range []string{"ftp://example.com/x", "javascript:alert(1)", "example.com/no-scheme", "https://user:pw@example.com/"} {
		_, err := f.svc.AddURL(f.ctx, kb.ID, bad, "", KnowledgeReader{})
		require.ErrorContains(t, err, "not a web page address", bad)
	}
}

// TL;DR: refreshing a source whose text is unchanged keeps its passages; a
// changed page replaces them.
func TestKnowledge_Refresh(t *testing.T) {
	f := newKnowledgeFixture(t)
	kb := f.kb(t, types.ProjectStatusDraft)
	f.pages["https://example.com/faq"] = "<p>Opening hours are nine to five.</p>"

	src, err := f.svc.AddURL(f.ctx, kb.ID, "https://example.com/faq", "FAQ", KnowledgeReader{})
	require.NoError(t, err)
	before, _, err := store.SearchKnowledgePassages(f.ctx, f.s, types.KnowledgePassageFilter{SourceID: []uint64{src.ID}})
	require.NoError(t, err)

	_, err = f.svc.Refresh(f.ctx, kb.ID, src.ID, KnowledgeReader{})
	require.NoError(t, err)
	same, _, err := store.SearchKnowledgePassages(f.ctx, f.s, types.KnowledgePassageFilter{SourceID: []uint64{src.ID}})
	require.NoError(t, err)
	require.Equal(t, before[0].ID, same[0].ID, "unchanged text keeps its passages")

	f.pages["https://example.com/faq"] = "<p>Opening hours are eight to four.</p>"
	_, err = f.svc.Refresh(f.ctx, kb.ID, src.ID, KnowledgeReader{})
	require.NoError(t, err)

	hits, err := f.svc.Search(f.ctx, []uint64{kb.ID}, "opening hours", 5)
	require.NoError(t, err)
	require.Len(t, hits, 1)
	require.Contains(t, hits[0].Text, "eight to four")

	_, err = f.svc.Refresh(f.ctx, kb.ID, nextID(), KnowledgeReader{})
	require.ErrorContains(t, err, "knowledge source not found")
}

// TL;DR: removing a source removes its passages, and its file once no other
// source (a copy in another version) still reads it.
func TestKnowledge_RemoveSource(t *testing.T) {
	f := newKnowledgeFixture(t)
	kb := f.kb(t, types.ProjectStatusDraft)

	src, err := f.addFile(t, kb.ID, "refunds.md", refundPolicy)
	require.NoError(t, err)

	other := f.kb(t, types.ProjectStatusDraft)
	copied := *src
	copied.ID, copied.KnowledgeBaseID = nextID(), other.ID
	require.NoError(t, store.CreateKnowledgeSource(f.ctx, f.s, &copied))

	require.NoError(t, f.svc.RemoveSource(f.ctx, kb.ID, src.ID))
	require.Zero(t, passageCount(t, f, src.ID))
	require.False(t, f.att.deleted[src.AttachmentID], "the copy still reads the file")

	require.NoError(t, f.svc.RemoveSource(f.ctx, other.ID, copied.ID))
	require.True(t, f.att.deleted[src.AttachmentID])

	require.ErrorContains(t, f.svc.RemoveSource(f.ctx, kb.ID, copied.ID), "knowledge source not found")
}

// TL;DR: sources change only in a draft project, by someone who may change
// the knowledge base; a search reads only knowledge bases the caller may
// read, while an agent searches its own regardless.
func TestKnowledge_Access(t *testing.T) {
	f := newKnowledgeFixture(t)
	draft := f.kb(t, types.ProjectStatusDraft)
	live := f.kb(t, types.ProjectStatusActive)

	_, err := f.addFile(t, live.ID, "a.txt", "text")
	require.ErrorContains(t, err, "only draft projects can be modified")

	src, err := f.addFile(t, draft.ID, "a.txt", "Warranty lasts two years.")
	require.NoError(t, err)

	f.access.update[draft.ID] = false
	_, err = f.addFile(t, draft.ID, "b.txt", "text")
	require.ErrorContains(t, err, "not allowed to update")
	require.ErrorContains(t, f.svc.RemoveSource(f.ctx, draft.ID, src.ID), "not allowed to update")

	f.access.read[draft.ID] = false
	_, err = f.svc.Search(f.ctx, []uint64{draft.ID}, "warranty", 5)
	require.ErrorContains(t, err, "not allowed to read")
	_, _, err = f.svc.Sources(f.ctx, draft.ID, filter.Paging{})
	require.ErrorContains(t, err, "not allowed to read")

	hits, err := f.svc.SearchForAgent(f.ctx, []uint64{draft.ID, nextID()}, "warranty", 5)
	require.NoError(t, err)
	require.Len(t, hits, 1, "an agent reads its own knowledge; a missing one is skipped")
}

// TL;DR: a knowledge base's records are searched live, only in the modules it
// lists fields for, and rank together with its passages.
func TestKnowledge_Records(t *testing.T) {
	f := newKnowledgeFixture(t)
	kb := f.kb(t, types.ProjectStatusDraft)
	kb.Context = &types.KnowledgeBaseContext{Namespaces: []types.KnowledgeBaseNamespaceContext{{
		NamespaceID: 7,
		ModuleIDs:   types.KnowledgeBaseIDList{70, 71},
		Fields:      []types.KnowledgeBaseModuleFields{{ModuleID: 70, Fields: []string{"Notes", "Status"}}},
	}}}
	require.NoError(t, store.UpdateKnowledgeBase(f.ctx, f.s, kb))

	f.recs.records = []KnowledgeRecord{
		{ID: 701, NamespaceID: 7, ModuleID: 70, ModuleName: "Orders", Title: "Order 10423", Text: "Notes: refund approved for the broken kettle\nStatus: refunded"},
		{ID: 702, NamespaceID: 7, ModuleID: 70, ModuleName: "Orders", Title: "Order 10424", Text: "Notes: delivered\nStatus: closed"},
		{ID: 711, NamespaceID: 7, ModuleID: 71, ModuleName: "Customers", Title: "Ana", Text: "refund refund refund"},
	}
	_, err := f.addFile(t, kb.ID, "refunds.md", refundPolicy)
	require.NoError(t, err)

	hits, err := f.svc.Search(f.ctx, []uint64{kb.ID}, "kettle refund", 5)
	require.NoError(t, err)

	require.Equal(t, []string{"7/70 [Notes Status] [kettle refund]"}, f.recs.asked, "module 71 has no fields chosen and is not asked")
	require.Equal(t, KnowledgeHitRecord, hits[0].Kind, "the record holding both words ranks first")
	require.Equal(t, uint64(701), hits[0].RecordID)
	require.Equal(t, "Order 10423", hits[0].Title)
	require.Equal(t, "Orders", hits[0].Ref)
	for _, h := range hits {
		require.NotEqual(t, uint64(702), h.RecordID, "a record sharing no word with the query is not a hit")
	}
}
