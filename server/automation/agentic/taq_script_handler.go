package agentic

import (
	"context"
	"fmt"
	"time"

	autoService "github.com/crusttech/human/server/automation/service"
	cmpAutomation "github.com/crusttech/human/server/compose/automation"
	cmpService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/jsenv"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/spf13/cast"
)

// Declaration for this handler is in taq_script_tools.go.

// scriptTest test-runs a Script step's source as a dry run, in the project the
// call is scoped to
func (h *taqHandler) scriptTest(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	projectID := projectlink.From(ctx)
	if !autoService.DefaultAccessControl.CanTestScript(ctx, projectID) {
		return nil, autoService.NgAutomationErrNotAllowedToCreate()
	}

	tester := cmpService.DefaultScriptTester
	if tester == nil {
		return nil, fmt.Errorf("scripts are not available")
	}

	source, err := toolkit.ReqStr(args, "source")
	if err != nil {
		return nil, err
	}

	tr := cmpAutomation.ScriptTestRequest{Source: source, ProjectID: projectID}

	if v, ok := args["timeout"]; ok && v != nil {
		secs := cast.ToInt64(v)
		if secs < 1 || time.Duration(secs)*time.Second > jsenv.ScriptMaxTimeout {
			return nil, errors.InvalidData("timeout is 1 to %d seconds", int(jsenv.ScriptMaxTimeout/time.Second))
		}
		tr.Timeout = time.Duration(secs) * time.Second
	}

	if v, ok := args["args"]; ok && v != nil {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, errors.InvalidData("args is a JSON object")
		}
		tr.Args = m
	}

	if v, ok := args["records"]; ok && v != nil {
		refs, ok := v.(map[string]any)
		if !ok {
			return nil, errors.InvalidData("records is an object of { namespaceID, moduleID, recordID } by argument name")
		}

		tr.Records = make(map[string]cmpAutomation.ScriptTestRecord, len(refs))
		for name, raw := range refs {
			ref, ok := raw.(map[string]any)
			if !ok {
				return nil, errors.InvalidData("records.%s is { namespaceID, moduleID, recordID }", name)
			}

			var rec cmpAutomation.ScriptTestRecord
			for key, dst := range map[string]*uint64{"namespaceID": &rec.NamespaceID, "moduleID": &rec.ModuleID, "recordID": &rec.RecordID} {
				if *dst = cast.ToUint64(ref[key]); *dst == 0 {
					return nil, errors.InvalidData("records.%s.%s is required, as an ID", name, key)
				}
			}

			tr.Records[name] = rec
		}
	}

	res, err := tester.TestScript(ctx, tr)
	if err != nil {
		return nil, toolkit.Errf("script test", err)
	}

	return toolkit.JSONResult(res)
}
