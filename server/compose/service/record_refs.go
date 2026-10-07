package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

type (
	// RecordExpansion holds, per record ID, the values reached through a
	// reference path: "account.industry" -> ["Tech"]
	RecordExpansion map[uint64]map[string][]string

	// refPath is one validated "<reference>.<target>" path
	refPath struct {
		raw    string
		source *types.ModuleField
		target string

		// set for a Record reference; zero for a User reference
		refModuleID uint64
		// the target field on the referenced module, for a Record reference
		targetField *types.ModuleField
	}
)

// RefPathMatchLimit bounds how many referenced records or users one filter
// path may resolve to; the rewrite is a disjunction over their IDs
const RefPathMatchLimit = 200

// maxExpandPaths bounds how many paths one expansion may name
const maxExpandPaths = 20

// userRefTargets are the user properties a User reference exposes
var userRefTargets = map[string]bool{"name": true, "email": true, "handle": true}

// userRefFilterTargets are the user properties a filter path can match with '='
var userRefFilterTargets = map[string]bool{"email": true, "handle": true}

// refPathTerm matches `account.name = 'Acme'`: a reference field, the field
// compared through it, an operator and a quoted literal
var refPathTerm = regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*(=|LIKE)\s*'((?:[^'\\]|\\.)*)'`)

// refPathAnyOp matches a path compared with an operator refPathTerm does not
var refPathAnyOp = regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\.([A-Za-z_][A-Za-z0-9_]*)\s*(!=|<>|>=|<=|>|<|NOT\s+LIKE|IS\b)`)

// findRefUsers looks users up for reference paths, with the read checks and
// privacy masking of the user service
var findRefUsers = defaultFindRefUsers

func defaultFindRefUsers(ctx context.Context, f systemTypes.UserFilter) (systemTypes.UserSet, error) {
	uu, _, err := systemService.DefaultUser.Find(ctx, f)
	return uu, err
}

// systemUserFields are the record's own user references
var systemUserFields = map[string]bool{"ownedBy": true, "createdBy": true, "updatedBy": true, "deletedBy": true}

// parseRefPath validates one "<reference>.<target>" path against module m
//
// The reference must be a Record or User field (or a system user field) the
// caller can read; a Record target must be a field of the referenced module
// the caller can read.
func (svc record) parseRefPath(ctx context.Context, m *types.Module, raw string, userTargets map[string]bool, mods map[uint64]*types.Module) (*refPath, error) {
	name, target, ok := strings.Cut(raw, ".")
	if !ok || name == "" || target == "" || strings.Contains(target, ".") {
		return nil, errors.InvalidData("%q is not a reference path; expected <field>.<field>", raw)
	}

	p := &refPath{raw: raw, target: target}

	if systemUserFields[name] {
		p.source = &types.ModuleField{Name: name, Kind: "User"}
	} else if f := m.Fields.FindByName(name); f != nil {
		if !svc.ac.CanReadRecordValueOnModuleField(ctx, f) {
			return nil, RecordErrNotAllowedToRead()
		}
		p.source = f
	} else {
		return nil, errors.InvalidData("%q: module has no field %q", raw, name)
	}

	switch p.source.Kind {
	case "User":
		if !userTargets[target] {
			return nil, errors.InvalidData("%q: a user reference exposes %s", raw, strings.Join(sortedKeys(userTargets), ", "))
		}
		return p, nil

	case "Record":
		p.refModuleID = p.source.Options.UInt64("moduleID")
		if p.refModuleID == 0 {
			return nil, errors.InvalidData("%q: field %q references no module", raw, name)
		}

		rm := mods[p.refModuleID]
		if rm == nil {
			var err error
			if rm, err = loadModuleWithFields(ctx, svc.store, m.NamespaceID, p.refModuleID); err != nil {
				return nil, err
			}
			mods[p.refModuleID] = rm
		}

		if p.targetField = rm.Fields.FindByName(target); p.targetField == nil {
			return nil, errors.InvalidData("%q: referenced module %q has no field %q", raw, rm.Handle, target)
		}

		if !svc.ac.CanReadRecordValueOnModuleField(ctx, p.targetField) {
			return nil, RecordErrNotAllowedToRead()
		}
		return p, nil
	}

	return nil, errors.InvalidData("%q: field %q is not a Record or User field", raw, name)
}

// resolveRefPaths rewrites `account.industry = 'Tech'` into a comparison on
// the IDs of the referenced records (or users) that match
//
// Each term is resolved on its own and substituted in place, so it composes
// with the AND/OR around it. An expression with no path is returned untouched.
func (svc record) resolveRefPaths(ctx context.Context, m *types.Module, expr string) (string, error) {
	if m == nil || !strings.Contains(expr, ".") {
		return expr, nil
	}

	quoted := LiteralRanges(expr)

	var (
		out  strings.Builder
		last int
		mods = map[uint64]*types.Module{}
	)

	for _, loc := range refPathTerm.FindAllStringSubmatchIndex(expr, -1) {
		if InRanges(quoted, loc[0]) {
			continue
		}

		var (
			field   = expr[loc[2]:loc[3]]
			target  = expr[loc[4]:loc[5]]
			op      = strings.ToUpper(expr[loc[6]:loc[7]])
			literal = expr[loc[8]:loc[9]]
		)

		if !isRefSource(m, field) {
			continue
		}

		p, err := svc.parseRefPath(ctx, m, field+"."+target, userRefFilterTargets, mods)
		if err != nil {
			return "", err
		}

		var ids []uint64
		if p.refModuleID > 0 {
			ids, err = svc.lookupRefRecordIDs(ctx, m.NamespaceID, p, op, literal)
		} else {
			ids, err = lookupRefUserIDs(ctx, p, op, literal)
		}
		if err != nil {
			return "", err
		}

		out.WriteString(expr[last:loc[0]])
		out.WriteString(idDisjunction(p.source, ids))
		last = loc[1]
	}
	out.WriteString(expr[last:])

	rewritten := out.String()
	quoted = LiteralRanges(rewritten)
	for _, loc := range refPathAnyOp.FindAllStringSubmatchIndex(rewritten, -1) {
		if InRanges(quoted, loc[0]) {
			continue
		}

		if field := rewritten[loc[2]:loc[3]]; isRefSource(m, field) {
			return "", errors.InvalidData(
				"%q compares through reference %q with %q; only '=' and LIKE are supported on a reference path",
				rewritten[loc[0]:loc[1]], field, strings.TrimSpace(rewritten[loc[6]:loc[7]]),
			)
		}
	}

	return rewritten, nil
}

// ResolveRefPaths rewrites the reference paths in a filter on a module for a
// caller that queries the DAL directly, such as export
func (svc record) ResolveRefPaths(ctx context.Context, namespaceID, moduleID uint64, query string) (string, error) {
	if !strings.Contains(query, ".") {
		return query, nil
	}

	m, err := loadModuleWithFields(ctx, svc.store, namespaceID, moduleID)
	if err != nil {
		return "", err
	}

	return svc.resolveRefPaths(ctx, m, query)
}

// isRefSource reports whether name is a field a path can start from
func isRefSource(m *types.Module, name string) bool {
	if systemUserFields[name] {
		return true
	}

	f := m.Fields.FindByName(name)
	return f != nil && (f.Kind == "Record" || f.Kind == "User")
}

func (svc record) lookupRefRecordIDs(ctx context.Context, namespaceID uint64, p *refPath, op, literal string) ([]uint64, error) {
	cond := fmt.Sprintf("%s %s '%s'", p.target, op, literal)

	set, _, err := svc.Search(ctx, types.RecordFilter{
		NamespaceID: namespaceID,
		ModuleID:    p.refModuleID,
		Query:       cond,
		Paging:      filter.Paging{Limit: RefPathMatchLimit + 1},
	})
	if err != nil {
		return nil, err
	}

	if len(set) > RefPathMatchLimit {
		return nil, errors.InvalidData("%s.%s matches more than %d records; narrow the filter", p.source.Name, cond, RefPathMatchLimit)
	}

	ids := make([]uint64, 0, len(set))
	for _, r := range set {
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func lookupRefUserIDs(ctx context.Context, p *refPath, op, literal string) ([]uint64, error) {
	if op != "=" {
		return nil, errors.InvalidData("%q: a user reference path supports only '='", p.raw)
	}

	f := systemTypes.UserFilter{AllKinds: true, Paging: filter.Paging{Limit: RefPathMatchLimit + 1}}
	value := unescapeLiteral(literal)

	switch p.target {
	case "email":
		f.Email = value
	case "handle":
		f.Handle = value
	}

	uu, err := findRefUsers(ctx, f)
	if err != nil {
		return nil, err
	}

	if len(uu) > RefPathMatchLimit {
		return nil, errors.InvalidData("%q matches more than %d users; narrow the filter", p.raw, RefPathMatchLimit)
	}

	ids := make([]uint64, 0, len(uu))
	for _, u := range uu {
		ids = append(ids, u.ID)
	}
	return ids, nil
}

// idDisjunction is the rewritten term: one IN list on a single-value field,
// membership per ID on a multi-value one (where IN against a list compares
// only the first value). With no IDs it still selects nothing.
func idDisjunction(f *types.ModuleField, ids []uint64) string {
	if len(ids) == 0 {
		return fmt.Sprintf("%s = '0'", f.Name)
	}

	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		if f.Multi {
			parts = append(parts, fmt.Sprintf("'%d' IN %s", id, f.Name))
		} else {
			parts = append(parts, fmt.Sprintf("'%d'", id))
		}
	}

	if f.Multi {
		return "(" + strings.Join(parts, " OR ") + ")"
	}
	return fmt.Sprintf("(%s IN (%s))", f.Name, strings.Join(parts, ", "))
}

// LiteralRanges reports where the single-quoted strings are; the query
// language escapes with a backslash, not by doubling the quote
func LiteralRanges(expr string) [][2]int {
	var (
		out  [][2]int
		open = -1
	)

	for i := 0; i < len(expr); i++ {
		switch {
		case open >= 0 && expr[i] == '\\':
			i++
		case expr[i] != '\'':
		case open < 0:
			open = i
		default:
			out = append(out, [2]int{open, i})
			open = -1
		}
	}

	if open >= 0 {
		out = append(out, [2]int{open, len(expr)})
	}
	return out
}

// InRanges reports whether pos lies inside one of the ranges
func InRanges(rr [][2]int, pos int) bool {
	for _, r := range rr {
		if pos > r[0] && pos < r[1] {
			return true
		}
	}
	return false
}

func unescapeLiteral(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// Expand resolves reference paths ("account.industry", "ownedBy.email") for
// a page of records of one module
//
// Each referenced module costs one search and all user references one user
// lookup, whatever the page size. Records, fields and users the caller cannot
// read are left out; user names and emails come masked where privacy says so.
func (svc record) Expand(ctx context.Context, namespaceID, moduleID uint64, rr types.RecordSet, paths []string) (out RecordExpansion, err error) {
	if len(paths) == 0 || len(rr) == 0 {
		return nil, nil
	}

	if len(paths) > maxExpandPaths {
		return nil, errors.InvalidData("at most %d reference paths can be expanded at once", maxExpandPaths)
	}

	m, err := loadModuleWithFields(ctx, svc.store, namespaceID, moduleID)
	if err != nil {
		return nil, err
	}

	var (
		pp   = make([]*refPath, 0, len(paths))
		mods = map[uint64]*types.Module{}
	)
	for _, raw := range paths {
		p, err := svc.parseRefPath(ctx, m, raw, userRefTargets, mods)
		if err != nil {
			return nil, err
		}
		pp = append(pp, p)
	}

	var (
		// referenced record IDs, per referenced module
		recIDs = map[uint64]map[uint64]bool{}
		usrIDs = map[uint64]bool{}
	)

	for _, p := range pp {
		for _, r := range rr {
			for _, id := range refIDs(r, p.source.Name) {
				if p.refModuleID > 0 {
					if recIDs[p.refModuleID] == nil {
						recIDs[p.refModuleID] = map[uint64]bool{}
					}
					recIDs[p.refModuleID][id] = true
				} else {
					usrIDs[id] = true
				}
			}
		}
	}

	var (
		recs  = map[uint64]*types.Record{}
		users = map[uint64]*systemTypes.User{}
	)

	for refModuleID, ids := range recIDs {
		set, _, err := svc.Search(ctx, types.RecordFilter{
			NamespaceID: namespaceID,
			ModuleID:    refModuleID,
			RecordID:    idList(ids),
			Paging:      filter.Paging{Limit: uint(len(ids))},
		})
		if err != nil {
			// not allowed to search the referenced module: nothing to show
			continue
		}
		for _, r := range set {
			recs[r.ID] = r
		}
	}

	if len(usrIDs) > 0 {
		ss := make([]string, 0, len(usrIDs))
		for id := range usrIDs {
			ss = append(ss, strconv.FormatUint(id, 10))
		}

		// not allowed to search users: nothing to show
		uu, _ := findRefUsers(ctx, systemTypes.UserFilter{
			UserID:   ss,
			AllKinds: true,
			Paging:   filter.Paging{Limit: uint(len(ss))},
		})
		for _, u := range uu {
			users[u.ID] = u
		}
	}

	out = RecordExpansion{}
	for _, r := range rr {
		for _, p := range pp {
			var vv []string
			for _, id := range refIDs(r, p.source.Name) {
				if p.refModuleID > 0 {
					if ref := recs[id]; ref != nil {
						for _, v := range ref.Values.FilterByName(p.target) {
							vv = append(vv, v.Value)
						}
					}
				} else if u := users[id]; u != nil {
					vv = append(vv, userProp(u, p.target))
				}
			}

			if len(vv) == 0 {
				continue
			}
			if out[r.ID] == nil {
				out[r.ID] = map[string][]string{}
			}
			out[r.ID][p.raw] = vv
		}
	}

	return out, nil
}

// refIDs are the IDs a record holds in a reference field
func refIDs(r *types.Record, name string) (out []uint64) {
	var sys uint64
	switch name {
	case "ownedBy":
		sys = r.OwnedBy
	case "createdBy":
		sys = r.CreatedBy
	case "updatedBy":
		sys = r.UpdatedBy
	case "deletedBy":
		sys = r.DeletedBy
	default:
		for _, v := range r.Values.FilterByName(name) {
			if id, err := strconv.ParseUint(v.Value, 10, 64); err == nil && id > 0 {
				out = append(out, id)
			}
		}
		return
	}

	if sys > 0 {
		out = append(out, sys)
	}
	return
}

func userProp(u *systemTypes.User, prop string) string {
	switch prop {
	case "name":
		return u.Name
	case "email":
		return u.Email
	case "handle":
		return u.Handle
	}
	return ""
}

func idList(ids map[uint64]bool) []uint64 {
	out := make([]uint64, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	return out
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for _, k := range []string{"name", "email", "handle"} {
		if m[k] {
			out = append(out, k)
		}
	}
	return out
}
