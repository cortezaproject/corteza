package resourceref

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/ql"
)

// How a configuration names a field.
const (
	// FieldInSetting is a setting that holds the field and nothing else.
	FieldInSetting = "setting"

	// FieldInFilter is a record filter that names the field, read by the
	// record query parser.
	FieldInFilter = "filter"

	// FieldInExpression is an expression whose identifiers include the
	// field's name; a variable of the same name reads the same.
	FieldInExpression = "expression"

	// FieldInMention is code or prose that has the field's name as a word: a
	// script or an agent's prompt that may use it.
	FieldInMention = "mention"
)

// FieldRef is one place a configuration uses a module field.
type FieldRef struct {
	// ModuleID or ModuleHandle names the field's module; both are empty when
	// the field is named by its ID, which names it on its own.
	ModuleID     uint64
	ModuleHandle string

	// Field is the field's name, or its ID when ByID.
	Field string
	ByID  bool

	// Form is how the field is named: FieldInSetting, FieldInFilter or
	// FieldInExpression.
	Form string

	// Path locates the reference inside the resource that holds it, in the
	// dotted form of Ref.Path.
	Path string

	// Entry is the list entry holding the reference, located like Path, when
	// taking it out of its list leaves the configuration working: a column,
	// a required field, a sort term. Empty when nothing can be taken out.
	Entry string
}

// AsEntries are rr, each the entry of its list at its own path.
func AsEntries(rr []FieldRef) []FieldRef {
	for i := range rr {
		rr[i].Entry = rr[i].Path
	}
	return rr
}

// Names reports whether r is a use of the field called name, or with ID id,
// on the module with moduleID or moduleHandle.
func (r FieldRef) Names(moduleID uint64, moduleHandle, name string, id uint64) bool {
	if r.ByID {
		return id != 0 && r.Field == strconv.FormatUint(id, 10)
	}

	sameModule := (r.ModuleID != 0 && r.ModuleID == moduleID) ||
		(r.ModuleHandle != "" && strings.EqualFold(r.ModuleHandle, moduleHandle))

	return sameModule && strings.EqualFold(r.Field, name)
}

// FieldModule is a module as configuration names it: an ID, or a handle.
func FieldModule(v string) (id uint64, handle string) {
	v = strings.TrimSpace(v)
	if v == "" || v == "0" {
		return 0, ""
	}
	if id, err := strconv.ParseUint(v, 10, 64); err == nil {
		return id, ""
	}
	return 0, v
}

// FieldsAt are the uses of each named field on one module, at one path and in
// one form; empty names are skipped.
func FieldsAt(moduleID uint64, moduleHandle, path, form string, names ...string) (out []FieldRef) {
	if moduleID == 0 && moduleHandle == "" {
		return nil
	}

	for _, n := range names {
		if n = strings.TrimSpace(n); n == "" {
			continue
		}
		out = append(out, FieldRef{ModuleID: moduleID, ModuleHandle: moduleHandle, Field: n, Form: form, Path: path})
	}

	return
}

// FieldByID is the use of a field named by its ID; a value that is not an ID
// (a system field's name) is none.
func FieldByID(v, path string) (FieldRef, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
	if err != nil || id == 0 {
		return FieldRef{}, false
	}
	return FieldRef{Field: strconv.FormatUint(id, 10), ByID: true, Form: FieldInSetting, Path: path}, true
}

// FieldsInFilter are the fields a record filter names, and the form they were
// read in: parsed as a record filter, or, when it does not parse, scanned as
// an expression. A reference path (account.industry) names its first field.
// Template holes (${record.values.x}) are values, not fields of the filtered
// module, and are left out.
func FieldsInFilter(q string) ([]string, string) {
	q = withoutHoles(q)
	if strings.TrimSpace(q) == "" {
		return nil, FieldInFilter
	}

	node, err := ql.NewParser().Parse(q)
	if err != nil {
		var out []string
		for _, p := range identPaths(q) {
			if !filterKeywords[strings.ToUpper(p[0])] {
				out = append(out, p[0])
			}
		}
		return unique(out), FieldInExpression
	}

	var out []string
	for _, s := range node.CollectSymbols() {
		if i := strings.Index(s, "."); i > 0 {
			s = s[:i]
		}
		out = append(out, s)
	}

	return unique(out), FieldInFilter
}

// FieldsInExpression are the fields an expression names through a record's
// values: values.x, record.values.x, new.values.x or old.values.x. With bare,
// a name standing alone is a field too, as it is in a field's own value
// expression and validators, where sibling fields are in scope by name.
func FieldsInExpression(expr string, bare bool) []string {
	var out []string

	for _, p := range identPaths(expr) {
		switch {
		case len(p) >= 2 && p[0] == "values":
			out = append(out, p[1])
		case len(p) >= 3 && p[1] == "values" && (p[0] == "record" || p[0] == "new" || p[0] == "old"):
			out = append(out, p[2])
		case bare && len(p) == 1 && !expressionKeywords[p[0]]:
			out = append(out, p[0])
		}
	}

	return unique(out)
}

var identPath = regexp.MustCompile(`[A-Za-z_$][\w$]*(?:\s*\.\s*[A-Za-z_$][\w$]*)*`)

// identPaths are the identifier paths outside string literals, without the
// names of functions called; not a parser, the names an expression mentions.
func identPaths(text string) (out [][]string) {
	inString := stringRanges(text)

	for _, m := range identPath.FindAllStringIndex(text, -1) {
		if inString(m[0]) {
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(text[m[1]:], " \t\r\n"), "(") {
			continue
		}

		parts := strings.Split(text[m[0]:m[1]], ".")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		out = append(out, parts)
	}

	return
}

// stringRanges reports whether an offset falls inside a quoted string.
func stringRanges(text string) func(int) bool {
	var ranges [][2]int

	for i := 0; i < len(text); i++ {
		q := text[i]
		if q != '\'' && q != '"' && q != '`' {
			continue
		}
		j := i + 1
		for ; j < len(text); j++ {
			if text[j] == '\\' {
				j++
				continue
			}
			if text[j] == q {
				break
			}
		}
		ranges = append(ranges, [2]int{i, j})
		i = j
	}

	return func(at int) bool {
		for _, r := range ranges {
			if at >= r[0] && at <= r[1] {
				return true
			}
		}
		return false
	}
}

// FieldsInTemplate are the fields a template's ${...} holes read through a
// record's values.
func FieldsInTemplate(text string) []string {
	var out []string
	eachHole(text, func(inner string) string {
		out = append(out, FieldsInExpression(inner, false)...)
		return ""
	})
	return unique(out)
}

// withoutHoles is a template with each ${...} hole made a literal.
func withoutHoles(text string) string {
	return eachHole(text, func(string) string { return "0" })
}

// eachHole is text with each ${...} hole replaced by what fn returns for its
// inner text; brace depth is tracked so a hole holding an object closes at
// the right place.
func eachHole(text string, fn func(inner string) string) string {
	var b strings.Builder

	for i := 0; i < len(text); i++ {
		if text[i] != '$' || i+1 >= len(text) || text[i+1] != '{' {
			b.WriteByte(text[i])
			continue
		}

		depth, j := 1, i+2
		for ; j < len(text) && depth > 0; j++ {
			switch text[j] {
			case '{':
				depth++
			case '}':
				depth--
			}
		}

		end := j - 1
		if depth > 0 {
			end = j
		}
		b.WriteString(fn(text[i+2 : end]))
		i = j - 1
	}

	return b.String()
}

func unique(ss []string) (out []string) {
	seen := make(map[string]bool, len(ss))
	for _, s := range ss {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return
}

// filterKeywords are the words of a record filter that are not names.
var filterKeywords = map[string]bool{
	"AND": true, "OR": true, "NOT": true, "LIKE": true, "IS": true, "NULL": true,
	"IN": true, "TRUE": true, "FALSE": true, "BETWEEN": true, "ASC": true, "DESC": true,
}

// expressionKeywords are the bare words of an expression that are not names.
var expressionKeywords = map[string]bool{
	"true": true, "false": true, "nil": true, "null": true, "and": true, "or": true,
	"not": true, "in": true, "value": true, "values": true, "record": true, "new": true, "old": true,
}
