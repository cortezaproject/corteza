package service

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/ql"
)

// queryField finds the module field a query or sort identifier names. The DAL
// resolves identifiers case-insensitively, so this does too; a reference path
// (account.industry) names its first segment.
func queryField(m *types.Module, ident string) *types.ModuleField {
	if i := strings.Index(ident, "."); i > 0 {
		ident = ident[:i]
	}

	for _, f := range m.Fields {
		if strings.EqualFold(f.Name, ident) {
			return f
		}
	}

	return nil
}

// checkQueryFieldAccess refuses a filter that names a field the caller can not
// read; comparing against a hidden value would reveal it through the records
// that match. System fields are not module fields and always pass.
func (svc record) checkQueryFieldAccess(ctx context.Context, m *types.Module, query string) error {
	if strings.TrimSpace(query) == "" {
		return nil
	}

	node, err := ql.NewParser().Parse(query)
	if err != nil {
		// the DAL parses with the same parser and refuses it there
		return nil
	}

	for _, sym := range node.CollectSymbols() {
		if f := queryField(m, sym); f != nil && !svc.ac.CanReadRecordValueOnModuleField(ctx, f) {
			return RecordErrNotAllowedToFilterByField(&recordActionProps{field: f.Name}).Apply(errors.Meta("field", f.Name))
		}
	}

	return nil
}

// checkSortFieldAccess refuses sorting by a field the caller can not read; the
// order of the records would reveal its values.
func (svc record) checkSortFieldAccess(ctx context.Context, m *types.Module, sort filter.SortExprSet) error {
	for _, s := range sort {
		if f := queryField(m, s.Column); f != nil && !svc.ac.CanReadRecordValueOnModuleField(ctx, f) {
			return RecordErrNotAllowedToSortByField(&recordActionProps{field: f.Name}).Apply(errors.Meta("field", f.Name))
		}
	}

	return nil
}

// checkCursorFieldAccess refuses a page cursor keyed on a field the caller can
// not read: the cursor orders the records by its keys and keeps only those past
// its values, so a crafted one compares against hidden values. A key's modifier
// (coalesce, isnull) reads the columns listed with it, so those are checked too.
func (svc record) checkCursorFieldAccess(ctx context.Context, m *types.Module, cur *filter.PagingCursor) error {
	if cur == nil {
		return nil
	}

	idents := append([]string{}, cur.Keys()...)
	for _, cc := range cur.KK() {
		idents = append(idents, cc...)
	}

	for _, ident := range idents {
		if f := queryField(m, ident); f != nil && !svc.ac.CanReadRecordValueOnModuleField(ctx, f) {
			return RecordErrNotAllowedToSortByField(&recordActionProps{field: f.Name}).Apply(errors.Meta("field", f.Name))
		}
	}

	return nil
}

// checkSummaryFieldAccess refuses summaries over a field the caller can not
// read; a sum or an extreme of its values would reveal them.
func (svc record) checkSummaryFieldAccess(ctx context.Context, m *types.Module, ss []types.RecordSummaryReq) error {
	for _, s := range ss {
		if f := queryField(m, s.Field); f != nil && !svc.ac.CanReadRecordValueOnModuleField(ctx, f) {
			return RecordErrNotAllowedToSummarizeField(&recordActionProps{field: f.Name}).Apply(errors.Meta("field", f.Name))
		}
	}

	return nil
}

// prepareQuery checks a caller's filter, sort and page cursor against field
// read access and resolves the reference paths in the filter
func (svc record) prepareQuery(ctx context.Context, m *types.Module, query string, sort filter.SortExprSet, cur *filter.PagingCursor) (string, error) {
	if err := svc.checkQueryFieldAccess(ctx, m, query); err != nil {
		return "", err
	}

	if err := svc.checkSortFieldAccess(ctx, m, sort); err != nil {
		return "", err
	}

	if err := svc.checkCursorFieldAccess(ctx, m, cur); err != nil {
		return "", err
	}

	return svc.resolveRefPaths(ctx, m, query)
}

// PrepareExportQuery is prepareQuery for a record export, which queries the
// DAL directly; it takes records.export on the module
func (svc record) PrepareExportQuery(ctx context.Context, namespaceID, moduleID uint64, query string) (string, error) {
	m, err := loadModuleWithFields(ctx, svc.store, namespaceID, moduleID)
	if err != nil {
		return "", err
	}

	if !svc.ac.CanExportRecordsOnModule(ctx, m) {
		return "", RecordErrNotAllowedToExport()
	}

	return svc.prepareQuery(ctx, m, query, nil, nil)
}
