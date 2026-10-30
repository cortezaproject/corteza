package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRecordValueSetMoveOption(t *testing.T) {
	lines := func(set RecordValueSet) (out []string) {
		for _, v := range set {
			out = append(out, v.Name+"="+v.Value+"@"+string(rune('0'+v.Place)))
		}
		return
	}
	set := RecordValueSet{
		{Name: "tags", Value: "hold", Place: 0},
		{Name: "title", Value: "hold"},
		{Name: "tags", Value: "open", Place: 1},
		{Name: "tags", Value: "vip", Place: 2},
	}

	require.Equal(t, []string{"tags=closed@0", "title=hold@0", "tags=open@1", "tags=vip@2"}, lines(set.MoveOption("tags", "hold", "closed")))
	require.Equal(t, []string{"title=hold@0", "tags=open@0", "tags=vip@1"}, lines(set.MoveOption("tags", "hold", "open")), "not doubled")
	require.Equal(t, []string{"title=hold@0", "tags=open@0", "tags=vip@1"}, lines(set.MoveOption("tags", "hold", "")), "cleared")
	require.Equal(t, "hold", set[0].Value, "the set itself is left alone")
}

func TestModuleFieldOptionMoves(t *testing.T) {
	f := &ModuleField{Kind: "Select", Options: ModuleFieldOptions{
		"options":              []interface{}{"open", map[string]interface{}{"value": "closed", "text": "Closed"}},
		ModuleFieldOptionMoves: map[string]interface{}{"hold": "open", "spam": ""},
	}}

	require.Equal(t, map[string]string{"hold": "open", "spam": ""}, f.OptionMoves())
	require.Equal(t, []ModuleFieldOption{{Value: "open", Text: "open"}, {Value: "closed", Text: "Closed"}}, f.SelectOptionTexts())
}
