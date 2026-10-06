package agentic

import (
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: an update keeps the record's owner.
// Example: a grants officer's agent corrected the phone number on an
// applicant's application, and the application became the agent's — Compose
// hands a record saved without an owner to whoever saves it, so the applicant,
// who may see only their own records, lost it.
func TestRecordForUpdate_KeepsOwner(t *testing.T) {
	cur := &cmpTypes.Record{ID: 1, NamespaceID: 2, ModuleID: 3, OwnedBy: 42, Values: cmpTypes.RecordValueSet{
		{Name: "title", Value: "Repair café"},
		{Name: "phone", Value: "040"},
	}}
	sent := cmpTypes.RecordValueSet{{Name: "phone", Value: "041"}}

	merged := recordForUpdate(cur, sent, []string{"phone"}, false, 0)
	require.Equal(t, uint64(42), merged.OwnedBy)
	require.Equal(t, "Repair café", merged.Values.Get("title", 0).Value)
	require.Equal(t, "041", merged.Values.Get("phone", 0).Value)

	replaced := recordForUpdate(cur, sent, []string{"phone"}, true, 0)
	require.Equal(t, uint64(42), replaced.OwnedBy)
	require.Nil(t, replaced.Values.Get("title", 0))

	handed := recordForUpdate(cur, sent, []string{"phone"}, false, 7)
	require.Equal(t, uint64(7), handed.OwnedBy, "an owner the caller names replaces the stored one")
}
