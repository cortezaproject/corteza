package service

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/actionlog"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
)

const (
	// NgAutomationRunAction is the action-log entry every finished TAQ run leaves behind
	NgAutomationRunAction = "run"

	ngAutomationRunResource = "automation:ng-automation"
)

// recordNgAutomationRun writes one action-log entry per terminal TAQ
// execution, the same entry recordWorkflowRun writes for a workflow session.
func recordNgAutomationRun(ctx context.Context, ex execTypes.Execution) {
	if DefaultActionlog == nil {
		return
	}

	a := &actionlog.Action{
		RequestOrigin:     actionlog.RequestOrigin_Automation,
		ResourceProjectID: ex.ProjectID,
		Resource:          ngAutomationRunResource,
		Action:            NgAutomationRunAction,
		Severity:          actionlog.Notice,
		Description:       "TAQ run " + string(ex.Status),
		Meta: actionlog.Meta{
			"automationID": plainID(ex.ExecutableID),
			"executionID":  plainID(ex.ID),
			"revision":     ex.Revision,
			"status":       string(ex.Status),
			"eventType":    ex.EventType,
			"resourceType": ex.ResourceType,
		},
	}

	if ex.EndedAt != nil {
		a.Meta["durationMs"] = ex.EndedAt.Sub(ex.CreatedAt).Milliseconds()
	}

	if ex.Status == execTypes.StatusFailed {
		a.Severity = actionlog.Error
		if ex.Error != nil {
			a.Error = ex.Error.Error()
		}
	}

	DefaultActionlog.Record(ctx, a)
}

// plainID renders an ID without the quotes id.ID.String() adds
func plainID(v id.ID) string {
	if v.IsZero() {
		return ""
	}

	if n := v.Num(); n != 0 {
		return strconv.FormatUint(n, 10)
	}

	return v.Str()
}
