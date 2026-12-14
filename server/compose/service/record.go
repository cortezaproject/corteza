package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/spf13/cast"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/locale"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service/event"
	"github.com/crusttech/human/server/compose/service/values"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/envoy/resource"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
)

const (
	IMPORT_ON_ERROR_SKIP         = "SKIP"
	IMPORT_ON_ERROR_FAIL         = "FAIL"
	IMPORT_ERROR_MAX_INDEX_COUNT = 500000
	IMPORT_ERROR_MAX_ROW_COUNT   = 5000
	IMPORT_ERROR_MAX_ERROR_COUNT = 5000

	// ImportMatchMetaKey keys the FailedRowMatch an import row error carries
	ImportMatchMetaKey = "importMatch"
)

type (
	record struct {
		dal dalDater

		actionlog actionlog.Recorder

		ac       recordAccessController
		eventbus eventDispatcher

		store store.Storer

		namespace namespaceFinder
		module    moduleFinder

		opt RecordOptions

		revisions *recordRevisions

		formatter   recordValuesFormatter
		sanitizer   recordValuesSanitizer
		validator   recordValuesValidator
		dupDetector recordValuesDupDetector
	}

	recordValuesFormatter interface {
		Run(*types.Module, types.RecordValueSet) types.RecordValueSet
	}

	recordValuesSanitizer interface {
		Run(*types.Module, types.RecordValueSet, *types.RecordValueErrorSet) types.RecordValueSet
		RunXSS(*types.Module, types.RecordValueSet) types.RecordValueSet
	}

	recordValuesValidator interface {
		Run(context.Context, store.Storer, *types.Module, *types.Record) *types.RecordValueErrorSet
		UniqueChecker(fn values.UniqueChecker)
		RecordRefChecker(fn values.ReferenceChecker)
		UserRefChecker(fn values.ReferenceChecker)
	}

	recordValuesDupDetector interface {
		CheckDuplication(context.Context, types.DeDupRuleSet, types.Record, types.RecordSet) (*types.RecordValueErrorSet, error)
	}

	recordValueAccessController interface {
		CanReadRecordValueOnModuleField(context.Context, *types.ModuleField) bool
		CanUpdateRecordValueOnModuleField(context.Context, *types.ModuleField) bool
	}

	recordManageOwnerAccessController interface {
		CanManageOwnerOnRecord(context.Context, *types.Record) bool
		CanCreateOwnedRecordOnModule(context.Context, *types.Module) bool
	}

	recordAccessController interface {
		CanCreateRecordOnModule(context.Context, *types.Module) bool
		CanSearchRecordsOnModule(context.Context, *types.Module) bool
		CanExportRecordsOnModule(context.Context, *types.Module) bool
		CanReadNamespace(context.Context, *types.Namespace) bool
		CanReadModule(context.Context, *types.Module) bool
		CanReadRecord(context.Context, *types.Record) bool
		CanUpdateRecord(context.Context, *types.Record) bool
		CanDeleteRecord(context.Context, *types.Record) bool
		CanUndeleteRecord(context.Context, *types.Record) bool
		CanSearchRevisionsOnRecord(context.Context, *types.Record) bool

		recordManageOwnerAccessController
		recordValueAccessController
	}

	moduleFinder interface {
		Search(ctx context.Context, filter types.ModuleFilter) (set types.ModuleSet, f types.ModuleFilter, err error)
	}

	namespaceFinder interface {
		Search(context.Context, types.NamespaceFilter) (types.NamespaceSet, types.NamespaceFilter, error)
	}

	RecordService interface {
		FindByID(ctx context.Context, namespaceID, moduleID, recordID uint64) (*types.Record, *types.RecordValueErrorSet, error)

		Report(ctx context.Context, namespaceID, moduleID uint64, metrics, dimensions, f string, deleted filter.State) (any, error)
		Search(ctx context.Context, filter types.RecordFilter) (set types.RecordSet, f types.RecordFilter, err error)
		FindN(ctx context.Context, filter types.RecordFilter) (set types.RecordSet, stats map[string]types.RecordSummary, f types.RecordFilter, err error)
		Expand(ctx context.Context, namespaceID, moduleID uint64, rr types.RecordSet, paths []string) (RecordExpansion, error)
		PrepareExportQuery(ctx context.Context, namespaceID, moduleID uint64, query string) (string, error)
		SearchRevisions(ctx context.Context, namespaceID, moduleID, recordID uint64, sorting filter.Sorting) (dal.Iterator, error)
		RecordExport(context.Context, *types.Module, types.RecordFilter) error
		RecordImport(context.Context, *types.Module, error) error
		RecordsWritable(context.Context, *types.Namespace) error

		Create(ctx context.Context, record *types.Record) (*types.Record, *types.RecordValueErrorSet, error)
		Update(ctx context.Context, record *types.Record) (*types.Record, *types.RecordValueErrorSet, error)
		Bulk(ctx context.Context, skipFailed bool, oo ...*types.RecordBulkOperation) ([]types.RecordBulkOperationResult, error)

		BulkModifyByFilter(ctx context.Context, f types.RecordFilter, values types.RecordValueSet, operation types.OperationType) (err error)

		Validate(ctx context.Context, rec *types.Record) error

		DeleteByID(ctx context.Context, namespaceID, moduleID uint64, recordID ...uint64) error
		UndeleteByID(ctx context.Context, namespaceID, moduleID uint64, recordID ...uint64) error

		Organize(ctx context.Context, namespaceID, moduleID, recordID uint64, sortingField, sortingValue, sortingFilter, valueField, value string) error

		Iterator(ctx context.Context, f types.RecordFilter, fn eventbus.HandlerFn, action string) (err error)

		TriggerScript(ctx context.Context, namespaceID, moduleID, recordID uint64, rvs types.RecordValueSet, script string) (*types.Module, *types.Record, error)
		TestScript(ctx context.Context, namespaceID, moduleID, recordID uint64, rvs types.RecordValueSet, script, eventType string) (*types.Module, *types.Record, error)
	}

	synteticRecordDataGen interface {
		LoremIpsumSentence(int) string
		IntRange(int, int) int
		DigitN(uint) string
		Email() string
		URL() string
		Date() time.Time
		Number(int, int) int
		Street() string
		City() string
		Country() string
	}

	RecordOptions struct {
		LimitRecords int
	}

	RecordImportSession struct {
		Name        string `json:"-"`
		SessionID   uint64 `json:"sessionID,string"`
		UserID      uint64 `json:"userID,string"`
		NamespaceID uint64 `json:"namespaceID,string"`
		ModuleID    uint64 `json:"moduleID,string"`

		OnError  string                `json:"onError"`
		Fields   map[string]string     `json:"fields"`
		Key      string                `json:"key"`
		Progress *RecordImportProgress `json:"progress"`

		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`

		Resources []resource.Interface `json:"-"`
		Providers []envoyx.Provider    `json:"-"`
	}

	RecordImportProgress struct {
		StartedAt  *time.Time `json:"startedAt"`
		FinishedAt *time.Time `json:"finishedAt"`
		EntryCount uint64     `json:"entryCount"`
		Completed  uint64     `json:"completed"`
		Failed     uint64     `json:"failed"`
		FailReason string     `json:"failReason,omitempty"`

		FailLog *FailLog `json:"failLog,omitempty"`
	}

	FailLog struct {
		// Records holds an array of record indexes
		Records          RecordIndex `json:"records"`
		RecordsTruncated bool        `json:"recordsTruncated"`
		// Errors specifies a map of occurred errors & the number of
		Errors ErrorIndex `json:"errors"`
		// Rows holds the first failed source entries with their errors
		Rows []FailedRow `json:"rows,omitempty"`
		// RowsTruncated is set when there were more failed entries than Rows holds
		RowsTruncated bool `json:"rowsTruncated"`
	}

	// FailedRow is a source entry that was not imported
	FailedRow struct {
		Entry   int              `json:"entry"`
		Errors  []string         `json:"errors"`
		Matches []FailedRowMatch `json:"matches,omitempty"`
	}

	// FailedRowMatch names the records a Record field label matched more than once
	FailedRowMatch struct {
		Field     string   `json:"field"`
		ModuleID  uint64   `json:"moduleID,string"`
		RecordIDs []string `json:"recordIDs"`
	}

	RecordIndex []int
	ErrorIndex  map[string]int

	recordReportEntry map[string]any
)

func Record(opts RecordOptions) *record {
	svc := &record{
		actionlog: DefaultActionlog,
		ac:        DefaultAccessControl,
		eventbus:  eventbus.Service(),
		store:     DefaultStore,
		dal:       dal.Service(),

		namespace: DefaultNamespace,
		module:    DefaultModule,

		opt: opts,

		revisions: &recordRevisions{revisions.Service(dal.Service())},

		formatter:   values.Formatter(),
		sanitizer:   values.Sanitizer(),
		dupDetector: types.DeDup(),
	}

	svc.validator = defaultValidator(svc)

	return svc
}

func defaultValidator(svc *record) recordValuesValidator {
	// Initialize validator and setup all checkers it needs
	validator := values.Validator()

	// Answers with the ID of another record already holding this value, or 0.
	//
	// The search runs under the DAL rather than the record service: a duplicate
	// the person saving is not allowed to read is still a duplicate, and a
	// uniqueness check that quietly skipped those would let it through.
	validator.UniqueChecker(func(ctx context.Context, s store.Storer, v *types.RecordValue, f *types.ModuleField, m *types.Module, r *types.Record) (uint64, error) {
		if svc == nil || v == nil || v.Value == "" {
			return 0, nil
		}

		// A multi-value field's uniqueness is isUniqueMultiValue's business —
		// within one record's own set, not across the module.
		if f.Multi {
			return 0, nil
		}

		// The stored column is typed, so the comparison goes in as the field's
		// own type rather than the string the value is carried as.
		cast, err := v.Cast(f)
		if err != nil {
			return 0, err
		}

		dd, err := dalutils.ComposeRecordsFindByValue(ctx, svc.dal, m, f.Name, cast)
		if err != nil {
			return 0, err
		}

		for _, d := range dd {
			// The record being saved already holds this value; that is not a
			// duplicate of itself.
			if r != nil && d.ID == r.ID {
				continue
			}

			return d.ID, nil
		}

		return 0, nil
	})

	// Referenced records and users are not looked up: a lookup per value on
	// every save (twice, around the before-handlers) multiplied the queries
	// a record save costs. Only the field's own configuration is checked.
	validator.RecordRefChecker(func(ctx context.Context, s store.Storer, v *types.RecordValue, f *types.ModuleField, m *types.Module) (bool, error) {
		if f.Options.Uint64("moduleID") == 0 {
			if raw := strings.TrimSpace(f.Options.String("moduleID")); raw != "" {
				return false, fmt.Errorf(
					"the field is misconfigured: it points at module %q, which is not a module ID — set the field's options.moduleID to the target module's ID (as a string) with a module update",
					raw,
				)
			}
			return false, fmt.Errorf("the field is misconfigured: it names no target module — set the field's options.moduleID to the target module's ID (as a string) with a module update")
		}

		return true, nil
	})

	validator.FileRefChecker(func(ctx context.Context, s store.Storer, v *types.RecordValue, f *types.ModuleField, m *types.Module) (bool, error) {
		if v.Ref == 0 {
			return false, nil
		}

		r, err := store.LookupComposeAttachmentByID(ctx, s, v.Ref)
		return r != nil, err
	})

	return validator
}

// lookup fn() orchestrates record lookup, namespace preload and check
func (svc record) lookup(ctx context.Context, namespaceID, moduleID uint64, lookup func(*types.Module, *recordActionProps) (*types.Record, error)) (r *types.Record, dd *types.RecordValueErrorSet, err error) {
	var (
		ns     *types.Namespace
		m      *types.Module
		aProps = &recordActionProps{record: &types.Record{NamespaceID: namespaceID}}
	)

	err = func() error {
		if ns, m, err = loadModuleCombo(ctx, svc.store, namespaceID, moduleID); err != nil {
			return err
		}

		aProps.setNamespace(ns)
		aProps.setModule(m)

		if r, err = lookup(m, aProps); errors.IsNotFound(err) {
			return RecordErrNotFound()
		} else if err != nil {
			return err
		}

		aProps.setRecord(r)

		if !svc.ac.CanReadRecord(ctx, r) {
			return RecordErrNotAllowedToRead()
		}

		ComposeRecordFilterAC(ctx, svc.ac, m, r)

		r.SetModule(m)
		r.Values = svc.sanitizer.RunXSS(m, r.Values)

		dd, err = svc.DupDetection(ctx, m, r)

		// Attach meta ID to each value error for FE identification
		if r != nil && dd != nil {
			dd.SetMetaID(r.ID)
		}

		return nil
	}()

	return r, dd, svc.recordAction(ctx, aProps, RecordActionLookup, err)
}

func (svc record) FindByID(ctx context.Context, namespaceID, moduleID, recordID uint64) (r *types.Record, dd *types.RecordValueErrorSet, err error) {
	return svc.lookup(ctx, namespaceID, moduleID, func(m *types.Module, props *recordActionProps) (*types.Record, error) {
		props.record.ID = recordID

		return dalutils.ComposeRecordsFind(ctx, svc.dal, m, recordID)
	})
}

// Report generates report for a given module using metrics, dimensions and filter
// @note will eventually be removed in favor of the system report endpoints
func (svc record) Report(ctx context.Context, namespaceID, moduleID uint64, metrics, dimensions, f string, deleted filter.State) (_ any, err error) {
	var (
		ns     *types.Namespace
		m      *types.Module
		aProps = &recordActionProps{record: &types.Record{NamespaceID: namespaceID}}

		iter        dal.Iterator
		reportItems = make([]recordReportEntry, 0, 16)
	)

	err = func() error {
		if ns, m, err = loadModuleCombo(ctx, svc.store, namespaceID, moduleID); err != nil {
			return err
		}

		aProps.setNamespace(ns)
		aProps.setModule(m)
		aProps.setRecord(moduleRecords(m))

		if !svc.ac.CanSearchRecordsOnModule(ctx, m) {
			return RecordErrNotAllowedToSearch()
		}

		if f, err = svc.resolveRefPaths(ctx, m, f); err != nil {
			return err
		}

		// values are aggregated, fields that can not be read must not be part of the report
		if err = svc.validateReportFieldPermissions(ctx, m, metrics, dimensions, f); err != nil {
			return err
		}

		readable, err := svc.reportReadable(ctx, m, f, deleted)
		if err != nil {
			return err
		}
		if readable != nil && len(readable) == 0 {
			return nil
		}

		pp, agg, err := recordReportToDalPipeline(m, metrics, dimensions, f, deleted, readable)
		if err != nil {
			return err
		}

		// Run it
		iter, err = svc.dal.Run(ctx, pp)
		if err != nil {
			return err
		}

		defer iter.Close()

		for iter.Next(ctx) {
			item := recordReportEntry{}
			err = iter.Scan(item)
			recordReportCorrectTypes(agg, item)
			if err != nil {
				return err
			}

			reportItems = append(reportItems, item)
		}
		return iter.Err()
	}()

	return reportItems, svc.recordAction(ctx, aProps, RecordActionReport, err)
}

func (svc record) Search(ctx context.Context, filter types.RecordFilter) (set types.RecordSet, f types.RecordFilter, err error) {
	var (
		m      *types.Module
		aProps = &recordActionProps{filter: &filter}
	)

	err = func() error {
		if m, err = loadModuleWithFields(ctx, svc.store, filter.NamespaceID, filter.ModuleID); err != nil {
			return err
		}
		aProps.setRecord(moduleRecords(m))

		if !svc.ac.CanSearchRecordsOnModule(ctx, m) {
			return RecordErrNotAllowedToSearch()
		}

		query := filter.Query
		if filter.Query, err = svc.prepareQuery(ctx, m, filter.Query, filter.Sort, filter.PageCursor); err != nil {
			return err
		}

		filter.Check = ComposeRecordFilterChecker(ctx, svc.ac, m)

		if set, f, err = dalutils.ComposeRecordsList(ctx, svc.dal, m, filter); err != nil {
			return err
		}
		f.Query = query

		_ = set.Walk(func(r *types.Record) error {
			r.SetModule(m)
			r.Values = svc.sanitizer.RunXSS(m, r.Values)
			return nil
		})

		ComposeRecordFilterAC(ctx, svc.ac, m, set...)

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, RecordActionSearch, err)
}

func (svc record) FindN(ctx context.Context, filter types.RecordFilter) (set types.RecordSet, stats map[string]types.RecordSummary, f types.RecordFilter, err error) {
	var (
		m      *types.Module
		aProps = &recordActionProps{filter: &filter}
	)

	err = func() error {
		if m, err = loadModuleWithFields(ctx, svc.store, filter.NamespaceID, filter.ModuleID); err != nil {
			return err
		}
		aProps.setRecord(moduleRecords(m))

		if !svc.ac.CanSearchRecordsOnModule(ctx, m) {
			return RecordErrNotAllowedToSearch()
		}

		query := filter.Query
		if filter.Query, err = svc.prepareQuery(ctx, m, filter.Query, filter.Sort, filter.PageCursor); err != nil {
			return err
		}

		if err = svc.checkSummaryFieldAccess(ctx, m, filter.Summaries); err != nil {
			return err
		}

		// A caller who reads every record has nothing filtered out; without the
		// per-record check the total can be counted by the database
		if !readsAllRecords(ctx, svc.ac, m) {
			filter.Check = ComposeRecordFilterChecker(ctx, svc.ac, m)
		}

		if set, stats, f, err = dalutils.ComposeRecordsListN(ctx, svc.dal, m, filter); err != nil {
			return err
		}
		f.Query = query

		_ = set.Walk(func(r *types.Record) error {
			r.SetModule(m)
			r.Values = svc.sanitizer.RunXSS(m, r.Values)
			return nil
		})

		ComposeRecordFilterAC(ctx, svc.ac, m, set...)

		return nil
	}()

	return set, stats, f, svc.recordAction(ctx, aProps, RecordActionSearch, err)
}

// SearchRevisions returns iterator for revisions of a record
func (svc record) SearchRevisions(ctx context.Context, namespaceID, moduleID, recordID uint64, sorting filter.Sorting) (dal.Iterator, error) {
	var (
		aProps = &recordActionProps{record: &types.Record{NamespaceID: namespaceID, ModuleID: moduleID, ID: recordID}}

		rec  *types.Record
		iter dal.Iterator
		mod  *types.Module
		ns   *types.Namespace
	)

	err := func() (err error) {
		ns, mod, rec, err = loadRecordCombo(ctx, svc.store, svc.dal, namespaceID, moduleID, recordID)
		if err != nil {
			return
		}

		aProps.setModule(mod)
		aProps.setNamespace(ns)
		aProps.setRecord(rec)

		if !mod.Config.RecordRevisions.Enabled {
			return RecordErrRevisionsDisabledOnModule()
		}

		if !svc.ac.CanSearchRevisionsOnRecord(ctx, rec) {
			return RecordErrNotAllowedToSearchRevisions()
		}

		iter, err = svc.revisions.search(ctx, rec, sorting)
		if err != nil {
			return
		}

		iter = readableRevisions{Iterator: iter, readable: func(name string) bool {
			f := mod.Fields.FindByName(name)
			return f == nil || svc.ac.CanReadRecordValueOnModuleField(ctx, f)
		}}
		return
	}()

	return iter, svc.recordAction(ctx, aProps, RecordActionSearchRevisions, err)
}

func (svc record) RecordImport(ctx context.Context, m *types.Module, err error) error {
	return svc.recordAction(ctx, &recordActionProps{record: moduleRecords(m)}, RecordActionImport, err)
}

// RecordExport records that the export has occurred
func (svc record) RecordExport(ctx context.Context, m *types.Module, f types.RecordFilter) (err error) {
	return svc.recordAction(ctx, &recordActionProps{record: moduleRecords(m), filter: &f}, RecordActionExport, err)
}

// moduleRecords is the records of a module as one logged resource: the
// module's record path with no record ID, in the module's project.
func moduleRecords(m *types.Module) *types.Record {
	return &types.Record{NamespaceID: m.NamespaceID, ModuleID: m.ID, ProjectID: m.ProjectID}
}

// Bulk handles provided set of bulk record operations.
// It's able to create, update or delete records in a single transaction.
func (svc record) Bulk(ctx context.Context, skipFailed bool, oo ...*types.RecordBulkOperation) (rr []types.RecordBulkOperationResult, err error) {
	var pr *types.Record
	rr = make([]types.RecordBulkOperationResult, len(oo))

	err = func() error {
		// pre-verify all
		for _, p := range oo {
			switch p.Operation {
			case types.OperationTypeCreate,
				types.OperationTypeUpdate,
				types.OperationTypeDelete,
				types.OperationTypePatch:
				// ok
			default:
				return RecordErrUnknownBulkOperation(&recordActionProps{bulkOperation: string(p.Operation)})
			}
		}

		var (
			dupErrors = &types.RecordValueErrorSet{}

			action func(props ...*recordActionProps) *recordAction
			r      *types.Record

			aProp = &recordActionProps{}
		)

		for i, p := range oo {
			var (
				valueErrors *types.RecordValueErrorSet
			)

			r = p.Record
			// Fetchthe requested record; primarily used for ops which don't need a base
			if p.RecordID != 0 {
				r, valueErrors, err = svc.FindByID(ctx, p.NamespaceID, p.ModuleID, p.RecordID)
				// This one can't be recovered
				if err != nil {
					continue
				}

				if p.Operation == types.OperationTypePatch {
					r.Values = p.Record.Values
				}

				rr[i] = types.RecordBulkOperationResult{
					Record:     r,
					ValueError: valueErrors,
					Error:      err,
				}
			} else {
				rr[i] = types.RecordBulkOperationResult{
					Record: r,
				}
			}

			aProp.setRecord(r)

			// Handle any pre processing, such as defining parent recordID.
			if p.LinkBy != "" {
				// As is, we can use the first record as the master record.
				// This is valid, since we do not allow this, if the master record is not defined
				rv := &types.RecordValue{
					Name: p.LinkBy,
				}
				if pr != nil {
					rv.Value = strconv.FormatUint(rr[0].Record.ID, 10)
					rv.Ref = rr[0].Record.ID
				}
				r.Values = r.Values.Set(rv)
			}

			opCtx := aProp.begin(ctx)
			aProp.setChangedFields("")
			switch p.Operation {
			case types.OperationTypeCreate:
				action = RecordActionCreate
				r, dupErrors, err = svc.create(opCtx, r)
				if r != nil {
					aProp.setChangedFields(filledFieldNames(r.Values))
				}

			case types.OperationTypeUpdate:
				var diff []*revisions.Change
				action = RecordActionUpdate
				r, _, diff, dupErrors, err = svc.update(opCtx, r)
				aProp.setChangedFields(changedFieldNames(diff))

			case types.OperationTypeDelete:
				action = RecordActionDelete
				r, err = svc.delete(opCtx, r.NamespaceID, r.ModuleID, r.ID)

			case types.OperationTypePatch:
				action = RecordActionPatch
				r, dupErrors, err = svc.patch(opCtx, r, r.Values)
			}

			aProp.setChanged(r)

			// Attach meta ID to each value error for FE identification
			if !dupErrors.HasStrictErrors() && r != nil {
				dupErrors.SetMetaID(r.ID)
			}
			rr[i].DuplicationError = dupErrors

			if rve := types.IsRecordValueErrorSet(err); rve != nil {
				if valueErrors == nil {
					valueErrors = &types.RecordValueErrorSet{}
				}

				// Attach additional meta to each value error for FE identification
				for _, re := range rve.Set {
					if re.Meta == nil {
						continue
					}

					if p.ID != "" {
						re.Meta["id"] = p.ID
					}

					valueErrors.Push(re)
				}

				// log record value error for this record
				_ = svc.recordAction(ctx, aProp, action, err)

				rr[i].ValueError = valueErrors

				// Clear the current error
				err = nil

				// do not return errors just yet, values on other records from the payload (if any)
				// might have errors too
				continue
			}

			_ = svc.recordAction(ctx, aProp, action, err)
			if !skipFailed && err != nil {
				return err
			} else {
				rr[i].Error = err
				err = nil
			}

			if pr == nil {
				pr = r
			}
		}

		var ee = &types.RecordValueErrorSet{}
		for _, r := range rr {
			if !r.ValueError.IsValid() {
				ee.Merge(r.ValueError)
			}
			if r.DuplicationError.HasStrictErrors() {
				ee.Merge(r.DuplicationError)
			}
		}
		if !skipFailed && !ee.IsValid() {
			// Any errors gathered?
			return RecordErrValueInput().Wrap(ee)
		}

		return nil
	}()

	if len(oo) == 1 {
		// was not really a bulk operation, and we already recorded the action
		// inside transaction loop
		return rr, err
	} else {
		// when doing bulk op (updating and/or creating more than one record at once),
		// we already log action for each operation
		//
		// to log the fact that the bulk op was done, we do one additional recording
		// without any props
		return rr, svc.recordAction(ctx, &recordActionProps{}, RecordActionBulk, err)
	}
}

// BulkModifyByFilter performs bulk record operations based on the provided filter query.
// It's able to update, delete or undelete records in a single transaction.
func (svc record) BulkModifyByFilter(ctx context.Context, f types.RecordFilter, values types.RecordValueSet, operation types.OperationType) (err error) {
	var (
		ns           *types.Namespace
		m            *types.Module
		r            *types.Record
		records      types.RecordSet
		recordFilter types.RecordFilter

		aProps = &recordActionProps{
			namespace: &types.Namespace{ID: f.NamespaceID},
			module:    &types.Module{ID: f.ModuleID},
		}
		action func(props ...*recordActionProps) *recordAction

		valueError *types.RecordValueErrorSet
	)

	// load both the namespace and module
	if ns, m, err = loadModuleCombo(ctx, svc.store, f.NamespaceID, f.ModuleID); err != nil {
		return err
	}
	if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
		return err
	}

	aProps.setNamespace(ns)
	aProps.setModule(m)

	f.Limit = 500

	if err = svc.namedAllowed(ctx, f, operation); err != nil {
		return err
	}

	after, nested := ctx.Value(afterWriteKey{}).(*afterWrites)
	if !nested {
		after = &afterWrites{}
	}

	// every record of the batch is written in one transaction on the module's
	// connection; what follows a write (after-handlers, the event log) waits
	// for its commit and is dropped when it rolls back
	err = svc.dal.Tx(ctx, m.ModelRef(), func(ctx context.Context) error {
		if !nested && dal.InTx(ctx) {
			ctx = context.WithValue(ctx, afterWriteKey{}, after)
		}

		// performing a batched search for IDs, processing them in batches of 500 for update.
		for {
			records, recordFilter, err = svc.Search(ctx, f)
			if err != nil {
				return err
			}

			for _, r = range records {
				aProps.setRecord(r)

				switch operation {
				case types.OperationTypePatch:
					action = RecordActionPatch
					r, valueError, err = svc.patch(ctx, r, values)
				case types.OperationTypeDelete:
					action = RecordActionDelete
					r, err = svc.processDelete(ctx, r, ns, m)
				case types.OperationTypeUndelete:
					action = RecordActionUndelete
					r, err = svc.processUndelete(ctx, r, ns, m)
				}

				aProps.setChanged(r)

				if valueError != nil && !valueError.IsValid() {
					return RecordErrValueInput().Wrap(valueError)
				}

				if err != nil {
					_ = svc.recordAction(ctx, aProps, action, err)
					return err
				}

				done, act := *aProps, action
				afterWrite(ctx, func(ctx context.Context) {
					_ = svc.recordAction(ctx, &done, act, nil)
				})
			}

			if recordFilter.NextPage == nil {
				break
			}

			f.PageCursor = recordFilter.NextPage
		}

		return nil
	})

	if err != nil || nested {
		return err
	}

	for _, fn := range after.fns {
		fn(ctx)
	}

	return nil
}

type (
	afterWriteKey struct{}

	// afterWrites is what waits for a bulk's transaction to commit
	afterWrites struct {
		fns []func(context.Context)
	}
)

// afterWrite runs fn with ctx, or, inside a bulk's transaction, once that
// has committed, with the context the bulk was called with; a bulk that
// rolls back never runs it
func afterWrite(ctx context.Context, fn func(context.Context)) {
	if q, ok := ctx.Value(afterWriteKey{}).(*afterWrites); ok {
		q.fns = append(q.fns, fn)
		return
	}

	fn(ctx)
}

// namedAllowed refuses a patch, delete or undelete that names a record the
// caller can not read, or may not change that way, before any record is changed
func (svc record) namedAllowed(ctx context.Context, f types.RecordFilter, operation types.OperationType) error {
	var (
		can    func(context.Context, *types.Record) bool
		denied func(...*recordActionProps) *errors.Error
	)

	switch operation {
	case types.OperationTypePatch:
		can, denied = svc.ac.CanUpdateRecord, RecordErrNotAllowedToUpdate
	case types.OperationTypeDelete:
		can, denied = svc.ac.CanDeleteRecord, RecordErrNotAllowedToDelete
	case types.OperationTypeUndelete:
		can, denied = svc.ac.CanUndeleteRecord, RecordErrNotAllowedToUndelete
	default:
		return nil
	}

	if len(f.RecordID) == 0 {
		return nil
	}

	unseen := make(map[uint64]bool, len(f.RecordID))
	for _, id := range f.RecordID {
		unseen[id] = true
	}

	for {
		records, next, err := svc.Search(ctx, f)
		if err != nil {
			return err
		}
		for _, r := range records {
			if !can(ctx, r) {
				return denied()
			}
			delete(unseen, r.ID)
		}
		if next.NextPage == nil {
			break
		}
		f.PageCursor = next.NextPage
	}

	if len(unseen) > 0 {
		return RecordErrNotFound()
	}
	return nil
}

// Raw create function that is responsible for value validation, event dispatching
// and creation.
func (svc record) create(ctx context.Context, new *types.Record) (rec *types.Record, dd *types.RecordValueErrorSet, err error) {
	var (
		aProps    = &recordActionProps{record: new}
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
		agentID   = auth.GetAgentIDFromContext(ctx)

		ns *types.Namespace
		m  *types.Module
	)

	ns, m, err = loadModuleCombo(ctx, svc.store, new.NamespaceID, new.ModuleID)
	if err != nil {
		return
	}

	aProps.setNamespace(ns)
	aProps.setModule(m)

	if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
		return
	}

	// A record is only ever addressed via namespace+module, so its owning project
	// cannot come from the request payload; inherit it from the namespace.
	//
	// NOTE: this is in-memory only — the record DAL model (moduleSystemFieldsToAttributes)
	// declares no projectID system attribute, so it is NOT persisted to rel_project.
	// It exists so the action log can attribute the event (see ToAction). Persisting
	// it would mean adding a system attribute to every module model, including
	// records held in external DAL connections.
	new.ProjectID = ns.ProjectID

	// check the records limit per namespace
	if err = svc.checkLimit(ctx, m); err != nil {
		return nil, nil, err
	}

	if !svc.ac.CanCreateRecordOnModule(ctx, m) {
		return nil, dd, RecordErrNotAllowedToCreate()
	}

	if err = RecordValueSanitization(m, new.Values); err != nil {
		return
	}

	var (
		rve           *types.RecordValueErrorSet
		invokerFields map[string]bool
	)

	// ensure module ref is set before running through records workflows and scripts
	new.SetModule(m)

	// Defaults fill what the payload left out, and they have to be in place
	// before anything judges the record: validation runs inside procCreate, so
	// a required field carrying a default was reported empty and the create
	// refused, for a value the module itself was about to supply. Applying them
	// again further down is harmless — RecordValueDefaults only fills a slot
	// that is still missing.
	new.Values = RecordValueDefaults(m, new.Values)

	{
		// handle deDup error/warnings
		dd, err = svc.DupDetection(ctx, m, new)

		// handle input payload errors
		if rve = svc.procCreate(ctx, invokerID, agentID, m, new, nil); !rve.IsValid() {
			return nil, dd, RecordErrValueInput().Wrap(rve)
		}

		// record value errors from dup detection
		if err != nil {
			return
		}

		// fields the invoker is changing are checked against the invoker's
		// permissions; what before-handlers (workflows, scripts) change on
		// top of that is their own action and is not re-checked as the
		// invoker's
		invokerFields = updatedFieldNames(new.Values)

		if err = svc.eventbus.WaitFor(ctx, event.RecordBeforeCreate(new, nil, m, ns, rve, nil, nil, "")); err != nil {
			return
		} else if !rve.IsValid() {
			return nil, dd, RecordErrValueInput().Wrap(rve)
		}
	}

	new.Values = RecordValueDefaults(m, new.Values)

	// Handle payload from automation scripts
	if rve = svc.procCreate(ctx, invokerID, agentID, m, new, invokerFields); !rve.IsValid() {
		return nil, dd, RecordErrValueInput().Wrap(rve)
	}

	aProps.setChanged(new)

	var meta []map[string]any
	if meta, err = dalutils.ComposeRecordCreate(ctx, svc.dal, m, new); err != nil {
		return
	}

	if len(meta) > 0 {
		id, ok := meta[0]["id"]
		if ok {
			auxID := new.ID
			new.ID = cast.ToUint64(id)
			if new.ID == 0 {
				new.ID = auxID
			}
		}
	}

	// store revision
	if m.Config.RecordRevisions.Enabled {
		if err = svc.revisions.created(ctx, new); err != nil {
			return
		}
	}

	// ensure module ref is set before running through records workflows and scripts
	new.SetModule(m)

	// At this point we can return the value
	rec = new

	{
		new.Values = svc.formatter.Run(m, new.Values)
		_ = svc.eventbus.WaitForEach(ctx, event.RecordAfterCreateImmutable(new, nil, m, ns, nil, nil, nil, ""))
	}

	return
}

func (svc record) checkLimit(ctx context.Context, m *types.Module) (err error) {
	if svc.opt.LimitRecords == 0 {
		return nil
	}

	// get the number of records count for the namespace
	// deleted records count towards the limit
	recordsCount, err := dalutils.ComposeRecordsCount(ctx, svc.dal, m, types.RecordFilter{
		NamespaceID: m.NamespaceID,
		ModuleID:    m.ID,
		Deleted:     filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	if recordsCount >= uint(svc.opt.LimitRecords) {
		return RecordErrMaxRecordsReached()
	}

	return nil
}

// RecordValueSanitization does basic field and format validation
//
// Received values must fit the data model: on unknown fields
// or multi/single value mismatch we return an error
//
// Record value errors is intentionally NOT used here; if input fails here
// we can assume that form builder (or whatever it was that assembled the record values)
// was misconfigured and will most likely failed to properly parse the
// record value errors payload too
func RecordValueSanitization(m *types.Module, vv types.RecordValueSet) (err error) {
	var (
		aProps  = &recordActionProps{}
		numeric = regexp.MustCompile(`^[1-9](\d*)$`)
	)

	err = vv.Walk(func(v *types.RecordValue) error {
		var field = m.Fields.FindByName(v.Name)
		if field == nil {
			return RecordErrFieldNotFound(aProps.setField(v.Name))
		}

		if field.IsRef() {
			if v.Value == "" || v.Value == "0" {
				return nil
			}

			if !numeric.MatchString(v.Value) {
				return RecordErrInvalidReferenceFormat(aProps.setField(v.Name).setValue(v.Value))
			}
		}

		return nil
	})

	if err != nil {
		return
	}

	// Make sure there are no multi values in a non-multi value fields
	err = m.Fields.Walk(func(field *types.ModuleField) error {
		if !field.Multi && len(vv.FilterByName(field.Name)) > 1 {
			return RecordErrInvalidValueStructure(aProps.setField(field.Name))
		}

		return nil
	})

	if err != nil {
		return
	}

	return
}

func SetRecordOwner(ctx context.Context, ac recordManageOwnerAccessController, s store.Storer, old, upd *types.Record, invoker uint64) *types.RecordValueErrorSet {
	if upd == nil {
		// no-op
		return nil
	}

	var (
		curOwner uint64
		updOwner = upd.OwnedBy
	)

	if old != nil {
		curOwner = old.OwnedBy
	}

	updOwner = CalcRecordOwner(curOwner, updOwner, invoker)

	var (
		mkError = func(kind, tkey string) *types.RecordValueErrorSet {
			return &types.RecordValueErrorSet{Set: []types.RecordValueError{{
				Kind:    kind,
				Meta:    map[string]interface{}{"field": "", "value": updOwner},
				Message: locale.Global().T(ctx, "compose", tkey),
			}}}
		}
	)

	if old == nil && updOwner != invoker {
		// Can be set on new records
		if !ac.CanCreateOwnedRecordOnModule(ctx, upd.GetModule()) {
			return mkError("accessDenied", "record.errors.ownershipChangeDenied")
		}
	}

	if old != nil && curOwner != updOwner {
		// Can ownership be changed on existing record?
		if !ac.CanManageOwnerOnRecord(ctx, upd) {
			return mkError("accessDenied", "record.errors.ownershipChangeDenied")
		}
	}

	if _, err := store.LookupUserByID(ctx, s, updOwner); err != nil {
		if errors.IsNotFound(err) {
			return mkError("invalidValue", "record.errors.invalidOwner")
		} else {
			return mkError("internal", "record.errors.store")
		}
	}

	upd.OwnedBy = updOwner
	return nil
}

// CalcRecordOwner is the owner a save leaves a record with: the one it names,
// else the current owner, else the invoker
func CalcRecordOwner(current, new, invoker uint64) uint64 {
	switch {
	case new != 0:
		return new
	case current != 0:
		return current
	default:
		return invoker
	}
}

// @todo: ?? this might be a good place for detection too
func RecordValueUpdateOpCheck(ctx context.Context, ac recordValueAccessController, m *types.Module, vv types.RecordValueSet) *types.RecordValueErrorSet {
	rve := &types.RecordValueErrorSet{}
	if ac == nil {
		return rve
	}

	_ = vv.Walk(func(v *types.RecordValue) error {
		f := m.Fields.FindByName(v.Name)

		// when f is nil, the module field was deleted so we shouldn't do any AC
		if f == nil {
			return nil
		}

		if v.IsUpdated() && !ac.CanUpdateRecordValueOnModuleField(ctx, f) {
			rve.Push(types.RecordValueError{Kind: "updateDenied", Meta: map[string]interface{}{"field": v.Name, "value": v.Value}})
		}

		return nil
	})

	return rve
}

// `old` is the record as stored before this save, or nil on a create; value
// expressions read it, and it is what tells one apart from the other.
func RecordPreparer(ctx context.Context, s store.Storer, ss recordValuesSanitizer, vv recordValuesValidator, ff recordValuesFormatter, m *types.Module, new *types.Record, old *types.Record) *types.RecordValueErrorSet {
	// Before values are processed further and
	// sent to automation scripts (if any)
	// we need to make sure it does not get un-sanitized data
	rve := &types.RecordValueErrorSet{}
	new.Values = ss.Run(m, new.Values, rve)

	values.Expression(ctx, m, new, old, rve)

	if !rve.IsValid() {
		return rve
	}

	// Computed values have only just been assigned, so they go through the same
	// sanitization every other value already had — which is also what resolves a
	// reference field's value into the ref the validators check.
	new.Values = ss.Run(m, new.Values, rve)

	// Run validation of the updated records
	rve = vv.Run(ctx, s, m, new)
	if !rve.IsValid() {
		return rve
	}

	// Cleanup the values
	new.Values = new.Values.GetClean()

	// Formatting
	new.Values = ff.Run(m, new.Values)

	return nil
}

func RecordValueDefaults(m *types.Module, vv types.RecordValueSet) (out types.RecordValueSet) {
	out = vv

	for _, f := range m.Fields {
		if f.DefaultValue == nil {
			continue
		}

		for i, dv := range f.DefaultValue {
			// Default values on field are (might be) without field name and place
			if !out.Has(f.Name, uint(i)) {
				out = append(out, &types.RecordValue{
					Name:  f.Name,
					Value: dv.Value,
					Place: uint(i),
				})
			}
		}
	}

	return
}

// Raw update function that is responsible for value validation, event dispatching
// and update.
func (svc record) update(ctx context.Context, upd *types.Record) (rec *types.Record, old *types.Record, diff []*revisions.Change, dd *types.RecordValueErrorSet, err error) {
	var (
		aProps    = &recordActionProps{record: upd}
		invokerID = auth.GetIdentityFromContext(ctx).Identity()

		ns *types.Namespace
		m  *types.Module
	)

	if upd.ID == 0 {
		return nil, nil, nil, dd, RecordErrInvalidID()
	}

	ns, m, old, err = loadRecordCombo(ctx, svc.store, svc.dal, upd.NamespaceID, upd.ModuleID, upd.ID)
	if err != nil {
		return
	}

	aProps.setNamespace(ns)
	aProps.setModule(m)
	aProps.setRecord(old)

	if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
		return
	}

	// Re-derive the owning project from the namespace (in-memory only, see create)
	// so the update event is attributed; neither the payload nor the stored record
	// carries it.
	upd.ProjectID = ns.ProjectID

	if !svc.ac.CanUpdateRecord(ctx, old) {
		return nil, nil, nil, dd, RecordErrNotAllowedToUpdate()
	}

	// Test if stale (update has an older version of data)
	if isStale(upd.UpdatedAt, old.UpdatedAt, old.CreatedAt) {
		return nil, nil, nil, dd, RecordErrStaleData()
	}

	if err = RecordValueSanitization(m, upd.Values); err != nil {
		return
	}

	var (
		rve           *types.RecordValueErrorSet
		invokerFields map[string]bool
	)

	// ensure module ref is set before running through records workflows and scripts
	upd.SetModule(m)
	old.SetModule(m)

	{
		// handle deDup error/warnings
		dd, err = svc.DupDetection(ctx, m, upd)

		// handle input payload errors
		if rve = svc.procUpdate(ctx, invokerID, m, upd, old, nil); !rve.IsValid() {
			return nil, nil, nil, dd, RecordErrValueInput().Wrap(rve)
		}

		// record value errors from dup detection
		if err != nil {
			return
		}

		// fields the invoker is changing are checked against the invoker's
		// permissions; what before-handlers (workflows, scripts) change on
		// top of that is their own action and is not re-checked as the
		// invoker's
		invokerFields = updatedFieldNames(upd.Values)

		// Scripts can (besides simple error value) return complex record value error set
		// that is passed back to the UI or any other API consumer
		//
		// rve (record-validation-errorset) struct is passed so it can be
		// used & filled by automation scripts
		if err = svc.eventbus.WaitFor(ctx, event.RecordBeforeUpdate(upd, old, m, ns, rve, nil, nil, "")); err != nil {
			return
		} else if !rve.IsValid() {
			return nil, nil, nil, dd, RecordErrValueInput().Wrap(rve)
		}
	}

	// Handle payload from automation scripts
	if rve = svc.procUpdate(ctx, invokerID, m, upd, old, invokerFields); !rve.IsValid() {
		return nil, nil, nil, dd, RecordErrValueInput().Wrap(rve)
	}

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		aProps.setChanged(upd)

		if err = dalutils.ComposeRecordUpdate(ctx, svc.dal, m, upd); err != nil {
			return err
		}

		if m.Config.RecordRevisions.Enabled {
			// Prepare record revision for update
			if err = svc.revisions.updated(ctx, upd, old); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, nil, nil, dd, err
	}

	// ensure module ref is set before running through records workflows and scripts
	upd.SetModule(m)
	old.SetModule(m)

	// Final value cleanup
	// These (clean) values are returned (and sent to after-update handler)
	upd.Values = upd.Values.GetClean()

	// At this point we can return the value
	rec = upd

	rev := &revisions.Revision{}
	if revErr := rev.CollectChanges(upd, old, svc.revisions.skippedField(m)...); revErr == nil {
		diff = rev.Changes
	}

	{
		// Before we pass values to automation scripts, they should be formatted
		upd.Values = svc.formatter.Run(m, upd.Values)
		afterWrite(ctx, func(ctx context.Context) {
			_ = svc.eventbus.WaitForEach(ctx, event.RecordAfterUpdateImmutable(upd, old, m, ns, nil, nil, nil, ""))
		})
	}
	return
}

// patch prepares a payload for the update function and utilizes that
func (svc record) patch(ctx context.Context, upd *types.Record, values types.RecordValueSet) (rec *types.Record, dd *types.RecordValueErrorSet, err error) {
	var (
		old *types.Record
		m   *types.Module
	)

	if upd.ID == 0 {
		return nil, dd, RecordErrInvalidID()
	}

	_, m, old, err = loadRecordCombo(ctx, svc.store, svc.dal, upd.NamespaceID, upd.ModuleID, upd.ID)
	if err != nil {
		return
	}

	// Create an update version from the old
	//
	// In case the record has any multi-value fields, they need to be removed
	// since they'll be replaced with new ones.
	upd = old.Clone()
	// - figure out what fields are multi value
	mvFields := make(map[string]bool)
	for _, f := range m.Fields {
		if f.Multi {
			mvFields[f.Name] = true
		}
	}
	// - figure out what fields need to be truncated (if a multi value field is not)
	//   present in the payload, it should not be truncated
	truncate := make(map[string]bool)
	for _, v := range values {
		if mvFields[v.Name] {
			truncate[v.Name] = true
		}
	}
	// - truncate updated multi value fields
	newValues := types.RecordValueSet{}
	for _, v := range upd.Values {
		if truncate[v.Name] {
			continue
		}
		newValues = append(newValues, v)
	}
	upd.Values = newValues

	values = svc.formatter.Run(m, values)
	for _, v := range values {
		err = upd.SetValue(v.Name, v.Place, v.Value)
		if err != nil {
			return
		}
	}
	upd.Values.SetUpdatedFlag(true)

	rec, _, _, dd, err = svc.update(ctx, upd)
	return
}

func (svc record) Create(ctx context.Context, new *types.Record) (rec *types.Record, dd *types.RecordValueErrorSet, err error) {
	var (
		aProps = &recordActionProps{record: new}
	)

	err = func() error {
		rec, dd, err = svc.create(aProps.begin(ctx), new)
		aProps.setRecord(rec)
		if rec != nil {
			aProps.setChangedFields(filledFieldNames(rec.Values))
		}
		return err
	}()

	return rec, dd, svc.recordAction(ctx, aProps, RecordActionCreate, err)
}

// Runs value sanitization, sets values that should be used
// and validates the final result
//
// This logic is kept in a utility function - it's used in the beginning
// of the creation procedure and after results are back from the automation scripts
//
// Both these points introduce external data that need to be checked fully in the same manner
// procCreate prepares the new record for storing
//
// checkFields limits the field permission check to the given fields; nil
// checks every updated value
func (svc record) procCreate(ctx context.Context, invokerID, agentID uint64, m *types.Module, new *types.Record, checkFields map[string]bool) (rve *types.RecordValueErrorSet) {
	new.Values.SetUpdatedFlag(true)

	new.Values.Walk(func(v *types.RecordValue) error {
		f := m.Fields.FindByName(v.Name)
		if f == nil {
			return nil
		}

		d := f.DefaultValue.Get("", v.Place)
		if d == nil {
			// just so that we do not miss any defaults that MIGHT have
			// field name set to it
			// this is highly unlikely but it does not hurt to try
			d = f.DefaultValue.Get(v.Name, v.Place)
		}

		// Mark as updated ONLY if value set is different from the default one
		v.Updated = d == nil || d.Value != v.Value

		return nil
	})

	// Reset values to new record
	// to make sure nobody slips in something we do not want
	new.ID = nextID()
	new.Revision = 1
	new.CreatedBy = invokerID
	new.CreatedByAgent = agentID
	new.CreatedAt = *nowUTC()
	new.UpdatedAt = nil
	new.UpdatedBy = 0
	new.DeletedAt = nil
	new.DeletedBy = 0

	if err := SetRecordOwner(ctx, svc.ac, svc.store, nil, new, invokerID); err != nil {
		return err
	}

	if rve = RecordValueUpdateOpCheck(ctx, svc.ac, m, checkedValues(new.Values, checkFields)); !rve.IsValid() {
		return
	}

	rve = RecordPreparer(ctx, svc.store, svc.sanitizer, svc.validator, svc.formatter, m, new, nil)
	return rve
}

func (svc record) Update(ctx context.Context, upd *types.Record) (rec *types.Record, dd *types.RecordValueErrorSet, err error) {
	var (
		aProps = &recordActionProps{record: upd}
		oldRec *types.Record
	)

	err = func() error {
		var diff []*revisions.Change
		rec, oldRec, diff, dd, err = svc.update(aProps.begin(ctx), upd)
		aProps.setRecord(rec)
		aProps.setChangedFields(changedFieldNames(diff))
		return err
	}()

	return rec, dd, svc.recordAction(ctx, aProps, RecordActionUpdate, err, oldRec, rec)
}

// Runs value sanitization, copies values that should updated
// and validates the final result
//
// This logic is kept in a utility function - it's used in the beginning
// of the update procedure and after results are back from the automation scripts
//
// Both these points introduce external data that need to be checked fully in the same manner
// changedFieldNames lists, comma-separated and sorted, the fields a change
// set touches; the action log keeps it for monitoring rules to match on.
func changedFieldNames(diff []*revisions.Change) string {
	names := make([]string, 0, len(diff))
	for _, c := range diff {
		if c != nil && c.Key != "" && !slices.Contains(names, c.Key) {
			names = append(names, c.Key)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ",")
}

// filledFieldNames lists, comma-separated and sorted, the fields a new
// record holds a value in.
func filledFieldNames(vv types.RecordValueSet) string {
	names := make([]string, 0, len(vv))
	for _, v := range vv {
		if v.Value != "" && !slices.Contains(names, v.Name) {
			names = append(names, v.Name)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ",")
}

// updatedFieldNames collects names of the fields with updated values
func updatedFieldNames(vv types.RecordValueSet) map[string]bool {
	out := make(map[string]bool)
	for _, v := range vv.GetUpdated() {
		out[v.Name] = true
	}

	return out
}

// checkedValues narrows the value set to the given fields; nil keeps all
func checkedValues(vv types.RecordValueSet, fields map[string]bool) types.RecordValueSet {
	if fields == nil {
		return vv
	}

	out, _ := vv.Filter(func(v *types.RecordValue) (bool, error) {
		return fields[v.Name], nil
	})

	return out
}

// procUpdate prepares the updated record for storing
//
// checkFields limits the field permission check to the given fields; nil
// checks every updated value
func (svc record) procUpdate(ctx context.Context, invokerID uint64, m *types.Module, upd *types.Record, old *types.Record, checkFields map[string]bool) (rve *types.RecordValueErrorSet) {
	upd.Revision = old.Revision + 1

	// Mark all values as updated (new)
	upd.Values.SetUpdatedFlag(true)

	// First sanitization
	//
	// Before values are merged with existing data and
	// sent to automation scripts (if any)
	// we need to make sure it does not get sanitized data
	upd.Values = svc.sanitizer.Run(m, upd.Values, rve)

	if upd.Meta == nil {
		// meta set to nil means we need to keep the old values!
		upd.Meta = old.Meta
	}

	// Copy values to updated record
	// to make sure nobody slips in something we do not want
	upd.CreatedAt = old.CreatedAt
	upd.CreatedBy = old.CreatedBy
	upd.UpdatedAt = nowUTC()
	upd.UpdatedBy = invokerID
	upd.DeletedAt = old.DeletedAt
	upd.DeletedBy = old.DeletedBy

	if rve = SetRecordOwner(ctx, svc.ac, svc.store, old, upd, invokerID); !rve.IsValid() {
		return
	}

	// a value the caller can not both read and update keeps its stored value
	// unless the save names it
	upd.Values = old.Values.Merge(m.Fields, upd.Values, func(f *types.ModuleField) bool {
		mf := m.Fields.FindByName(f.Name)
		return svc.ac.CanReadRecordValueOnModuleField(ctx, mf) && svc.ac.CanUpdateRecordValueOnModuleField(ctx, mf)
	})

	if rve = RecordValueUpdateOpCheck(ctx, svc.ac, m, checkedValues(upd.Values, checkFields)); !rve.IsValid() {
		return
	}

	rve = RecordPreparer(ctx, svc.store, svc.sanitizer, svc.validator, svc.formatter, m, upd, old)
	return
}

func (svc record) recordInfoUpdate(ctx context.Context, r *types.Record) {
	r.UpdatedAt = now()
	r.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
}

func (svc record) delete(ctx context.Context, namespaceID, moduleID, recordID uint64) (del *types.Record, err error) {
	var (
		ns *types.Namespace
		m  *types.Module
	)

	if namespaceID == 0 {
		return nil, RecordErrInvalidNamespaceID()
	}
	if moduleID == 0 {
		return nil, RecordErrInvalidModuleID()
	}
	if recordID == 0 {
		return nil, RecordErrInvalidID()
	}

	ns, m, del, err = loadRecordCombo(ctx, svc.store, svc.dal, namespaceID, moduleID, recordID)
	if err != nil {
		return nil, err
	}
	if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
		return nil, err
	}

	return svc.processDelete(ctx, del, ns, m)
}

func (svc record) processDelete(ctx context.Context, del *types.Record, namespace *types.Namespace, module *types.Module) (record *types.Record, err error) {
	var (
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
	)

	if !svc.ac.CanDeleteRecord(ctx, del) {
		return nil, RecordErrNotAllowedToDelete()
	}

	// The record loaded from the store carries no project (the record DAL model
	// has no projectID system attribute, so it is never persisted); re-derive it
	// from the namespace so the delete event is still attributed.
	del.ProjectID = namespace.ProjectID

	del.DeletedAt = nowUTC()
	del.DeletedBy = invokerID

	// ensure module ref is set before running through records workflows and scripts
	del.SetModule(module)

	// deleted, revision need to be set when RecordBeforeDelete is triggered
	del.DeletedAt = nowUTC()
	del.DeletedBy = invokerID
	del.Revision = del.Revision + 1

	{
		// Calling before-record-delete scripts
		if err = svc.eventbus.WaitFor(ctx, event.RecordBeforeDelete(nil, del, module, namespace, nil, nil, nil, "")); err != nil {
			return nil, err
		}
	}

	if module.Config.RecordRevisions.Enabled {
		// Prepare record revision for update
		if err = svc.revisions.softDeleted(ctx, del); err != nil {
			return
		}
	}

	if err = dalutils.ComposeRecordSoftDelete(ctx, svc.dal, module, del); err != nil {
		return nil, err
	}

	// ensure module ref is set before running through records workflows and scripts
	del.SetModule(module)

	{
		afterWrite(ctx, func(ctx context.Context) {
			_ = svc.eventbus.WaitForEach(ctx, event.RecordAfterDeleteImmutable(nil, del, module, namespace, nil, nil, nil, ""))
		})
	}

	return del, nil
}

func (svc record) undelete(ctx context.Context, namespaceID, moduleID, recordID uint64) (undel *types.Record, err error) {
	var (
		ns *types.Namespace
		m  *types.Module
	)

	ns, m, undel, err = loadRecordCombo(ctx, svc.store, svc.dal, namespaceID, moduleID, recordID)
	if err != nil {
		return nil, err
	}
	if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
		return nil, err
	}

	return svc.processUndelete(ctx, undel, ns, m)
}

func (svc record) processUndelete(ctx context.Context, undel *types.Record, namespace *types.Namespace, module *types.Module) (record *types.Record, err error) {
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanUndeleteRecord(ctx, undel) {
		return nil, RecordErrNotAllowedToUndelete()
	}

	undel.DeletedAt = nil
	undel.DeletedBy = 0

	// ensure module ref is set before running through records workflows and scripts
	undel.SetModule(module)

	undel.DeletedAt = nil
	undel.DeletedBy = 0
	undel.Revision = undel.Revision + 1

	{
		// Calling before-record-undelete scripts
		if err = svc.eventbus.WaitFor(ctx, event.RecordBeforeUndelete(nil, undel, module, namespace, nil, nil, nil, "")); err != nil {
			return nil, err
		}
	}

	if module.Config.RecordRevisions.Enabled {
		// Prepare record revision for update
		if err = svc.revisions.undeleted(ctx, undel); err != nil {
			return
		}
	}

	if err = dalutils.ComposeRecordUndelete(ctx, svc.dal, module, undel); err != nil {
		return nil, err
	}

	// ensure module ref is set before running through records workflows and scripts
	undel.SetModule(module)

	{
		afterWrite(ctx, func(ctx context.Context) {
			_ = svc.eventbus.WaitForEach(ctx, event.RecordAfterUndeleteImmutable(nil, undel, module, namespace, nil, nil, nil, ""))
		})
	}

	return undel, nil
}

// DeleteByID removes one or more records (all from the same module and namespace)
//
// Before and after each record is deleted beforeDelete and afterDelete events are emitted
// If beforeRecord aborts the action it does so for that specific record only
func (svc record) DeleteByID(ctx context.Context, namespaceID, moduleID uint64, recordIDs ...uint64) (err error) {
	var (
		aProps = &recordActionProps{
			namespace: &types.Namespace{ID: namespaceID},
			module:    &types.Module{ID: moduleID},
		}

		isBulkDelete = len(recordIDs) > 1

		ns *types.Namespace
		m  *types.Module
		r  *types.Record
	)

	err = func() error {
		if namespaceID == 0 {
			return RecordErrInvalidNamespaceID()
		}
		if moduleID == 0 {
			return RecordErrInvalidModuleID()
		}

		ns, m, err = loadModuleCombo(ctx, svc.store, namespaceID, moduleID)
		if err != nil {
			return err
		}

		aProps.setNamespace(ns)
		aProps.setModule(m)

		return guardRecordsWritable(ctx, svc.store, ns)
	}()

	if err != nil {
		return svc.recordAction(ctx, aProps, RecordActionDelete, err)
	}

	for _, recordID := range recordIDs {
		err := func() (err error) {
			r, err = svc.delete(aProps.begin(ctx), namespaceID, moduleID, recordID)
			aProps.setRecord(recordOrRef(r, namespaceID, moduleID, recordID))

			// Record each record deletion action
			return svc.recordAction(ctx, aProps, RecordActionDelete, err)
		}()

		// We'll not break for failed delete,
		// if we are deleting records in bulk.
		if err != nil && !isBulkDelete {
			return err
		}

	}

	// all errors (if any) were recorded
	// and in case of error for a non-bulk record deletion
	// error is already returned
	return nil
}

func (svc record) UndeleteByID(ctx context.Context, namespaceID, moduleID uint64, recordIDs ...uint64) (err error) {
	var (
		aProps = &recordActionProps{
			namespace: &types.Namespace{ID: namespaceID},
			module:    &types.Module{ID: moduleID},
		}

		isBulkUndelete = len(recordIDs) > 1

		ns *types.Namespace
		m  *types.Module
		r  *types.Record
	)

	err = func() error {
		if namespaceID == 0 {
			return RecordErrInvalidNamespaceID()
		}
		if moduleID == 0 {
			return RecordErrInvalidModuleID()
		}

		ns, m, err = loadModuleCombo(ctx, svc.store, namespaceID, moduleID)
		if err != nil {
			return err
		}

		aProps.setNamespace(ns)
		aProps.setModule(m)

		return guardRecordsWritable(ctx, svc.store, ns)
	}()

	if err != nil {
		return svc.recordAction(ctx, aProps, RecordActionUndelete, err)
	}

	for _, recordID := range recordIDs {
		err := func() (err error) {
			r, err = svc.undelete(aProps.begin(ctx), namespaceID, moduleID, recordID)
			aProps.setRecord(recordOrRef(r, namespaceID, moduleID, recordID))
			if err == nil {
				err = dalutils.ComposeRecordUpdate(ctx, svc.dal, m, r)
			}

			return svc.recordAction(ctx, aProps, RecordActionUndelete, err)
		}()

		if err != nil && !isBulkUndelete {
			return err
		}
	}

	return nil
}

// recordOrRef is r, or a reference to the record by its IDs when there is none.
func recordOrRef(r *types.Record, namespaceID, moduleID, recordID uint64) *types.Record {
	if r != nil {
		return r
	}
	return &types.Record{ID: recordID, NamespaceID: namespaceID, ModuleID: moduleID}
}

func (svc record) Organize(ctx context.Context, namespaceID, moduleID, recordID uint64, posField, position, filter, grpField, group string) (err error) {
	var (
		ns *types.Namespace
		m  *types.Module
		r  *types.Record

		aProps = &recordActionProps{record: &types.Record{NamespaceID: namespaceID, ModuleID: moduleID, ID: recordID}}

		reorderingRecords bool
	)

	err = func() error {
		ns, m, r, err = loadRecordCombo(ctx, svc.store, svc.dal, namespaceID, moduleID, recordID)
		if err != nil {
			return err
		}

		aProps.setNamespace(ns)
		aProps.setModule(m)
		aProps.setRecord(r)

		if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
			return err
		}

		if !svc.ac.CanUpdateRecord(ctx, r) {
			return RecordErrNotAllowedToUpdate()
		}

		old := r.Clone()

		// Dispatch beforeOrganize event
		if err = svc.eventbus.WaitFor(ctx, event.RecordBeforeOrganize(r, old, m, ns, nil, nil, nil, "")); err != nil {
			return err
		}

		if posField != "" {
			reorderingRecords = true

			// Position field checks
			{
				// Check field existence and permissions
				// check if numeric -- we cannot reorder on any other field type
				sf := m.Fields.FindByName(posField)
				if sf == nil {
					return RecordErrMissingPositionField()
				}

				aProps.setPositionField(sf)

				if !sf.IsNumeric() {
					return RecordErrInvalidPositionFieldKind()
				}

				if sf.Multi {
					return RecordErrInvalidPositionFieldConfigMultiValue()
				}

				if !svc.ac.CanUpdateRecordValueOnModuleField(ctx, sf) {
					return RecordErrNotAllowedToUpdate()
				}
			}

			// Value checks
			{
				if !regexp.MustCompile(`^[0-9]+$`).MatchString(position) {
					return RecordErrInvalidPositionValueType()
				}
			}

			// Set new position
			if err = r.SetValue(posField, 0, position); err != nil {
				return err
			}
		}

		if grpField != "" {
			// Group field checks
			{
				vf := m.Fields.FindByName(grpField)
				if vf == nil {
					return RecordErrMissingGroupField()
				}

				aProps.setGroupField(vf)

				if vf.Multi {
					return RecordErrInvalidGroupFieldConfigMultiValue()
				}

				if !svc.ac.CanUpdateRecordValueOnModuleField(ctx, vf) {
					return RecordErrNotAllowedToUpdate()
				}
			}

			// Set new value
			if err = r.SetValue(grpField, 0, group); err != nil {
				return err
			}
		}

		svc.recordInfoUpdate(ctx, r)

		// A drop changes the record, so it is an update as well as an organize.
		// Fired with the new position and group already on the record and before
		// anything is written, so a handler reads what the drop set and can still
		// refuse it — the same contract the save path offers.
		//
		// Only this record: the reorder below rewrites the position of every
		// record the drop displaced, and firing an update for each would turn one
		// move into a run per card in the column.
		rve := &types.RecordValueErrorSet{}
		if err = svc.eventbus.WaitFor(ctx, event.RecordBeforeUpdate(r, old, m, ns, rve, nil, nil, "")); err != nil {
			return err
		} else if !rve.IsValid() {
			return RecordErrValueInput().Wrap(rve)
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			if err = dalutils.ComposeRecordUpdate(ctx, svc.dal, m, r); err != nil {
				return err
			}

			if reorderingRecords {
				var (
					recordOrderPlace uint64
				)

				// If we already have filter, wrap it in parenthesis
				if filter != "" {
					filter = fmt.Sprintf("(%s) AND ", filter)
				}

				if recordOrderPlace, err = strconv.ParseUint(position, 0, 64); err != nil {
					return err
				}

				// Assemble record filter:
				// We are interested only in records that have value of a sorting field greater than
				// the place we're moving our record to.
				// and sort the set with sorting field
				//
				// The moved record is excluded: it already holds the place being
				// made for it, so sweeping it up with the records it displaced
				// leaves the two tied on one value and the iterator deciding
				// which comes first — half the time the card is renumbered
				// behind the record it was dropped in front of.
				reorderFilter := types.RecordFilter{
					ModuleID:    moduleID,
					NamespaceID: namespaceID,
				}
				reorderFilter.Query = fmt.Sprintf("%s(%s >= %d) AND (recordID != %d)", filter, posField, recordOrderPlace, recordID)
				if err = reorderFilter.Sort.Set(posField); err != nil {
					return err
				}

				var iter dal.Iterator
				if iter, _, err = dalutils.ComposeRecordsIterator(ctx, svc.dal, m, reorderFilter); err != nil {
					return err
				}

				const updateChunkSize = 300
				updateChunk := make(types.RecordSet, 0, updateChunkSize)
				err = dalutils.WalkIterator(ctx, iter, m, func(r *types.Record) (err error) {
					recordOrderPlace++
					if err = r.SetValue(posField, 0, strconv.FormatUint(recordOrderPlace, 10)); err != nil {
						return
					}

					// Update in chunks so we don't update one at a time and we don't keep
					// too much data in memory.
					updateChunk = append(updateChunk, r)
					if len(updateChunk) >= updateChunkSize {
						if err = dalutils.ComposeRecordUpdate(ctx, svc.dal, m, updateChunk...); err != nil {
							return
						}
						updateChunk = make(types.RecordSet, 0, updateChunkSize)
					}

					return
				})
				if err != nil {
					return err
				}

				// Assure the last chunk is handled
				if len(updateChunk) > 0 {
					if err = dalutils.ComposeRecordUpdate(ctx, svc.dal, m, updateChunk...); err != nil {
						return err
					}
				}
			}

			// The record is written; an update handler is told, and cannot
			// refuse what already happened.
			_ = svc.eventbus.WaitForEach(ctx, event.RecordAfterUpdateImmutable(r, old, m, ns, nil, nil, nil, ""))

			// Dispatch afterOrganize event
			if err = svc.eventbus.WaitForEach(ctx, event.RecordAfterOrganize(r, old, m, ns, nil, nil, nil, "")); err != nil {
				return err
			}

			return nil
		})
	}()

	return svc.recordAction(ctx, aProps, RecordActionOrganize, err)
}

func (svc record) Validate(ctx context.Context, rec *types.Record) error {
	m, err := loadModuleWithFields(ctx, svc.store, rec.NamespaceID, rec.ModuleID)
	if err != nil {
		return err
	}

	// Values arrive from an automation script, where nothing marks them
	// updated; both the sanitizer and the validator skip values that are not.
	rec.Values.SetUpdatedFlag(true)

	rve := &types.RecordValueErrorSet{}
	rec.Values = svc.sanitizer.Run(m, rec.Values, rve)
	if !rve.IsValid() {
		return rve
	}

	// svc.validator carries the unique and reference checkers; a bare
	// values.Validator() skips every reference check and discards the whole
	// error set the moment the module has a unique field.
	if rve = svc.validator.Run(ctx, svc.store, m, rec); !rve.IsValid() {
		return rve
	}

	return nil
}

// TriggerScript loads requested record sanitizes and validates values and passes all to the automation script
//
// For backward compatibility (of controllers), it returns module+record
func (svc record) TriggerScript(ctx context.Context, namespaceID, moduleID, recordID uint64, rvs types.RecordValueSet, script string) (*types.Module, *types.Record, error) {
	var (
		ns, m, r, err = loadRecordCombo(ctx, svc.store, svc.dal, namespaceID, moduleID, recordID)
	)

	if err != nil {
		return nil, nil, err
	}

	// record is passed to the script and returned to the caller
	if !svc.ac.CanReadRecord(ctx, r) {
		return nil, nil, RecordErrNotAllowedToRead()
	}

	original := r.Clone()
	r.Values = values.Sanitizer().Run(m, rvs, nil)
	validated := values.Validator().Run(ctx, svc.store, m, r)

	err = corredor.Service().Exec(ctx, script, event.RecordOnManual(r, original, m, ns, validated, nil, nil, ""))
	if err != nil {
		return nil, nil, err
	}

	return m, r, nil
}

// recordTestEvent makes the record event a script is tested with
type recordTestEvent func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs

// recordTestEvents are the record events a script can be tested with, by type
var recordTestEvents = map[string]recordTestEvent{
	"onManual": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordOnManual(r, old, m, ns, rves, nil, nil, "")
	},
	"beforeCreate": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordBeforeCreate(r, nil, m, ns, rves, nil, nil, "")
	},
	"beforeUpdate": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordBeforeUpdate(r, old, m, ns, rves, nil, nil, "")
	},
	"beforeDelete": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordBeforeDelete(nil, r, m, ns, rves, nil, nil, "")
	},
	"afterCreate": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordAfterCreate(r, nil, m, ns, rves, nil, nil, "")
	},
	"afterUpdate": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordAfterUpdate(r, old, m, ns, rves, nil, nil, "")
	},
	"afterDelete": func(r, old *types.Record, m *types.Module, ns *types.Namespace, rves *types.RecordValueErrorSet) corredor.ScriptArgs {
		return event.RecordAfterDelete(nil, r, m, ns, rves, nil, nil, "")
	},
}

// TestScript runs any server script once on a record, with the record event
// eventType (onManual when empty), outside the script's trigger. The values in
// rvs stand in for the record's, as an unsaved edit would; the record comes
// back as the script left it and nothing is saved.
func (svc record) TestScript(ctx context.Context, namespaceID, moduleID, recordID uint64, rvs types.RecordValueSet, script, eventType string) (*types.Module, *types.Record, error) {
	if eventType == "" {
		eventType = "onManual"
	}

	mk, ok := recordTestEvents[eventType]
	if !ok {
		return nil, nil, errors.InvalidData("a record test takes onManual, beforeCreate, beforeUpdate, beforeDelete, afterCreate, afterUpdate or afterDelete, not %q", eventType)
	}

	ns, m, r, err := loadRecordCombo(ctx, svc.store, svc.dal, namespaceID, moduleID, recordID)
	if err != nil {
		return nil, nil, err
	}

	if !svc.ac.CanReadRecord(ctx, r) {
		return nil, nil, RecordErrNotAllowedToRead()
	}

	original := r.Clone()
	if len(rvs) > 0 {
		r.Values = values.Sanitizer().Run(m, rvs, nil)
	}
	validated := values.Validator().Run(ctx, svc.store, m, r)

	if err = corredor.Service().Test(ctx, script, mk(r, original, m, ns, validated)); err != nil {
		return nil, nil, err
	}

	return m, r, nil
}

// Iterator loads and iterates through list of records
//
// For each record, RecordOnIteration is generated and passed to fn()
// to be then passed to automation script that invoked the iteration
//
// No other triggers (before/after update/delete/create) are fired when (if)
// records are changed
//
// action arg enables one of the following scenarios:
//   - clone:   make new record (unless aborted)
//   - update:  update records (unless aborted)
//   - delete:  delete records (unless aborted)
//   - default: only iterates over records, records are not changed, return value is ignored
//
// Iterator can be invoked only when defined in corredor script:
//
//	return default {
//	  iterator (each) {
//	    return each({
//	      resourceType: 'compose:record',
//	      // action: 'update',
//	      filter: {
//	        namespace: '122709101053521922',
//	        module: '122709116471783426',
//	        query: "Status = 'foo'",
//	        sort: 'Status DESC',
//	        limit: 3,
//	      },
//	    })
//	  },
//
//	  // this is required in case of a deferred iterator
//	  // security: { runAs: .... } }
//
//	  // exec gets called for every record found by iterator
//	  exec () { ... }
//	}
func (svc record) Iterator(ctx context.Context, f types.RecordFilter, fn eventbus.HandlerFn, action string) (err error) {
	var (
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
		agentID   = auth.GetAgentIDFromContext(ctx)

		ns   *types.Namespace
		m    *types.Module
		iter dal.Iterator

		aProps = &recordActionProps{}
	)

	err = func() error {
		ns, m, err = loadModuleCombo(ctx, svc.store, f.NamespaceID, f.ModuleID)
		if err != nil {
			return err
		}

		if !svc.ac.CanSearchRecordsOnModule(ctx, m) {
			return RecordErrNotAllowedToSearch()
		}

		switch action {
		case "clone", "update", "delete", "undelete":
			if err = guardRecordsWritable(ctx, svc.store, ns); err != nil {
				return err
			}
		}

		if f.Query, err = svc.prepareQuery(ctx, m, f.Query, f.Sort, f.PageCursor); err != nil {
			return err
		}

		// undeleting walks the deleted records
		if action == "undelete" && f.Deleted == filter.StateExcluded {
			f.Deleted = filter.StateExclusive
		}

		iter, _, err = dalutils.ComposeRecordsIterator(ctx, svc.dal, m, f)
		if err != nil {
			return err
		}
		defer iter.Close()

		err = dalutils.WalkIterator(ctx, iter, m, func(rec *types.Record) (err error) {
			// a record the user may not read is not theirs to iterate
			if !svc.ac.CanReadRecord(ctx, rec) {
				return nil
			}

			switch action {
			case "clone":
				if !svc.ac.CanCreateRecordOnModule(ctx, m) {
					return RecordErrNotAllowedToCreate()
				}

			case "update":
				if !svc.ac.CanUpdateRecord(ctx, rec) {
					return RecordErrNotAllowedToUpdate()
				}

			case "delete":
				if !svc.ac.CanDeleteRecord(ctx, rec) {
					return RecordErrNotAllowedToDelete()
				}
			case "undelete":
				if !svc.ac.CanUndeleteRecord(ctx, rec) {
					return RecordErrNotAllowedToUndelete()
				}
			}
			recordableAction := RecordActionIteratorIteration

			err = func() error {
				if err = fn(ctx, event.RecordOnIteration(rec, nil, m, ns, nil, nil, nil, "")); err != nil {
					if errors.Is(err, corredor.ScriptExecAborted) {
						// When script was softly aborted (return false),
						// proceed with iteration but do not clone, update or delete
						// current record!
						return nil
					}
				}

				switch action {
				case "clone":
					recordableAction = RecordActionIteratorClone

					// Assign defaults (only on missing values)
					rec.Values = RecordValueDefaults(m, rec.Values)

					// Handle payload from automation scripts
					if rve := svc.procCreate(ctx, invokerID, agentID, m, rec, nil); !rve.IsValid() {
						return RecordErrValueInput().Wrap(rve)
					}

					return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
						// @todo?
						_, err = dalutils.ComposeRecordCreate(ctx, svc.dal, m, rec)
						return err
					})
				case "update":
					recordableAction = RecordActionIteratorUpdate

					// Handle input payload
					if rve := svc.procUpdate(ctx, invokerID, m, rec, rec, nil); !rve.IsValid() {
						return RecordErrValueInput().Wrap(rve)
					}

					return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
						return dalutils.ComposeRecordUpdate(ctx, svc.dal, m, rec)
					})
				case "delete":
					recordableAction = RecordActionIteratorDelete

					return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
						rec.DeletedAt = nowUTC()
						rec.DeletedBy = invokerID
						return dalutils.ComposeRecordSoftDelete(ctx, svc.dal, m, rec)
					})
				case "undelete":
					recordableAction = RecordActionIteratorUndelete

					return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
						rec.DeletedAt = nil
						rec.DeletedBy = 0
						return dalutils.ComposeRecordUndelete(ctx, svc.dal, m, rec)
					})
				}

				return nil
			}()

			// record iteration action and
			// break the loop in case of an error
			_ = svc.recordAction(ctx, aProps, recordableAction, err)
			if err != nil {
				return err
			}

			return
		})
		if err != nil {
			return err
		}

		return nil
	}()

	return svc.recordAction(ctx, aProps, RecordActionIteratorInvoked, err)
}

// DupDetection check for any duplicate records and returns error for strict duplication
func (svc record) DupDetection(ctx context.Context, m *types.Module, rec *types.Record) (out *types.RecordValueErrorSet, err error) {
	if m == nil || rec == nil {
		return
	}

	// @todo: improve per records duplicate detection,
	//  	since it is bit too extreme besides we do have bulk operations
	var (
		records types.RecordSet

		rProps = &recordActionProps{}
		config = m.Config.RecordDeDup
	)

	if len(config.Rules) > 0 && config.Rules.Validate() == nil {
		records, _, err = svc.Search(ctx, types.RecordFilter{
			ModuleID:    m.ID,
			NamespaceID: m.NamespaceID,
		})
		if err != nil {
			return
		}

		out, err = svc.dupDetector.CheckDuplication(ctx, config.Rules, *rec, records)
		if err != nil {
			return
		}

		rProps.setValueErrors(out)

		// Error out if duplicate record exist
		if (config.Strict && !out.IsValid()) || out.HasStrictErrors() {
			return out, types.IsRecordValueErrorSet(out)
		} else {
			return out, nil
		}
	}

	return
}

func (svc record) CreateSynthetic(ctx context.Context, src synteticRecordDataGen, mod *types.Module, total uint) error {
	if !svc.ac.CanCreateRecordOnModule(ctx, mod) {
		return RecordErrNotAllowedToCreate()
	}
	if err := svc.guardModuleRecordsWritable(ctx, mod); err != nil {
		return err
	}

	const (
		maxRetries = 10

		preloadUsers   = 100
		preloadRecords = 100
	)

	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		var (
			retry uint
			synth *types.Record

			uu systemTypes.UserSet
			rr types.RecordSet

			refUsers   []uint64
			refRecords map[uint64][]uint64
		)

		refRecords = make(map[uint64][]uint64)

		for _, f := range mod.Fields {

			switch strings.ToLower(f.Kind) {
			case "user":
				if len(refUsers) == 0 {
					// preload 100 users
					flt := systemTypes.UserFilter{}
					flt.Limit = preloadUsers
					if uu, _, err = store.SearchUsers(ctx, s, flt); err != nil {
						return
					}
					refUsers = uu.IDs()
				}

			case "record":
				refModID := f.Options.Uint64("moduleID")

				if len(refRecords[refModID]) == 0 {
					// preload 100 records
					flt := types.RecordFilter{}
					flt.Limit = preloadRecords
					if rr, _, err = dalutils.ComposeRecordsList(ctx, svc.dal, mod, flt); err != nil {
						return
					}

					refRecords[refModID] = rr.IDs()
				}
			}

		}

		for total > 0 || maxRetries < retry {
			synth = syntheticRecord(src, refUsers, refRecords, mod)

			if err = RecordValueSanitization(mod, synth.Values); err != nil {
				return
			}

			_, err = dalutils.ComposeRecordCreate(ctx, svc.dal, mod, synth)
			if err != nil {
				return
			}

			total--
		}

		return
	})
}

func syntheticRecord(src synteticRecordDataGen, userRefs []uint64, recRefs map[uint64][]uint64, mod *types.Module) (r *types.Record) {
	var (
		randUser = func() uint64 {
			if len(userRefs) == 0 {
				return 0
			}

			return userRefs[src.IntRange(0, len(userRefs)-1)]
		}
	)

	r = &types.Record{
		ID:          nextID(),
		ModuleID:    mod.ID,
		NamespaceID: mod.NamespaceID,

		// Make sure all users are created in the past
		CreatedAt: time.Now().Add(time.Hour * time.Duration(src.Number(100000, 1000000)*-1)),
		CreatedBy: randUser(),

		Values: syntheticRecordValues(src, userRefs, recRefs, mod),

		Meta: map[string]any{"synthetic": true},
	}

	if src.Number(0, 1) > 0 {
		aux := time.Now().Add(time.Hour * time.Duration(src.Number(100, 100000)*-1))
		r.UpdatedAt = &aux
		r.UpdatedBy = randUser()
	}

	return
}

func syntheticRecordValues(src synteticRecordDataGen, userRefs []uint64, recRefs map[uint64][]uint64, mod *types.Module) (rvs types.RecordValueSet) {
	var (
		fname          string
		valuesPerField uint
		val            *types.RecordValue

		pickRandomID = func(vals []uint64) string {
			if len(vals) == 0 {
				return ""
			}

			// picks random value from vals
			return strconv.FormatUint(vals[src.IntRange(0, len(vals)-1)], 10)
		}
	)

fields:
	for _, f := range mod.Fields {
		valuesPerField = 1
		fname = strings.ToLower(f.Name)

		if f.Multi {
			valuesPerField = uint(src.Number(0, 10))
		}

		for p := uint(0); p < valuesPerField; p++ {
			val = &types.RecordValue{
				Name:  f.Name,
				Place: p,
			}

			switch strings.ToLower(f.Kind) {

			case "bool":
				val.Value = fmt.Sprintf("%d", src.Number(0, 1))

			case "datetime":
				// @todo respect present/past
				// @todo respect date/time
				val.Value = src.Date().Format(time.RFC3339)

			case "email":
				val.Value = src.Email()

			case "file":
				continue fields

			case "string":
				fname = strings.ToLower(f.Name)
				switch {
				case strings.Contains(fname, "name"),
					strings.Contains(fname, "title"),
					strings.Contains(fname, "label"):
					val.Value = src.LoremIpsumSentence(src.Number(3, 5))
				case strings.Contains(fname, "street"):
					val.Value = src.Street()
				case strings.Contains(fname, "city"):
					val.Value = src.Street()
				case strings.Contains(fname, "country"):
					val.Value = src.Country()
				case strings.Contains(fname, "desc"),
					strings.Contains(fname, "note"):
					val.Value = src.LoremIpsumSentence(src.Number(10, 100))
				default:
					val.Value = src.LoremIpsumSentence(src.Number(4, 40))
				}

			case "number":
				val.Value = src.DigitN(5)

			case "record":
				refModID := f.Options.Uint64("moduleID")

				if refModID == 0 && len(recRefs[refModID]) == 0 {
					continue fields
				}

				val.Value = pickRandomID(recRefs[refModID])

			case "select":
				// val.Value = src.Select(f.Options)
				continue fields

			case "url":
				val.Value = src.URL()

			case "user":
				val.Value = pickRandomID(userRefs)

			default:
				continue fields
			}

			rvs = append(rvs, val)
		}
	}

	return
}

func (svc record) RemoveSynthetic(ctx context.Context, mod *types.Module) (err error) {
	// not a mistake, we do not need or want to check if user can be deleted
	if !svc.ac.CanCreateRecordOnModule(ctx, mod) {
		return RecordErrNotAllowedToCreate()
	}
	if err = svc.guardModuleRecordsWritable(ctx, mod); err != nil {
		return err
	}

	var (
		f  = types.RecordFilter{Meta: map[string]any{"synthetic": true}}
		rr []*types.Record
	)

	f.Limit = 1000

	for {
		rr, _, err = dalutils.ComposeRecordsList(ctx, svc.dal, mod, f)
		if err != nil || len(rr) == 0 {
			return
		}

		if err = dalutils.ComposeRecordDelete(ctx, svc.dal, mod, rr...); err != nil {
			return
		}
	}
}

// RecordsWritable refuses record writes on a version that is out of service.
func (svc record) RecordsWritable(ctx context.Context, ns *types.Namespace) error {
	return guardRecordsWritable(ctx, svc.store, ns)
}

// guardModuleRecordsWritable is guardRecordsWritable for the namespace of mod.
func (svc record) guardModuleRecordsWritable(ctx context.Context, mod *types.Module) error {
	ns, err := loadNamespace(ctx, svc.store, mod.NamespaceID)
	if err != nil {
		return err
	}
	return guardRecordsWritable(ctx, svc.store, ns)
}

func ComposeRecordFilterChecker(ctx context.Context, ac recordAccessController, m *types.Module) func(*types.Record) (bool, error) {
	return func(rec *types.Record) (bool, error) {
		// Setting module right before we do access control
		//
		// Why?
		//  - Access control can use one of the contextual roles
		//  - Contextual role can use expression that accesses values
		//  - Record's values are only exported into expression's scope when
		//    module is set on record at the time when Dict() fn is called.
		rec.SetModule(m)

		if !ac.CanReadRecord(ctx, rec) {
			return false, nil
		}

		return true, nil
	}
}

// checks record-value-read access permissions for all module fields and removes unreadable fields from all records
func ComposeRecordFilterAC(ctx context.Context, ac recordValueAccessController, m *types.Module, rr ...*types.Record) {
	var (
		readableFields = map[string]bool{}
	)

	for _, f := range m.Fields {
		readableFields[f.Name] = ac.CanReadRecordValueOnModuleField(ctx, f)
	}

	for _, r := range rr {
		r.Values, _ = r.Values.Filter(func(v *types.RecordValue) (bool, error) {
			return readableFields[v.Name], nil
		})
	}
}

// loadRecordCombo Loads namespace, module and record
func loadRecordCombo(ctx context.Context, s store.Storer, dal dalDater, namespaceID, moduleID, recordID uint64) (ns *types.Namespace, m *types.Module, r *types.Record, err error) {
	if recordID == 0 {
		return nil, nil, nil, RecordErrInvalidID()
	}

	if ns, m, err = loadModuleCombo(ctx, s, namespaceID, moduleID); err != nil {
		return
	}

	if r, err = dalutils.ComposeRecordsFind(ctx, dal, m, recordID); err != nil {
		return
	}

	if r.ModuleID != moduleID {
		return nil, nil, nil, RecordErrInvalidModuleID()
	}

	return
}

// loadRecord loads record
//
// function uses global DAL service to load records
// this is because we need to be able to call it from AccessControl service
// that does not have DAL
func loadRecord(ctx context.Context, s store.Storer, namespaceID, moduleID, recordID uint64) (res *types.Record, err error) {
	_, _, res, err = loadRecordCombo(ctx, s, dal.Service(), namespaceID, moduleID, recordID)
	return
}

func loadRecordScoped(ctx context.Context, s store.Storer, namespaceID, moduleID, recordID uint64) (res *types.Record, err error) {
	if res, err = loadRecord(ctx, s, namespaceID, moduleID, recordID); err == nil && res.ModuleID != moduleID {
		return nil, RecordErrNotFound()
	}
	return
}

// reportFilter is the report's filter; readable, when not nil, limits it to
// those record IDs.
func reportFilter(f string, deleted filter.State, readable []any) filter.Filter {
	if readable != nil {
		return filter.Generic(
			filter.WithExpression(f),
			filter.WithStateConstraint("deletedAt", deleted),
			filter.WithConstraints(map[string][]any{sysID: readable}),
		)
	}
	return filter.Generic(filter.WithExpression(f), filter.WithStateConstraint("deletedAt", deleted))
}

// recordReportToDalPipeline builds the report; readable, when not nil, limits
// it to those record IDs.
func recordReportToDalPipeline(m *types.Module, metrics, dimensions, f string, deleted filter.State, readable []any) (pp dal.Pipeline, _ *dal.Aggregate, err error) {
	// Each dimension is one group key, dimension_<i>, and the rows are ordered
	// by every key in turn.
	//
	// No dimension is not a grouping by nothing — it is one row for the whole
	// set, which is what a plain "what does this add up to" asks for. Building
	// the group unconditionally put an empty expression in the GROUP BY and the
	// query failed, so the simplest aggregate there is was the one that could
	// not be run.
	var (
		parts = SplitReportDimensions(dimensions)
		dim   = make([]dal.AggregateAttr, 0, len(parts))
		oo    = make(filter.SortExprSet, 0, len(parts))
	)

	if len(parts) == 0 {
		// The DAL requires a group, so an ungrouped report groups by a constant
		// instead: one bucket holding everything, which is the same answer.
		dim = append(dim, dal.AggregateAttr{
			Identifier: "dimension_0",
			RawExpr:    "'*'",
			Type:       &dal.TypeText{},
			Key:        true,
		})
	}

	for i, part := range parts {
		auxDim := dal.AggregateAttr{
			Identifier: fmt.Sprintf("dimension_%d", i),
			RawExpr:    part,
			Key:        true,
		}

		if ff := m.Fields.FindByName(part); ff != nil {
			auxDim.MultiValue = ff.Multi
			auxDim.Label = ff.Label
		}

		dim = append(dim, auxDim)
	}

	for _, d := range dim {
		oo = append(oo, &filter.SortExpr{Column: d.Identifier})
	}

	// Map metrics to the aggregate attrs
	// - count is always present
	mms := []dal.AggregateAttr{
		{
			Identifier: "count",
			RawExpr:    "count(ID)",
			Type:       &dal.TypeNumber{},
		},
	}

	// - other requested metrices
	if len(metrics) > 0 {
		mm := strings.Split(metrics, ",")
		for _, m := range mm {
			m = strings.TrimSpace(m)
			pts := strings.Split(m, " AS ")
			expr := strings.TrimSpace(pts[0])
			ident := expr
			if len(pts) > 1 {
				ident = strings.TrimSpace(pts[1])
			}

			mms = append(mms, dal.AggregateAttr{
				Identifier: ident,
				RawExpr:    expr,
				Type:       &dal.TypeNumber{},
			})
		}
	}

	agg := &dal.Aggregate{
		Ident:         "agg",
		RelSource:     "ds",
		Group:         dim,
		OutAttributes: mms,
		Filter: filter.Generic(
			filter.WithOrderBy(oo),
		),
	}

	// Build the pipeline
	pp = dal.Pipeline{
		&dal.Datasource{
			Ident:  "ds",
			Filter: reportFilter(f, deleted, readable),
			ModelRef: dal.ModelRef{
				ConnectionID: m.Config.DAL.ConnectionID,
				ResourceID:   m.ID,
				ResourceType: types.ModuleResourceType,
			},
		},
		agg,
	}

	return pp, agg, pp.LinkSteps()
}

// SplitReportDimensions splits a report's dimensions at its top-level commas.
//
// A comma inside parentheses or inside a quoted literal belongs to its
// expression: "region, DATE_FORMAT(createdAt, '%Y-%m-01')" is two dimensions.
// Inside a literal a backslash escapes the next character, as in the query
// language. Parts are trimmed and empty ones dropped, so a blank string has no
// dimensions.
func SplitReportDimensions(dimensions string) (out []string) {
	var (
		depth int
		start int
		quote rune
		esc   bool
	)

	add := func(part string) {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}

	for i, r := range dimensions {
		switch {
		case esc:
			esc = false
		case quote != 0:
			switch r {
			case '\\':
				esc = true
			case quote:
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
		case r == '(':
			depth++
		case r == ')':
			if depth > 0 {
				depth--
			}
		case r == ',' && depth == 0:
			add(dimensions[start:i])
			start = i + 1
		}
	}

	add(dimensions[start:])
	return
}

// recordReportCorrectTypes assures the types are casted to what Compose charts expect
// @todo this is a temporary solution
//
// This addresses:
// - output metrics are presented as numbers
// - dimenssion values are presented as strings for ID and ref., float for number, string for rest
//
// A nil value is left as nil in both cases. Records with no value for the grouped
// field aggregate into their own group, and casting that group's nil to 0 would make
// it indistinguishable from records that really do hold 0 -- which is what the chart
// needs in order to skip or relabel empty groups.
func recordReportCorrectTypes(def *dal.Aggregate, entry recordReportEntry) {
	for _, a := range def.OutAttributes {
		v, ok := entry[a.Identifier]
		if !ok || v == nil {
			continue
		}

		// Metrics are currently always numbers so we don't need to be fancy
		entry[a.Identifier] = cast.ToFloat64(v)
	}

	for _, a := range def.Group {
		v, ok := entry[a.Identifier]
		if !ok || v == nil {
			continue
		}

		switch a.Type.(type) {
		case *dal.TypeNumber:
			entry[a.Identifier] = cast.ToFloat64(v)

		case *dal.TypeText:
			entry[a.Identifier] = cast.ToString(v)

		case *dal.TypeID, *dal.TypeRef:
			entry[a.Identifier] = cast.ToString(v)
		}
	}
}

// AddRow records a failed source entry and its errors, as far as each cap allows
func (fl *FailLog) AddRow(row FailedRow) {
	for _, msg := range row.Errors {
		if !fl.Errors.Add(msg) {
			fl.RecordsTruncated = true
		}
	}

	if len(fl.Records) < IMPORT_ERROR_MAX_INDEX_COUNT {
		fl.Records = append(fl.Records, row.Entry)
	} else {
		fl.RecordsTruncated = true
	}

	if len(fl.Rows) < IMPORT_ERROR_MAX_ROW_COUNT {
		fl.Rows = append(fl.Rows, row)
	} else {
		fl.RowsTruncated = true
	}
}

// Add counts err; a new error past IMPORT_ERROR_MAX_ERROR_COUNT distinct ones
// is not kept and Add returns false
func (ei ErrorIndex) Add(err string) bool {
	if _, has := ei[err]; has {
		ei[err]++
		return true
	}
	if len(ei) >= IMPORT_ERROR_MAX_ERROR_COUNT {
		return false
	}
	ei[err] = 1
	return true
}

func (ri RecordIndex) MarshalJSON() ([]byte, error) {
	sort.Ints(ri)

	rr := make([][]int, 0, len(ri))
	start := -1
	crt := -1

	for i := 0; i < len(ri); i++ {
		if start == -1 {
			start = ri[i]
			crt = ri[i]
			continue
		}

		// If the index increases for more then 1, the set is complete
		if ri[i]-crt > 1 {
			rr = append(rr, []int{start, crt})
			start = ri[i]
		}

		crt = ri[i]
	}

	rr = append(rr, []int{start, crt})
	return json.Marshal(rr)
}

func (rr recordReportEntry) SetValue(n string, pos uint, v any) error {
	if pos > 0 {
		// When aggregated, multi value fields are collapsed into a single value
		// so we don't need to support multi values here
		panic("impossible case")
	}

	rr[n] = v

	return nil
}

// validateReportFieldPermissions checks if the user is allowed to read all fields used by the report
//
// Metrics and dimensions are free-form expressions, fields are matched by their name
func (svc record) validateReportFieldPermissions(ctx context.Context, m *types.Module, exprs ...string) error {
	for _, f := range m.Fields {
		if svc.ac.CanReadRecordValueOnModuleField(ctx, f) {
			continue
		}

		// identifiers resolve case-insensitively in the DAL, so the check must too
		re, err := regexp.Compile(`(?i)(^|[^\w])` + regexp.QuoteMeta(f.Name) + `([^\w]|$)`)
		if err != nil {
			return err
		}

		for _, e := range exprs {
			if re.MatchString(e) {
				return RecordErrNotAllowedToReportOnField(&recordActionProps{field: f.Name}).Apply(errors.Meta("field", f.Name))
			}
		}
	}

	return nil
}
