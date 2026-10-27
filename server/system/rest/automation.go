package rest

import (
	"context"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/service/event"
)

type (
	Automation struct {
		ac      automationAccessController
		scripts *service.CorredorScriptService
	}

	// scriptTestPayload is what a test run returned and did; the result is
	// the arguments with what the script returned merged in
	scriptTestPayload struct {
		Result map[string]interface{} `json:"result"`
		Run    *corredor.RunSummary   `json:"run"`
	}

	scriptRunSetPayload struct {
		Filter automationTypes.ScriptRunFilter `json:"filter"`
		Set    automationTypes.ScriptRunSet    `json:"set"`
	}

	automationAccessController interface {
		CanSearchCorredorScripts(context.Context) bool
	}
)

func (Automation) New() *Automation {
	return &Automation{
		ac:      service.DefaultAccessControl,
		scripts: service.DefaultCorredorScript,
	}
}

func (ctrl *Automation) List(ctx context.Context, r *request.AutomationList) (interface{}, error) {
	if !ctrl.ac.CanSearchCorredorScripts(ctx) {
		return nil, errors.Unauthorized("not allowed to search or list Corredor scripts")
	}

	return corredor.GenericListHandler(
		ctx,
		corredor.Service(),
		corredor.Filter{
			ResourceTypePrefixes: r.ResourceTypePrefixes,
			ExcludeInvalid:       r.ExcludeInvalid,
			ResourceTypes:        r.ResourceTypes,
			EventTypes:           r.EventTypes,
			ExcludeServerScripts: r.ExcludeServerScripts,
			ExcludeClientScripts: r.ExcludeClientScripts,
		},
		"system",
	)
}

// The bundle is the client scripts' own source and the trigger runs one, so
// both are for the people this instance knows; listing the catalogue asks for
// more than that, and a script's own security still decides who may run it.
func (ctrl *Automation) Bundle(ctx context.Context, r *request.AutomationBundle) (interface{}, error) {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return nil, errors.Unauthorized("cannot read the Corredor client script bundle")
	}

	return corredor.GenericBundleHandler(
		ctx,
		corredor.Service(),
		r.Bundle,
		r.Type,
		r.Ext,
	)
}

func (ctrl *Automation) TriggerScript(ctx context.Context, r *request.AutomationTriggerScript) (interface{}, error) {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return nil, errors.Unauthorized("cannot run a Corredor script")
	}

	if r.Args == nil {
		// Script results are returned through args
		r.Args = map[string]interface{}{}
	}

	sArgs := corredor.ExtendScriptArgs(event.SystemOnManual(), r.Args)
	if err := corredor.Service().Exec(ctx, r.Script, sArgs); err != nil {
		return nil, err
	}
	return r.Args, nil
}

func (ctrl *Automation) TestScript(ctx context.Context, r *request.AutomationTestScript) (interface{}, error) {
	res, err := ctrl.scripts.Test(ctx, r.Script, r.EventType, r.Args)
	if res == nil || res.Run.Summary() == nil {
		return nil, err
	}

	// a run that failed is still the answer: its logs say why
	return scriptTestPayload{Result: res.Args, Run: res.Run.Summary()}, nil
}

func (ctrl *Automation) Runs(ctx context.Context, r *request.AutomationRuns) (interface{}, error) {
	var (
		err error
		f   = automationTypes.ScriptRunFilter{
			Script:  r.Script,
			Kind:    r.Kind,
			Status:  r.Status,
			TraceID: r.TraceID,
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}
	f.IncTotal = r.IncTotal

	set, f, err := ctrl.scripts.Runs(ctx, f)
	if err != nil {
		return nil, err
	}

	return scriptRunSetPayload{Filter: f, Set: set}, nil
}

func (ctrl *Automation) Run(ctx context.Context, r *request.AutomationRun) (interface{}, error) {
	return ctrl.scripts.Run(ctx, r.RunID)
}
