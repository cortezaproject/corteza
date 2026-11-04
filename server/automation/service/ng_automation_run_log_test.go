package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a finished TAQ run is recorded against the version its TAQ belongs to.
// Example: a TAQ of project version 42 fails; its "run" entry names version 42,
// so that version's event log shows the failure.
func TestNgAutomationRun_RecordsItsProject(t *testing.T) {
	log := &capturingActionlog{}
	prev := DefaultActionlog
	DefaultActionlog = log
	defer func() { DefaultActionlog = prev }()

	recordNgAutomationRun(context.Background(), execTypes.Execution{ProjectID: 42, Status: execTypes.StatusFailed})

	require.Len(t, log.recorded, 1)
	a := log.recorded[0]
	require.Equal(t, ngAutomationRunResource, a.Resource)
	require.Equal(t, actionlog.Error, a.Severity)
	require.Equal(t, uint64(42), a.ResourceProjectID)
}
