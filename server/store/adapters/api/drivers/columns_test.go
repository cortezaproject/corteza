package drivers

import (
	"database/sql"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/stretchr/testify/require"
	"testing"
)

// test deep ident expression generator
func Test_SimpleJsonDocColumn_Decode(t *testing.T) {
	var (
		cc = []struct {
			name string
			json string
			rvs  types.RecordValueSet
			attr []*dal.Attribute
		}{
			{
				name: "empty object",
				json: `{}`,
				rvs:  nil,
			},
			{
				name: "empty string",
				json: ``,
				rvs:  nil,
			},
			{
				name: "mixed",
				json: `{"foo":["bar"],"num":[11,"22"],"bool":[true, false]}`,
				rvs: types.RecordValueSet{
					{RecordID: 0, Name: "foo", Value: "bar"},
					{RecordID: 0, Name: "num", Value: "11"},
					{RecordID: 0, Name: "num", Value: "22", Place: 1},
					{RecordID: 0, Name: "bool", Value: "1"},
					{RecordID: 0, Name: "bool", Value: "", Place: 1},
				},

				attr: []*dal.Attribute{
					{Ident: "foo"},
					{Ident: "num", MultiValue: true},
					{Ident: "bool", MultiValue: true, Type: &dal.TypeBoolean{}},
				},
			},
		}
	)

	for _, c := range cc {
		t.Run(c.name, func(t *testing.T) {
			var (
				req = require.New(t)
			)

			var (
				sjdc = &SimpleJsonDocColumn{attributes: c.attr}
				raw  = sql.RawBytes(c.json)
				rec  = &types.Record{}
			)

			req.NoError(sjdc.Decode(&raw, rec))
			req.Equal(c.rvs.String(), rec.Values.String())
		})
	}
}

// A REST response body is decoded before the columns see it, so the column
// gets a map rather than raw JSON.
func Test_SimpleJsonDocColumn_DecodedPayloadRoundTrip(t *testing.T) {
	req := require.New(t)
	attrs := []*dal.Attribute{
		{Ident: "foo"},
		{Ident: "num", MultiValue: true},
		{Ident: "bool", Type: &dal.TypeBoolean{}},
	}
	col := &SimpleJsonDocColumn{attributes: attrs}

	payload := map[string]any{"foo": []any{"bar"}, "num": []any{11.0, "22"}, "bool": []any{true}, "missing": nil}
	rec := &types.Record{}
	req.NoError(col.Decode(payload, rec))
	req.Equal(types.RecordValueSet{
		{Name: "foo", Value: "bar"},
		{Name: "num", Value: "11"},
		{Name: "num", Value: "22", Place: 1},
		{Name: "bool", Value: "1"},
	}.String(), rec.Values.String())

	enc, err := col.Encode(rec)
	req.NoError(err)
	back := &types.Record{}
	req.NoError(col.Decode(enc, back))
	req.Equal(rec.Values.String(), back.Values.String(), "what Encode produces decodes to the same values")

	req.NoError(col.Decode(nil, &types.Record{}), "an absent column is no values")
}
