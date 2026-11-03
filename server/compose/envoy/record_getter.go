package envoy

import (
	"context"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
)

type (
	// recordGetter is a utility struct to resolve record references from
	// different parts of the system such as the dep graph and the database
	recordGetter struct {
		// Bits to get data from the dep graph
		relDatasource *RecordDatasource

		// Bits to get data from the database
		dalSvc     dal.FullService
		relModule  types.Module
		baseFilter types.RecordFilter

		// resolved refs, including misses; imports resolve the same handful
		// of refs over and over so this saves a query per value
		cache map[string]uint64
	}

	// recordLabelGetter resolves an imported Record field value against the
	// records the importer may read: an existing record's ID as is, anything
	// else as the label the record selector shows
	recordLabelGetter struct {
		dalSvc dal.FullService
		access recordReadAccess
		field  string
		ref    refModWrap

		cache  map[string]uint64
		failed map[string]error
	}
)

// recordLabelMaxListed caps the record IDs a "more than one" error names
const recordLabelMaxListed = 10

// makeRecordLabelGetter returns nil when the field references no module that
// still exists
func makeRecordLabelGetter(ctx context.Context, s store.Storer, dalSvc dal.FullService, access recordReadAccess, f *types.ModuleField) (g *recordLabelGetter, err error) {
	ref, err := mkRecordRefWrap(ctx, s, f)
	if err != nil || ref.modLvl1 == nil {
		return nil, err
	}

	return &recordLabelGetter{
		dalSvc: dalSvc,
		access: access,
		field:  f.Name,
		ref:    ref,
		cache:  make(map[string]uint64),
		failed: make(map[string]error),
	}, nil
}

// resolve fails unless the value is the ID of a readable record or the label
// of exactly one
func (g *recordLabelGetter) resolve(ctx context.Context, ref any) (out uint64, err error) {
	key := strings.TrimSpace(cast.ToString(ref))
	if key == "" {
		return 0, nil
	}

	if out, ok := g.cache[key]; ok {
		return out, nil
	}
	if err = g.failed[key]; err != nil {
		return 0, err
	}

	out, err = g.lookup(ctx, key)
	if err != nil {
		g.failed[key] = err
		return 0, err
	}

	g.cache[key] = out
	return
}

func (g *recordLabelGetter) lookup(ctx context.Context, key string) (uint64, error) {
	mod := g.ref.modLvl1

	if id, perr := strconv.ParseUint(key, 10, 64); perr == nil {
		rr, err := recordsByID(ctx, g.dalSvc, mod, []uint64{id})
		if err != nil {
			return 0, err
		}
		if len(rr) > 0 {
			if len(readableRecords(ctx, g.access, mod, rr)) == 0 {
				return 0, errors.InvalidData("%s: you may not read %s record %d", g.field, mod.Name, id)
			}
			return id, nil
		}
	}

	if g.ref.labelLvl1 == "" || mod.Fields.FindByName(g.ref.labelLvl1) == nil {
		return 0, errors.InvalidData("%s: %q is not a record ID; put the record ID in this row's %s column", g.field, key, g.field)
	}

	all, err := g.byLabel(ctx, key)
	if err != nil {
		return 0, err
	}

	matched := readableRecords(ctx, g.access, mod, all)
	switch {
	case len(matched) == 1:
		return matched[0].ID, nil

	case len(matched) > 1:
		ids := make([]string, 0, recordLabelMaxListed)
		for _, r := range matched {
			if len(ids) == recordLabelMaxListed {
				break
			}
			ids = append(ids, strconv.FormatUint(r.ID, 10))
		}

		return 0, errors.InvalidData("%s: more than one %s record is named %q (%s); put the correct record ID in this row's %s column",
			g.field, mod.Name, key, strings.Join(ids, ", "), g.field).
			Apply(errors.Meta(service.ImportMatchMetaKey, service.FailedRowMatch{
				Field:     g.field,
				ModuleID:  mod.ID,
				RecordIDs: ids,
			}))

	case len(all) > 0:
		return 0, g.notAllowed(key)

	default:
		return 0, errors.InvalidData("%s: no %s record is named %q; check the spelling or put the record ID in this row's %s column",
			g.field, mod.Name, key, g.field)
	}
}

// byLabel returns every record of the related module the label names,
// readable or not, following recordLabelField one level down when the label
// field is itself a reference
func (g *recordLabelGetter) byLabel(ctx context.Context, key string) (types.RecordSet, error) {
	ref := g.ref
	if !canReadValue(ctx, g.access, ref.modLvl1, ref.labelLvl1) {
		return nil, g.notAllowed(key)
	}

	if ref.modLvl2 == nil {
		return dalutils.ComposeRecordsListByValue(ctx, g.dalSvc, ref.modLvl1, ref.labelLvl1, key)
	}

	if !canReadValue(ctx, g.access, ref.modLvl2, ref.labelLvl2) {
		return nil, g.notAllowed(key)
	}

	nested, err := dalutils.ComposeRecordsListByValue(ctx, g.dalSvc, ref.modLvl2, ref.labelLvl2, key)
	if err != nil {
		return nil, err
	}

	readableNested := readableRecords(ctx, g.access, ref.modLvl2, nested)
	if len(nested) > 0 && len(readableNested) == 0 {
		return nil, g.notAllowed(key)
	}

	var out types.RecordSet
	for _, n := range readableNested {
		rr, err := dalutils.ComposeRecordsListByValue(ctx, g.dalSvc, ref.modLvl1, ref.labelLvl1, strconv.FormatUint(n.ID, 10))
		if err != nil {
			return nil, err
		}
		out = append(out, rr...)
	}

	return out, nil
}

func (g *recordLabelGetter) notAllowed(key string) error {
	return errors.InvalidData("%s: you may not read the %s record named %q", g.field, g.ref.modLvl1.Name, key)
}

func makeRecordGetter(dalSvc dal.FullService, tt envoyx.Traverser, n *envoyx.Node, modRef, dsRef envoyx.Ref) (g *recordGetter) {
	g = &recordGetter{
		dalSvc: dalSvc,
		cache:  make(map[string]uint64),
	}

	// Resolve from dep graph
	auxDs := tt.ParentForRef(n, dsRef)
	if auxDs != nil {
		g.relDatasource = auxDs.Datasource.(*RecordDatasource)
	}

	// Resolve from the database
	mod := g.getRefMod(tt, n, modRef)
	if mod != nil {
		g.baseFilter = types.RecordFilter{
			ModuleID:    mod.ID,
			NamespaceID: mod.NamespaceID,
		}
	}

	return
}

// resolve resolves the provided reference into a record ID; 0 if can't be resolved
func (g *recordGetter) resolve(ctx context.Context, ref any) (out uint64, err error) {
	key := cast.ToString(ref)
	if out, ok := g.cache[key]; ok {
		return out, nil
	}
	defer func() {
		if err == nil {
			g.cache[key] = out
		}
	}()

	// Try to get from datasource
	if g.relDatasource != nil {
		out, err = g.getDS(ref)
		if err != nil {
			return
		}
	}
	if out > 0 {
		return
	}

	// Fallback to the store
	out, err = g.getDB(ctx, ref)
	if err != nil {
		return
	}
	if out > 0 {
		return
	}
	return
}

func (g *recordGetter) getDS(ref any) (out uint64, err error) {
	return g.relDatasource.ResolveRef(ref)
}

func (g *recordGetter) getDB(ctx context.Context, ref any) (out uint64, err error) {
	// @note the old version only resolved IDs so that's what we're doing here also
	// @todo consider expanding this
	id, err := cast.ToUint64E(ref)
	if err != nil {
		return 0, nil
	}

	aux, err := dalutils.ComposeRecordsFind(ctx, g.dalSvc, &g.relModule, id)
	if err != nil {
		return
	}

	out = aux.ID
	return
}

func (g *recordGetter) getRefMod(tt envoyx.Traverser, n *envoyx.Node, ref envoyx.Ref) (refMod *types.Module) {
	aux := tt.ParentForRef(n, ref)
	if aux == nil {
		return nil
	}

	return aux.Resource.(*types.Module)
}
