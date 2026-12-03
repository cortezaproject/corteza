package automation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
)

const wfTransferFile = `
workflow:
  - handle: wf_transfer
    enabled: true
    meta: { name: Transfer }
trigger:
  - workflowID: wf_transfer
    enabled: true
    resourceType: corteza::system
    eventType: onManual
`

type wfTransferReview struct {
	CanCreate bool `json:"canCreate"`
	Workflows []struct {
		Key        string `json:"key"`
		Handle     string `json:"handle"`
		Exists     bool   `json:"exists"`
		WorkflowID string `json:"workflowID"`
		Triggers   int    `json:"triggers"`
		CanUpdate  bool   `json:"canUpdate"`
	} `json:"workflows"`
	Unresolved []map[string]any `json:"unresolved"`
}

type wfTransferResult struct {
	Created []struct{ WorkflowID, Handle string } `json:"created"`
	Updated []struct{ WorkflowID, Handle string } `json:"updated"`
}

func (h helper) clearTransfer() {
	h.clearWorkflows()
	h.noError(store.TruncateAutomationTriggers(context.Background(), service.DefaultStore))
}

// wfTransferPost posts a workflow file to an import endpoint and returns the
// error message the response carries
func (h helper) wfTransferPost(path, file string, form map[string]string, out any) string {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, err := w.CreateFormFile("upload", "workflows.yaml")
	h.noError(err)
	_, err = part.Write([]byte(file))
	h.noError(err)
	for k, v := range form {
		h.noError(w.WriteField(k, v))
	}
	h.noError(w.Close())

	rsp := h.apiInit().
		Post(path).
		Header("Accept", "application/json").
		Body(body.String()).
		ContentType(w.FormDataContentType()).
		Expect(h.t).
		End()
	defer rsp.Response.Body.Close()
	bb, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)

	var aux struct {
		Error    struct{ Message string }
		Response json.RawMessage
	}
	h.noError(json.Unmarshal(bb, &aux))
	if aux.Error.Message == "" && out != nil {
		h.noError(json.Unmarshal(aux.Response, out))
	}
	return aux.Error.Message
}

func (h helper) transferWorkflows() types.WorkflowSet {
	ww, _, err := store.SearchAutomationWorkflows(context.Background(), service.DefaultStore, types.WorkflowFilter{
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	h.noError(err)
	return ww
}

// Reading a workflow does not export it
func TestWorkflowExportNeedsExport(t *testing.T) {
	h := newHelper(t)
	h.clearTransfer()
	helpers.AllowMe(h, types.WorkflowRbacResource(0), "read")

	wf := h.repoMakeWorkflow("", "wf_read_only")

	h.apiInit().
		Get("/workflows/export/out.yaml").
		Query("workflowID", fmt.Sprint(wf.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("workflow.errors.notAllowedToExport")).
		End()

	helpers.AllowMe(h, types.WorkflowRbacResource(0), "export")
	h.apiInit().
		Get("/workflows/export/out.yaml").
		Query("workflowID", fmt.Sprint(wf.ID)).
		Expect(t).
		Status(http.StatusOK).
		End()
}

func TestWorkflowExportRefusesProjectWorkflows(t *testing.T) {
	h := newHelper(t)
	h.clearTransfer()
	helpers.AllowMe(h, types.WorkflowRbacResource(0), "read", "export")

	own := h.repoMakeWorkflow("", "wf_own")
	project := h.createWorkflow(&types.Workflow{Handle: "wf_project", ProjectID: id.Next(), Enabled: true})

	h.apiInit().
		Get("/workflows/export/out.yaml").
		Query("workflowID", fmt.Sprint(own.ID)).
		Query("workflowID", fmt.Sprint(project.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("workflow.errors.exportProjectWorkflows")).
		End()

	rsp := h.apiInit().
		Get("/workflows/export/out.yaml").
		Query("workflowID", fmt.Sprint(own.ID)).
		Expect(t).
		Status(http.StatusOK).
		End()
	defer rsp.Response.Body.Close()
	bb, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)
	h.a.Contains(string(bb), "handle: wf_own")
	h.a.Contains(rsp.Response.Header.Get("Content-Disposition"), `filename="out.yaml"`)

	h.apiInit().
		Get("/workflows/export/out.yaml").
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("workflow.errors.exportNothingSelected")).
		End()
}

func TestWorkflowImportNeedsPermissions(t *testing.T) {
	h := newHelper(t)
	h.clearTransfer()

	// both the check and the run take workflows import first
	h.a.Equal("workflow.errors.notAllowedToImport", h.wfTransferPost("/workflows/import/check", wfTransferFile, nil, nil))
	helpers.AllowMe(h, types.ComponentRbacResource(), "workflow.create")
	h.a.Equal("workflow.errors.notAllowedToImport", h.wfTransferPost("/workflows/import/run", wfTransferFile, nil, nil))
	h.a.Empty(h.transferWorkflows(), "nothing is written")
	helpers.DenyMe(h, types.ComponentRbacResource(), "workflow.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "workflows.import")

	var rv wfTransferReview
	h.a.Empty(h.wfTransferPost("/workflows/import/check", wfTransferFile, nil, &rv))
	h.a.False(rv.CanCreate)
	h.a.Len(rv.Workflows, 1)
	h.a.False(rv.Workflows[0].Exists)
	h.a.Equal(1, rv.Workflows[0].Triggers)
	h.a.Empty(rv.Unresolved)

	msg := h.wfTransferPost("/workflows/import/run", wfTransferFile, nil, nil)
	h.a.Equal("workflow.errors.importNotAllowedToCreate", msg)
	h.a.Empty(h.transferWorkflows(), "nothing is written")

	helpers.AllowMe(h, types.ComponentRbacResource(), "workflow.create")
	var res wfTransferResult
	h.a.Empty(h.wfTransferPost("/workflows/import/run", wfTransferFile, nil, &res))
	h.a.Len(res.Created, 1)
	h.a.Equal("wf_transfer", res.Created[0].Handle)

	h.a.Empty(h.wfTransferPost("/workflows/import/check", wfTransferFile, nil, &rv))
	h.a.True(rv.Workflows[0].Exists)
	h.a.Equal(res.Created[0].WorkflowID, rv.Workflows[0].WorkflowID)
	h.a.False(rv.Workflows[0].CanUpdate)

	before := h.transferWorkflows()[0].UpdatedAt
	msg = h.wfTransferPost("/workflows/import/run", wfTransferFile, nil, nil)
	h.a.Equal("workflow.errors.importNotAllowedToUpdate", msg)
	h.a.Equal(before, h.transferWorkflows()[0].UpdatedAt)

	// a copy only creates
	h.a.Empty(h.wfTransferPost("/workflows/import/run", wfTransferFile, map[string]string{"modes": `{"wf_transfer":"copy"}`}, nil))
	h.a.Len(h.transferWorkflows(), 2)

	helpers.AllowMe(h, types.WorkflowRbacResource(0), "update", "triggers.manage")
	h.a.Empty(h.wfTransferPost("/workflows/import/run", wfTransferFile, nil, &res))
	h.a.Len(res.Updated, 1)
	h.a.Len(h.transferWorkflows(), 2)

	msg = h.wfTransferPost("/workflows/import/run", wfTransferFile, map[string]string{"modes": `{"wf_transfer":"move"}`}, nil)
	h.a.Contains(msg, `unknown import mode "move"`)

	msg = h.wfTransferPost("/workflows/import/check", "namespace:\n  crm: { name: CRM }\n", nil, nil)
	h.a.Equal("workflow.errors.importInvalidFile", msg)
}

// Updating a workflow that runs as somebody else replaces its steps, which
// takes impersonate on them, as saving it by hand does, even when the file
// keeps the same run-as user
func TestWorkflowImportUpdateRunningAsSomebodyElseNeedsImpersonate(t *testing.T) {
	h := newHelper(t)
	h.clearTransfer()
	bot := h.repoMakeRunAsUser()

	h.noError(store.CreateAutomationWorkflow(context.Background(), service.DefaultStore, &types.Workflow{
		ID: id.Next(), Handle: "wf_bot", Enabled: true, RunAs: bot.ID, Meta: &types.WorkflowMeta{Name: "Runs as the bot"},
	}))
	helpers.AllowMe(h, types.ComponentRbacResource(), "workflow.create", "workflows.import")
	helpers.AllowMe(h, types.WorkflowRbacResource(0), "update", "triggers.manage")

	file := fmt.Sprintf("workflow:\n  - handle: wf_bot\n    enabled: true\n    runAs: %s\n    meta: { name: Changed }\n", bot.Email)
	msg := h.wfTransferPost("/workflows/import/run", file, nil, nil)
	h.a.Equal("workflow.errors.importNotAllowedToSetRunAs", msg)
	h.a.Equal("Runs as the bot", h.transferWorkflows()[0].Meta.Name, "nothing is written")

	helpers.AllowMe(h, bot.RbacResource(), "impersonate")
	h.a.Empty(h.wfTransferPost("/workflows/import/run", file, nil, nil))
	h.a.Equal("Changed", h.transferWorkflows()[0].Meta.Name)
}
