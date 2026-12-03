package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/crusttech/human/server/automation/rest/request"
	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	cmpAutomation "github.com/crusttech/human/server/compose/automation"
	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/api"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/jsenv"
	"github.com/modern-go/reflect2"
)

type (
	NgAutomation struct {
		ngAutomation interface {
			Search(ctx context.Context, filter types.NgAutomationFilter) (types.NgAutomationSet, types.NgAutomationFilter, error)
			FindByID(ctx context.Context, automationID uint64) (*types.NgAutomation, error)
			Create(ctx context.Context, new *types.NgAutomation) (*types.NgAutomation, error)
			Update(ctx context.Context, upd *types.NgAutomation) (*types.NgAutomation, error)
			DeleteByID(ctx context.Context, automationID uint64) error
			UndeleteByID(ctx context.Context, automationID uint64) error

			ExecAndWait(ctx context.Context, automationID uint64, p types.NgAutomationExecParams) (*execTypes.ExecutionResult, error)
			GetExecutions(ctx context.Context, automationID uint64) ([]*execTypes.ExecutionResult, error)
			GetExecutionTrace(ctx context.Context, exeID, executionID uint64, rev int) ([]execTypes.StackFrame, error)
			StopExecution(ctx context.Context, automationID, executionID uint64) error
			GetAllExecutions(ctx context.Context, f types.NgExecutionFilter) ([]*execTypes.ExecutionResult, types.NgExecutionFilter, error)
		}

		// cross-link with compose service to load module on resolved records
		svcModule interface {
			FindByID(ctx context.Context, namespaceID, moduleID uint64) (*cmpTypes.Module, error)
		}

		// the Script step, which lives with compose's record helpers
		scripts func() cmpAutomation.ScriptTester

		ac ngAutomationAccessControl
	}

	ngAutomationAccessControl interface {
		CanGrant(context.Context) bool

		CanCreateNgAutomation(context.Context) bool
		CanBuildInProject(context.Context, uint64) bool
		CanTestScript(context.Context, uint64) bool

		CanUpdateNgAutomation(context.Context, *types.NgAutomation) bool
		CanExportNgAutomation(context.Context, *types.NgAutomation) bool
		CanDeleteNgAutomation(context.Context, *types.NgAutomation) bool
		CanUndeleteNgAutomation(context.Context, *types.NgAutomation) bool
		CanExecuteNgAutomation(context.Context, *types.NgAutomation) bool
		CanManageExecutionsOnNgAutomation(context.Context, *types.NgAutomation) bool
	}

	ngAutomationPayload struct {
		*types.NgAutomation

		CanGrant                        bool `json:"canGrant"`
		CanUpdateNgAutomation           bool `json:"canUpdateNgAutomation"`
		CanExportNgAutomation           bool `json:"canExportNgAutomation"`
		CanDeleteNgAutomation           bool `json:"canDeleteNgAutomation"`
		CanUndeleteNgAutomation         bool `json:"canUndeleteNgAutomation"`
		CanExecuteNgAutomation          bool `json:"canExecuteNgAutomation"`
		CanManageNgAutomationExecutions bool `json:"canManageNgAutomationExecutions"`
	}

	ngAutomationSetPayload struct {
		Filter types.NgAutomationFilter `json:"filter"`
		Set    []*ngAutomationPayload   `json:"set"`
	}

	executionSetPayload struct {
		Filter types.NgExecutionFilter      `json:"filter"`
		Set    []*execTypes.ExecutionResult `json:"set"`
	}
)

func (NgAutomation) New() *NgAutomation {
	ctrl := &NgAutomation{}
	ctrl.ngAutomation = service.DefaultNgAutomation
	ctrl.svcModule = cmpService.DefaultModule
	ctrl.scripts = func() cmpAutomation.ScriptTester { return cmpService.DefaultScriptTester }
	ctrl.ac = service.DefaultAccessControl
	return ctrl
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl NgAutomation) makeFilter(ctx context.Context, r *request.NgAutomationList) (types.NgAutomationFilter, error) {
	var (
		err error
		f   = types.NgAutomationFilter{
			AutomationID: r.AutomationID,
			ProjectID:    r.ProjectID,
			Query:        r.Query,
			Labels:       r.Labels,
			Deleted:      filter.State(r.Deleted),
			Disabled:     filter.State(r.Disabled),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Create controller
// already mapped the plain-value params.
func (ctrl NgAutomation) beforeCreate(ctx context.Context, res *types.NgAutomation, r *request.NgAutomationCreate) error {
	// TAQs have no parent namespace to inherit the project from (unlike compose
	// modules), so the owning project is passed explicitly on create.
	res.ProjectID = r.ProjectID
	res.Meta = r.Meta
	res.Scope = r.Scope
	res.Triggers = r.Triggers
	res.Steps = r.Steps
	res.Paths = r.Paths
	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params (and ID/UpdatedAt).
func (ctrl NgAutomation) beforeUpdate(ctx context.Context, res *types.NgAutomation, r *request.NgAutomationUpdate) error {
	res.Meta = r.Meta
	res.Scope = r.Scope
	res.Triggers = r.Triggers
	res.Steps = r.Steps
	res.Paths = r.Paths
	return nil
}

func (ctrl NgAutomation) Test(ctx context.Context, r *request.NgAutomationTest) (interface{}, error) {
	return nil, fmt.Errorf("not implemented")
}

// ScriptTest runs a Script step's source as a dry run. Whoever may build a
// TAQ where the script would run may test it: in a project, its builders;
// outside one, whoever may create TAQs. A script that fails answers with its
// error and logs; bad input and a refusal are errors.
func (ctrl NgAutomation) ScriptTest(ctx context.Context, r *request.NgAutomationScriptTest) (interface{}, error) {
	if !ctrl.ac.CanTestScript(ctx, r.ProjectID) {
		return nil, service.NgAutomationErrNotAllowedToCreate()
	}

	tester := ctrl.scripts()
	if tester == nil {
		return nil, fmt.Errorf("scripts are not available")
	}

	req := cmpAutomation.ScriptTestRequest{
		Source:    r.Source,
		Timeout:   time.Duration(r.Timeout) * time.Second,
		ProjectID: r.ProjectID,
	}

	if r.Timeout > uint(jsenv.ScriptMaxTimeout/time.Second) {
		return nil, errors.InvalidData("timeout is at most %d seconds", int(jsenv.ScriptMaxTimeout/time.Second))
	}

	if len(r.Args) > 0 && string(r.Args) != "null" {
		if err := json.Unmarshal(r.Args, &req.Args); err != nil {
			return nil, errors.InvalidData("args is an object: %v", err)
		}
	}

	if len(r.Records) > 0 && string(r.Records) != "null" {
		var refs map[string]map[string]json.RawMessage
		if err := json.Unmarshal(r.Records, &refs); err != nil {
			return nil, errors.InvalidData("records is an object of { namespaceID, moduleID, recordID }: %v", err)
		}

		req.Records = make(map[string]cmpAutomation.ScriptTestRecord, len(refs))
		for name, ref := range refs {
			var (
				rec cmpAutomation.ScriptTestRecord
				err error
			)

			for key, dst := range map[string]*uint64{"namespaceID": &rec.NamespaceID, "moduleID": &rec.ModuleID, "recordID": &rec.RecordID} {
				if *dst, err = jsonID(ref[key]); err != nil {
					return nil, errors.InvalidData("records.%s.%s: %v", name, key, err)
				}
			}

			req.Records[name] = rec
		}
	}

	return tester.TestScript(ctx, req)
}

// jsonID reads an ID given as a string or a number
func jsonID(raw json.RawMessage) (uint64, error) {
	var aux any

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&aux); err != nil {
		return 0, fmt.Errorf("an ID is required")
	}

	var s string
	switch v := aux.(type) {
	case string:
		s = v
	case json.Number:
		s = v.String()
	default:
		return 0, fmt.Errorf("an ID is a string of digits")
	}

	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("%q is not an ID", s)
	}

	return id, nil
}

func (ctrl NgAutomation) Exec(ctx context.Context, r *request.NgAutomationExec) (interface{}, error) {
	input := r.Input

	if !reflect2.IsNil(input) {
		err := input.ResolveTypes(service.Registry().Type)
		if err != nil {
			return nil, err
		}
	}

	return ctrl.ngAutomation.ExecAndWait(ctx, r.AutomationID, types.NgAutomationExecParams{
		EntryPoint: r.EntryPoint,
		Input:      input,
		Trace:      r.Trace,
	})
}

func (ctrl NgAutomation) Executions(ctx context.Context, r *request.NgAutomationExecutions) (interface{}, error) {
	return ctrl.ngAutomation.GetExecutions(ctx, r.AutomationID)
}

func (ctrl NgAutomation) AllExecutions(ctx context.Context, r *request.NgAutomationAllExecutions) (interface{}, error) {
	var (
		err error
		f   = types.NgExecutionFilter{
			AutomationID: r.AutomationID,
			EventType:    r.EventType,
			ResourceType: r.ResourceType,
			Status:       r.Status,
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}

	f.IncTotal = r.IncTotal

	set, f, err := ctrl.ngAutomation.GetAllExecutions(ctx, f)
	if err != nil {
		return nil, err
	}

	return executionSetPayload{Filter: f, Set: set}, nil
}

func (ctrl NgAutomation) ExecutionTrace(ctx context.Context, r *request.NgAutomationExecutionTrace) (interface{}, error) {
	return ctrl.ngAutomation.GetExecutionTrace(
		ctx,
		r.AutomationID,
		r.ExecutionID,
		// @todo revisions
		0,
	)
}

func (ctrl NgAutomation) StopExecution(ctx context.Context, r *request.NgAutomationStopExecution) (interface{}, error) {
	return api.OK(), ctrl.ngAutomation.StopExecution(ctx, r.AutomationID, r.ExecutionID)
}

func (ctrl NgAutomation) makeFilterPayload(ctx context.Context, set types.NgAutomationSet, f types.NgAutomationFilter, err error) (*ngAutomationSetPayload, error) {
	if err != nil {
		return nil, err
	}

	wfsp := &ngAutomationSetPayload{Filter: f, Set: make([]*ngAutomationPayload, len(set))}

	for i, wf := range set {
		wfsp.Set[i], _ = ctrl.makePayload(ctx, wf, nil)
	}

	return wfsp, nil
}

func (ctrl NgAutomation) makePayload(ctx context.Context, wf *types.NgAutomation, err error) (*ngAutomationPayload, error) {
	if err != nil {
		return nil, err
	}

	return &ngAutomationPayload{
		NgAutomation: wf,

		CanGrant:                ctrl.ac.CanGrant(ctx),
		CanUpdateNgAutomation:   ctrl.ac.CanUpdateNgAutomation(ctx, wf),
		CanExportNgAutomation:   ctrl.ac.CanExportNgAutomation(ctx, wf),
		CanDeleteNgAutomation:   ctrl.ac.CanDeleteNgAutomation(ctx, wf),
		CanUndeleteNgAutomation: ctrl.ac.CanUndeleteNgAutomation(ctx, wf),
		CanExecuteNgAutomation:  ctrl.ac.CanExecuteNgAutomation(ctx, wf),

		CanManageNgAutomationExecutions: ctrl.ac.CanManageExecutionsOnNgAutomation(ctx, wf),
	}, nil
}
