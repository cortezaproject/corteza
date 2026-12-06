package values

import (
	"context"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
	"reflect"
	"testing"
	"time"
)

func makeLocaleService() localeService {
	return locale.Global()
}

func Test_validator_vDatetime(t *testing.T) {
	var (
		vldtr = validator{
			now: func() time.Time {
				t, err := time.Parse(time.RFC3339, "2020-02-20T10:10:10Z")
				if err != nil {
					panic(err)
				}
				return t
			},
			localeSvc: makeLocaleService(),
		}
		tests = []struct {
			name string
			val  string
			opt  types.ModuleFieldOptions
			want []types.RecordValueError
		}{
			{
				name: "unparsable",
				val:  "unparsable",
				want: e2s(types.RecordValueError{Kind: "invalidValue", Meta: map[string]interface{}{"field": "", "value": "unparsable"}, Message: "record-field.errors.invalidValue"}),
			},
			{
				name: "valid datetime value",
				val:  "2020-02-20T10:10:10Z",
			},
			{
				name: "valid date value",
				val:  "2020-02-20",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyDate: true},
			},
			{
				name: "valid time value",
				val:  "10:10:10",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyTime: true},
			},
			{
				name: "valid future datetime value",
				val:  "2021-02-20T10:10:10Z",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyFutureValues: true},
			},
			{
				name: "valid future date value",
				val:  "2021-02-20",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyFutureValues: true, fieldOpt_Datetime_onlyDate: true},
			},
			{
				name: "valid future time value",
				val:  "11:10:10",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyFutureValues: true, fieldOpt_Datetime_onlyTime: true},
			},
			{
				name: "valid past datetime value",
				val:  "2019-02-20T10:10:10Z",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyPastValues: true},
			},
			{
				name: "valid past date value",
				val:  "2019-02-20",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyPastValues: true, fieldOpt_Datetime_onlyDate: true},
			},
			{
				name: "valid past time value",
				val:  "09:10:10",
				opt:  types.ModuleFieldOptions{fieldOpt_Datetime_onlyPastValues: true, fieldOpt_Datetime_onlyTime: true},
			},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vldtr.vDatetime(context.Background(), &types.RecordValue{Value: tt.val}, &types.ModuleField{Options: tt.opt}, nil, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("vDatetime() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func Test_validator_vNumber(t *testing.T) {
	var (
		vldtr = validator{
			localeSvc: makeLocaleService(),
		}
		tests = []struct {
			name string
			val  string
			opt  types.ModuleFieldOptions
			want []types.RecordValueError
		}{
			{
				name: "unparsable",
				val:  "unparsable",
				want: e2s(types.RecordValueError{Kind: "invalidValue", Meta: map[string]interface{}{"field": "", "value": "unparsable"}, Message: "record-field.errors.invalidValue"}),
			},
			{
				name: "valid number value",
				val:  "42",
			},
			{
				name: "valid number value",
				val:  "42.123",
			},
			{
				name: "valid number value",
				val:  "412412412.322894325892365",
			},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vldtr.vNumber(context.Background(), &types.RecordValue{Value: tt.val}, &types.ModuleField{Options: tt.opt}, nil, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("vNumber() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func Test_validator_vGeometry(t *testing.T) {
	var (
		vldtr = validator{localeSvc: makeLocaleService()}
		bad   = func(val string) []types.RecordValueError {
			return e2s(types.RecordValueError{Kind: "invalidValue", Meta: map[string]interface{}{"field": "", "value": val}, Message: "record-field.errors.invalidValue"})
		}
		tests = []struct {
			name string
			val  string
			ok   bool
		}{
			{name: "a point in Dhaka", val: `{"coordinates":[23.8103,90.4125]}`, ok: true},
			{name: "the corners of the globe", val: `{"coordinates":[-90,180]}`, ok: true},
			{name: "numbers written as text", val: `{"coordinates":["23.8","90.4"]}`, ok: true},
			{name: "a third altitude value", val: `{"coordinates":[23.8,90.4,5]}`, ok: true},
			{name: "latitude past the pole", val: `{"coordinates":[95,90.4]}`},
			{name: "longitude past the date line", val: `{"coordinates":[23.8,200]}`},
			{name: "not coordinates", val: `not-a-geometry`},
			{name: "one value", val: `{"coordinates":[23.8]}`},
			{name: "four values", val: `{"coordinates":[1,2,3,4]}`},
			{name: "text that is not a number", val: `{"coordinates":["north",90.4]}`},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var want []types.RecordValueError
			if !tt.ok {
				want = bad(tt.val)
			}
			if got := vldtr.vGeometry(context.Background(), &types.RecordValue{Value: tt.val}, &types.ModuleField{}, nil, nil); !reflect.DeepEqual(got, want) {
				t.Errorf("vGeometry() = %+v, want %+v", got, want)
			}
		})
	}
}

func Test_validator_vUrl(t *testing.T) {
	var (
		vldtr = validator{
			localeSvc: makeLocaleService(),
		}
		tests = []struct {
			name string
			val  string
			opt  types.ModuleFieldOptions
			want []types.RecordValueError
		}{
			{
				name: "invalid-url",
				val:  "invalid-url",
				want: e2s(types.RecordValueError{Kind: "invalidValue", Meta: map[string]interface{}{"field": "", "value": "invalid-url"}, Message: "record-field.errors.invalidValue"}),
			},
			{
				name: "valid value",
				val:  "https://crust.tech/",
			},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vldtr.vUrl(context.Background(), &types.RecordValue{Value: tt.val}, &types.ModuleField{Options: tt.opt}, nil, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("vUrl() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func Test_validator_vEmail(t *testing.T) {
	var (
		vldtr = validator{
			localeSvc: makeLocaleService(),
		}
		tests = []struct {
			name string
			val  string
			opt  types.ModuleFieldOptions
			want []types.RecordValueError
		}{
			{
				name: "unparsable",
				val:  "un pars able",
				want: e2s(types.RecordValueError{Kind: "invalidValue", Meta: map[string]interface{}{"field": "", "value": "un pars able"}, Message: "record-field.errors.invalidValue"}),
			},
			{
				name: "valid value",
				val:  "qa@crust.tech",
			},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vldtr.vEmail(context.Background(), &types.RecordValue{Value: tt.val}, &types.ModuleField{Options: tt.opt}, nil, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("vEmail() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func Test_validator_vSelect(t *testing.T) {
	var (
		vldtr = validator{
			localeSvc: makeLocaleService(),
		}
		tests = []struct {
			name string
			val  string
			opt  types.ModuleFieldOptions
			want []types.RecordValueError
		}{
			{
				name: "unparsable",
				val:  "dummy",
			},
			{
				name: "valid value",
				val:  "crust",
				opt:  types.ModuleFieldOptions{"options": []string{"crust", "human"}},
			},
			{
				name: "valid value",
				val:  "the rest",
				opt:  types.ModuleFieldOptions{"options": []string{"crust", "human"}},
				want: e2s(types.RecordValueError{Kind: "invalidValue", Meta: map[string]interface{}{"field": "", "value": "the rest"}, Message: "record-field.errors.invalidValue"}),
			},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := vldtr.vSelect(context.Background(), &types.RecordValue{Value: tt.val}, &types.ModuleField{Options: tt.opt}, nil, nil); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("vSelect() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func Test_validator_customExpr(t *testing.T) {
	var (
		vldtr = validator{}
		m     = &types.Module{}
		f     = &types.ModuleField{Name: "num", Kind: "Number"}
		r     = &types.Record{}
	)

	f.Expressions.Validators = []types.ModuleFieldValidator{
		{Test: "value < 5", Error: "value is lower than 5"},
	}
	m.Fields = append(m.Fields, f)
	r.Values = r.Values.Replace("num", "1")

	rve := vldtr.Run(context.Background(), nil, m, r)
	require.False(t, rve.IsValid())

	r.Values = r.Values.Replace("num", "10")
	rve = vldtr.Run(context.Background(), nil, m, r)
	require.True(t, rve.IsValid())
}

// An empty value used to return from Run outright, which threw away every error
// gathered before it — a required field left blank was reported as valid, and
// any value after the empty one went unvalidated.
func Test_validator_emptyValueKeepsEarlierErrors(t *testing.T) {
	var (
		req   = require.New(t)
		vldtr = validator{localeSvc: makeLocaleService()}

		m = &types.Module{Fields: types.ModuleFieldSet{
			&types.ModuleField{Name: "req_string", Kind: "String", Required: true},
			&types.ModuleField{Name: "opt_string", Kind: "String"},
		}}
	)

	t.Run("required field sent empty is still reported", func(t *testing.T) {
		r := &types.Record{Values: types.RecordValueSet{
			&types.RecordValue{Name: "req_string", Value: "", Updated: true},
		}}

		out := vldtr.Run(context.Background(), nil, m, r)
		req.NotNil(out)
		req.False(out.IsValid())
		req.Len(out.Set, 1)
		req.Equal("empty", out.Set[0].Kind)
		req.Equal("req_string", out.Set[0].Meta["field"])
	})

	t.Run("an empty optional value does not clear the required error", func(t *testing.T) {
		// The optional empty value is walked after the required one; returning on
		// it discarded the error the required field had already produced.
		r := &types.Record{Values: types.RecordValueSet{
			&types.RecordValue{Name: "req_string", Value: "", Updated: true},
			&types.RecordValue{Name: "opt_string", Value: "", Updated: true},
		}}

		out := vldtr.Run(context.Background(), nil, m, r)
		req.NotNil(out)
		req.False(out.IsValid())
		req.Len(out.Set, 1)
		req.Equal("req_string", out.Set[0].Meta["field"])
	})

	t.Run("no errors when the required field is filled", func(t *testing.T) {
		r := &types.Record{Values: types.RecordValueSet{
			&types.RecordValue{Name: "req_string", Value: "given", Updated: true},
			&types.RecordValue{Name: "opt_string", Value: "", Updated: true},
		}}

		// Run signals "valid" by returning nil.
		req.Nil(vldtr.Run(context.Background(), nil, m, r))
	})
}

func Test_validator_missingUniqueCheckerKeepsErrors(t *testing.T) {
	var (
		req = require.New(t)

		m = &types.Module{ID: 1, Fields: types.ModuleFieldSet{
			&types.ModuleField{Name: "req", Kind: "String", Required: true},
			&types.ModuleField{Name: "uniq", Kind: "String", Options: types.ModuleFieldOptions{"isUnique": true}},
		}}

		r = &types.Record{Values: types.RecordValueSet{
			&types.RecordValue{Name: "uniq", Value: "x", Updated: true},
		}}

		// no UniqueChecker registered
		vldtr = validator{localeSvc: makeLocaleService()}
	)

	out := vldtr.Run(context.Background(), nil, m, r)
	req.NotNil(out, "unique field with no checker discarded the whole error set")
	req.Equal("empty", out.Set[0].Kind)
}

func Test_validator_uniqueCheckerSeesTheRecord(t *testing.T) {
	// The checker has to exclude the record being saved from its own search:
	// on an update the value it is checking is already stored against it.
	var (
		req = require.New(t)

		m = &types.Module{ID: 1, Fields: types.ModuleFieldSet{
			&types.ModuleField{Name: "uniq", Kind: "String", Options: types.ModuleFieldOptions{"isUnique": true}},
		}}

		r = &types.Record{ID: 42, Values: types.RecordValueSet{
			&types.RecordValue{Name: "uniq", Value: "x", Updated: true},
		}}

		gotRecord *types.Record

		vldtr = validator{
			localeSvc: makeLocaleService(),
			uniqueCheckerFn: func(_ context.Context, _ store.Storer, _ *types.RecordValue, _ *types.ModuleField, _ *types.Module, rec *types.Record) (uint64, error) {
				gotRecord = rec
				return 0, nil
			},
		}
	)

	req.Nil(vldtr.Run(context.Background(), nil, m, r))
	req.NotNil(gotRecord, "the checker was not told which record is being saved")
	req.Equal(uint64(42), gotRecord.ID)
}

func Test_validator_duplicateValueErrorCarriesTheValue(t *testing.T) {
	// The message is a template with a {{value}} placeholder filled from meta;
	// without the value the reader is shown the placeholder itself.
	var (
		req = require.New(t)

		m = &types.Module{ID: 1, Fields: types.ModuleFieldSet{
			&types.ModuleField{Name: "uniq", Kind: "String", Options: types.ModuleFieldOptions{"isUnique": true}},
		}}

		r = &types.Record{ID: 42, Values: types.RecordValueSet{
			&types.RecordValue{Name: "uniq", Value: "taken", Updated: true},
		}}

		vldtr = validator{
			localeSvc: makeLocaleService(),
			uniqueCheckerFn: func(_ context.Context, _ store.Storer, _ *types.RecordValue, _ *types.ModuleField, _ *types.Module, _ *types.Record) (uint64, error) {
				return 7, nil
			},
		}
	)

	out := vldtr.Run(context.Background(), nil, m, r)
	req.NotNil(out)
	req.Equal("duplicateValue", out.Set[0].Kind)
	req.Equal("taken", out.Set[0].Meta["value"])
	req.Equal("7", out.Set[0].Meta["recordID"])
}
func Test_validator_requiredBoolAcceptsFalse(t *testing.T) {
	var (
		vldtr = validator{localeSvc: makeLocaleService()}
		m     = &types.Module{Fields: types.ModuleFieldSet{
			{Name: "flag", Kind: "Bool", Required: true},
		}}
		r = &types.Record{}
	)

	// false is sanitized to an empty string; that is a value, not a missing one
	r.Values = r.Values.Set(&types.RecordValue{Name: "flag", Value: "", Updated: true})
	require.True(t, vldtr.Run(context.Background(), nil, m, r).IsValid())

	// a required bool that is not sent at all is false as well
	r.Values = types.RecordValueSet{}
	require.True(t, vldtr.Run(context.Background(), nil, m, r).IsValid())

	// true still passes
	r.Values = types.RecordValueSet{{Name: "flag", Value: "1", Updated: true}}
	require.True(t, vldtr.Run(context.Background(), nil, m, r).IsValid())
}

// A validator comparing two date fields reads both through values.<field>,
// which are typed alike; value is the raw string.
// Example: "value < values.startDate" refused a same-day leave request, a
// string compared against a time.
func Test_validator_comparesDatesThroughValues(t *testing.T) {
	var (
		vldtr = validator{now: time.Now, localeSvc: makeLocaleService()}
		start = &types.ModuleField{Name: "startDate", Kind: "DateTime", Options: types.ModuleFieldOptions{"onlyDate": true}}
		end   = &types.ModuleField{Name: "endDate", Kind: "DateTime", Options: types.ModuleFieldOptions{"onlyDate": true}}
		m     = &types.Module{Fields: types.ModuleFieldSet{start, end}}
	)
	end.Expressions.Validators = []types.ModuleFieldValidator{
		{Test: "values.endDate < values.startDate", Error: "End date cannot be before the start date"},
	}

	for _, c := range []struct {
		start, end string
		valid      bool
	}{
		{"2026-11-16", "2026-11-16", true},
		{"2026-11-16", "2026-11-20", true},
		{"2026-11-16", "2026-11-15", false},
	} {
		r := &types.Record{}
		r.Values = r.Values.Replace("startDate", c.start).Replace("endDate", c.end)
		require.Equal(t, c.valid, vldtr.Run(context.Background(), nil, m, r).IsValid(), "%s → %s", c.start, c.end)
	}
}
