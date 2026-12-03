package service

import (
	"context"
	"fmt"
	"time"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	dmlDAL interface {
		SearchExternalModels(ctx context.Context, connectionID uint64) (dal.ModelSet, error)
		SearchExternalData(ctx context.Context, connectionID uint64, model *dal.Model, f filter.Filter) (dal.Iterator, error)
		ReplaceConnection(ctx context.Context, cw *dal.ConnectionWrap, isDefault bool) error
		RemoveConnection(ctx context.Context, ID uint64) error
	}

	dmlAC interface {
		CanCreateDmlConnection(ctx context.Context) bool
		CanSearchDmlConnections(ctx context.Context) bool
		CanReadDmlConnection(ctx context.Context, r *types.DmlConnection) bool
		CanUpdateDmlConnection(ctx context.Context, r *types.DmlConnection) bool
		CanImportDmlConnection(ctx context.Context, r *types.DmlConnection) bool
	}

	// dmlConnOp is what a caller does on a database import connection.
	dmlConnOp int

	DmlConnectionSvc struct {
		store store.Storer
		dal   dmlDAL
		ac    dmlAC
	}
)

const (
	dmlConnRead dmlConnOp = iota
	dmlConnUpdate
	dmlConnImport
)

// dmlInternalConnectionType is the short-lived connection a project publish
// reads the outgoing version's records through; it is no one's to call.
const dmlInternalConnectionType = "corteza::dal:connection:internal"

func NewDmlConnectionSvc(s store.Storer, d dmlDAL, ac dmlAC) *DmlConnectionSvc {
	return &DmlConnectionSvc{store: s, dal: d, ac: ac}
}

func (svc *DmlConnectionSvc) Create(ctx context.Context, in types.DmlConnectionInput) (*types.DmlConnection, error) {
	if !svc.ac.CanCreateDmlConnection(ctx) {
		return nil, errors.Unauthorized("not allowed to create database import connections")
	}
	if in.Handle == "" {
		return nil, fmt.Errorf("dml: connection handle required")
	}
	if in.Params == nil {
		return nil, fmt.Errorf("dml: connection params required")
	}
	if in.Params.Type == dmlInternalConnectionType {
		return nil, errors.InvalidData("dml: connection type %q is not one a connection can be created with", in.Params.Type)
	}

	label := in.Label
	if label == "" {
		label = in.Handle
	}
	if in.Params.ModelIdent == "" {
		in.Params.ModelIdent = "compose_records_{{namespace}}_{{module}}"
	}

	conn := &types.DmlConnection{
		ID:        id.Next(),
		Handle:    in.Handle,
		Label:     label,
		Params:    *in.Params,
		CreatedAt: time.Now(),
	}
	if err := store.CreateDmlConnection(ctx, svc.store, conn); err != nil {
		return nil, fmt.Errorf("dml: store connection: %w", err)
	}
	if err := svc.registerInDAL(ctx, conn); err != nil {
		return nil, err
	}
	return conn.Masked(), nil
}

func (svc *DmlConnectionSvc) Find(ctx context.Context, f types.DmlConnectionFilter) ([]*types.DmlConnection, error) {
	if !svc.ac.CanSearchDmlConnections(ctx) {
		return nil, errors.Unauthorized("not allowed to list database import connections")
	}
	f.Deleted = filter.StateExcluded
	set, _, err := store.SearchDmlConnections(ctx, svc.store, f)
	if err != nil {
		return nil, err
	}
	out := make([]*types.DmlConnection, 0, len(set))
	for _, conn := range set {
		if conn.Params.Type != dmlInternalConnectionType && svc.ac.CanReadDmlConnection(ctx, conn) {
			out = append(out, conn.Masked())
		}
	}
	return out, nil
}

// FindByID returns the connection with its credentials masked.
func (svc *DmlConnectionSvc) FindByID(ctx context.Context, connectionID uint64) (*types.DmlConnection, error) {
	conn, err := svc.Allowed(ctx, connectionID, dmlConnRead)
	if err != nil {
		return nil, err
	}
	return conn.Masked(), nil
}

// Allowed returns the database import connection the ID names when the caller
// may do op on it. An ID naming anything else (the primary database, a data
// source, a publish's own connection, nothing at all) is not found.
func (svc *DmlConnectionSvc) Allowed(ctx context.Context, connectionID uint64, op dmlConnOp) (*types.DmlConnection, error) {
	conn, err := svc.lookup(ctx, connectionID)
	if err != nil {
		return nil, err
	}

	var ok bool
	switch op {
	case dmlConnRead:
		ok = svc.ac.CanReadDmlConnection(ctx, conn)
	case dmlConnUpdate:
		ok = svc.ac.CanUpdateDmlConnection(ctx, conn)
	case dmlConnImport:
		ok = svc.ac.CanImportDmlConnection(ctx, conn)
	}
	if !ok {
		return nil, errors.Unauthorized("not allowed to %s database import connection %d", op, connectionID)
	}
	return conn, nil
}

func (svc *DmlConnectionSvc) lookup(ctx context.Context, connectionID uint64) (*types.DmlConnection, error) {
	if connectionID == 0 {
		return nil, errors.NotFound("database import connection not found")
	}
	conn, err := store.LookupDmlConnectionByID(ctx, svc.store, connectionID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if conn == nil || conn.DeletedAt != nil || conn.Params.Type == dmlInternalConnectionType {
		return nil, errors.NotFound("database import connection %d not found", connectionID)
	}
	return conn, nil
}

func (op dmlConnOp) String() string {
	switch op {
	case dmlConnUpdate:
		return "change the mappings of"
	case dmlConnImport:
		return "run imports from"
	default:
		return "read"
	}
}

// LoadAll registers all stored DML connections with the DAL. Called at startup, no AC check.
func (svc *DmlConnectionSvc) LoadAll(ctx context.Context) error {
	set, _, err := store.SearchDmlConnections(ctx, svc.store, types.DmlConnectionFilter{
		Deleted: filter.StateExcluded,
	})
	if err != nil {
		return err
	}
	for _, conn := range set {
		if err := svc.registerInDAL(ctx, conn); err != nil {
			return err
		}
	}
	return nil
}

func (svc *DmlConnectionSvc) FindModels(ctx context.Context, connectionID uint64, f types.DmlModelFilter) ([]*types.DmlModel, error) {
	conn, err := svc.Allowed(ctx, connectionID, dmlConnRead)
	if err != nil {
		return nil, err
	}
	models, err := svc.dal.SearchExternalModels(ctx, conn.ID)
	if err != nil {
		return nil, err
	}
	out := make([]*types.DmlModel, 0, len(models))
	for _, m := range models {
		out = append(out, dmlModelFromDAL(m))
	}
	return filterDmlModels(out, f), nil
}

func (svc *DmlConnectionSvc) FindModelByIdent(ctx context.Context, connectionID uint64, ident string) (*types.DmlModel, error) {
	models, err := svc.FindModels(ctx, connectionID, types.DmlModelFilter{Ident: []string{ident}})
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, fmt.Errorf("dml: model %q not found on connection %d", ident, connectionID)
	}
	return models[0], nil
}

func (svc *DmlConnectionSvc) registerInDAL(ctx context.Context, conn *types.DmlConnection) error {
	cw := dal.MakeConnection(conn.ID, nil, dal.ConnectionParams{
		Type:   conn.Params.Type,
		Params: conn.Params.Params,
	}, dal.ConnectionConfig{})
	if err := svc.dal.ReplaceConnection(ctx, cw, false); err != nil {
		return fmt.Errorf("dml: register connection in dal: %w", err)
	}
	return nil
}

func dmlModelFromDAL(m *dal.Model) *types.DmlModel {
	dm := &types.DmlModel{
		ConnectionID: m.ConnectionID,
		Ident:        m.Ident,
		Label:        m.Label,
		ResourceType: m.ResourceType,
	}
	for _, a := range m.Attributes {
		dm.Attributes = append(dm.Attributes, dmlAttributeFromDAL(a))
	}
	return dm
}

func dmlAttributeFromDAL(a *dal.Attribute) *types.DmlAttribute {
	da := &types.DmlAttribute{
		Ident:      a.Ident,
		Label:      a.Label,
		PrimaryKey: a.PrimaryKey,
		Sortable:   a.Sortable,
		Filterable: a.Filterable,
	}
	if a.Type != nil {
		da.Type = string(a.Type.Type())
	}
	if a.Store != nil {
		da.Store = string(a.Store.Type())
	}
	return da
}

func filterDmlModels(in []*types.DmlModel, f types.DmlModelFilter) []*types.DmlModel {
	if len(f.Ident) == 0 {
		return in
	}
	allowed := make(map[string]struct{}, len(f.Ident))
	for _, ident := range f.Ident {
		allowed[ident] = struct{}{}
	}
	out := make([]*types.DmlModel, 0, len(f.Ident))
	for _, m := range in {
		if _, ok := allowed[m.Ident]; ok {
			out = append(out, m)
		}
	}
	return out
}

// loadDmlConnection is the RBAC resource loader: what a permission trace or an
// effective-permissions read evaluates for a database import connection.
func loadDmlConnection(ctx context.Context, s store.DmlConnections, ID uint64) (*types.DmlConnection, error) {
	if ID == 0 {
		return nil, errors.InvalidData("database import connection ID required")
	}
	res, err := store.LookupDmlConnectionByID(ctx, s, ID)
	if errors.IsNotFound(err) || (err == nil && res == nil) {
		return nil, errors.NotFound("database import connection %d not found", ID)
	}
	return res, err
}
