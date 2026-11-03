package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	"github.com/crusttech/human/server/compose/dalutils"
	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/values"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/store"
	systemEnvoy "github.com/crusttech/human/server/system/envoy"
	"github.com/spf13/cast"
)

type (
	recordBulkPatchRecord struct {
		Record      *types.Record              `json:"record"`
		Error       error                      `json:"error,omitempty"`
		ValueErrors *types.RecordValueErrorSet `json:"valueErrors,omitempty"`
	}
	recordBulkPatchPayload struct {
		Records []recordBulkPatchRecord `json:"records"`
	}

	recordPayload struct {
		*types.Record

		Records           types.RecordSet            `json:"records,omitempty"`
		RecordValueErrors *types.RecordValueErrorSet `json:"valueErrors"`

		// How the values of fields with formatters are shown, by field name;
		// the values themselves stay as stored.
		Formatted map[string][]string `json:"formatted,omitempty"`

		CanManageOwnerOnRecord bool `json:"canManageOwnerOnRecord"`
		CanUpdateRecord        bool `json:"canUpdateRecord"`
		CanReadRecord          bool `json:"canReadRecord"`
		CanDeleteRecord        bool `json:"canDeleteRecord"`
		CanUndeleteRecord      bool `json:"canUndeleteRecord"`
		CanSearchRevisions     bool `json:"canSearchRevisions"`

		CanGrant bool `json:"canGrant"`
	}

	recordSetPayload struct {
		Filter    *types.RecordFilter            `json:"filter,omitempty"`
		Summaries map[string]types.RecordSummary `json:"summaries,omitempty"`
		Set       []*recordPayload               `json:"set"`
		Expanded  service.RecordExpansion        `json:"expanded,omitempty"`
	}

	Record struct {
		importSession service.ImportSessionService
		record        service.RecordService
		module        service.ModuleService
		namespace     service.NamespaceService
		attachment    service.AttachmentService
		ac            recordAccessController
	}

	recordAccessController interface {
		CanGrant(context.Context) bool

		CanUpdateRecord(context.Context, *types.Record) bool
		CanReadRecord(context.Context, *types.Record) bool
		CanDeleteRecord(context.Context, *types.Record) bool
		CanUndeleteRecord(context.Context, *types.Record) bool
		CanManageOwnerOnRecord(context.Context, *types.Record) bool
		CanSearchRevisionsOnRecord(context.Context, *types.Record) bool

		CanCreateRecordOnModule(context.Context, *types.Module) bool
		CanImportRecordsOnModule(context.Context, *types.Module) bool
		CanCreateOwnedRecordOnModule(context.Context, *types.Module) bool
		CanReadRecordValueOnModuleField(context.Context, *types.ModuleField) bool
		CanUpdateRecordValueOnModuleField(context.Context, *types.ModuleField) bool
	}
)

const (
	defaultRecordSearchSize uint = 500
	maxRecordSearchSize          = 1000
)

func (Record) New() *Record {
	return &Record{
		importSession: service.DefaultImportSession,
		record:        service.DefaultRecord,
		module:        service.DefaultModule,
		namespace:     service.DefaultNamespace,
		attachment:    service.DefaultAttachment,
		ac:            service.DefaultAccessControl,
	}
}

func (ctrl *Record) Report(ctx context.Context, r *request.RecordReport) (interface{}, error) {
	return ctrl.record.Report(ctx, r.NamespaceID, r.ModuleID, r.Metrics, r.Dimensions, r.Filter, filter.State(r.Deleted))
}

func (ctrl *Record) List(ctx context.Context, r *request.RecordList) (interface{}, error) {
	var (
		m   *types.Module
		err error

		f = types.RecordFilter{
			NamespaceID: r.NamespaceID,
			ModuleID:    r.ModuleID,
			Meta:        r.Meta,
			Deleted:     filter.State(r.Deleted),
			RecordID:    payload.ParseUint64s(r.RecordID),
		}
	)

	if r.Summaries != "" {
		var aux []types.RecordSummaryReq
		err = json.Unmarshal([]byte(r.Summaries), &aux)
		if err != nil {
			return nil, err
		}

		f.Summaries = aux
	}

	if err = f.Sort.Set(r.Sort); err != nil {
		return nil, err
	}

	if m, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}

	if r.Query != "" {
		// Query param takes preference
		f.Query = r.Query
	}

	if r.Limit == 0 {
		r.Limit = defaultRecordSearchSize
	}

	r.Limit = uint(math.Min(float64(r.Limit), float64(maxRecordSearchSize)))

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}

	f.IncTotal = r.IncTotal
	f.IncPageNavigation = r.IncPageNavigation

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return nil, err
	}

	rr, smr, filter, err := ctrl.record.FindN(ctx, f)
	if err != nil {
		return nil, err
	}

	var exp service.RecordExpansion
	if paths := splitExpandPaths(r.Expand); len(paths) > 0 {
		if exp, err = ctrl.record.Expand(ctx, r.NamespaceID, r.ModuleID, rr, paths); err != nil {
			return nil, err
		}
	}

	out, err := ctrl.makeFilterPayloadN(ctx, m, rr, smr, &filter, nil)
	if err != nil {
		return nil, err
	}

	out.Expanded = exp
	return out, nil
}

func splitExpandPaths(raw string) (out []string) {
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return
}

func (ctrl *Record) Read(ctx context.Context, r *request.RecordRead) (interface{}, error) {
	var (
		m   *types.Module
		err error
	)

	if m, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}

	record, dd, err := ctrl.record.FindByID(ctx, r.NamespaceID, r.ModuleID, r.RecordID)

	// Temp workaround until we do proper by-module filtering for record findByID
	if record != nil && record.ModuleID != r.ModuleID {
		return nil, store.ErrNotFound
	}

	return ctrl.makePayload(ctx, m, record, dd, err)
}

func (ctrl *Record) Create(ctx context.Context, r *request.RecordCreate) (interface{}, error) {
	var (
		m   *types.Module
		err error
	)

	if m, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}

	oo := make([]*types.RecordBulkOperation, 0)

	// If defined, initialize parent record
	if r.Values != nil {
		rr := &types.Record{
			NamespaceID: r.NamespaceID,
			ModuleID:    r.ModuleID,
			Values:      r.Values,
			Meta:        r.Meta,
			OwnedBy:     r.OwnedBy,
		}

		oo = append(oo, &types.RecordBulkOperation{
			Record:    rr,
			Operation: types.OperationTypeCreate,
			ID:        "parent:0",
		})
	}

	// If defined, initialize sub records for creation
	oob, err := r.Records.ToBulkOperations(r.ModuleID, r.NamespaceID)
	if err != nil {
		return nil, err
	}

	// Validate returned bulk operations
	for _, o := range oob {
		if o.LinkBy != "" && len(oo) == 0 {
			return nil, fmt.Errorf("missing parent record definition")
		}
	}
	oo = append(oo, oob...)

	results, err := ctrl.record.Bulk(ctx, false, oo...)
	if rve := types.IsRecordValueErrorSet(err); rve != nil {
		return ctrl.handleValidationError(rve), nil
	}

	var (
		rr types.RecordSet
		dd = &types.RecordValueErrorSet{}
	)

	for _, r := range results {
		rr = append(rr, r.Record)
		dd.Merge(r.DuplicationError)
	}

	return ctrl.makeBulkPayload(ctx, m, dd, err, rr...)
}

func (ctrl *Record) Patch(ctx context.Context, req *request.RecordPatch) (interface{}, error) {
	var (
		f = types.RecordFilter{
			Query:       req.Query,
			RecordID:    payload.ParseUint64s(req.RecordID),
			NamespaceID: req.NamespaceID,
			ModuleID:    req.ModuleID,
			Deleted:     filter.State(0),
		}

		err error
	)

	counters := make(map[string]uint)
	for _, v := range req.Values {
		v.Place = counters[v.Name]
		counters[v.Name]++
	}

	err = ctrl.record.BulkModifyByFilter(ctx, f, req.Values, types.OperationTypePatch)

	if rve := types.IsRecordValueErrorSet(err); rve != nil {
		return ctrl.handleValidationError(rve), nil
	}

	return api.OK(), err
}

func (ctrl *Record) Update(ctx context.Context, r *request.RecordUpdate) (interface{}, error) {
	var (
		m   *types.Module
		err error
	)

	if m, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}

	oo := make([]*types.RecordBulkOperation, 0)

	// If defined, initialize parent record for creation
	if r.Values != nil {
		rr := &types.Record{
			ID:          r.RecordID,
			NamespaceID: r.NamespaceID,
			ModuleID:    r.ModuleID,
			Values:      r.Values,
			Meta:        r.Meta,
			OwnedBy:     r.OwnedBy,
			UpdatedAt:   r.UpdatedAt,
		}

		oo = append(oo, &types.RecordBulkOperation{
			Record:    rr,
			Operation: types.OperationTypeUpdate,
			ID:        strconv.FormatUint(rr.ID, 10),
		})
	}

	// If defined, initialize sub records for creation
	oob, err := r.Records.ToBulkOperations(r.ModuleID, r.NamespaceID)
	if err != nil {
		return nil, err
	}

	// Validate returned bulk operations
	for _, o := range oob {
		if o.LinkBy != "" && len(oo) == 0 {
			return nil, fmt.Errorf("missing parent record definition")
		}
	}
	oo = append(oo, oob...)

	results, err := ctrl.record.Bulk(ctx, false, oo...)
	if rve := types.IsRecordValueErrorSet(err); rve != nil {
		return ctrl.handleValidationError(rve), nil
	}

	var rr types.RecordSet
	dd := &types.RecordValueErrorSet{}

	for _, r := range results {
		rr = append(rr, r.Record)
		dd.Merge(r.DuplicationError)
	}

	return ctrl.makeBulkPayload(ctx, m, dd, err, rr...)
}

func (ctrl *Record) BulkDelete(ctx context.Context, r *request.RecordBulkDelete) (interface{}, error) {
	var (
		f = types.RecordFilter{
			Query:       r.Query,
			RecordID:    payload.ParseUint64s(r.RecordID),
			NamespaceID: r.NamespaceID,
			ModuleID:    r.ModuleID,
			Deleted:     filter.State(0),
		}
	)

	if r.Truncate {
		return nil, fmt.Errorf("pending implementation")
	}

	return api.OK(), ctrl.record.BulkModifyByFilter(ctx, f, nil, types.OperationTypeDelete)
}

func (ctrl *Record) BulkUndelete(ctx context.Context, r *request.RecordBulkUndelete) (interface{}, error) {
	var (
		f = types.RecordFilter{
			Query:       r.Query,
			RecordID:    payload.ParseUint64s(r.RecordID),
			NamespaceID: r.NamespaceID,
			ModuleID:    r.ModuleID,
			Deleted:     filter.State(1),
		}
	)

	return api.OK(), ctrl.record.BulkModifyByFilter(ctx, f, nil, types.OperationTypeUndelete)
}

func (ctrl *Record) Upload(ctx context.Context, r *request.RecordUpload) (interface{}, error) {
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}

	defer file.Close()

	a, err := ctrl.attachment.CreateRecordAttachment(
		ctx,
		r.NamespaceID,
		r.Upload.Filename,
		r.Upload.Size,
		file,
		r.ModuleID,
		r.RecordID,
		r.FieldName,
	)

	return makeAttachmentPayload(ctx, a, err)
}

// ImportInit and ImportRun take records import and record create on the
// module; each imported row is checked like a save by hand
func (ctrl *Record) ImportInit(ctx context.Context, r *request.RecordImportInit) (interface{}, error) {
	mod, err := ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID)
	if err != nil {
		return nil, err
	}
	if !ctrl.ac.CanImportRecordsOnModule(ctx, mod) {
		return nil, service.RecordErrNotAllowedToImport()
	}
	if !ctrl.ac.CanCreateRecordOnModule(ctx, mod) {
		return nil, service.RecordErrNotAllowedToCreate()
	}

	f, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Mime type detection library fails for some .csv files, so let's help them out a bit.
	// The detection can now fallback to the user-provided content-type.
	ct := r.Upload.Header.Get("Content-Type")
	return ctrl.importSession.Create(ctx, f, r.Upload.Filename, ct, r.NamespaceID, r.ModuleID)
}

// @todo :')
func (ctrl *Record) ImportRun(ctx context.Context, r *request.RecordImportRun) (_ interface{}, err error) {
	var (
		ns  *types.Namespace
		mod *types.Module
	)
	if mod, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}
	if !ctrl.ac.CanImportRecordsOnModule(ctx, mod) {
		return nil, service.RecordErrNotAllowedToImport()
	}
	if !ctrl.ac.CanCreateRecordOnModule(ctx, mod) {
		return nil, service.RecordErrNotAllowedToCreate()
	}
	if ns, err = ctrl.namespace.FindByID(ctx, r.NamespaceID); err != nil {
		return nil, err
	}

	var importSession *service.RecordImportSession
	err = func() (err error) {
		// Check if session ok
		{
			importSession, err = ctrl.importSession.FindByID(ctx, r.SessionID)
			if err != nil {
				return
			}

			if importSession.Progress.StartedAt != nil {
				return fmt.Errorf("unable to start import: import session already active")
			}
		}

		for i, p := range importSession.Providers {
			err = p.SetConfigs(map[string]any{
				"multiValueDelimiter": r.MultiValueDelimiter,
			})
			if err != nil {
				return
			}

			importSession.Providers[i] = p
		}

		sa := time.Now()
		importSession.Progress.StartedAt = &sa

		// Some prereq
		{
			importSession.Fields = make(map[string]string)
			err = json.Unmarshal(r.Fields, &importSession.Fields)
			if err != nil {
				return err
			}

			importSession.OnError = r.OnError
		}

		// Prep envoy bits
		var (
			envoySvc     *envoyx.Service
			encodeParams envoyx.EncodeParams

			nodeScope    envoyx.Scope
			nodes        envoyx.NodeSet
			node         *envoyx.Node
			storeEncoder = composeEnvoy.StoreEncoder{}
		)
		{
			envoySvc = envoyx.New()
			// @todo add when/if needed
			envoySvc.AddEncoder(envoyx.EncodeTypeStore,
				storeEncoder,
			)

			encodeParams = envoyx.EncodeParams{
				Type: envoyx.EncodeTypeStore,
				Params: map[string]any{
					"storer": service.DefaultStore,
					"dal":    dal.Service(),
					// cancelling on a failed row saves none of the rows
					composeEnvoy.ParamsKeyAllOrNothing: importSession.OnError != service.IMPORT_ON_ERROR_SKIP,
				},
				DeferOk: func() {
					importSession.Progress.Completed++
				},
				DeferNok: func(err error) error {
					importSession.Progress.Failed++

					if importSession.Progress.FailLog == nil {
						importSession.Progress.FailLog = &service.FailLog{
							Errors: make(service.ErrorIndex),
						}
					}

					// Source entries are numbered from 1
					row := service.FailedRow{Entry: int(importSession.Progress.Completed + importSession.Progress.Failed)}

					if rve, is := err.(*types.RecordValueErrorSet); is {
						for _, ve := range rve.Set {
							for k, v := range ve.Meta {
								row.Errors = append(row.Errors, fmt.Sprintf("%s %s %v", ve.Kind, k, v))
							}
						}
					} else {
						row.Errors = append(row.Errors, err.Error())

						if e, is := err.(*errors.Error); is {
							if m, has := e.MetaValue(service.ImportMatchMetaKey); has {
								row.Matches = append(row.Matches, m.(service.FailedRowMatch))
							}
						}
					}

					for _, msg := range row.Errors {
						if !importSession.Progress.FailLog.Errors.Add(msg) {
							importSession.Progress.FailLog.RecordsTruncated = true
						}
					}

					if len(importSession.Progress.FailLog.Records) < service.IMPORT_ERROR_MAX_INDEX_COUNT {
						importSession.Progress.FailLog.Records = append(importSession.Progress.FailLog.Records, row.Entry)
					} else {
						importSession.Progress.FailLog.RecordsTruncated = true
					}

					if len(importSession.Progress.FailLog.Rows) < service.IMPORT_ERROR_MAX_ROW_COUNT {
						importSession.Progress.FailLog.Rows = append(importSession.Progress.FailLog.Rows, row)
					} else {
						importSession.Progress.FailLog.RecordsTruncated = true
					}

					if importSession.OnError == service.IMPORT_ON_ERROR_SKIP {
						return nil
					}
					return err
				},
			}

			nodeScope = envoyx.Scope{
				ResourceType: types.NamespaceResourceType,
				Identifiers:  envoyx.MakeIdentifiers(importSession.NamespaceID),
			}

			fieldMapping := map[string]envoyx.MapEntry{}
			for c, f := range importSession.Fields {
				fieldMapping[c] = envoyx.MapEntry{
					Column: c,
					Field:  f,
				}
			}

			nsNode := &envoyx.Node{
				Resource:     ns,
				ResourceType: types.NamespaceResourceType,
				Identifiers:  envoyx.MakeIdentifiers(ns.Slug, ns.ID),
				Scope:        nodeScope,
				Placeholder:  true,
			}

			modNode := &envoyx.Node{
				Resource:     mod,
				ResourceType: types.ModuleResourceType,
				Identifiers:  envoyx.MakeIdentifiers(mod.Handle, mod.ID),
				Scope:        nodeScope,
				References: map[string]envoyx.Ref{
					"NamespaceID": {
						ResourceType: types.NamespaceResourceType,
						Identifiers:  nsNode.Identifiers,
						Scope:        nsNode.Scope,
					},
				},
				Placeholder: true,
			}

			keyField := []string{}

			// Check if we're mapping the ID field even
			for _, v := range importSession.Fields {
				auxf := strings.ToLower(v)

				if auxf == "id" || auxf == "recordid" || auxf == "record_id" {
					keyField = []string{importSession.Key}
				}
			}

			node = &envoyx.Node{
				Datasource: &composeEnvoy.RecordDatasource{
					Access: ctrl.ac,
					Mapping: envoyx.DatasourceMapping{
						SourceIdent: importSession.Name,
						References:  map[string]string{},
						Scope:       map[string]string{},
						Defaultable: false,
						KeyField:    keyField,
						Mapping: envoyx.FieldMapping{
							Map: fieldMapping,
						},
					},

					CheckExisting: func(ctx context.Context, idents ...[]string) (out []uint64, err error) {
						ids := make([]uint64, 0, len(idents))
						for _, ident := range idents {
							if len(ident) != 1 {
								continue
							}

							if rid := cast.ToUint64(ident[0]); rid != 0 {
								ids = append(ids, rid)
							}
						}

						var bong types.RecordSet
						if len(ids) > 0 {
							bong, _, err = dalutils.ComposeRecordsList(ctx, dal.Service(), mod, types.RecordFilter{
								ModuleID:    mod.ID,
								NamespaceID: mod.NamespaceID,
								RecordID:    ids,
							})
							if err != nil {
								return
							}
						}

						for _, ident := range idents {
							if len(ident) != 1 {
								out = append(out, 0)
								continue
							}

							rid := cast.ToUint64(ident[0])
							if rid == 0 {
								out = append(out, 0)
								continue
							}

							// Find the correct one in the fetched slice
							got := uint64(0)
							for _, r := range bong {
								if r.ID == rid {
									got = r.ID
									break
								}
							}

							out = append(out, got)
						}

						return
					},
				},
				ResourceType: composeEnvoy.ComposeRecordDatasourceAuxType,
				Identifiers:  envoyx.MakeIdentifiers(importSession.Name),

				References: map[string]envoyx.Ref{
					"ModuleID": {
						ResourceType: types.ModuleResourceType,
						Identifiers:  envoyx.MakeIdentifiers(importSession.ModuleID),
						Scope:        nodeScope,
					},
					"NamespaceID": {
						ResourceType: types.NamespaceResourceType,
						Identifiers:  envoyx.MakeIdentifiers(importSession.NamespaceID),
						Scope:        nodeScope,
					},
				},
				Scope: nodeScope,
			}

			nodes = envoyx.NodeSet{nsNode, modNode, node}
		}

		// encoding stuff
		var (
			depGraph *envoyx.DepGraph
		)
		{
			depGraph, err = envoySvc.Bake(ctx, encodeParams, importSession.Providers, nodes...)
			if err != nil {
				return
			}

			// panic("AAAAAA")

			{
				// @todo this is temporary because the service's logic is a bit flawed for this case
				err = storeEncoder.Prepare(ctx, encodeParams, composeEnvoy.ComposeRecordDatasourceAuxType, envoyx.NodeSet{node})
				if err != nil {
					return
				}

				err = storeEncoder.Encode(ctx, encodeParams, composeEnvoy.ComposeRecordDatasourceAuxType, envoyx.NodeSet{node}, depGraph)
				// @note err is handled lower down; bare with
			}

			// err = envoySvc.Encode(ctx, encodeParams, depGraph)
			now := time.Now()
			importSession.Progress.FinishedAt = &now
			if err != nil {
				importSession.Progress.FailReason = err.Error()
				if importSession.OnError != service.IMPORT_ON_ERROR_SKIP {
					// nothing was saved
					importSession.Progress.Completed = 0
				}
				return
			}
			return
		}
	}()
	return importSession, ctrl.record.RecordImport(ctx, mod, err)
}

func (ctrl *Record) ImportProgress(ctx context.Context, r *request.RecordImportProgress) (interface{}, error) {
	// Get session
	ses, err := ctrl.importSession.FindByID(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}

	return ses, nil
}

func (ctrl *Record) Export(ctx context.Context, r *request.RecordExport) (interface{}, error) {
	var (
		err error

		filename = fmt.Sprintf("; filename=%s.%s", r.Filename, r.Ext)

		rf = &types.RecordFilter{
			Query:       r.Filter,
			NamespaceID: r.NamespaceID,
			ModuleID:    r.ModuleID,
		}

		contentType string
		mod         *types.Module
	)

	// Access control
	if mod, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}

	if rf.Query, err = ctrl.record.PrepareExportQuery(ctx, r.NamespaceID, r.ModuleID, rf.Query); err != nil {
		return nil, err
	}

	if len(r.Fields) == 1 {
		r.Fields = strings.Split(r.Fields[0], ",")
	}

	return func(w http.ResponseWriter, req *http.Request) {
		if len(r.Fields) == 0 {
			http.Error(w, "no record value fields provided", http.StatusBadRequest)
		}

		fx := make(map[string]bool)
		for _, f := range r.Fields {
			fx[f] = true
		}

		envoySvc := envoyx.New()
		envoySvc.AddDecoder(envoyx.DecodeTypeStore,
			composeEnvoy.StoreDecoder{},
			systemEnvoy.StoreDecoder{},
			automationEnvoy.StoreDecoder{},
		)

		switch strings.ToLower(r.Ext) {
		case "json", "jsonl", "ldjson", "ndjson":
			contentType = "application/jsonl"
			envoySvc.AddEncoder(
				envoyx.EncodeTypeIo,
				composeEnvoy.JsonlEncoder{},
			)

		case "csv":
			contentType = "text/csv"
			envoySvc.AddEncoder(
				envoyx.EncodeTypeIo,
				composeEnvoy.CsvEncoder{},
			)

		default:
			http.Error(w, "unsupported format ("+r.Ext+")", http.StatusBadRequest)
			return
		}

		w.Header().Add("Content-Type", contentType)
		w.Header().Add("Content-Disposition", "attachment"+filename)

		// Report a failed export instead of an empty download; browsers hide
		// an error sent as an attachment, so drop it while nothing is written
		fail := func(err error) {
			w.Header().Del("Content-Disposition")
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

		var nodes envoyx.NodeSet
		nodes, _, err = envoySvc.Decode(ctx, envoyx.DecodeParams{
			Type: envoyx.DecodeTypeStore,
			Params: map[string]any{
				"storer":      service.DefaultStore,
				"dal":         dal.Service(),
				"resolveRefs": r.GetResolveRefs(),
				"recordIDs":   payload.ParseUint64s(r.RecordID),
			},
			Filter: map[string]envoyx.ResourceFilter{
				composeEnvoy.ComposeRecordDatasourceAuxType: {
					Query: rf.Query,
					Refs: map[string]envoyx.Ref{
						"NamespaceID": {
							ResourceType: types.NamespaceResourceType,
							Identifiers:  envoyx.MakeIdentifiers(r.NamespaceID),
							Scope: envoyx.Scope{
								ResourceType: types.NamespaceResourceType,
								Identifiers:  envoyx.MakeIdentifiers(r.NamespaceID)},
						},
						"ModuleID": {
							ResourceType: types.ModuleResourceType,
							Identifiers:  envoyx.MakeIdentifiers(r.ModuleID),
							Scope: envoyx.Scope{
								ResourceType: types.NamespaceResourceType,
								Identifiers:  envoyx.MakeIdentifiers(r.NamespaceID),
							},
						},
					},
					Scope: envoyx.Scope{
						ResourceType: types.NamespaceResourceType,
						Identifiers:  envoyx.MakeIdentifiers(r.NamespaceID),
					},
				},
			},
		})
		if err != nil {
			fail(err)
			return
		}

		var gg *envoyx.DepGraph
		gg, err = envoySvc.Bake(ctx, envoyx.EncodeParams{
			Type: envoyx.EncodeTypeStore,
			Params: map[string]any{
				"storer": service.DefaultStore,
				"dal":    dal.Service(),
			},
		}, nil, nodes...)
		if err != nil {
			fail(err)
			return
		}

		mapping := make([]envoyx.MapEntry, 0, len(r.Fields))
		for _, f := range r.Fields {
			mapping = append(mapping, envoyx.MapEntry{
				Column: f,
				Field:  f,
			})
		}

		err = envoySvc.Encode(ctx, envoyx.EncodeParams{
			Type: envoyx.EncodeTypeIo,
			Params: map[string]any{
				"writer":              w,
				"multiValueDelimiter": r.MultiValueDelimiter,
				"wrapMultiValue":      r.WrapMultiValue,
			},
			FieldMapping: mapping,
		}, gg)
		if err != nil {
			fail(err)
			return
		}

		if err = ctrl.record.RecordExport(ctx, mod, *rf); err != nil {
			fail(err)
		}
	}, err
}

func (ctrl Record) Exec(ctx context.Context, r *request.RecordExec) (interface{}, error) {
	aa := request.ProcedureArgs(r.Args)

	switch r.Procedure {
	case "organize":
		return api.OK(), ctrl.record.Organize(ctx,
			r.NamespaceID,
			r.ModuleID,
			aa.GetUint64("recordID"),
			aa.Get("positionField"),
			aa.Get("position"),
			aa.Get("filter"),
			aa.Get("groupField"),
			aa.Get("group"),
		)
	default:
		return nil, fmt.Errorf("unknown procedure")
	}
}

func (ctrl *Record) TriggerScript(ctx context.Context, r *request.RecordTriggerScript) (interface{}, error) {
	module, record, err := ctrl.record.TriggerScript(ctx, r.NamespaceID, r.ModuleID, r.RecordID, r.Values, r.Script)

	// Script can return modified record and we'll pass it on to the caller
	return ctrl.makePayload(ctx, module, record, nil, err)
}

// TestScript answers with the record as the script left it and with what the
// run did; a run that failed is answered too, since its logs say why
func (ctrl *Record) TestScript(ctx context.Context, r *request.RecordTestScript) (interface{}, error) {
	ctx, run := corredor.CaptureRun(ctx)
	module, record, err := ctrl.record.TestScript(ctx, r.NamespaceID, r.ModuleID, r.RecordID, r.Values, r.Script, r.EventType)
	if run.Summary() == nil {
		return nil, err
	}

	var rec interface{}
	if err == nil {
		if rec, err = ctrl.makePayload(ctx, module, record, nil, nil); err != nil {
			return nil, err
		}
	}

	return struct {
		Record interface{}          `json:"record"`
		Run    *corredor.RunSummary `json:"run"`
	}{rec, run.Summary()}, nil
}

func (ctrl *Record) TriggerScriptOnList(ctx context.Context, r *request.RecordTriggerScriptOnList) (rsp interface{}, err error) {
	//var (
	//	module    *types.Module
	//	namespace *types.Namespace
	//)
	//
	//if module, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
	//	return
	//}
	//
	//if namespace, err = ctrl.namespace.With(ctx).FindByID(r.NamespaceID); err != nil {
	//	return
	//}

	// @todo this does not need to be under /record ... where then?!?!
	err = corredor.Service().ExecIterator(ctx, r.Script)

	// Script can return modified record and we'll pass it on to the caller
	return api.OK(), err
}

func (ctrl *Record) Revisions(ctx context.Context, r *request.RecordRevisions) (interface{}, error) {
	var (
		makeRev = func() dal.ValueSetter { return &revisions.Revision{} }
		sorting filter.Sorting
		err     error
	)

	if sorting, err = filter.NewSorting(r.Sort); err != nil {
		return nil, err
	}

	iter, err := ctrl.record.SearchRevisions(ctx, r.NamespaceID, r.ModuleID, r.RecordID, sorting)
	if err != nil {
		return nil, err
	}

	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if _, err = w.Write([]byte(`{"response":{"set":[`)); err != nil {
			return
		}

		err = dal.IteratorEncodeJSON(ctx, w, iter, makeRev)
		if err != nil {
			return
		}

		if _, err = w.Write([]byte(`]}}`)); err != nil {
			return
		}

		return
	}, err
}

func (ctrl Record) makeBulkPayload(ctx context.Context, m *types.Module, dd *types.RecordValueErrorSet, err error, rr ...*types.Record) (*recordPayload, error) {
	if err != nil || rr == nil {
		return nil, err
	}

	var formatted map[string][]string
	if m != nil {
		formatted = values.Formatter().Display(m, rr[0].Values)
	}

	return &recordPayload{
		Record:            rr[0],
		Records:           rr[1:],
		RecordValueErrors: dd,
		Formatted:         formatted,

		CanManageOwnerOnRecord: ctrl.ac.CanManageOwnerOnRecord(ctx, rr[0]),
		CanUpdateRecord:        ctrl.ac.CanUpdateRecord(ctx, rr[0]),
		CanReadRecord:          ctrl.ac.CanReadRecord(ctx, rr[0]),
		CanDeleteRecord:        ctrl.ac.CanDeleteRecord(ctx, rr[0]),
		CanUndeleteRecord:      ctrl.ac.CanUndeleteRecord(ctx, rr[0]),
		CanSearchRevisions:     ctrl.ac.CanSearchRevisionsOnRecord(ctx, rr[0]),
	}, nil
}

func (ctrl Record) makeRecordBulkPatchPayload(ctx context.Context, rr []types.RecordBulkOperationResult, err error) (*recordBulkPatchPayload, error) {
	if err != nil {
		return nil, err
	}

	out := &recordBulkPatchPayload{
		Records: make([]recordBulkPatchRecord, 0, len(rr)),
	}

	for _, r := range rr {
		vr := r.ValueError
		vr.Merge(r.DuplicationError)
		out.Records = append(out.Records, recordBulkPatchRecord{
			Record:      r.Record,
			ValueErrors: vr,
			Error:       r.Error,
		})
	}

	return out, nil
}

func (ctrl Record) makePayload(ctx context.Context, m *types.Module, r *types.Record, dd *types.RecordValueErrorSet, err error) (*recordPayload, error) {
	if err != nil || r == nil {
		return nil, err
	}

	var formatted map[string][]string
	if m != nil {
		formatted = values.Formatter().Display(m, r.Values)
	}

	return &recordPayload{
		Record:            r,
		RecordValueErrors: dd,
		Formatted:         formatted,

		CanGrant: ctrl.ac.CanGrant(ctx),

		CanManageOwnerOnRecord: ctrl.ac.CanManageOwnerOnRecord(ctx, r),
		CanUpdateRecord:        ctrl.ac.CanUpdateRecord(ctx, r),
		CanReadRecord:          ctrl.ac.CanReadRecord(ctx, r),
		CanDeleteRecord:        ctrl.ac.CanDeleteRecord(ctx, r),
		CanUndeleteRecord:      ctrl.ac.CanUndeleteRecord(ctx, r),
		CanSearchRevisions:     ctrl.ac.CanSearchRevisionsOnRecord(ctx, r),
	}, nil
}

func (ctrl Record) makeFilterPayloadN(ctx context.Context, m *types.Module, rr types.RecordSet, smr map[string]types.RecordSummary, f *types.RecordFilter, err error) (*recordSetPayload, error) {
	if err != nil {
		return nil, err
	}

	modp := &recordSetPayload{Filter: f, Summaries: smr, Set: make([]*recordPayload, len(rr))}

	for i := range rr {
		modp.Set[i], _ = ctrl.makePayload(ctx, m, rr[i], nil, nil)
	}

	return modp, nil
}

// Special care for record validation errors
//
// We need to return a bit different format of response
// with all details that were collected through validation
func (ctrl Record) handleValidationError(rve *types.RecordValueErrorSet) interface{} {
	return func(w http.ResponseWriter, _ *http.Request) {
		rval := struct {
			Error struct {
				Message string                   `json:"message"`
				Details []types.RecordValueError `json:"details,omitempty"`
			} `json:"error"`
		}{}

		rval.Error.Message = rve.Error()
		rval.Error.Details = rve.Set

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(rval)
	}
}
