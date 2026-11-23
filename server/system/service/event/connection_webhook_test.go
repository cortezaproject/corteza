package event

import (
	"testing"

	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/stretchr/testify/assert"
)

// TL;DR: a connector event answers a trigger's constraints by the names a TAQ
// trigger registers them under, so a trigger hears only its own connection and
// its own scope.
func TestConnectionWebhookEventMatch(t *testing.T) {
	ev := ConnectionWebhookEvent(500, 111, "values.updated", map[string]any{
		"configuredConnectionID": uint64(111),
		"spreadsheetId":          "MINE",
		"sheet.name":             "Claims",
	})

	for _, tc := range []struct {
		name, value string
		want        bool
	}{
		{"configurationID.id", "111", true},
		{"configurationID.id", "222", false},
		{"configurationID", "222", false},
		{"configuredConnectionID", "111", true},
		{"connectionID", "500", true},
		{"connectionID", "501", false},
		{"spreadsheetId.name", "MINE", true},
		{"spreadsheetId.name", "OTHER", false},
		{"spreadsheetId", "OTHER", false},
		{"sheet.name", "Claims", true},
		{"sheet.name", "Other", false},
		{"eventType", "values.updated", true},
		{"eventType", "values.deleted", false},
		// A field the event does not carry constrains nothing.
		{"sheetName.name", "Q1", true},
	} {
		c := eventbus.MustMakeConstraint(tc.name, "eq", tc.value)
		assert.Equal(t, tc.want, ev.Match(c), "%s = %s", tc.name, tc.value)
	}
}
