package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

var dmlHandleRe = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

type (
	dmlConnections interface {
		FindModels(ctx context.Context, connectionID uint64, f types.DmlModelFilter) ([]*types.DmlModel, error)
		Allowed(ctx context.Context, connectionID uint64, op dmlConnOp) (*types.DmlConnection, error)
	}

	DmlMappingSvc struct {
		store store.Storer
		conns dmlConnections
	}
)

func NewDmlMappingSvc(s store.Storer, conns dmlConnections) *DmlMappingSvc {
	return &DmlMappingSvc{store: s, conns: conns}
}

func (svc *DmlMappingSvc) Create(ctx context.Context, mp *types.DmlMapping) (*types.DmlMapping, error) {
	if _, err := svc.conns.Allowed(ctx, mp.ConnectionID, dmlConnUpdate); err != nil {
		return nil, err
	}
	if mp.ID == 0 {
		mp.ID = id.Next()
	}
	if err := validateDmlMapping(mp); err != nil {
		return nil, err
	}
	mp.CreatedAt = time.Now()
	if err := store.CreateDmlMapping(ctx, svc.store, mp); err != nil {
		return nil, err
	}
	return mp, nil
}

func (svc *DmlMappingSvc) Find(ctx context.Context, f types.DmlMappingFilter) ([]*types.DmlMapping, error) {
	f.Deleted = filter.StateExcluded
	set, _, err := store.SearchDmlMappings(ctx, svc.store, f)
	if err != nil {
		return nil, err
	}
	readable := make(map[uint64]bool)
	out := make([]*types.DmlMapping, 0, len(set))
	for _, mp := range set {
		ok, seen := readable[mp.ConnectionID]
		if !seen {
			_, err := svc.conns.Allowed(ctx, mp.ConnectionID, dmlConnRead)
			ok = err == nil
			readable[mp.ConnectionID] = ok
		}
		if ok {
			out = append(out, mp)
		}
	}
	return out, nil
}

// FindByID returns the mapping when the caller may read its connection.
func (svc *DmlMappingSvc) FindByID(ctx context.Context, mappingID uint64) (*types.DmlMapping, error) {
	return svc.allowed(ctx, mappingID, dmlConnRead)
}

// ForImport returns the mapping when the caller may run imports from its
// connection.
func (svc *DmlMappingSvc) ForImport(ctx context.Context, mappingID uint64) (*types.DmlMapping, error) {
	return svc.allowed(ctx, mappingID, dmlConnImport)
}

// LookupByID returns the mapping without checking anything: it is for an
// import already allowed and for a project publish's own mappings.
func (svc *DmlMappingSvc) LookupByID(ctx context.Context, mappingID uint64) (*types.DmlMapping, error) {
	return svc.loadMapping(ctx, mappingID)
}

// CanReadConnection says whether the caller may read the connection the ID
// names.
func (svc *DmlMappingSvc) CanReadConnection(ctx context.Context, connectionID uint64) error {
	_, err := svc.conns.Allowed(ctx, connectionID, dmlConnRead)
	return err
}

// Update changes a mapping in place; it stays on its connection.
func (svc *DmlMappingSvc) Update(ctx context.Context, mp *types.DmlMapping) (*types.DmlMapping, error) {
	old, err := svc.allowed(ctx, mp.ID, dmlConnUpdate)
	if err != nil {
		return nil, err
	}
	if mp.ConnectionID != old.ConnectionID {
		return nil, errors.NotFound("dml: mapping %d not found", mp.ID)
	}
	if err := validateDmlMapping(mp); err != nil {
		return nil, err
	}
	mp.CreatedAt = old.CreatedAt
	now := time.Now()
	mp.UpdatedAt = &now
	if err := store.UpdateDmlMapping(ctx, svc.store, mp); err != nil {
		return nil, err
	}
	return mp, nil
}

func (svc *DmlMappingSvc) DeleteByID(ctx context.Context, mappingID uint64) error {
	mp, err := svc.allowed(ctx, mappingID, dmlConnUpdate)
	if err != nil {
		return err
	}
	now := time.Now()
	mp.DeletedAt = &now
	return store.UpdateDmlMapping(ctx, svc.store, mp)
}

func (svc *DmlMappingSvc) allowed(ctx context.Context, mappingID uint64, op dmlConnOp) (*types.DmlMapping, error) {
	mp, err := svc.loadMapping(ctx, mappingID)
	if err != nil {
		return nil, err
	}
	if _, err := svc.conns.Allowed(ctx, mp.ConnectionID, op); err != nil {
		return nil, err
	}
	return mp, nil
}

// GenerateMapping introspects a connection and returns one suggested DmlMapping per external table.
// Callers may persist the returned mappings via Create.
func (svc *DmlMappingSvc) GenerateMapping(ctx context.Context, connectionID uint64) ([]*types.DmlMapping, error) {
	models, err := svc.conns.FindModels(ctx, connectionID, types.DmlModelFilter{})
	if err != nil {
		return nil, fmt.Errorf("dml: cannot introspect connection %d: %w", connectionID, err)
	}

	now := time.Now()
	out := make([]*types.DmlMapping, 0, len(models))
	for _, model := range models {
		mp := &types.DmlMapping{
			ID:           id.Next(),
			ConnectionID: connectionID,
			SourceIdent:  model.Ident,
			ModuleHandle: sanitizeDmlHandle(model.Ident),
			ModuleName:   model.Label,
			CreatedAt:    now,
		}
		for _, attr := range model.Attributes {
			mp.Columns = append(mp.Columns, &types.DmlColumnMap{
				SourceIdent: attr.Ident,
				FieldName:   attr.Ident,
				FieldKind:   dmlAttrTypeToFieldKind(attr.Type),
			})
		}
		out = append(out, mp)
	}
	return out, nil
}

func (svc *DmlMappingSvc) loadMapping(ctx context.Context, mappingID uint64) (*types.DmlMapping, error) {
	mp, err := store.LookupDmlMappingByID(ctx, svc.store, mappingID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if mp == nil || mp.DeletedAt != nil {
		return nil, errors.NotFound("dml: mapping %d not found", mappingID)
	}
	return mp, nil
}

func validateDmlMapping(mp *types.DmlMapping) error {
	if mp.NamespaceHandle != "" && !dmlHandleRe.MatchString(mp.NamespaceHandle) {
		return fmt.Errorf("dml: invalid namespace handle %q", mp.NamespaceHandle)
	}
	if mp.Skip {
		return nil
	}
	if !dmlHandleRe.MatchString(mp.ModuleHandle) {
		return fmt.Errorf("dml: invalid module handle %q", mp.ModuleHandle)
	}
	hasCol := false
	for _, c := range mp.Columns {
		if !c.Skip {
			hasCol = true
			break
		}
	}
	if !hasCol {
		return fmt.Errorf("dml: mapping for %q has no non-skipped columns", mp.SourceIdent)
	}
	for _, c := range mp.Columns {
		if !c.Skip && cmpTypes.IsReservedModuleFieldName(c.FieldName) {
			return errors.InvalidData(
				"column %q of %q cannot be imported as a field named %q: @Human keeps that name for its own fields. Give the field another name, or skip the column.",
				c.SourceIdent, mp.SourceIdent, c.FieldName)
		}
	}
	if mp.Identifier != "" {
		found := false
		for _, c := range mp.Columns {
			if c.SourceIdent == mp.Identifier && !c.Skip {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("dml: identifier column %q not found in mapping for %q", mp.Identifier, mp.SourceIdent)
		}
	}
	return nil
}

func sanitizeDmlHandle(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9_-]`).ReplaceAllString(s, "_")
	s = regexp.MustCompile(`_+`).ReplaceAllString(s, "_")
	s = strings.Trim(s, "_-")
	if len(s) == 0 || (s[0] >= '0' && s[0] <= '9') {
		s = "t_" + s
	}
	return s
}

func dmlAttrTypeToFieldKind(typeStr string) string {
	switch typeStr {
	case "corteza::dal:attribute-type:number":
		return "Number"
	case "corteza::dal:attribute-type:boolean":
		return "Bool"
	case "corteza::dal:attribute-type:timestamp",
		"corteza::dal:attribute-type:date",
		"corteza::dal:attribute-type:time":
		return "DateTime"
	case "corteza::dal:attribute-type:ref":
		return "Number"
	default:
		return "String"
	}
}
