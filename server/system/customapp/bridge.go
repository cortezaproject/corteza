package customapp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	autoService "github.com/crusttech/human/server/automation/service"
	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"

	cmpAuto "github.com/crusttech/human/server/compose/automation"
	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// The bounds a page's calls are held to, the same as the webapp's host.
const (
	// MaxLimit is the most records one listing may ask for.
	MaxLimit = 500
	// MaxRefs is the most referenced records one call labels.
	MaxRefs = 500
	// MaxFile is the largest file files.read hands back.
	MaxFile = 5 * 1024 * 1024
	// MaxUpload is the largest file files.upload stores, decoded.
	MaxUpload = 10 * 1024 * 1024
	// MaxUsers is the most users one search hands back.
	MaxUsers = 50
)

// args is every argument any operation takes; each reads the ones it needs.
type args struct {
	Module       string          `json:"module"`
	RecordID     json.RawMessage `json:"recordID"`
	Filter       string          `json:"filter"`
	Sort         string          `json:"sort"`
	Limit        json.RawMessage `json:"limit"`
	PageCursor   string          `json:"pageCursor"`
	Dimension    json.RawMessage `json:"dimension"`
	Dimensions   json.RawMessage `json:"dimensions"`
	Metrics      string          `json:"metrics"`
	Values       []argValue      `json:"values"`
	Field        string          `json:"field"`
	AttachmentID json.RawMessage `json:"attachmentID"`
	Name         string          `json:"name"`
	DataURL      string          `json:"dataURL"`
	Automation   string          `json:"automation"`
	Input        json.RawMessage `json:"input"`
	Query        string          `json:"query"`
}

type argValue struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

type (
	listResult struct {
		Set            cmpTypes.RecordSet   `json:"set"`
		Refs           map[string]string    `json:"refs"`
		NextPageCursor *filter.PagingCursor `json:"nextPageCursor"`
	}

	readResult struct {
		Record *cmpTypes.Record  `json:"record"`
		Refs   map[string]string `json:"refs"`
	}

	writeResult struct {
		Record *cmpTypes.Record `json:"record"`
	}

	reportResult struct {
		Rows any               `json:"rows"`
		Refs map[string]string `json:"refs"`
	}

	moduleResult struct {
		Handle   string                  `json:"handle"`
		ModuleID string                  `json:"moduleID"`
		Name     string                  `json:"name"`
		Writable bool                    `json:"writable"`
		Fields   cmpTypes.ModuleFieldSet `json:"fields"`
	}

	fileResult struct {
		AttachmentID string `json:"attachmentID"`
		Name         string `json:"name"`
		Mimetype     string `json:"mimetype"`
		Size         int64  `json:"size"`
		DataURL      string `json:"dataURL,omitempty"`
	}

	userResult struct {
		UserID string `json:"userID"`
		Name   string `json:"name"`
		Email  string `json:"email"`
	}
)

// Where is the record a page is shown on, as the shell showing it says: a
// Custom block on a record page. A public page is shown on none.
type Where struct {
	ModuleID uint64 `json:"moduleID,string,omitempty"`
	RecordID uint64 `json:"recordID,string,omitempty"`
}

// Run answers one bridge call as the identity already on ctx, held to what the
// page declares.
func Run(ctx context.Context, meta *types.ApplicationSourceMeta, op string, raw json.RawMessage) (any, error) {
	return RunAt(ctx, meta, op, raw, Where{})
}

// RunAt is Run for a page shown on a record: an automation it runs gets that
// record as its `record` input, read as the identity on ctx.
func RunAt(ctx context.Context, meta *types.ApplicationSourceMeta, op string, raw json.RawMessage, where Where) (any, error) {
	if meta == nil {
		meta = &types.ApplicationSourceMeta{}
	}

	var a args
	if len(bytes.TrimSpace(raw)) > 0 && string(bytes.TrimSpace(raw)) != "null" {
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, fmt.Errorf("the arguments of %q could not be read: %v", op, err)
		}
	}

	b := &bridge{meta: meta, where: where}

	switch op {
	case "modules":
		return b.modules(ctx)
	case "records.list":
		return b.list(ctx, a)
	case "records.read":
		return b.read(ctx, a)
	case "records.report":
		return b.report(ctx, a)
	case "records.create":
		return b.create(ctx, a)
	case "records.update":
		return b.update(ctx, a)
	case "records.delete":
		return b.delete(ctx, a)
	case "files.list":
		return b.filesList(ctx, a)
	case "files.read":
		return b.filesRead(ctx, a)
	case "files.upload":
		return b.filesUpload(ctx, a)
	case "automation.run":
		return b.runAutomation(ctx, a)
	case "users.search":
		return b.searchUsers(ctx, a)
	case "user":
		return nil, nil
	default:
		return nil, fmt.Errorf("operation %q is not available to an app here", op)
	}
}

type bridge struct {
	meta  *types.ApplicationSourceMeta
	where Where
}

// moduleID resolves a declared module through the IDs stored with the page;
// a handle is never looked up.
func (b *bridge) moduleID(handle string) (uint64, error) {
	if handle == "" {
		return 0, errors.New("no module was named")
	}
	if !slices.Contains(b.meta.Modules, handle) {
		return 0, fmt.Errorf("module %q is not declared for this app", handle)
	}

	id, _ := strconv.ParseUint(b.meta.ModuleIDs[handle], 10, 64)
	if b.meta.NamespaceID == 0 || id == 0 {
		return 0, fmt.Errorf("module %q was not found in namespace %q", handle, b.meta.Namespace)
	}
	return id, nil
}

func (b *bridge) writableModuleID(handle string) (uint64, error) {
	if _, err := b.moduleID(handle); err != nil {
		return 0, err
	}
	if !slices.Contains(b.meta.Writes, handle) {
		return 0, fmt.Errorf("module %q is not declared as one this app may change", handle)
	}
	return b.moduleID(handle)
}

func (b *bridge) module(ctx context.Context, handle string) (*cmpTypes.Module, error) {
	id, err := b.moduleID(handle)
	if err != nil {
		return nil, err
	}
	return cmpService.DefaultModule.FindByID(ctx, b.meta.NamespaceID, id)
}

func (b *bridge) modules(ctx context.Context) (any, error) {
	out := make([]moduleResult, 0, len(b.meta.Modules))
	for _, handle := range b.meta.Modules {
		m, err := b.module(ctx, handle)
		if err != nil {
			return nil, err
		}
		out = append(out, moduleResult{
			Handle:   handle,
			ModuleID: strconv.FormatUint(m.ID, 10),
			Name:     m.Name,
			Writable: slices.Contains(b.meta.Writes, handle),
			Fields:   m.Fields,
		})
	}
	return out, nil
}

func (b *bridge) list(ctx context.Context, a args) (any, error) {
	m, err := b.module(ctx, a.Module)
	if err != nil {
		return nil, err
	}

	f := cmpTypes.RecordFilter{
		NamespaceID: b.meta.NamespaceID,
		ModuleID:    m.ID,
		Query:       a.Filter,
	}
	if err = f.Sort.Set(a.Sort); err != nil {
		return nil, err
	}
	if f.Paging, err = filter.NewPaging(capLimit(a.Limit), a.PageCursor); err != nil {
		return nil, err
	}
	if f.Sorting, err = filter.NewSorting(a.Sort); err != nil {
		return nil, err
	}

	set, _, f, err := cmpService.DefaultRecord.FindN(ctx, f)
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = cmpTypes.RecordSet{}
	}

	return listResult{Set: set, Refs: b.refs(ctx, m, set), NextPageCursor: f.NextPage}, nil
}

// capLimit is the page size asked for, at most MaxLimit; nothing usable asks
// for the most.
func capLimit(raw json.RawMessage) uint {
	asked, err := strconv.ParseFloat(strings.Trim(string(raw), `" `), 64)
	if err != nil || !(asked >= 1 && asked <= MaxLimit) {
		return MaxLimit
	}
	return uint(asked)
}

func (b *bridge) read(ctx context.Context, a args) (any, error) {
	m, err := b.module(ctx, a.Module)
	if err != nil {
		return nil, err
	}
	id, err := recordIDFor(a.RecordID, "records.read needs the recordID of the record to read")
	if err != nil {
		return nil, err
	}

	rec, err := b.findRecord(ctx, m, id)
	if err != nil {
		return nil, err
	}
	return readResult{Record: rec, Refs: b.refs(ctx, m, cmpTypes.RecordSet{rec})}, nil
}

func (b *bridge) findRecord(ctx context.Context, m *cmpTypes.Module, id uint64) (*cmpTypes.Record, error) {
	rec, _, err := cmpService.DefaultRecord.FindByID(ctx, b.meta.NamespaceID, m.ID, id)
	if err != nil {
		return nil, err
	}
	if rec == nil || rec.ModuleID != m.ID {
		return nil, cmpService.RecordErrNotFound()
	}
	return rec, nil
}

var digits = regexp.MustCompile(`^[0-9]+$`)

// recordIDFor is the one record a call names: digits, and not zero, which
// the record filter would read as no record at all.
func recordIDFor(raw json.RawMessage, refusal string) (uint64, error) {
	id := strings.TrimSpace(textOf(raw))
	if id == "" {
		return 0, errors.New(refusal)
	}
	n, err := strconv.ParseUint(id, 10, 64)
	if !digits.MatchString(id) || err != nil || n == 0 {
		return 0, fmt.Errorf("%q is not a record ID", id)
	}
	return n, nil
}

// textOf is a JSON string's text, or any other value as it was written.
func textOf(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return string(raw)
}

func (b *bridge) report(ctx context.Context, a args) (any, error) {
	m, err := b.module(ctx, a.Module)
	if err != nil {
		return nil, err
	}

	dimension := dimensionOf(a.Dimension)
	if dimension == "" {
		dimension = dimensionOf(a.Dimensions)
	}
	if dimension == "" {
		return nil, errors.New("a report needs a `dimension`: the field to group by")
	}

	rows, err := cmpService.DefaultRecord.Report(ctx, b.meta.NamespaceID, m.ID, a.Metrics, dimension, a.Filter, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	return reportResult{Rows: rows, Refs: b.dimensionRefs(ctx, m, dimension, rows)}, nil
}

// dimensionOf takes the field a report groups by as one name, or a list of
// them joined the way the API reads them.
func dimensionOf(raw json.RawMessage) string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return strings.Join(list, ",")
	}
	return strings.TrimSpace(textOf(raw))
}

// storeValues are the page's values as the record service takes them: each a
// field the module has, a repeated field placed in the order given.
func storeValues(m *cmpTypes.Module, in []argValue) (cmpTypes.RecordValueSet, error) {
	out := make(cmpTypes.RecordValueSet, 0, len(in))
	places := map[string]uint{}

	for _, v := range in {
		if m.Fields.FindByName(v.Name) == nil {
			return nil, fmt.Errorf("%q is not a field of this module", v.Name)
		}

		value, err := storeValue(v.Value)
		if err != nil {
			return nil, fmt.Errorf("value of %q: %w", v.Name, err)
		}

		out = append(out, &cmpTypes.RecordValue{Name: v.Name, Value: value, Place: places[v.Name]})
		places[v.Name]++
	}
	return out, nil
}

// storeValue writes one value the way the webapp's own editors do: true as
// "1", false and nothing as empty.
func storeValue(raw json.RawMessage) (string, error) {
	raw = bytes.TrimSpace(raw)
	switch {
	case len(raw) == 0, string(raw) == "null", string(raw) == "false":
		return "", nil
	case string(raw) == "true":
		return "1", nil
	case raw[0] == '"':
		var s string
		err := json.Unmarshal(raw, &s)
		return s, err
	case raw[0] == '{' || raw[0] == '[':
		return "", errors.New("a value is a string, number or boolean")
	default:
		var n json.Number
		if err := json.Unmarshal(raw, &n); err != nil {
			return "", err
		}
		return n.String(), nil
	}
}

func (b *bridge) create(ctx context.Context, a args) (any, error) {
	if _, err := b.writableModuleID(a.Module); err != nil {
		return nil, err
	}
	m, err := b.module(ctx, a.Module)
	if err != nil {
		return nil, err
	}
	values, err := storeValues(m, a.Values)
	if err != nil {
		return nil, err
	}

	rec, dd, err := cmpService.DefaultRecord.Create(ctx, &cmpTypes.Record{
		NamespaceID: b.meta.NamespaceID,
		ModuleID:    m.ID,
		Values:      values,
	})
	if err != nil {
		return nil, withValueIssues(err, dd)
	}
	return writeResult{Record: rec}, nil
}

func (b *bridge) update(ctx context.Context, a args) (any, error) {
	if _, err := b.writableModuleID(a.Module); err != nil {
		return nil, err
	}
	id, err := recordIDFor(a.RecordID, "records.update needs the recordID of the one record to change")
	if err != nil {
		return nil, err
	}
	m, err := b.module(ctx, a.Module)
	if err != nil {
		return nil, err
	}
	values, err := storeValues(m, a.Values)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, errors.New("records.update needs at least one value to change")
	}

	if err = b.patch(ctx, m, id, values); err != nil {
		return nil, err
	}

	rec, err := b.findRecord(ctx, m, id)
	if err != nil {
		return nil, err
	}
	return writeResult{Record: rec}, nil
}

// patch changes the listed fields of the one record named, through the path
// the record endpoint's PATCH takes.
func (b *bridge) patch(ctx context.Context, m *cmpTypes.Module, id uint64, values cmpTypes.RecordValueSet) error {
	if id == 0 {
		return errors.New("a change names the one record it changes")
	}
	err := cmpService.DefaultRecord.BulkModifyByFilter(ctx, cmpTypes.RecordFilter{
		NamespaceID: b.meta.NamespaceID,
		ModuleID:    m.ID,
		RecordID:    []uint64{id},
		Deleted:     filter.StateExcluded,
	}, values, cmpTypes.OperationTypePatch)
	return withValueIssues(err, nil)
}

// withValueIssues names, in the message, each field the record service
// refused a value for and why.
func withValueIssues(err error, dd *cmpTypes.RecordValueErrorSet) error {
	if err == nil {
		return nil
	}
	if dd.IsValid() {
		var wrapped *cmpTypes.RecordValueErrorSet
		if errors.As(err, &wrapped) {
			dd = wrapped
		}
	}
	if dd.IsValid() {
		return err
	}

	var (
		lines []string
		seen  = map[string]bool{}
	)
	for _, e := range dd.Set {
		line := e.Kind
		if line == "" {
			line = e.Message
		}
		if field, ok := e.Meta["field"].(string); ok && field != "" {
			line = field + ": " + line
		}
		if !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	return fmt.Errorf("%w (%s)", err, strings.Join(lines, "; "))
}

func (b *bridge) delete(ctx context.Context, a args) (any, error) {
	if !slices.Contains(b.meta.Deletes, a.Module) {
		return nil, fmt.Errorf("module %q is not one this app may delete records from", a.Module)
	}
	id, err := recordIDFor(a.RecordID, "records.delete removes one record; name it with recordID")
	if err != nil {
		return nil, err
	}
	modID, err := b.moduleID(a.Module)
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultRecord.DeleteByID(ctx, b.meta.NamespaceID, modID, id); err != nil {
		return nil, err
	}
	return true, nil
}

// fileField is a File field of a declared module, and the record it is read
// from: the only way a page names a file.
func (b *bridge) fileField(ctx context.Context, a args) (*cmpTypes.Module, *cmpTypes.ModuleField, uint64, error) {
	id, err := recordIDFor(a.RecordID, "a file is read from a record; name it with recordID")
	if err != nil {
		return nil, nil, 0, err
	}
	m, err := b.module(ctx, a.Module)
	if err != nil {
		return nil, nil, 0, err
	}
	f := m.Fields.FindByName(a.Field)
	if f == nil {
		return nil, nil, 0, fmt.Errorf("module %q has no field %q", a.Module, a.Field)
	}
	if f.Kind != "File" {
		return nil, nil, 0, fmt.Errorf("field %q is a %s field, not a File field", a.Field, f.Kind)
	}
	return m, f, id, nil
}

// fileIDs are the attachments a record's File field holds.
func (b *bridge) fileIDs(ctx context.Context, m *cmpTypes.Module, id uint64, field string) ([]string, error) {
	rec, err := b.findRecord(ctx, m, id)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, v := range rec.Values {
		if v.Name == field && v.Value != "" && v.Value != "0" {
			out = append(out, v.Value)
		}
	}
	return out, nil
}

func (b *bridge) attachment(ctx context.Context, id string) (*cmpTypes.Attachment, error) {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%q is not a file ID", id)
	}
	return cmpService.DefaultAttachment.FindByID(ctx, b.meta.NamespaceID, n)
}

func describeFile(att *cmpTypes.Attachment) fileResult {
	return fileResult{
		AttachmentID: strconv.FormatUint(att.ID, 10),
		Name:         att.Name,
		Mimetype:     att.Meta.Original.Mimetype,
		Size:         att.Meta.Original.Size,
	}
}

func (b *bridge) filesList(ctx context.Context, a args) (any, error) {
	m, f, id, err := b.fileField(ctx, a)
	if err != nil {
		return nil, err
	}
	ids, err := b.fileIDs(ctx, m, id, f.Name)
	if err != nil {
		return nil, err
	}

	out := make([]fileResult, 0, len(ids))
	for _, attID := range ids {
		att, err := b.attachment(ctx, attID)
		if err != nil {
			return nil, err
		}
		out = append(out, describeFile(att))
	}
	return out, nil
}

func (b *bridge) filesRead(ctx context.Context, a args) (any, error) {
	m, f, id, err := b.fileField(ctx, a)
	if err != nil {
		return nil, err
	}
	ids, err := b.fileIDs(ctx, m, id, f.Name)
	if err != nil {
		return nil, err
	}

	attID := strings.TrimSpace(textOf(a.AttachmentID))
	if attID == "" && len(ids) > 0 {
		attID = ids[0]
	}
	if attID == "" {
		return nil, fmt.Errorf("field %q of record %d holds no file", f.Name, id)
	}
	if !slices.Contains(ids, attID) {
		return nil, fmt.Errorf("file %s is not one field %q of record %d holds", attID, f.Name, id)
	}

	att, err := b.attachment(ctx, attID)
	if err != nil {
		return nil, err
	}
	out := describeFile(att)
	if out.Size > MaxFile {
		return nil, fmt.Errorf("a file read is at most %d bytes; %s is %d", MaxFile, out.Name, out.Size)
	}

	fh, err := cmpService.DefaultAttachment.OpenOriginal(att)
	if err != nil {
		return nil, err
	}
	if fh == nil {
		return nil, fmt.Errorf("file %s has no content", attID)
	}
	defer fh.Close()

	data, err := io.ReadAll(io.LimitReader(fh, MaxFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFile {
		return nil, fmt.Errorf("a file read is at most %d bytes; %s is larger", MaxFile, out.Name)
	}

	mimetype := out.Mimetype
	if mimetype == "" {
		mimetype = "application/octet-stream"
	}
	out.DataURL = "data:" + mimetype + ";base64," + base64.StdEncoding.EncodeToString(data)
	return out, nil
}

var dataURLPattern = regexp.MustCompile(`(?s)^data:([^;,]*)(;base64)?,(.*)$`)

// dataURLFile decodes a file handed over as a data: URL, at most MaxUpload
// bytes.
func dataURLFile(dataURL string) ([]byte, error) {
	m := dataURLPattern.FindStringSubmatch(dataURL)
	if m == nil {
		return nil, errors.New("a file is uploaded as a data: URL")
	}

	var (
		data []byte
		err  error
	)
	if m[2] != "" {
		payload := strings.Join(strings.Fields(m[3]), "")
		if base64.StdEncoding.DecodedLen(len(payload)) > MaxUpload+3 {
			return nil, fmt.Errorf("an upload is at most %d bytes; this one is %d", MaxUpload, base64.StdEncoding.DecodedLen(len(payload)))
		}
		if data, err = base64.StdEncoding.DecodeString(payload); err != nil {
			if data, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(payload, "=")); err != nil {
				return nil, errors.New("a file's data: URL is not valid base64")
			}
		}
	} else {
		s, err := url.PathUnescape(m[3])
		if err != nil {
			return nil, errors.New("a file's data: URL could not be decoded")
		}
		data = []byte(s)
	}

	if len(data) > MaxUpload {
		return nil, fmt.Errorf("an upload is at most %d bytes; this one is %d", MaxUpload, len(data))
	}
	return data, nil
}

// fileName is a file name of the page's choosing, reduced to one: no path of
// its own, no leading dot, and a name when it offers none.
func fileName(name string) string {
	cleaned := strings.NewReplacer("/", "-", `\`, "-").Replace(name)
	cleaned = strings.TrimSpace(strings.TrimLeft(cleaned, "."))
	if r := []rune(cleaned); len(r) > 120 {
		cleaned = string(r[:120])
	}
	if cleaned == "" {
		return "file"
	}
	return cleaned
}

func (b *bridge) filesUpload(ctx context.Context, a args) (any, error) {
	if _, err := b.writableModuleID(a.Module); err != nil {
		return nil, err
	}
	m, f, id, err := b.fileField(ctx, a)
	if err != nil {
		return nil, err
	}
	data, err := dataURLFile(a.DataURL)
	if err != nil {
		return nil, err
	}

	var held []string
	if f.Multi {
		if held, err = b.fileIDs(ctx, m, id, f.Name); err != nil {
			return nil, err
		}
	}

	att, err := cmpService.DefaultAttachment.CreateRecordAttachment(ctx, b.meta.NamespaceID, fileName(a.Name), int64(len(data)), bytes.NewReader(data), m.ID, id, f.Name)
	if err != nil {
		return nil, err
	}

	// The record holds the file once the field names it: beside what a
	// multi-value field held, instead of what a single one did.
	values := make(cmpTypes.RecordValueSet, 0, len(held)+1)
	for i, v := range append(held, strconv.FormatUint(att.ID, 10)) {
		values = append(values, &cmpTypes.RecordValue{Name: f.Name, Value: v, Place: uint(i)})
	}
	if err = b.patch(ctx, m, id, values); err != nil {
		return nil, err
	}
	return describeFile(att), nil
}

func (b *bridge) runAutomation(ctx context.Context, a args) (any, error) {
	handle := strings.TrimSpace(a.Automation)
	if handle == "" {
		return nil, errors.New("automation.run needs the handle of an automation the app declared")
	}
	if !slices.Contains(b.meta.Automations, handle) {
		return nil, fmt.Errorf("automation %q is not declared for this app", handle)
	}
	input, err := automationInput(a.Input, b.shownOn(ctx))
	if err != nil {
		return nil, err
	}
	if b.meta.NamespaceID == 0 {
		return nil, fmt.Errorf("there is no automation %q this app can run", handle)
	}

	ns, err := cmpService.DefaultNamespace.FindByID(ctx, b.meta.NamespaceID)
	if err != nil {
		return nil, err
	}

	// A handle is unique within a project: the one run is the namespace's
	// project's, or outside any project for a namespace outside one.
	taqs, _, err := autoService.DefaultNgAutomation.Search(ctx, autoTypes.NgAutomationFilter{Handle: handle})
	if err == nil {
		for _, t := range taqs {
			if t.Handle == handle && t.ProjectID == ns.ProjectID {
				out, err := autoService.DefaultNgAutomation.ExecAndWait(ctx, t.ID, autoTypes.NgAutomationExecParams{Input: input})
				if err == nil {
					err = autoService.NgRunError(out)
				}
				if err != nil {
					return nil, err
				}
				return automationReply(out.Output), nil
			}
		}
	}

	wfs, _, err := autoService.DefaultWorkflow.Search(ctx, autoTypes.WorkflowFilter{Handle: handle})
	if err != nil {
		return nil, fmt.Errorf("there is no automation %q this app can run", handle)
	}
	for _, wf := range wfs {
		if wf.Handle != handle || wf.ProjectID != ns.ProjectID {
			continue
		}

		triggers, _, err := autoService.DefaultTrigger.Search(ctx, autoTypes.TriggerFilter{
			WorkflowID: []string{strconv.FormatUint(wf.ID, 10)},
			EventType:  "onManual",
		})
		if err != nil || len(triggers) == 0 {
			return nil, fmt.Errorf("workflow %q has no manual trigger to start it", handle)
		}

		results, _, _, err := autoService.DefaultWorkflow.Exec(ctx, wf.ID, autoTypes.WorkflowExecParams{
			StepID: triggers[0].StepID,
			Input:  input,
			Wait:   true,
		})
		if err != nil {
			return nil, err
		}
		var declared []autoTypes.WorkflowIODef
		if wf.Meta != nil {
			declared = wf.Meta.Output
		}
		return automationReply(declaredOutput(results, declared)), nil
	}

	return nil, fmt.Errorf("there is no automation %q this app can run", handle)
}

// automationReply is what automation.run answers a page: ok, and what the
// automation returned when it returned anything.
func automationReply(output map[string]any) map[string]any {
	reply := map[string]any{"ok": true}
	if len(output) > 0 {
		reply["output"] = output
	}
	return reply
}

// declaredOutput is the part of a workflow's results its declared outputs
// name, as plain values: whatever else the workflow set stays with it.
func declaredOutput(results *expr.Vars, declared []autoTypes.WorkflowIODef) map[string]any {
	if results == nil || len(declared) == 0 {
		return nil
	}

	all := results.GetValue()
	out := make(map[string]any, len(declared))
	for _, d := range declared {
		if v, ok := all[d.Name]; ok && d.Name != "" {
			out[d.Name] = expr.Plain(v)
		}
	}
	return out
}

// automationInput is what a page hands an automation: a flat object of
// strings, numbers and booleans, nothing nested.
func automationInput(raw json.RawMessage, record *cmpTypes.Record) (*expr.Vars, error) {
	values := map[string]expr.TypedValue{}

	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && string(raw) != "null" {
		var in map[string]json.RawMessage
		if raw[0] != '{' || json.Unmarshal(raw, &in) != nil {
			return nil, errors.New("an automation input is an object of named values")
		}

		for name, v := range in {
			v = bytes.TrimSpace(v)
			var (
				tv  expr.TypedValue
				err error
			)
			switch {
			case len(v) > 0 && v[0] == '"':
				var s string
				_ = json.Unmarshal(v, &s)
				tv, err = expr.NewString(s)
			case string(v) == "true" || string(v) == "false":
				tv, err = expr.NewBoolean(string(v) == "true")
			case len(v) > 0 && (v[0] == '-' || (v[0] >= '0' && v[0] <= '9')):
				if i, ierr := strconv.ParseInt(string(v), 10, 64); ierr == nil {
					tv, err = expr.NewInteger(i)
				} else {
					var f float64
					if json.Unmarshal(v, &f) != nil {
						return nil, fmt.Errorf("input %q is not a string, number or boolean", name)
					}
					tv, err = expr.NewFloat(f)
				}
			default:
				return nil, fmt.Errorf("input %q is not a string, number or boolean", name)
			}
			if err != nil {
				return nil, err
			}
			values[name] = tv
		}
	}

	// The record the page is shown on goes along, unless the page named an
	// input of its own so.
	if _, named := values["record"]; record != nil && !named {
		tv, err := cmpAuto.NewComposeRecord(record)
		if err != nil {
			return nil, err
		}
		values["record"] = tv
	}

	return expr.NewVars(values)
}

// shownOn is the record the page is shown on, as the identity may read it, or
// nil.
func (b *bridge) shownOn(ctx context.Context) *cmpTypes.Record {
	if b.where.RecordID == 0 || b.where.ModuleID == 0 || b.meta.NamespaceID == 0 {
		return nil
	}
	rec, _, err := cmpService.DefaultRecord.FindByID(ctx, b.meta.NamespaceID, b.where.ModuleID, b.where.RecordID)
	if err != nil {
		return nil
	}
	return rec
}

func (b *bridge) searchUsers(ctx context.Context, a args) (any, error) {
	query := strings.TrimSpace(a.Query)
	if len([]rune(query)) < 2 {
		return nil, errors.New("users.search needs at least two characters to look for")
	}

	limit := 10
	if asked, err := strconv.ParseFloat(strings.Trim(string(a.Limit), `" `), 64); err == nil && asked != 0 && !math.IsNaN(asked) {
		limit = int(max(min(asked, MaxUsers), 1))
	}

	f := types.UserFilter{Query: query}
	f.Limit = uint(limit)
	set, _, err := sysService.DefaultUser.Find(ctx, f)
	if err != nil {
		return nil, err
	}

	out := make([]userResult, 0, len(set))
	for _, u := range set {
		if len(out) == limit {
			break
		}
		out = append(out, userResult{UserID: strconv.FormatUint(u.ID, 10), Name: userLabel(u), Email: u.Email})
	}
	return out, nil
}

func userLabel(u *types.User) string {
	for _, s := range []string{u.Name, u.Username, u.Email} {
		if s != "" {
			return s
		}
	}
	return strconv.FormatUint(u.ID, 10)
}

// refs labels the users and records a set of records points at: owners,
// authors and User fields by name, Record fields by the target's label field.
// Labelling never fails the call; what cannot be read stays unlabelled.
func (b *bridge) refs(ctx context.Context, m *cmpTypes.Module, set cmpTypes.RecordSet) map[string]string {
	out := map[string]string{}

	var userIDs []uint64
	for _, r := range set {
		userIDs = append(userIDs, r.OwnedBy, r.CreatedBy)
		for _, v := range r.Values {
			if f := m.Fields.FindByName(v.Name); f != nil && f.Kind == "User" {
				if n, err := strconv.ParseUint(v.Value, 10, 64); err == nil {
					userIDs = append(userIDs, n)
				}
			}
		}
	}
	for id, label := range userLabels(ctx, userIDs) {
		out[id] = label
	}

	for id, label := range b.recordLabels(ctx, referenceTargets(m, set)) {
		out[id] = label
	}
	return out
}

// userLabels are the names behind a set of user IDs, as the identity may read
// them.
func userLabels(ctx context.Context, ids []uint64) map[string]string {
	out := map[string]string{}

	var wanted []string
	seen := map[uint64]bool{}
	for _, id := range ids {
		if id != 0 && !seen[id] {
			seen[id] = true
			wanted = append(wanted, strconv.FormatUint(id, 10))
		}
	}
	if len(wanted) == 0 {
		return out
	}

	f := types.UserFilter{UserID: wanted}
	f.Limit = uint(len(wanted))
	set, _, err := sysService.DefaultUser.Find(ctx, f)
	if err != nil {
		return out
	}
	for _, u := range set {
		out[strconv.FormatUint(u.ID, 10)] = userLabel(u)
	}
	return out
}

// target is the records a set points at in one module, and how the first
// reference to it says they are labelled.
type target struct {
	moduleID         uint64
	ids              []string
	labelField       string
	recordLabelField string
}

// referenceTargets groups every record a set points at by the module it lives
// in, in the order the module's fields name them.
func referenceTargets(m *cmpTypes.Module, set cmpTypes.RecordSet) []*target {
	var (
		out   []*target
		byMod = map[uint64]*target{}
		seen  = map[uint64]map[string]bool{}
	)

	for _, f := range m.Fields {
		if f.Kind != "Record" {
			continue
		}
		modID := f.Options.UInt64("moduleID")
		if modID == 0 {
			continue
		}

		t := byMod[modID]
		if t == nil {
			t = &target{
				moduleID:         modID,
				labelField:       f.Options.String("labelField"),
				recordLabelField: f.Options.String("recordLabelField"),
			}
			byMod[modID] = t
			seen[modID] = map[string]bool{}
			out = append(out, t)
		}

		for _, r := range set {
			for _, v := range r.Values {
				if v.Name == f.Name && v.Value != "" && v.Value != "0" && !seen[modID][v.Value] {
					seen[modID][v.Value] = true
					t.ids = append(t.ids, v.Value)
				}
			}
		}
	}
	return out
}

// labelFieldOf is the field that stands in for a referenced record: the one
// the reference names, else the target's first field.
func labelFieldOf(m *cmpTypes.Module, named string) *cmpTypes.ModuleField {
	if m == nil || len(m.Fields) == 0 {
		return nil
	}
	if named != "" {
		if f := m.Fields.FindByName(named); f != nil {
			return f
		}
	}
	return m.Fields[0]
}

func valueOf(r *cmpTypes.Record, name string) string {
	for _, v := range r.Values {
		if v.Name == name && v.Value != "" {
			return v.Value
		}
	}
	return ""
}

// recordLabels labels the records targets name, one level further when a
// label is itself a reference: at most MaxRefs records, one listing per target
// module, read as the identity. A target module need not be declared — only
// its label leaves it.
func (b *bridge) recordLabels(ctx context.Context, targets []*target) map[string]string {
	out := map[string]string{}
	budget := MaxRefs

	load := func(moduleID uint64, ids []string) (*cmpTypes.Module, cmpTypes.RecordSet) {
		if len(ids) > budget {
			ids = ids[:budget]
		}
		if len(ids) == 0 {
			return nil, nil
		}
		budget -= len(ids)

		m, err := cmpService.DefaultModule.FindByID(ctx, b.meta.NamespaceID, moduleID)
		if err != nil || m == nil {
			return nil, nil
		}

		recIDs := make([]uint64, 0, len(ids))
		for _, id := range ids {
			if n, err := strconv.ParseUint(id, 10, 64); err == nil && n > 0 {
				recIDs = append(recIDs, n)
			}
		}
		if len(recIDs) == 0 {
			return m, nil
		}

		f := cmpTypes.RecordFilter{NamespaceID: b.meta.NamespaceID, ModuleID: moduleID, RecordID: recIDs}
		f.Limit = uint(len(recIDs))
		set, _, err := cmpService.DefaultRecord.Search(ctx, f)
		if err != nil {
			return m, nil
		}
		return m, set
	}

	for _, t := range targets {
		if len(t.ids) == 0 || budget <= 0 {
			continue
		}

		m, records := load(t.moduleID, t.ids)
		field := labelFieldOf(m, t.labelField)
		if field == nil {
			continue
		}

		nested := map[string]string{}
		if innerID := field.Options.UInt64("moduleID"); field.Kind == "Record" && innerID > 0 {
			var ids []string
			seen := map[string]bool{}
			for _, r := range records {
				if v := valueOf(r, field.Name); v != "" && !seen[v] {
					seen[v] = true
					ids = append(ids, v)
				}
			}
			innerMod, inner := load(innerID, ids)
			if innerField := labelFieldOf(innerMod, t.recordLabelField); innerField != nil && innerField.Kind != "Record" {
				for _, r := range inner {
					if label := valueOf(r, innerField.Name); label != "" {
						nested[strconv.FormatUint(r.ID, 10)] = label
					}
				}
			}
		}

		for _, r := range records {
			if value := valueOf(r, field.Name); value != "" {
				if label := nested[value]; label != "" {
					value = label
				}
				out[strconv.FormatUint(r.ID, 10)] = value
			}
		}
	}
	return out
}

// dimensionRefs labels the bare IDs a report grouped by a User or Record
// field is keyed by.
func (b *bridge) dimensionRefs(ctx context.Context, m *cmpTypes.Module, dimension string, rows any) map[string]string {
	out := map[string]string{}

	field := m.Fields.FindByName(dimension)
	if field == nil || (field.Kind != "User" && field.Kind != "Record") {
		return out
	}

	var list []map[string]any
	if enc, err := json.Marshal(rows); err != nil || json.Unmarshal(enc, &list) != nil {
		return out
	}

	var ids []string
	seen := map[string]bool{}
	for _, row := range list {
		id := strings.TrimSpace(fmt.Sprint(row["dimension_0"]))
		if row["dimension_0"] == nil || id == "" || id == "0" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return out
	}

	if field.Kind == "User" {
		var userIDs []uint64
		for _, id := range ids {
			if n, err := strconv.ParseUint(id, 10, 64); err == nil {
				userIDs = append(userIDs, n)
			}
		}
		return userLabels(ctx, userIDs)
	}

	modID := field.Options.UInt64("moduleID")
	if modID == 0 {
		return out
	}
	return b.recordLabels(ctx, []*target{{
		moduleID:         modID,
		ids:              ids,
		labelField:       field.Options.String("labelField"),
		recordLabelField: field.Options.String("recordLabelField"),
	}})
}
