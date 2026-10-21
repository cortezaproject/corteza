package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/rest/request"
	"github.com/stretchr/testify/require"
)

// The list narrows to the TAQs named by automationID.
func TestNgAutomationMakeFilter_AutomationID(t *testing.T) {
	f, err := NgAutomation{}.makeFilter(context.Background(), &request.NgAutomationList{
		AutomationID: []string{"101", "102"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"101", "102"}, f.AutomationID)
}
