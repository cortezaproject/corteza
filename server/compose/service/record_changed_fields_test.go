package service

import (
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/stretchr/testify/require"
)

// A record create logs the fields it filled and an update the fields it
// changed, sorted, each once.
func TestRecordChangedFieldNames(t *testing.T) {
	require.Equal(t, "owner,status", changedFieldNames([]*revisions.Change{
		{Key: "status"}, {Key: "owner"}, {Key: "status"}, nil,
	}))
	require.Equal(t, "", changedFieldNames(nil))

	require.Equal(t, "name,tags", filledFieldNames(types.RecordValueSet{
		{Name: "tags", Value: "a"}, {Name: "tags", Value: "b", Place: 1}, {Name: "name", Value: "x"}, {Name: "note"},
	}))
}
