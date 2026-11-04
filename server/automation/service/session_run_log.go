package service

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
)

const (
	// WorkflowRunAction is the action-log entry every finished workflow
	// session leaves behind
	WorkflowRunAction = "run"

	workflowRunResource = "automation:workflow"
)

// recordWorkflowRun writes one action-log entry per finished workflow
// session, the same entry recordNgAutomationRun writes for a TAQ run
func recordWorkflowRun(ctx context.Context, ses *types.Session) {
	if DefaultActionlog == nil {
		return
	}

	if ses.TraceID != "" {
		ctx = actionlog.WithTrace(ctx, ses.TraceID)
	}
	ctx = actionlog.WithParent(ctx, ses.ParentActionID)

	a := &actionlog.Action{
		RequestOrigin:     actionlog.RequestOrigin_Automation,
		ResourceProjectID: ses.ProjectID,
		Resource:          workflowRunResource,
		Action:            WorkflowRunAction,
		Severity:          actionlog.Notice,
		Description:       "Workflow run " + ses.Status.String(),
		Meta: actionlog.Meta{
			"workflowID":   strconv.FormatUint(ses.WorkflowID, 10),
			"sessionID":    strconv.FormatUint(ses.ID, 10),
			"status":       ses.Status.String(),
			"eventType":    ses.EventType,
			"resourceType": ses.ResourceType,
		},
	}

	if ses.CompletedAt != nil {
		a.Meta["durationMs"] = ses.CompletedAt.Sub(ses.CreatedAt).Milliseconds()
	}

	if ses.Status == types.SessionFailed {
		a.Severity = actionlog.Error
		a.Error = ses.Error
	}

	DefaultActionlog.Record(ctx, a)
}
