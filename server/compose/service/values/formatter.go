package values

import (
	"strings"
	"time"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/logger"
	"go.uber.org/zap"
)

type (
	formatter struct{}
)

// Formatter initializes formatter
//
// Not really needed, following pattern in the package
func Formatter() *formatter {
	return &formatter{}
}

// Run puts each value in the form its kind is stored in: a boolean as "1" or
// "", a date and time in the internal layout. It never applies a field's
// formatter expressions; those change only how a value is shown (Display).
func (f formatter) Run(m *types.Module, vv types.RecordValueSet) types.RecordValueSet {
	for _, v := range vv {
		fld := m.Fields.FindByName(v.Name)
		if fld == nil {
			continue
		}

		switch strings.ToLower(fld.Kind) {
		case "bool":
			f.fBool(v)
		case "datetime":
			f.fDatetime(v, fld)
		}
	}

	return vv
}

// Display is how the values of fields with formatter expressions are shown:
// field name to the values in place order, each passed through the field's
// formatters in turn. The values themselves are left as stored. A formatter
// that fails leaves the value as it was.
func (f formatter) Display(m *types.Module, vv types.RecordValueSet) map[string][]string {
	var (
		exprParser = expr.Parser()
		out        map[string][]string
		log        = logger.Default().With(logger.Uint64("module", m.ID))
	)

	for _, v := range vv {
		fld := m.Fields.FindByName(v.Name)
		if fld == nil || len(fld.Expressions.Formatters) == 0 || v.IsDeleted() {
			continue
		}

		shown := v.Value
		for _, e := range fld.Expressions.Formatters {
			rval, err := exprParser.Evaluate(e, map[string]interface{}{"value": shown})
			if err != nil {
				log.Error(
					"failed to evaluate formatter expression",
					zap.String("field", fld.Name),
					zap.String("expr", e),
					zap.Error(err),
				)
				continue
			}
			shown = sanitize(fld, rval)
		}

		if out == nil {
			out = map[string][]string{}
		}
		out[v.Name] = append(out[v.Name], shown)
	}

	return out
}

// Boolean values are outputed as "1" (true) and "" (false)
func (formatter) fBool(v *types.RecordValue) *types.RecordValue {
	if v.Value != strBoolTrue {
		v.Value = ""
	}

	return v
}

func (formatter) fDatetime(v *types.RecordValue, f *types.ModuleField) *types.RecordValue {
	var (
		// database formats
		dbFormats []string

		// output format
		internalFormat string
	)

	if f.Options.Bool("onlyDate") {
		internalFormat = datetimeInternalFormatDate
		dbFormats = []string{
			datetimeInternalFormatDate,
		}
	} else if f.Options.Bool("onlyTime") {
		internalFormat = datetimeIntenralFormatTime
		dbFormats = []string{
			datetimeIntenralFormatTime,
			"15:04",
		}
	} else {
		internalFormat = datetimeInternalFormatFull
		// date & time
		dbFormats = []string{
			datetimeInternalFormatFull,
			"2006-01-02 15:04:05",
			"2006-01-02 15:04",
		}
	}

	for _, format := range dbFormats {
		parsed, err := time.Parse(format, v.Value)
		if err == nil {
			v.Value = parsed.UTC().Format(internalFormat)
			return v
		}
	}

	v.Value = ""
	return v

}
