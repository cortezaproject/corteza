package service

import (
	"context"
	"strconv"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"go.uber.org/zap"
)

type (
	// CorredorScriptService is corredorScript, for the controllers and tools
	// that hold one
	CorredorScriptService = corredorScript

	// corredorScript is the server's side of Corredor scripts: who may list,
	// run and test them, and the history of what they did
	corredorScript struct {
		store store.AutomationScriptRuns
		ac    corredorScriptAccessController
		log   *zap.Logger

		keepFailed    time.Duration
		keepCompleted time.Duration
	}

	corredorScriptAccessController interface {
		CanSearchCorredorScripts(context.Context) bool
		CanTestCorredorScripts(context.Context) bool
	}

	// ScriptRunResult is what a run asked for through the API did
	ScriptRunResult struct {
		Args map[string]interface{} `json:"args"`
		Run  *corredor.RunReport    `json:"-"`
	}
)

const (
	// how often script runs past their purge time are deleted
	scriptRunPurgeInterval = time.Hour

	scriptRunDefaultLimit = 50
	scriptRunMaxLimit     = 500
)

// systemTestEvents are the system-level events a script can be tested with
var systemTestEvents = map[string]func() corredor.ScriptArgs{
	"onManual":    func() corredor.ScriptArgs { return event.SystemOnManual() },
	"onInterval":  func() corredor.ScriptArgs { return event.SystemOnInterval() },
	"onTimestamp": func() corredor.ScriptArgs { return event.SystemOnTimestamp() },
}

func CorredorScript(s store.AutomationScriptRuns, ac corredorScriptAccessController, log *zap.Logger, opt options.CorredorOpt) *corredorScript {
	return &corredorScript{
		store:         s,
		ac:            ac,
		log:           log.Named("corredor-script"),
		keepFailed:    opt.RunKeepFailed,
		keepCompleted: opt.RunKeepCompleted,
	}
}

// CanSearch reports whether the caller may list scripts and read their runs
func (svc *corredorScript) CanSearch(ctx context.Context) error {
	if !svc.ac.CanSearchCorredorScripts(ctx) {
		return errors.Unauthorized("not allowed to search or list Corredor scripts")
	}
	return nil
}

// Exec runs a manual system-level script; the script's own security decides
// who may run it
func (svc *corredorScript) Exec(ctx context.Context, script string, args map[string]interface{}) (*ScriptRunResult, error) {
	if !intAuth.GetIdentityFromContext(ctx).Valid() {
		return nil, errors.Unauthorized("cannot run a Corredor script")
	}

	if args == nil {
		args = map[string]interface{}{}
	}

	ctx, run := corredor.CaptureRun(ctx)
	err := corredor.Service().Exec(ctx, script, corredor.ExtendScriptArgs(event.SystemOnManual(), args))
	return &ScriptRunResult{Args: args, Run: run}, err
}

// Test runs any server script once at system level, with the system event
// eventType (onManual when empty); nothing the script returns is applied
func (svc *corredorScript) Test(ctx context.Context, script, eventType string, args map[string]interface{}) (*ScriptRunResult, error) {
	if eventType == "" {
		eventType = "onManual"
	}

	mk, ok := systemTestEvents[eventType]
	if !ok {
		return nil, errors.InvalidData("a system-level test takes onManual, onInterval or onTimestamp, not %q; test a record script against a record", eventType)
	}

	if args == nil {
		args = map[string]interface{}{}
	}

	ctx, run := corredor.CaptureRun(ctx)
	err := corredor.Service().Test(ctx, script, corredor.ExtendScriptArgs(mk(), args))
	return &ScriptRunResult{Args: args, Run: run}, err
}

// CanTest reports whether the caller may test scripts
func (svc *corredorScript) CanTest(ctx context.Context) error {
	if !svc.ac.CanTestCorredorScripts(ctx) {
		return errors.Unauthorized("not allowed to test Corredor scripts")
	}
	return nil
}

// Runs lists script runs newest first
func (svc *corredorScript) Runs(ctx context.Context, f automationTypes.ScriptRunFilter) (automationTypes.ScriptRunSet, automationTypes.ScriptRunFilter, error) {
	if err := svc.CanSearch(ctx); err != nil {
		return nil, f, err
	}

	if f.Limit == 0 {
		f.Limit = scriptRunDefaultLimit
	}
	f.Limit = min(f.Limit, scriptRunMaxLimit)

	if len(f.Sort) == 0 {
		if err := f.Sort.Set("createdAt DESC"); err != nil {
			return nil, f, err
		}
	}

	return svc.store.SearchAutomationScriptRuns(ctx, f)
}

// Run is one script run, its logs included
func (svc *corredorScript) Run(ctx context.Context, runID uint64) (*automationTypes.ScriptRun, error) {
	if err := svc.CanSearch(ctx); err != nil {
		return nil, err
	}

	r, err := svc.store.LookupAutomationScriptRunByID(ctx, runID)
	if errors.IsNotFound(err) {
		return nil, errors.NotFound("script run %d does not exist or was purged", runID)
	}

	return r, err
}

// Record stores a finished run; a run that cannot be stored is logged and
// does not fail the script
func (svc *corredorScript) Record(ctx context.Context, r *corredor.RunReport) {
	completedAt := r.EndedAt.UTC()

	keep := svc.keepCompleted
	if r.Status == corredor.RunFailed {
		keep = svc.keepFailed
	}

	row := &automationTypes.ScriptRun{
		ID:           r.RunID,
		ProjectID:    projectaccess.InNamespace(actionlog.ProjectFromContext(ctx), r.NamespaceID),
		Script:       r.Script,
		Label:        r.Label,
		Kind:         r.Kind,
		Status:       r.Status,
		EventType:    r.EventType,
		ResourceType: r.ResourceType,
		TraceID:      r.TraceID,
		RunAs:        r.RunAs,
		Logs:         r.Logs,
		Result:       r.Result,
		Error:        r.Error,
		Stack:        r.Stack,
		CreatedBy:    r.InvokedBy,
		CreatedAt:    r.StartedAt.UTC(),
		CompletedAt:  &completedAt,
	}

	if keep > 0 {
		at := row.CreatedAt.Add(keep)
		row.PurgeAt = &at
	}

	// the run outlives a request that is already answered
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	if err := svc.store.CreateAutomationScriptRun(ctx, row); err != nil {
		svc.log.Error("could not store script run",
			zap.String("script", r.Script),
			zap.String("runID", strconv.FormatUint(r.RunID, 10)),
			zap.Error(err),
		)
	}
}

// Watch deletes the runs whose purge time has passed, every
// scriptRunPurgeInterval until ctx is done
func (svc *corredorScript) Watch(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(scriptRunPurgeInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := svc.store.DeleteExpiredAutomationScriptRuns(ctx); err != nil {
					svc.log.Error("could not purge expired script runs", zap.Error(err))
				}
			}
		}
	}()
}
