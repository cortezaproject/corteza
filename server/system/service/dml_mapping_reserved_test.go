package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// A column that would become a field with a reserved name is refused when the
// mapping is saved, naming the column, rather than failing the import run.
func TestDmlMappingRefusesReservedFieldNames(t *testing.T) {
	mapping := func(cols ...*types.DmlColumnMap) *types.DmlMapping {
		return &types.DmlMapping{SourceIdent: "orders", ModuleHandle: "orders", Columns: cols}
	}
	title := &types.DmlColumnMap{SourceIdent: "title", FieldName: "title"}

	for _, name := range []string{"ID", "createdAt", "meta", "count", "Count", "like"} {
		err := validateDmlMapping(mapping(title, &types.DmlColumnMap{SourceIdent: name, FieldName: name}))
		require.Error(t, err, name)
		require.Contains(t, err.Error(), `column "`+name+`" of "orders"`)
		require.Contains(t, err.Error(), "another name, or skip the column")
	}

	require.NoError(t, validateDmlMapping(mapping(title, &types.DmlColumnMap{SourceIdent: "ID", FieldName: "source_id"})), "renamed")
	require.NoError(t, validateDmlMapping(mapping(title, &types.DmlColumnMap{SourceIdent: "ID", FieldName: "ID", Skip: true})), "skipped")
}
