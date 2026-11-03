package envoy

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/values"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/envoyx/datasource"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	systemEnvoy "github.com/crusttech/human/server/system/envoy"
	"github.com/spf13/cast"
)

const (
	recordBatchMaxChunk = 100

	// ParamsKeyAllOrNothing makes a record datasource save its rows only once
	// every row has passed, and none of them when one fails
	ParamsKeyAllOrNothing = "allOrNothing"
)

var (
	rvSanitizer = values.Sanitizer()
	rvValidator = values.Validator()
	rvFormatter = values.Formatter()
)

func (e StoreEncoder) prepareRecordDatasource(ctx context.Context, p envoyx.EncodeParams, s store.Storer, dl dal.FullService, nn envoyx.NodeSet) (err error) {
	// @todo match existing records; for now use just the ID like V1

	for _, n := range nn {
		if n.Datasource == nil {
			panic("unexpected state: cannot call prepareRecordDatasource with nodes without a defined Datasource")
		}

		ds, ok := n.Datasource.(*RecordDatasource)
		if !ok {
			panic("unexpected datasource type: node expecting type of RecordDatasource")
		}

		err = e.prepareRecords(ctx, p, s, dl, ds, nn)
		if err != nil {
			return
		}
		err = ds.Reset(ctx)
		if err != nil {
			return
		}
	}

	return
}

func (e StoreEncoder) prepareRecords(ctx context.Context, p envoyx.EncodeParams, s store.Storer, dl dal.FullService, ds *RecordDatasource, nn envoyx.NodeSet) (err error) {
	var (
		aux   = make(datasource.RawRecord)
		more  bool
		ident []string
	)

	ds.refToID = make(map[string]uint64)
	ds.existingIDs = make(map[uint64]bool)

	// Just so we don't need to do a branch later down the line
	cex := ds.CheckExisting
	if cex == nil || len(ds.Mapping.KeyField) == 0 {
		cex = func(ctx context.Context, ref ...[]string) ([]uint64, error) {
			return make([]uint64, len(ref)), nil
		}
	}

	for {
		ident, more, err = ds.Next(ctx, aux)
		if err != nil || !more {
			return
		}

		// @todo we'll need to batch these up
		existing, err := cex(ctx, ident)
		if err != nil {
			return err
		}

		if existing[0] != 0 {
			ds.existingIDs[existing[0]] = true
		}

		if existing[0] == 0 {
			existing[0] = id.Next()
		}

		ds.AddRef(existing[0], ident...)

		// Construct a simple record for basic validation/preprocessing
		rec := types.Record{}
		for k, vv := range aux {
			for i, v := range vv.Values {
				// Ignore errors at this point since some values can't yet be properly casted
				rec.SetValue(k, uint(i), v)
			}
		}

		// @note defaults and validation will have to happen again when encoding
		//       since we won't persist it.
		//       Consider supporting updating the datasource's data.
		err = e.setRecordDefaults(&rec)
		if err != nil {
			return err
		}

		err = e.validateRecord(&rec)
		if err != nil {
			return err
		}
	}
}

func (e StoreEncoder) encodeRecordDatasources(ctx context.Context, p envoyx.EncodeParams, s store.Storer, dl dal.FullService, nn envoyx.NodeSet, tree envoyx.Traverser) (err error) {
	for _, n := range nn {
		err = e.encodeRecordDatasource(ctx, p, s, dl, n, tree)
		if err != nil {
			return
		}
	}

	return
}

func (e StoreEncoder) encodeRecordDatasource(ctx context.Context, p envoyx.EncodeParams, s store.Storer, dl dal.FullService, n *envoyx.Node, tree envoyx.Traverser) (err error) {
	var (
		auxRec = make(datasource.RawRecord)
		more   bool
		ident  []string

		nsNode  *envoyx.Node
		ns      *types.Namespace
		modNode *envoyx.Node
		mod     *types.Module

		// This was already validated so we can blindly cast
		ds = n.Datasource.(*RecordDatasource)
	)

	// Get the parent namespace
	nsNode = tree.ParentForRef(n, n.References["NamespaceID"])
	if nsNode == nil {
		err = fmt.Errorf("cannot encode record datasource: missing reference for NamespaceID")
		return
	}
	ns = nsNode.Resource.(*types.Namespace)

	// Get the parent module
	modNode = tree.ParentForRef(n, n.References["ModuleID"])
	if modNode == nil {
		err = fmt.Errorf("cannot encode record datasource: missing reference for ModuleID")
		return
	}
	mod = modNode.Resource.(*types.Module)

	// Prepare getters for related resources
	recordGetters := e.makeRecordGetters(dl, tree, n)
	labelGetters, err := e.makeRecordLabelGetters(ctx, s, dl, ds.Access, mod, recordGetters)
	if err != nil {
		return
	}
	userGetters, sysUserFields := e.makeUserGetters(s, dl, tree, mod, n)

	maykr := e.recordMaker(ns, mod, recordGetters, labelGetters, userGetters, sysUserFields)

	var (
		rec     types.Record
		creates types.RecordSet
		updates types.RecordSet
		rve     *types.RecordValueErrorSet

		mapped = make(map[string]bool)
	)
	for _, m := range ds.Mapping.Mapping.Map {
		if !m.Skip {
			mapped[m.Field] = true
		}
	}

	allOrNothing := cast.ToBool(p.Params[ParamsKeyAllOrNothing])

	// flush saves the rows still waiting, a batch at a time
	flush := func() error {
		for len(creates) > 0 {
			n := min(len(creates), recordBatchMaxChunk)
			if _, err := dalutils.ComposeRecordCreate(ctx, dl, mod, creates[:n]...); err != nil {
				return err
			}
			creates = creates[n:]
		}
		for len(updates) > 0 {
			n := min(len(updates), recordBatchMaxChunk)
			if err := dalutils.ComposeRecordUpdate(ctx, dl, mod, updates[:n]...); err != nil {
				return err
			}
			updates = updates[n:]
		}
		return nil
	}

	for {
		ident, more, err = ds.Next(ctx, auxRec)
		if err != nil {
			return
		}
		if !more {
			break
		}

		err = func() (err error) {
			rec, err = maykr(ctx, auxRec)
			if err != nil {
				return
			}

			// Do these at the end so they can't be overwritten
			rec.NamespaceID = ns.ID
			rec.ModuleID = mod.ID
			rec.CreatedAt = time.Now()
			named := rec.OwnedBy
			rec.OwnedBy = service.CalcRecordOwner(0, rec.OwnedBy, p.Encoder.DefaultUserID)
			rec.CreatedBy = e.getCreatedBy(ctx, rec)
			rec.ID, err = ds.ResolveRefS(ident...)
			if err != nil {
				return err
			}

			// Standard record processing
			rec.Values.SetUpdatedFlag(true)
			//
			rve = service.RecordValueUpdateOpCheck(ctx, ds.Access, mod, rec.Values)
			if !rve.IsValid() {
				return rve
			}

			if ds.Access != nil {
				find := func(id uint64) (*types.Record, error) { return dalutils.ComposeRecordsFind(ctx, dl, mod, id) }
				if err = checkRecordImport(ctx, ds.Access, s, find, mod, mapped, &rec, named, ds.existingIDs[rec.ID]); err != nil {
					return err
				}
			}
			//
			rve = service.RecordPreparer(ctx, s, rvSanitizer, rvValidator, rvFormatter, mod, &rec, nil)
			if !rve.IsValid() {
				return rve
			}

			ax := rec

			if ds.existingIDs[rec.ID] {
				updates = append(updates, &ax)
			} else {
				creates = append(creates, &ax)
			}

			if !allOrNothing && (len(creates) >= recordBatchMaxChunk || len(updates) >= recordBatchMaxChunk) {
				return flush()
			}
			return
		}()

		if p.Defer != nil {
			p.Defer()
		}
		if err != nil {
			if p.DeferNok != nil {
				err = p.DeferNok(err)
			}
			if err != nil {
				// the import stops at this row: all or nothing drops the rows
				// held so far, otherwise the rows before it are saved
				if allOrNothing {
					return
				}
				if ferr := flush(); ferr != nil {
					return fmt.Errorf("%w (the rows before it could not be saved: %v)", err, ferr)
				}
				return
			}
		} else if p.DeferOk != nil {
			p.DeferOk()
		}
	}

	return flush()
}

// checkRecordImport checks one imported row as a save by hand: an existing
// record takes update on it and keeps its creator, its owner unless the row
// names one, and every value the row leaves out except those of mapped fields
// the caller may read and update; a new one is created by the caller
func checkRecordImport(ctx context.Context, ac RecordImportAccess, s store.Storer, find func(uint64) (*types.Record, error), mod *types.Module, mapped map[string]bool, rec *types.Record, named uint64, existing bool) error {
	var (
		invoker = auth.GetIdentityFromContext(ctx).Identity()
		old     *types.Record
		err     error
	)

	if existing {
		if old, err = find(rec.ID); err != nil {
			return err
		}
		if !ac.CanUpdateRecord(ctx, old) {
			return service.RecordErrNotAllowedToUpdate()
		}

		rec.CreatedAt, rec.CreatedBy = old.CreatedAt, old.CreatedBy
		now := time.Now()
		rec.UpdatedAt, rec.UpdatedBy = &now, invoker

		for _, f := range mod.Fields {
			if len(rec.Values.FilterByName(f.Name)) > 0 || (mapped[f.Name] && ac.CanReadRecordValueOnModuleField(ctx, f) && ac.CanUpdateRecordValueOnModuleField(ctx, f)) {
				continue
			}
			rec.Values = append(rec.Values, old.Values.FilterByName(f.Name).GetClean()...)
		}
	} else {
		rec.CreatedBy = invoker
	}

	rec.OwnedBy = named
	rec.SetModule(mod)
	if rve := service.SetRecordOwner(ctx, ac, s, old, rec, invoker); rve != nil && !rve.IsValid() {
		return rve
	}
	return nil
}

func (e StoreEncoder) getCreatedBy(ctx context.Context, rec types.Record) uint64 {
	if rec.CreatedBy > 0 {
		return rec.CreatedBy
	}

	idt := auth.GetIdentityFromContext(ctx)
	if idt == nil {
		return 0
	}

	return idt.Identity()
}

// maceRecordGetters returns a map of getters where the key is the field name
func (e StoreEncoder) makeRecordGetters(dl dal.FullService, tree envoyx.Traverser, n *envoyx.Node) (getters map[string]*recordGetter) {
	var (
		modIndex = make(map[string]envoyx.Ref)
		dsIndex  = make(map[string]envoyx.Ref)
	)

	// First pass collects all the references
	for k, v := range n.References {
		if k == "NamespaceID" || k == "ModuleID" {
			continue
		}

		// Encoded as <fieldName>.<refKind>
		pp := strings.Split(k, ".")
		f := pp[0]
		kind := pp[1]

		switch kind {
		case "module":
			modIndex[f] = v
		case "datasource":
			dsIndex[f] = v
		}
	}

	// - second pass makes the getters
	getters = make(map[string]*recordGetter)
	for k := range modIndex {
		getters[k] = makeRecordGetter(dl, tree, n, modIndex[k], dsIndex[k])
	}

	return
}

// makeRecordLabelGetters returns a label getter for every Record field the
// dep graph does not resolve; the key is the field name
func (e StoreEncoder) makeRecordLabelGetters(ctx context.Context, s store.Storer, dl dal.FullService, access RecordImportAccess, mod *types.Module, recordGetters map[string]*recordGetter) (getters map[string]*recordLabelGetter, err error) {
	var ra recordReadAccess
	if access != nil {
		ra = access
	}

	getters = make(map[string]*recordLabelGetter)
	for _, f := range mod.Fields {
		if f.Kind != "Record" || recordGetters[f.Name] != nil {
			continue
		}

		var g *recordLabelGetter
		if g, err = makeRecordLabelGetter(ctx, s, dl, ra, f); err != nil {
			return
		}
		if g != nil {
			getters[f.Name] = g
		}
	}

	return
}

// sysUserRefFields are the record system user fields in the spellings
// types.Record.SetValue understands
var sysUserRefFields = []string{
	"ownedBy", "OwnedBy", "owned_by",
	"createdBy", "CreatedBy", "created_by",
	"updatedBy", "UpdatedBy", "updated_by",
	"deletedBy", "DeletedBy", "deleted_by",
}

func (e StoreEncoder) makeUserGetters(s store.Storer, dl dal.FullService, tree envoyx.Traverser, mod *types.Module, n *envoyx.Node) (getters map[string]*systemEnvoy.UserGetter, sysFields map[string]bool) {
	userGetter := systemEnvoy.MakeUserGetter(s, tree)

	getters = make(map[string]*systemEnvoy.UserGetter, len(sysUserRefFields))
	sysFields = make(map[string]bool, len(sysUserRefFields))
	for _, name := range sysUserRefFields {
		getters[name] = userGetter
		sysFields[name] = true
	}

	// Module fields take precedence over the system field spellings; only
	// User kind fields resolve through the getter
	for _, f := range mod.Fields {
		if f.Kind == "User" {
			getters[f.Name] = userGetter
		} else {
			delete(getters, f.Name)
		}
		delete(sysFields, f.Name)
	}

	return
}

func (e StoreEncoder) recordMaker(ns *types.Namespace, mod *types.Module, recordGetters map[string]*recordGetter, labelGetters map[string]*recordLabelGetter, userGetters map[string]*systemEnvoy.UserGetter, sysUserFields map[string]bool) func(ctx context.Context, auxRec datasource.RawRecord) (r types.Record, err error) {
	return func(ctx context.Context, auxRec datasource.RawRecord) (rec types.Record, err error) {
		// Iterate mapified record values and populate the provided values
		var auxvv types.RecordValueSet
		for k, vv := range auxRec {
			auxvv = nil

			if rg := recordGetters[k]; rg != nil {
				auxvv, err = resolveRefs(ctx, rg.resolve, k, vv.Values)
			} else if lg := labelGetters[k]; lg != nil {
				auxvv, err = resolveRefs(ctx, lg.resolve, k, vv.Values)
			} else if ug := userGetters[k]; ug != nil {
				vals := vv.Values
				// system fields hold a single user; the first value wins
				if sysUserFields[k] && len(vals) > 1 {
					vals = vals[:1]
				}
				auxvv, err = resolveRefs(ctx, ug.Resolve, k, vals)
			} else {
				// Default is regular values
				for i, v := range vv.Values {
					err = rec.SetValue(k, uint(i), v)
					if err != nil {
						return
					}
				}
				continue
			}
			if err != nil {
				return
			}

			for _, auxv := range auxvv {
				err = rec.SetValue(k, auxv.Place, auxv.Ref)
				if err != nil {
					return
				}
			}
		}

		return
	}
}

// resolveRefs resolves reference values (user or record identifiers) into IDs
func resolveRefs(ctx context.Context, resolve func(context.Context, any) (uint64, error), k string, vals []string) (out types.RecordValueSet, err error) {
	var (
		ref   uint64
		place uint
	)

	for _, v := range vals {
		// mini-csv decoding can produce empty entries; nothing to resolve
		if strings.TrimSpace(v) == "" {
			continue
		}

		ref, err = resolve(ctx, v)
		if err != nil {
			return
		}

		out = append(out, &types.RecordValue{
			Name:  k,
			Place: place,
			Ref:   ref,
			Value: cast.ToString(ref),
		})
		place++
	}

	return
}
