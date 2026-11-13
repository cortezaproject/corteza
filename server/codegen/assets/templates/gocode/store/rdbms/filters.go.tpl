package rdbms

{{ template "gocode/header-gentext.tpl" }}

import (
	"strings"
	{{- range $path, $alias :=  .imports }}
    {{ $alias }} {{ printf "%q" $path }}
	{{- end }}
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers"
	"github.com/doug-martin/goqu/v9"
)

type (
	// extendedFilters allows special per-resource
	// filters to be attached to store
	//
	// when optional filter is set, generated filter function is NOT called automatically
	// (but can be called from the optional filter)
	extendedFilters struct {
		// Filter extensions for search/query functions
	{{ range .types }}

		// optional {{ .ident }} filter function called after the generated function
		{{ .expIdent }} func(*Store, {{ .goFilterType }}) ([]goqu.Expression, {{ .goFilterType }}, error)
	{{ end }}
	}
)

{{- range .types }}
// {{ .expIdent }}Filter returns logical expressions
//
// This function is called from Store.Query{{ .expIdentPlural }}() and can be extended
// by setting Store.Filters.{{ .expIdent }}. Extension is called after all expressions
// are generated and can choose to ignore or alter them.
//
// This function is auto-generated
func {{ .expIdent }}Filter(d drivers.Dialect, f {{ .goFilterType }})(ee []goqu.Expression, _ {{ .goFilterType }}, err error) {
	{{ range .filter.byNilState }}
		if expr := stateNilComparison(d,{{ printf "%q" .storeIdent }}, f.{{ .expIdent }}); expr != nil {
			ee = append(ee, expr)
		}
	{{ end }}

	{{ range .filter.byFalseState }}
		if expr := stateFalseComparison(d,{{ printf "%q" .storeIdent }}, f.{{ .expIdent }}); expr != nil {
			ee = append(ee, expr)
		}
	{{ end }}

	{{ range .filter.byValue }}
		{{ if eq .goType "string" }}
		if val := strings.TrimSpace(f.{{ .expIdent }}); len(val) > 0 {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).Eq(f.{{ .expIdent }}))
		}
		{{ else if eq .goType "types.CredentialSecret" }}
		if val := strings.TrimSpace(string(f.{{ .expIdent }})); len(val) > 0 {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).Eq(f.{{ .expIdent }}))
		}
		{{ else if eq .goType "[]string" }}
		if ss := trimStringSlice(f.{{ .expIdent }}); len(ss) > 0 {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).In(ss))
		}
		{{ else if eq .goType "bool" }}
		if f.{{ .expIdent }} {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).IsTrue())
		}
		{{ else if eq .goType "uint64" }}
		if f.{{ .expIdent }} > 0 {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).Eq(f.{{ .expIdent }}))
		}
		{{ else if eq .goType "[]uint64" }}
		if len(f.{{ .expIdent }}) > 0 {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).In(f.{{ .expIdent }}))
		}
		{{ else if eq .goType "[]uint" }}
		if len(f.{{ .expIdent }}) > 0 {
			ee = append(ee, goqu.C({{ printf "%q" .storeIdent }}).In(f.{{ .expIdent }}))
		}
		{{ else }}
		{{ fail (printf "store filter %s (%s) has no case in filters.go.tpl" .expIdent .goType) }}
		{{ end }}
	{{ end }}

	{{ if .filter.byLabel }}
	if len(f.LabeledIDs) > 0 {
		ee = append(ee, goqu.I("id").In(f.LabeledIDs))
	}
	{{ end }}

	{{ if .filter.byFlag }}
	if len(f.FlaggedIDs) > 0 {
		ee = append(ee, goqu.I("id").In(f.FlaggedIDs))
	}
	{{ end }}

	{{ if .filter.query }}
	if f.Query != "" {
		qq := make([]goqu.Expression, 0, {{ len .filter.query }})
		{{- range .filter.query }}
		{{- if .queryJSON }}
		if expr, err := queryJSONExpr(d, {{ printf "%q" .queryJSON }}, f.Query); err != nil {
			return nil, f, err
		} else {
			qq = append(qq, expr)
		}
		{{- else }}
		qq = append(qq, goqu.C({{ printf "%q" .storeIdent }}).ILike("%" + f.Query + "%"))
		{{- end }}
		{{- end }}
		ee = append(ee, goqu.Or(qq...))
	}
	{{ end }}

	return ee, f, err
}
{{ end }}

// trimStringSlice is a utility to trim all of the string slice elements and omit empty ones
func trimStringSlice(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if t := strings.TrimSpace(s); len(t) > 0 {
			out = append(out, t)
		}
	}
	return out
}
