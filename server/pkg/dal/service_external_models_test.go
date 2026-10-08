package dal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: a connection that could not connect answers with an error, not a panic.
// Example: a DML test's Postgres was down; the connection stayed registered
// without a client and listing its external models dereferenced nil.
func TestSearchExternalModelsUnconnected(t *testing.T) {
	svc := &service{connections: map[uint64]*ConnectionWrap{7: {ID: 7}}}

	_, err := svc.SearchExternalModels(context.Background(), 7)
	require.EqualError(t, err, "dal: connection 7 is not connected")

	_, err = svc.SearchExternalModels(context.Background(), 8)
	require.EqualError(t, err, "dal: connection 8 not found")
}
