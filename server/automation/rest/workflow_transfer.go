package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	"github.com/crusttech/human/server/automation/rest/request"
	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// Export writes the selected workflows, with their triggers, as a YAML file
func (ctrl Workflow) Export(ctx context.Context, r *request.WorkflowExport) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	var (
		ids   []uint64
		seen  = map[uint64]bool{}
		owned []string
	)
	for _, raw := range r.WorkflowID {
		for _, v := range strings.Split(raw, ",") {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}
			wID, err := strconv.ParseUint(v, 10, 64)
			if err != nil || wID == 0 {
				return nil, errors.InvalidData("invalid workflow ID %q", v)
			}
			if !seen[wID] {
				seen[wID] = true
				ids = append(ids, wID)
			}
		}
	}
	if len(ids) == 0 {
		return nil, service.WorkflowErrExportOfNothing()
	}

	for _, wID := range ids {
		wf, err := ctrl.workflow.FindByID(ctx, wID)
		if err != nil {
			return nil, err
		}
		if wf.DeletedAt != nil {
			return nil, service.WorkflowErrExportOfDeleted(workflowLabel(wf))
		}
		if !ctrl.ac.CanExportWorkflow(ctx, wf) {
			return nil, service.WorkflowErrNotAllowedToExport()
		}
		if wf.ProjectID != 0 {
			owned = append(owned, workflowLabel(wf))
		}
	}
	if len(owned) > 0 {
		return nil, service.WorkflowErrExportOfProjectWorkflows(owned)
	}

	out, err := automationEnvoy.ExportWorkflows(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), ids)
	if err != nil {
		return nil, err
	}

	fn := exportFilename(r.Filename) + ".yaml"
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fn))
		http.ServeContent(w, req, fn, time.Now(), bytes.NewReader(out))
	}, nil
}

// ImportCheck reports what a workflow file holds, matched to this instance
func (ctrl Workflow) ImportCheck(ctx context.Context, r *request.WorkflowImportCheck) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	if !ctrl.ac.CanImportWorkflows(ctx) {
		return nil, service.WorkflowErrNotAllowedToImport()
	}

	nodes, err := decodeWorkflowFile(ctx, r.Upload)
	if err != nil {
		return nil, err
	}

	rv, err := automationEnvoy.ReviewWorkflowImport(ctx, service.DefaultStore, nodes)
	if err != nil {
		return nil, service.WorkflowErrImportOfInvalidFile(err.Error())
	}

	rv.CanCreate = ctrl.ac.CanCreateWorkflow(ctx)
	for i, wf := range rv.Workflows {
		if wf.Existing != nil {
			rv.Workflows[i].CanUpdate = ctrl.canReplaceWorkflow(ctx, wf.Existing)
		}
	}
	return rv, nil
}

// ImportRun imports a workflow file in one transaction
func (ctrl Workflow) ImportRun(ctx context.Context, r *request.WorkflowImportRun) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	if !ctrl.ac.CanImportWorkflows(ctx) {
		return nil, service.WorkflowErrNotAllowedToImport()
	}

	modes := map[string]automationEnvoy.WorkflowMode{}
	if strings.TrimSpace(r.Modes) != "" {
		if err := json.Unmarshal([]byte(r.Modes), &modes); err != nil {
			return nil, errors.InvalidData("modes: expecting a JSON object of workflow handle to update, copy or skip: %s", err.Error())
		}
	}

	nodes, err := decodeWorkflowFile(ctx, r.Upload)
	if err != nil {
		return nil, err
	}

	res, err := automationEnvoy.ImportWorkflows(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), nodes, automationEnvoy.WorkflowImportOptions{
		Modes:           modes,
		AllowUnresolved: r.AllowUnresolved,
		UserID:          auth.GetIdentityFromContext(ctx).Identity(),
		Authorize:       ctrl.authorizeWorkflowImport,
	})
	if err != nil {
		if _, is := err.(*errors.Error); is {
			return nil, err
		}
		if un, is := err.(automationEnvoy.UnresolvedWorkflowsError); is {
			return nil, service.WorkflowErrImportOfUnresolved(un.List())
		}
		return nil, errors.InvalidData("%s", err.Error())
	}

	// the import is saved; a failed reload leaves the next restart to it
	if ctrl.syncWorkflows != nil {
		_ = ctrl.syncWorkflows(ctx, res.WorkflowIDs()...)
	}

	return res, nil
}

// authorizeWorkflowImport refuses an import the caller may not make: creating
// or copying needs the right to create workflows, updating the rights to
// update the workflow and manage its triggers, and a run-as user other than
// the caller the right to impersonate them
func (ctrl Workflow) authorizeWorkflowImport(ctx context.Context, plan []automationEnvoy.PlannedWorkflow) error {
	var (
		create, update, runAs []string
		canCreate             = ctrl.ac.CanCreateWorkflow(ctx)
		caller                = auth.GetIdentityFromContext(ctx).Identity()
	)

	for _, p := range plan {
		label := p.Handle
		if label == "" {
			label = p.Name
		}

		switch p.Action {
		case "skip":
			continue
		case "update":
			if !ctrl.canReplaceWorkflow(ctx, p.Existing) {
				update = append(update, label)
			}
		default:
			if !canCreate {
				create = append(create, label)
			}
		}

		// an update replaces the steps, which takes the same right as
		// making the workflow run as them, as saving it by hand does
		if p.RunAs == 0 || p.RunAs == caller {
			continue
		}
		if !ctrl.ac.CanImpersonateUser(ctx, &sysTypes.User{ID: p.RunAs}) {
			runAs = append(runAs, label)
		}
	}

	switch {
	case len(create) > 0:
		return service.WorkflowErrImportMayNotCreate(create)
	case len(update) > 0:
		return service.WorkflowErrImportMayNotUpdate(update)
	case len(runAs) > 0:
		return service.WorkflowErrImportMayNotSetRunAs(runAs)
	}
	return nil
}

// canReplaceWorkflow tells the caller may update the workflow and its triggers
func (ctrl Workflow) canReplaceWorkflow(ctx context.Context, wf *types.Workflow) bool {
	return ctrl.ac.CanUpdateWorkflow(ctx, wf) && ctrl.ac.CanManageTriggersOnWorkflow(ctx, wf)
}

// decodeWorkflowFile decodes an uploaded workflow file and refuses anything
// that is not one
func decodeWorkflowFile(ctx context.Context, upload *multipart.FileHeader) (nodes envoyx.NodeSet, err error) {
	if upload == nil {
		return nil, service.WorkflowErrImportOfInvalidFile("no file was uploaded")
	}

	f, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	nodes, providers, err := envoyx.Global().Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeIO,
		Params: map[string]any{"reader": f, "mime": "text/yaml"},
	})
	if err != nil {
		return nil, service.WorkflowErrImportOfInvalidFile(err.Error())
	}
	if len(providers) > 0 {
		return nil, service.WorkflowErrImportOfInvalidFile("a workflow file carries workflows and their triggers only")
	}
	if err = automationEnvoy.CheckWorkflowNodes(nodes); err != nil {
		return nil, service.WorkflowErrImportOfInvalidFile(err.Error())
	}
	return nodes, nil
}

func workflowLabel(wf *types.Workflow) string {
	if wf.Handle != "" {
		return wf.Handle
	}
	if wf.Meta != nil && wf.Meta.Name != "" {
		return wf.Meta.Name
	}
	return strconv.FormatUint(wf.ID, 10)
}

// exportFilename keeps the characters a download name may hold
func exportFilename(fn string) string {
	fn = strings.Map(func(r rune) rune {
		switch {
		case r == '"' || r == '\\' || r == '/' || r < 0x20:
			return -1
		}
		return r
	}, strings.TrimSuffix(fn, ".yaml"))
	if fn == "" {
		return "workflows"
	}
	return fn
}
