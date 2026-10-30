package service

import (
	"context"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
)

// mayFix reports whether the list entries h holds may be taken out: h is a
// page, layout or module the person may update.
func (svc *module) mayFix(ctx context.Context, h *consequenceHolder) bool {
	switch r := h.resource.(type) {
	case *types.Page:
		return svc.ac.CanUpdatePage(ctx, r)
	case *types.PageLayout:
		return svc.ac.CanUpdatePageLayout(ctx, r)
	case *types.Module:
		return svc.ac.CanUpdateModule(ctx, r)
	}
	return false
}

// fixUses takes the dropped fields of module m out of the lists naming them,
// in the namespace's pages, layouts and other modules the person may update.
// What is not a list entry, or is held elsewhere, is left as it is.
func (svc *module) fixUses(ctx context.Context, s store.Storer, ns *types.Namespace, m *types.Module, dropped types.ModuleFieldSet) error {
	if len(dropped) == 0 {
		return nil
	}

	holders, err := consequenceHolders(ctx, s, ns, m.ID)
	if err != nil {
		return err
	}

	for _, h := range holders {
		var entries []resourceref.FieldRef
		for _, r := range h.fields {
			if r.Entry == "" {
				continue
			}
			for _, f := range dropped {
				if r.Names(m.ID, m.Handle, f.Name, f.ID) {
					entries = append(entries, r)
					break
				}
			}
		}
		if len(entries) == 0 || !svc.mayFix(ctx, h) {
			continue
		}

		changed := takeOutEntries(h.resource, entries)
		if len(changed) == 0 {
			continue
		}

		if err = storeFixed(ctx, s, h.resource, changed); err != nil {
			return err
		}
	}

	return nil
}

// storeFixed stores what fixing changed in resource: a page or layout whole,
// a module's changed fields.
func storeFixed(ctx context.Context, s store.Storer, resource any, changed []string) error {
	switch r := resource.(type) {
	case *types.Page:
		r.UpdatedAt = now()
		return store.UpdateComposePage(ctx, s, r)

	case *types.PageLayout:
		r.UpdatedAt = now()
		return store.UpdateComposePageLayout(ctx, s, r)

	case *types.Module:
		seen := map[int]bool{}
		for _, path := range changed {
			parts := strings.SplitN(path, ".", 3)
			if len(parts) < 2 || parts[0] != "Fields" {
				continue
			}
			i, err := strconv.Atoi(parts[1])
			if err != nil || i < 0 || i >= len(r.Fields) || seen[i] {
				continue
			}
			seen[i] = true
			r.Fields[i].UpdatedAt = now()
			if err = store.UpdateComposeModuleField(ctx, s, r.Fields[i]); err != nil {
				return err
			}
		}
	}

	return nil
}

// takeOutEntries takes each entry out of resource: an element out of its
// list, or a sort term out of a sort string. Entries of one list go from the
// last, so each index still points where it did. It returns the entries
// taken out.
func takeOutEntries(resource any, entries []resourceref.FieldRef) (changed []string) {
	slices.SortFunc(entries, func(a, b resourceref.FieldRef) int { return -comparePaths(a.Entry, b.Entry) })

	done := map[string]bool{}
	for _, e := range entries {
		key := e.Entry + "\x00" + e.Field
		if done[key] {
			continue
		}
		done[key] = true

		segs := strings.Split(e.Entry, ".")
		last := segs[len(segs)-1]

		var ok bool
		if i, err := strconv.Atoi(last); err == nil {
			ok = rewrite(reflect.ValueOf(resource), segs[:len(segs)-1], func(v reflect.Value) reflect.Value {
				return withoutIndex(v, i)
			})
		} else {
			ok = rewrite(reflect.ValueOf(resource), segs, func(v reflect.Value) reflect.Value {
				return withoutSortTerm(v, e.Field)
			})
		}
		if ok {
			changed = append(changed, e.Entry)
		}
	}

	return
}

// rewrite replaces the value at path inside v with what change makes of it,
// through structs, maps and slices; false when the path leads nowhere or
// change makes nothing.
func rewrite(v reflect.Value, path []string, change func(reflect.Value) reflect.Value) bool {
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if len(path) == 0 {
		return false
	}

	var (
		child reflect.Value
		set   func(reflect.Value)
	)

	switch v.Kind() {
	case reflect.Struct:
		child = v.FieldByName(path[0])
		if !child.IsValid() || !child.CanSet() {
			return false
		}
		set = child.Set

	case reflect.Map:
		key := reflect.ValueOf(path[0])
		if !key.Type().ConvertibleTo(v.Type().Key()) {
			return false
		}
		key = key.Convert(v.Type().Key())
		child = v.MapIndex(key)
		if !child.IsValid() {
			return false
		}
		set = func(n reflect.Value) { v.SetMapIndex(key, n) }

	case reflect.Slice:
		i, err := strconv.Atoi(path[0])
		if err != nil || i < 0 || i >= v.Len() {
			return false
		}
		child = v.Index(i)
		set = child.Set

	default:
		return false
	}

	if len(path) > 1 {
		if v.Kind() != reflect.Map {
			return rewrite(child, path[1:], change)
		}
		// A map's value is a copy: change the copy, then put it back.
		cp := reflect.New(child.Type()).Elem()
		cp.Set(child)
		if !rewrite(cp, path[1:], change) {
			return false
		}
		set(cp)
		return true
	}

	n := change(child)
	if !n.IsValid() {
		return false
	}
	if !n.Type().AssignableTo(child.Type()) {
		return false
	}
	set(n)
	return true
}

// withoutIndex is the list v without its i-th element; invalid when v is not
// a list that long.
func withoutIndex(v reflect.Value, i int) reflect.Value {
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Slice || i < 0 || i >= v.Len() {
		return reflect.Value{}
	}

	out := reflect.MakeSlice(v.Type(), 0, v.Len()-1)
	out = reflect.AppendSlice(out, v.Slice(0, i))
	return reflect.AppendSlice(out, v.Slice(i+1, v.Len()))
}

// withoutSortTerm is the sort string v without the terms sorting by field;
// invalid when v is not a string or has no such term.
func withoutSortTerm(v reflect.Value, field string) reflect.Value {
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return reflect.Value{}
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.String {
		return reflect.Value{}
	}

	var (
		kept    []string
		removed bool
	)
	for _, part := range strings.Split(v.String(), ",") {
		ff := strings.Fields(part)
		if len(ff) > 0 && strings.EqualFold(ff[0], field) {
			removed = true
			continue
		}
		if strings.TrimSpace(part) != "" {
			kept = append(kept, strings.TrimSpace(part))
		}
	}
	if !removed {
		return reflect.Value{}
	}

	return reflect.ValueOf(strings.Join(kept, ", "))
}

// comparePaths orders dotted paths segment by segment, numbers by value.
func comparePaths(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		if as[i] == bs[i] {
			continue
		}
		ai, aerr := strconv.Atoi(as[i])
		bi, berr := strconv.Atoi(bs[i])
		if aerr == nil && berr == nil {
			return ai - bi
		}
		return strings.Compare(as[i], bs[i])
	}
	return len(as) - len(bs)
}
