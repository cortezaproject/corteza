package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	httpRestricted "github.com/crusttech/human/server/pkg/http"
	"github.com/crusttech/human/server/pkg/knowledge"
	"github.com/crusttech/human/server/store"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
)

const (
	// KnowledgeFileMaxBytes is the largest file a knowledge base takes.
	KnowledgeFileMaxBytes = 20 << 20
	// knowledgePageMaxBytes is the most of a web page that is read.
	knowledgePageMaxBytes = 5 << 20
	// knowledgeSourceMaxPassages caps the passages one source is split into.
	knowledgeSourceMaxPassages = 5000
	// knowledgeRecordCandidates caps the records one module contributes to a
	// search before they are ranked.
	knowledgeRecordCandidates = 100
	// KnowledgeSearchMaxLimit is the most passages one search returns.
	KnowledgeSearchMaxLimit = 20

	knowledgeFetchTimeout = 20 * time.Second
)

// The kinds of hit a knowledge search returns.
const (
	KnowledgeHitFile   = types.KnowledgeSourceKindFile
	KnowledgeHitURL    = types.KnowledgeSourceKindURL
	KnowledgeHitRecord = "record"
)

// KnowledgeHit is one passage or record a knowledge search found.
type KnowledgeHit = agenticRuntime.KnowledgeHit

type (
	// KnowledgeRecord is one record a knowledge search matched, with the
	// values of the fields it searched rendered as text.
	KnowledgeRecord struct {
		ID          uint64
		NamespaceID uint64
		ModuleID    uint64
		ModuleName  string
		// Title names the record: its first searched value.
		Title string
		Text  string
	}

	// KnowledgeRecordSearcher finds the records of a module whose fields
	// contain one of the words, as the person asking: records they cannot
	// read are never returned, and fields they cannot read are neither
	// searched nor returned.
	KnowledgeRecordSearcher interface {
		SearchKnowledgeRecords(ctx context.Context, namespaceID, moduleID uint64, fields, words []string, limit uint) ([]KnowledgeRecord, error)
	}

	knowledgeAccessController interface {
		CanReadKnowledgeBase(context.Context, *types.KnowledgeBase) bool
		CanUpdateKnowledgeBase(context.Context, *types.KnowledgeBase) bool
		CanReadAgent(context.Context, *types.Agent) bool
	}

	// KnowledgeReader is whose AI provider reads the scanned pages and
	// pictures of a file or page being added or read again: the agent whose
	// editor adds it, or with New an agent not saved yet, whose first save
	// reads them. With neither, a scan is not read.
	KnowledgeReader struct {
		AgentID uint64
		New     bool
	}

	// knowledgeInput is what a source is read from.
	knowledgeInput struct {
		name    string
		format  knowledge.Format
		picture bool
		data    []byte
		readErr error
	}

	knowledgeAttachments interface {
		FindByID(ctx context.Context, ID uint64) (*types.Attachment, error)
		CreateKnowledgeAttachment(ctx context.Context, knowledgeBaseID uint64, name string, size int64, fh io.ReadSeeker) (*types.Attachment, error)
		OpenOriginal(att *types.Attachment) (io.ReadSeekCloser, error)
		DeleteByID(ctx context.Context, ID uint64) error
	}

	knowledgeService struct {
		store       store.Storer
		ac          knowledgeAccessController
		attachments knowledgeAttachments
		records     KnowledgeRecordSearcher

		// fetch reads a web page; the restricted client unless a test sets it.
		fetch func(ctx context.Context, address string) (body []byte, contentType string, err error)

		// scans reads scanned pages and pictures through an AI provider.
		scans scanReader
		// background runs the reading of scans; a test runs it in place.
		background func(func())

		mu    sync.Mutex
		cache map[string]*knowledgeIndex
	}

	// knowledgeIndex is the BM25 index over the passages of a set of
	// knowledge bases, valid while their sources are as version says.
	knowledgeIndex struct {
		version  string
		index    *knowledge.Index
		passages map[uint64]*types.KnowledgePassage
		sources  map[uint64]*types.KnowledgeSource
	}
)

// Knowledge is the service behind knowledge sources and knowledge search.
func Knowledge(s store.Storer, ac knowledgeAccessController, att knowledgeAttachments) *knowledgeService {
	return &knowledgeService{
		store:       s,
		ac:          ac,
		attachments: att,
		fetch:       fetchPage,
		background:  func(fn func()) { go fn() },
		cache:       map[string]*knowledgeIndex{},
	}
}

// ParseKnowledgeReader reads the agent a request names: its ID, "new" for an
// agent not saved yet, or nothing.
func ParseKnowledgeReader(s string) (KnowledgeReader, error) {
	switch s = strings.TrimSpace(s); s {
	case "", "0":
		return KnowledgeReader{}, nil
	case "new":
		return KnowledgeReader{New: true}, nil
	}
	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return KnowledgeReader{}, AgentErrInvalidID()
	}
	return KnowledgeReader{AgentID: id}, nil
}

// SetRecordSearcher gives the service the compose side it searches records
// through. Without one, a knowledge base's records are not searched.
func (svc *knowledgeService) SetRecordSearcher(r KnowledgeRecordSearcher) {
	svc.records = r
}

// Sources lists the files and web pages of a knowledge base, oldest first,
// a page at a time when paging has a limit.
func (svc *knowledgeService) Sources(ctx context.Context, knowledgeBaseID uint64, paging filter.Paging) (types.KnowledgeSourceSet, types.KnowledgeSourceFilter, error) {
	f := types.KnowledgeSourceFilter{KnowledgeBaseID: []uint64{knowledgeBaseID}, Paging: paging}
	if _, err := svc.readable(ctx, knowledgeBaseID); err != nil {
		return nil, f, err
	}
	if err := f.Sort.Set("id"); err != nil {
		return nil, f, err
	}
	return store.SearchKnowledgeSources(ctx, svc.store, f)
}

// AddFile stores a file in a knowledge base and indexes its text. A file
// whose text cannot be read is still added, marked failed with the reason, so
// the person who added it sees why.
func (svc *knowledgeService) AddFile(ctx context.Context, knowledgeBaseID uint64, name, title string, size int64, fh io.ReadSeeker, reader KnowledgeReader) (*types.KnowledgeSource, error) {
	kb, err := svc.writable(ctx, knowledgeBaseID)
	if err != nil {
		return nil, err
	}
	if err = svc.checkReader(ctx, kb, reader); err != nil {
		return nil, err
	}

	if size > KnowledgeFileMaxBytes {
		return nil, KnowledgeBaseErrFileTooLarge()
	}
	if knowledge.FormatOf(name, "") == "" && !knowledge.IsPicture(name, "") {
		return nil, KnowledgeBaseErrUnsupportedFile()
	}

	att, err := svc.attachments.CreateKnowledgeAttachment(ctx, kb.ID, name, size, fh)
	if err != nil {
		return nil, err
	}

	src := svc.newSource(ctx, kb, types.KnowledgeSourceKindFile, firstNonEmpty(title, name))
	src.AttachmentID = att.ID

	if _, err = fh.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(fh, KnowledgeFileMaxBytes+1))
	if err != nil {
		return nil, err
	}

	return src, svc.indexNew(ctx, kb, src, fileInput(att, data, nil), reader)
}

func fileInput(att *types.Attachment, data []byte, readErr error) knowledgeInput {
	return knowledgeInput{
		name:    att.Name,
		format:  knowledge.FormatOf(att.Name, att.Meta.Original.Mimetype),
		picture: knowledge.IsPicture(att.Name, att.Meta.Original.Mimetype),
		data:    data,
		readErr: readErr,
	}
}

func pageInput(address string, body []byte, contentType string, fetchErr error) knowledgeInput {
	in := knowledgeInput{
		name:    path.Base(address),
		format:  knowledge.FormatOf(path.Base(address), contentType),
		picture: knowledge.IsPicture(path.Base(address), contentType) || knowledge.IsPicture("", contentType),
		data:    body,
		readErr: fetchErr,
	}
	if in.picture {
		in.format = ""
	} else if in.format == "" && fetchErr == nil {
		in.format = knowledge.FormatHTML
	}
	return in
}

// AddURL adds a web page to a knowledge base and indexes its text.
func (svc *knowledgeService) AddURL(ctx context.Context, knowledgeBaseID uint64, address, title string, reader KnowledgeReader) (*types.KnowledgeSource, error) {
	kb, err := svc.writable(ctx, knowledgeBaseID)
	if err != nil {
		return nil, err
	}
	if err = svc.checkReader(ctx, kb, reader); err != nil {
		return nil, err
	}

	if address, err = pageAddress(address); err != nil {
		return nil, err
	}

	src := svc.newSource(ctx, kb, types.KnowledgeSourceKindURL, title)
	src.URL = address

	body, contentType, fetchErr := svc.fetch(ctx, address)
	return src, svc.indexNew(ctx, kb, src, pageInput(address, body, contentType, fetchErr), reader)
}

// Refresh reads a source again: a file from its stored copy, a page from the
// web. Text that has not changed keeps its passages, and a source whose scans
// are being read is left to finish.
func (svc *knowledgeService) Refresh(ctx context.Context, knowledgeBaseID, sourceID uint64, reader KnowledgeReader) (*types.KnowledgeSource, error) {
	kb, err := svc.writable(ctx, knowledgeBaseID)
	if err != nil {
		return nil, err
	}
	if err = svc.checkReader(ctx, kb, reader); err != nil {
		return nil, err
	}
	src, err := svc.source(ctx, knowledgeBaseID, sourceID)
	if err != nil {
		return nil, err
	}
	if src.Status == types.KnowledgeSourceStatusPending {
		return src, nil
	}

	return src, svc.index(ctx, kb, src, svc.input(ctx, src), reader)
}

// input reads what a source is made of again: a file's stored copy or the
// page from the web.
func (svc *knowledgeService) input(ctx context.Context, src *types.KnowledgeSource) knowledgeInput {
	switch src.Kind {
	case types.KnowledgeSourceKindFile:
		att, err := svc.attachments.FindByID(ctx, src.AttachmentID)
		if err != nil {
			return knowledgeInput{readErr: err}
		}
		var data []byte
		rc, err := svc.attachments.OpenOriginal(att)
		if err == nil {
			data, err = io.ReadAll(io.LimitReader(rc, KnowledgeFileMaxBytes+1))
			rc.Close()
		}
		return fileInput(att, data, err)
	default:
		data, contentType, fetchErr := svc.fetch(ctx, src.URL)
		return pageInput(src.URL, data, contentType, fetchErr)
	}
}

// RemoveSource removes a file or page and its passages from a knowledge base.
// A file is deleted unless another source, in another version of the
// project, still reads it.
func (svc *knowledgeService) RemoveSource(ctx context.Context, knowledgeBaseID, sourceID uint64) error {
	if _, err := svc.writable(ctx, knowledgeBaseID); err != nil {
		return err
	}
	src, err := svc.source(ctx, knowledgeBaseID, sourceID)
	if err != nil {
		return err
	}

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if err := deleteKnowledgePassages(ctx, s, src.ID); err != nil {
			return err
		}
		return store.DeleteKnowledgeSource(ctx, s, src)
	})
	if err != nil {
		return err
	}

	if src.AttachmentID == 0 {
		return nil
	}
	others, _, err := store.SearchKnowledgeSources(ctx, svc.store, types.KnowledgeSourceFilter{AttachmentID: src.AttachmentID})
	if err != nil || len(others) > 0 {
		return err
	}
	return svc.attachments.DeleteByID(ctx, src.AttachmentID)
}

// Search finds the passages and records of knowledge bases the caller may
// read that best match the query.
func (svc *knowledgeService) Search(ctx context.Context, knowledgeBaseIDs []uint64, query string, limit int) ([]KnowledgeHit, error) {
	kbs := make(types.KnowledgeBaseSet, 0, len(knowledgeBaseIDs))
	for _, id := range knowledgeBaseIDs {
		kb, err := svc.readable(ctx, id)
		if err != nil {
			return nil, err
		}
		kbs = append(kbs, kb)
	}
	return svc.search(ctx, kbs, query, limit)
}

// SearchForAgent searches the knowledge bases an agent is configured with.
// Their files and pages are part of the agent, so reading them takes no
// permission of the caller's own; their records are still searched as the
// caller. A knowledge base that is gone is skipped.
func (svc *knowledgeService) SearchForAgent(ctx context.Context, knowledgeBaseIDs []uint64, query string, limit int) ([]KnowledgeHit, error) {
	kbs := make(types.KnowledgeBaseSet, 0, len(knowledgeBaseIDs))
	for _, id := range knowledgeBaseIDs {
		kb, err := store.LookupKnowledgeBaseByID(ctx, svc.store, id)
		if err != nil || kb.DeletedAt != nil {
			continue
		}
		kbs = append(kbs, kb)
	}
	return svc.search(ctx, kbs, query, limit)
}

func (svc *knowledgeService) search(ctx context.Context, kbs types.KnowledgeBaseSet, query string, limit int) ([]KnowledgeHit, error) {
	if limit <= 0 {
		limit = 5
	}
	limit = min(limit, KnowledgeSearchMaxLimit)
	if strings.TrimSpace(query) == "" || len(kbs) == 0 {
		return nil, nil
	}

	ix, err := svc.indexFor(ctx, kbs)
	if err != nil {
		return nil, err
	}

	var (
		records []KnowledgeRecord
		recKB   []uint64
		words   = knowledge.QueryWords(query)
	)
	if svc.records != nil && len(words) > 0 {
		for _, kb := range kbs {
			if kb.Context == nil {
				continue
			}
			for _, ns := range kb.Context.Namespaces {
				for _, moduleID := range ns.ModuleIDs {
					fields := ns.FieldsOf(moduleID)
					if len(fields) == 0 {
						continue
					}
					rr, err := svc.records.SearchKnowledgeRecords(ctx, ns.NamespaceID, moduleID, fields, words, knowledgeRecordCandidates)
					if err != nil {
						// a module the caller cannot search adds nothing
						continue
					}
					for _, r := range rr {
						records = append(records, r)
						recKB = append(recKB, kb.ID)
					}
				}
			}
		}
	}

	texts := make([]string, len(records))
	for i, r := range records {
		texts[i] = r.Text
	}

	hits := ix.index.SearchWith(query, limit, texts)
	out := make([]KnowledgeHit, 0, len(hits))
	for _, h := range hits {
		if h.Extra {
			r := records[h.ID]
			out = append(out, KnowledgeHit{
				Kind:            KnowledgeHitRecord,
				KnowledgeBaseID: recKB[h.ID],
				NamespaceID:     r.NamespaceID,
				ModuleID:        r.ModuleID,
				RecordID:        r.ID,
				Title:           r.Title,
				Ref:             r.ModuleName,
				Text:            r.Text,
				Score:           h.Score,
			})
			continue
		}

		p := ix.passages[h.ID]
		src := ix.sources[p.SourceID]
		out = append(out, KnowledgeHit{
			Kind:            src.Kind,
			KnowledgeBaseID: p.KnowledgeBaseID,
			SourceID:        src.ID,
			AttachmentID:    src.AttachmentID,
			URL:             src.URL,
			Title:           src.Title,
			Ref:             p.Ref,
			Heading:         p.Heading,
			Text:            p.Text,
			Score:           h.Score,
		})
	}
	return out, nil
}

// indexFor returns the index over these knowledge bases' passages, building
// it again when one of their sources changed since it was built.
func (svc *knowledgeService) indexFor(ctx context.Context, kbs types.KnowledgeBaseSet) (*knowledgeIndex, error) {
	ids := make([]uint64, len(kbs))
	for i, kb := range kbs {
		ids[i] = kb.ID
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	sources, _, err := store.SearchKnowledgeSources(ctx, svc.store, types.KnowledgeSourceFilter{KnowledgeBaseID: ids})
	if err != nil {
		return nil, err
	}

	var (
		key     = joinIDs(ids)
		version strings.Builder
		ready   []uint64
		byID    = map[uint64]*types.KnowledgeSource{}
	)
	sort.Slice(sources, func(i, j int) bool { return sources[i].ID < sources[j].ID })
	for _, s := range sources {
		if s.Status != types.KnowledgeSourceStatusReady {
			continue
		}
		ready = append(ready, s.ID)
		byID[s.ID] = s
		indexed := int64(0)
		if s.IndexedAt != nil {
			indexed = s.IndexedAt.UnixNano()
		}
		fmt.Fprintf(&version, "%d:%d:%d;", s.ID, indexed, s.Passages)
	}

	svc.mu.Lock()
	cached := svc.cache[key]
	svc.mu.Unlock()
	if cached != nil && cached.version == version.String() {
		return cached, nil
	}

	ix := &knowledgeIndex{version: version.String(), passages: map[uint64]*types.KnowledgePassage{}, sources: byID}
	var (
		pids  []uint64
		texts []string
	)
	if len(ready) > 0 {
		pp, _, err := store.SearchKnowledgePassages(ctx, svc.store, types.KnowledgePassageFilter{SourceID: ready})
		if err != nil {
			return nil, err
		}
		sort.Slice(pp, func(i, j int) bool {
			if pp[i].SourceID != pp[j].SourceID {
				return pp[i].SourceID < pp[j].SourceID
			}
			return pp[i].Ordinal < pp[j].Ordinal
		})
		for _, p := range pp {
			ix.passages[p.ID] = p
			pids = append(pids, p.ID)
			texts = append(texts, passageText(p))
		}
	}
	ix.index = knowledge.NewIndex(pids, texts)

	svc.mu.Lock()
	svc.cache[key] = ix
	svc.mu.Unlock()
	return ix, nil
}

// passageText is what a passage is matched on: its heading and its text.
func passageText(p *types.KnowledgePassage) string {
	if p.Heading == "" {
		return p.Text
	}
	return p.Heading + "\n" + p.Text
}

func (svc *knowledgeService) newSource(ctx context.Context, kb *types.KnowledgeBase, kind, title string) *types.KnowledgeSource {
	return &types.KnowledgeSource{
		ID:              nextID(),
		TenantID:        kb.TenantID,
		ProjectID:       kb.ProjectID,
		KnowledgeBaseID: kb.ID,
		Kind:            kind,
		Title:           strings.TrimSpace(title),
		Status:          types.KnowledgeSourceStatusPending,
		CreatedAt:       *now(),
		CreatedBy:       a.GetIdentityFromContext(ctx).Identity(),
	}
}

// indexNew stores a new source and indexes it. A source whose text could
// not be read is stored as failed, and the reason is returned too.
func (svc *knowledgeService) indexNew(ctx context.Context, kb *types.KnowledgeBase, src *types.KnowledgeSource, in knowledgeInput, reader KnowledgeReader) error {
	if err := store.CreateKnowledgeSource(ctx, svc.store, src); err != nil {
		return err
	}
	return svc.index(ctx, kb, src, in, reader)
}

// index extracts a source's text, splits it into passages and replaces the
// source's passages with them, recording the outcome on the source. Scanned
// pages and pictures are read by the reader's provider after index returns,
// with the source pending meanwhile; for an agent not saved yet they wait.
func (svc *knowledgeService) index(ctx context.Context, kb *types.KnowledgeBase, src *types.KnowledgeSource, in knowledgeInput, reader KnowledgeReader) error {
	if in.readErr != nil {
		return svc.fail(ctx, src, in.readErr)
	}
	if len(in.data) > KnowledgeFileMaxBytes {
		return svc.fail(ctx, src, KnowledgeBaseErrFileTooLarge())
	}

	hash := contentHash(in.data)
	if hash == src.ContentHash && src.Status == types.KnowledgeSourceStatusReady {
		src.IndexedAt, src.UpdatedAt = now(), now()
		return store.UpdateKnowledgeSource(ctx, svc.store, src)
	}

	scans, texts, err := scansOf(in)
	if err != nil {
		return svc.fail(ctx, src, err)
	}
	if scans > 0 {
		switch {
		case reader.New:
			src.Status = types.KnowledgeSourceStatusWaiting
			src.Error = ""
			src.Scan = &types.KnowledgeSourceScan{Pages: scans}
			src.UpdatedAt = now()
			return store.UpdateKnowledgeSource(ctx, svc.store, src)

		case reader.AgentID != 0:
			ag, err := store.LookupAgentByID(ctx, svc.store, reader.AgentID)
			if err != nil {
				return svc.fail(ctx, src, err)
			}
			return svc.startReading(ctx, kb, src, ag, in, texts)

		case in.picture || scans == len(texts):
			return svc.fail(ctx, src, KnowledgeBaseErrScanNeedsAgent())
		}
	}

	doc, err := knowledge.Extract(in.format, in.data)
	switch {
	case errors.Is(err, knowledge.ErrUnsupported):
		return svc.fail(ctx, src, KnowledgeBaseErrUnsupportedFile())
	case errors.Is(err, knowledge.ErrNoText):
		return svc.fail(ctx, src, KnowledgeBaseErrNoText())
	case err != nil:
		return svc.fail(ctx, src, err)
	}
	src.Scan = nil
	return svc.storePassages(ctx, svc.store, src, doc, hash)
}

// scansOf is how many of a file's pages an AI provider would have to read:
// a picture's one, or the pages of a PDF that hold no text, with each PDF
// page's text.
func scansOf(in knowledgeInput) (int, []string, error) {
	if in.picture {
		return 1, nil, nil
	}
	if in.format != knowledge.FormatPDF {
		return 0, nil, nil
	}
	texts, err := knowledge.PDFPageTexts(in.data)
	if err != nil {
		// Extract reports what is wrong with the PDF.
		return 0, nil, nil
	}
	return scannedPageCount(texts), texts, nil
}

// startReading marks a source pending and has the agent's provider read its
// scans in the background. With no provider to read them, it fails.
func (svc *knowledgeService) startReading(ctx context.Context, kb *types.KnowledgeBase, src *types.KnowledgeSource, ag *types.Agent, in knowledgeInput, texts []string) error {
	job, err := svc.scanJob(ctx, kb, ag)
	if err != nil {
		return svc.fail(ctx, src, err)
	}

	scans := 1
	if !in.picture {
		scans = scannedPageCount(texts)
	}
	src.Status = types.KnowledgeSourceStatusPending
	src.Error = ""
	src.Scan = &types.KnowledgeSourceScan{Pages: scans, AgentID: ag.ID}
	src.UpdatedAt = now()
	if err = store.UpdateKnowledgeSource(ctx, svc.store, src); err != nil {
		return err
	}

	readCtx := context.WithoutCancel(ctx)
	read := src.Clone()
	svc.background(func() { svc.readScans(readCtx, read, in, texts, job) })
	return nil
}

// readScans has the job's provider read a source's scanned pages or picture
// and stores the passages, or marks the source failed. A source removed while
// it was read is left alone.
func (svc *knowledgeService) readScans(ctx context.Context, src *types.KnowledgeSource, in knowledgeInput, texts []string, job knowledgeScanJob) {
	var (
		doc       knowledge.Document
		scansRead int
		err       error
	)
	if in.picture {
		var t agentFileText
		if t, err = svc.scans.picture(ctx, job.scanJob, in.name, in.data); err == nil {
			doc.Sections = []knowledge.Section{{Text: t.text}}
			scansRead = 1
		}
	} else {
		var pp scannedPages
		if pp, err = svc.scans.scannedPDF(ctx, job.scanJob, in.name, in.data, texts); err == nil {
			for i, t := range pp.texts {
				if t = strings.TrimSpace(t); t != "" {
					doc.Sections = append(doc.Sections, knowledge.Section{Ref: "p. " + strconv.Itoa(i+1), Text: t})
				}
			}
			scansRead = pp.scansRead
			if len(doc.Sections) == 0 {
				err = KnowledgeBaseErrNoText()
			}
		}
	}

	current, lookupErr := store.LookupKnowledgeSourceByID(ctx, svc.store, src.ID)
	if lookupErr != nil || current.Status != types.KnowledgeSourceStatusPending {
		return
	}
	if err != nil {
		_ = svc.fail(ctx, current, err)
		return
	}

	current.Scan = &types.KnowledgeSourceScan{
		Pages:     src.Scan.Pages,
		PagesRead: scansRead,
		ReadBy:    job.providerName,
		AgentID:   src.Scan.AgentID,
	}
	_ = svc.storePassages(ctx, svc.store, current, doc, contentHash(in.data))
}

// ReadWaiting reads the scans that wait for an agent's first save, in the
// knowledge bases the agent searches, with the provider it was saved with.
func (svc *knowledgeService) ReadWaiting(ctx context.Context, ag *types.Agent) {
	if svc == nil || ag == nil || len(ag.Behavior.KnowledgeBases) == 0 {
		return
	}
	sources, _, err := store.SearchKnowledgeSources(ctx, svc.store, types.KnowledgeSourceFilter{KnowledgeBaseID: ag.Behavior.KnowledgeBases})
	if err != nil {
		return
	}
	for _, src := range sources {
		if src.Status != types.KnowledgeSourceStatusWaiting {
			continue
		}
		kb, err := store.LookupKnowledgeBaseByID(ctx, svc.store, src.KnowledgeBaseID)
		if err != nil || kb.DeletedAt != nil {
			continue
		}
		in := svc.input(ctx, src)
		if in.readErr != nil {
			_ = svc.fail(ctx, src, in.readErr)
			continue
		}
		_, texts, _ := scansOf(in)
		_ = svc.startReading(ctx, kb, src, ag, in, texts)
	}
}

// StopUnfinishedReads marks failed the sources whose scans were being read
// when the server stopped.
func (svc *knowledgeService) StopUnfinishedReads(ctx context.Context) error {
	sources, _, err := store.SearchKnowledgeSources(ctx, svc.store, types.KnowledgeSourceFilter{})
	if err != nil {
		return err
	}
	for _, src := range sources {
		if src.Status == types.KnowledgeSourceStatusPending && src.Scan != nil {
			if err = svc.markFailed(ctx, src, KnowledgeBaseErrReadingStopped()); err != nil {
				return err
			}
		}
	}
	return nil
}

// fail marks a source failed with the reason, and returns the reason.
func (svc *knowledgeService) fail(ctx context.Context, src *types.KnowledgeSource, cause error) error {
	if err := svc.markFailed(ctx, src, cause); err != nil {
		return err
	}
	return cause
}

func (svc *knowledgeService) markFailed(ctx context.Context, src *types.KnowledgeSource, cause error) error {
	src.Status = types.KnowledgeSourceStatusFailed
	src.Error = failureText(cause)
	src.UpdatedAt = now()
	return store.UpdateKnowledgeSource(ctx, svc.store, src)
}

func contentHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// storePassages splits a document into passages, replaces the source's
// passages with them and marks the source ready.
func (svc *knowledgeService) storePassages(ctx context.Context, s store.Storer, src *types.KnowledgeSource, doc knowledge.Document, hash string) error {
	if src.Title == "" {
		src.Title = firstNonEmpty(doc.Title, src.URL)
	}

	passages := knowledge.Chunk(doc, knowledge.PassageWords)
	if len(passages) > knowledgeSourceMaxPassages {
		passages = passages[:knowledgeSourceMaxPassages]
	}

	return store.Tx(ctx, s, func(ctx context.Context, s store.Storer) error {
		if err := deleteKnowledgePassages(ctx, s, src.ID); err != nil {
			return err
		}

		rows := make([]*types.KnowledgePassage, len(passages))
		for i, p := range passages {
			rows[i] = &types.KnowledgePassage{
				ID:              nextID(),
				TenantID:        src.TenantID,
				KnowledgeBaseID: src.KnowledgeBaseID,
				SourceID:        src.ID,
				Ordinal:         i,
				Ref:             p.Ref,
				Heading:         p.Heading,
				Text:            p.Text,
			}
		}
		if len(rows) > 0 {
			if err := store.CreateKnowledgePassage(ctx, s, rows...); err != nil {
				return err
			}
		}

		src.Status = types.KnowledgeSourceStatusReady
		src.Error = ""
		src.Passages = len(rows)
		src.ContentHash = hash
		src.IndexedAt, src.UpdatedAt = now(), now()
		src.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		return store.UpdateKnowledgeSource(ctx, s, src)
	})
}

// failureText is what a failed source shows: the error's own message, without
// the wrapping a lower layer added.
func failureText(err error) string {
	msg := err.Error()
	if len(msg) > 1000 {
		msg = msg[:1000]
	}
	return msg
}

func deleteKnowledgePassages(ctx context.Context, s store.Storer, sourceID uint64) error {
	pp, _, err := store.SearchKnowledgePassages(ctx, s, types.KnowledgePassageFilter{SourceID: []uint64{sourceID}})
	if err != nil || len(pp) == 0 {
		return err
	}
	return store.DeleteKnowledgePassage(ctx, s, pp...)
}

// readable loads a knowledge base the caller may read.
func (svc *knowledgeService) readable(ctx context.Context, id uint64) (*types.KnowledgeBase, error) {
	kb, err := loadKnowledgeBase(ctx, svc.store, id)
	if err != nil {
		return nil, err
	}
	if kb.DeletedAt != nil {
		return nil, KnowledgeBaseErrNotFound()
	}
	if !svc.ac.CanReadKnowledgeBase(ctx, kb) {
		return nil, KnowledgeBaseErrNotAllowedToRead()
	}
	return kb, nil
}

// writable loads a knowledge base the caller may change, in a draft project.
func (svc *knowledgeService) writable(ctx context.Context, id uint64) (*types.KnowledgeBase, error) {
	kb, err := loadKnowledgeBase(ctx, svc.store, id)
	if err != nil {
		return nil, err
	}
	if kb.DeletedAt != nil {
		return nil, KnowledgeBaseErrNotFound()
	}
	if !svc.ac.CanUpdateKnowledgeBase(ctx, kb) {
		return nil, KnowledgeBaseErrNotAllowedToUpdate()
	}
	if err = guardProjectWritable(ctx, svc.store, kb.ProjectID); err != nil {
		return nil, err
	}
	return kb, nil
}

func (svc *knowledgeService) source(ctx context.Context, knowledgeBaseID, sourceID uint64) (*types.KnowledgeSource, error) {
	src, err := store.LookupKnowledgeSourceByID(ctx, svc.store, sourceID)
	if err != nil || src.KnowledgeBaseID != knowledgeBaseID {
		return nil, KnowledgeBaseErrSourceNotFound()
	}
	return src, nil
}

// pageAddress checks a web page address and returns it tidied.
func pageAddress(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return "", KnowledgeBaseErrInvalidURL()
	}
	u.Fragment = ""
	return u.String(), nil
}

// fetchPage reads a page through the restricted client, which refuses the
// networks the instance restricts (link-local unless configured otherwise),
// redirects included.
func fetchPage(ctx context.Context, address string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, knowledgeFetchTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", KnowledgeBaseErrInvalidURL()
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; knowledge-fetch/1.0)")
	req.Header.Set("Accept", "text/html,text/plain,text/markdown,application/pdf;q=0.9,*/*;q=0.5")

	rsp, err := httpRestricted.RestrictedClientWithTimeout(knowledgeFetchTimeout).Do(req)
	if err != nil {
		return nil, "", KnowledgeBaseErrFetchFailed().Wrap(err)
	}
	defer rsp.Body.Close()

	if rsp.StatusCode < 200 || rsp.StatusCode > 299 {
		return nil, "", KnowledgeBaseErrFetchFailed().Wrap(fmt.Errorf("the server answered %s", rsp.Status))
	}

	body, err := io.ReadAll(io.LimitReader(rsp.Body, knowledgePageMaxBytes))
	if err != nil {
		return nil, "", KnowledgeBaseErrFetchFailed().Wrap(err)
	}

	contentType, _, _ := mime.ParseMediaType(rsp.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = http.DetectContentType(body)
	}
	return bytes.TrimSpace(body), contentType, nil
}

func joinIDs(ids []uint64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatUint(id, 10)
	}
	return strings.Join(parts, ",")
}
