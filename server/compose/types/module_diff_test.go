package types

import (
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/stretchr/testify/require"
)

// A field removed from the front of a module is one removal in the action
// log's diff; the fields after it keep their own names.
func TestModuleDiffKeysFieldsByName(t *testing.T) {
	before := &Module{Name: "Repair", Fields: ModuleFieldSet{
		{Name: "title", Label: "Title"},
		{Name: "phone", Label: "Phone"},
	}}
	after := &Module{Name: "Repair", Fields: ModuleFieldSet{
		{Name: "phone", Label: "Phone number"},
	}}

	keys := map[string]bool{}
	for _, c := range actionlog.DiffResourceState(before, after) {
		keys[c.Key] = true
	}
	require.True(t, keys["fields.phone.label"])
	require.True(t, keys["fields.title.label"])
	require.False(t, keys["fields.phone.name"], "phone is still phone")
	require.False(t, keys["fields.0.name"], "no field is named by its position")
}
