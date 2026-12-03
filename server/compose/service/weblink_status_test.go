package service

import (
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/stretchr/testify/require"
)

// A link's record status comes from the module's first single Select named or
// labelled as a status, state or stage the record has a value for, as its
// option's text with the colours the option sets; any other Select is not a
// status, and an option without colours gives none.
func TestRecordStatus(t *testing.T) {
	sel := func(name, label string, multi bool) *types.ModuleField {
		return &types.ModuleField{Name: name, Label: label, Kind: "Select", Multi: multi, Options: types.ModuleFieldOptions{
			"options": []any{
				map[string]any{"value": "neg", "text": "Negotiation", "style": map[string]any{"backgroundColor": "#fcebe2", "textColor": "#c45a2b"}},
				map[string]any{"value": "won", "text": "Won"},
			},
		}}
	}
	rec := func(vv ...*types.RecordValue) *types.Record { return &types.Record{Values: vv} }

	m := &types.Module{Fields: types.ModuleFieldSet{
		sel("region", "Region", false),
		sel("tags_stage", "Tags", true),
		sel("pipeline", "Deal stage", false),
	}}

	status, style := RecordStatus(m, rec(&types.RecordValue{Name: "region", Value: "neg"}, &types.RecordValue{Name: "pipeline", Value: "neg"}))
	require.Equal(t, "Negotiation", status)
	require.Equal(t, &weblink.Style{BackgroundColor: "#fcebe2", TextColor: "#c45a2b"}, style)

	status, style = RecordStatus(m, rec(&types.RecordValue{Name: "pipeline", Value: "won"}))
	require.Equal(t, "Won", status)
	require.Nil(t, style)

	status, style = RecordStatus(m, rec(&types.RecordValue{Name: "region", Value: "neg"}, &types.RecordValue{Name: "tags_stage", Value: "neg"}))
	require.Empty(t, status)
	require.Nil(t, style)
}
