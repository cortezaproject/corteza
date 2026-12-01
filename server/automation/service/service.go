package service

import (
	"context"
	"github.com/crusttech/human/server/pkg/rbac"
	"time"

	"github.com/crusttech/human/server/automation/automation"
	"github.com/crusttech/human/server/pkg/actionlog"
	runnerSvc "github.com/crusttech/human/server/pkg/automation_exec"
	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/objstore"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	websocketSender interface {
		Send(kind string, payload interface{}, userIDs ...uint64) error
	}

	Config struct {
		ActionLog      options.ActionLogOpt
		ActionlogStore store.Storer
		Workflow       options.WorkflowOpt
		Corredor       options.CorredorOpt
	}

	userService interface {
		FindByAny(ctx context.Context, identifier interface{}) (*sysTypes.User, error)
	}
)

var (
	DefaultObjectStore objstore.Store

	// DefaultStore is an interface to storage backend(s)
	// ng (next-gen) is a temporary prefix
	// so that we can differentiate between it and the file-only store
	DefaultStore store.Storer

	DefaultLogger *zap.Logger

	// DefaultAccessControl Access control checking
	DefaultAccessControl *accessControl

	DefaultActionlog actionlog.Recorder

	DefaultUser     userService
	DefaultWorkflow *workflow
	DefaultTrigger  *trigger
	DefaultSession  *session
	DefaultRun      *run

	DefaultNgAutomation *ngAutomation

	// wrapper around time.Now() that will aid service testing
	now = func() *time.Time {
		c := time.Now().Round(time.Second)
		return &c
	}

	// wrapper around nextID that will aid service testing
	nextID = func() uint64 {
		return id.Next()
	}
)

func Initialize(ctx context.Context, log *zap.Logger, s store.Storer, ws websocketSender, c Config) (err error) {
	var (
	//hcd = healthcheck.Defaults()
	)

	// we're doing conversion to avoid having
	// store interface exposed or generated inside app package
	DefaultStore = s

	DefaultLogger = log.Named("workflow")

	{
		tee := zap.NewNop()
		policy := actionlog.MakeProductionPolicy()

		if !c.ActionLog.Enabled {
			policy = actionlog.MakeDisabledPolicy()
		} else if c.ActionLog.Debug {
			policy = actionlog.MakeDebugPolicy()
			tee = log
		}

		actionlogStore := s
		if c.ActionlogStore != nil {
			actionlogStore = c.ActionlogStore
		}
		DefaultActionlog = actionlog.NewService(actionlogStore, log, tee, policy)
	}

	DefaultAccessControl = AccessControl(s)
	DefaultAccessControl.rbac = rbac.WithUserCeiling(DefaultAccessControl.rbac)

	DefaultSession = Session(DefaultLogger.Named("session"), c.Workflow, ws)
	DefaultRun = Run(s, DefaultAccessControl)
	DefaultWorkflow = Workflow(DefaultLogger.Named("workflow"), c.Corredor, c.Workflow)
	DefaultTrigger = Trigger(DefaultLogger.Named("trigger"), c.Workflow)

	DefaultWorkflow.services.triggers = DefaultTrigger
	registerWeblinks()

	execLog := DefaultLogger.Named("automation-execution")
	failInterruptedNgExecutions(ctx, s, execLog)

	// Populate the runtime for the current (mocked single) scope into the
	// global scope registry. The engine is built with the app-lifetime ctx,
	// not a request ctx: its governor and runtime-manager retain it for
	// background work.
	// TODO(multi-tenancy): build+register a runtime per active tenant/project.
	{
		sc := scope.Scope{}
		eng, err := runnerSvc.AutomationService(ctx,
			execLog.With(
				zap.Uint64("tenantID", sc.TenantID),
				zap.Uint64("projectID", sc.ProjectID),
			),
			manager.Config{MaxConcurrent: 10, MaxDepth: c.Workflow.CallStackSize},
			runnerSvc.WithExecutionSink(recordNgAutomationRun),
			runnerSvc.WithExecutionStore(storeNgExecution(s, execLog)),
		)
		if err != nil {
			return err
		}

		go purgeNgExecutions(ctx, s, execLog)

		rt := scope.NewRuntime(sc)
		scope.Set[executionEngine](rt.Container(), eng)
		scope.Default.Set(rt)
	}

	DefaultNgAutomation = NgAutomation(DefaultLogger.Named("ng-automation"), c.Corredor)

	Registry().AddTypes(
		&expr.Any{},
		&expr.Array{},
		&expr.Boolean{},
		&expr.ID{},
		&expr.Integer{},
		&expr.UnsignedInteger{},
		&expr.Float{},
		&expr.String{},
		&expr.Handle{},
		&expr.DateTime{},
		&expr.Duration{},
		&expr.KV{},
		&expr.KVV{},
		&expr.Reader{},
		&expr.Vars{},
		&expr.HttpRequest{},
		&expr.Bytes{},

		&automation.EmailMessage{},
	)

	automation.HttpRequestHandler(Registry())
	automation.LogHandler(Registry())
	automation.QueueHandler(Registry())
	automation.JsenvHandler(Registry())
	automation.Oauth2Handler(Registry())
	automation.LoopHandler(Registry(), DefaultWorkflow.services.parser)
	automation.NgLoopHandler(ConstructLibrary(), DefaultWorkflow.services.parser)
	automation.NgWorkflowHandler(ConstructLibrary(), DefaultWorkflow)
	automation.NgCorredorHandler(ConstructLibrary(), corredor.Service(), c.Corredor.Enabled)
	automation.CorredorHandler(Registry(), corredor.Service())
	automation.EmailHandler(Registry())
	automation.NgEmailHandler(ConstructLibrary())
	automation.JwtHandler(Registry())
	automation.ApigwBodyHandler(Registry())
	return
}

func Activate(ctx context.Context) (err error) {
	if err = DefaultWorkflow.Load(ctx); err != nil {
		return
	}

	if err = DefaultNgAutomation.Load(ctx); err != nil {
		return
	}

	return
}

func Watchers(ctx context.Context) {
	DefaultSession.Watch(ctx)
	return
}

// Data is stale when new date does not match updatedAt or createdAt (before first update)
func isStale(new *time.Time, updatedAt *time.Time, createdAt time.Time) bool {
	if new == nil {
		// Change to true for stale-data-check
		return false
	}

	if updatedAt != nil {
		return !sameMilli(*new, *updatedAt)
	}

	return !sameMilli(*new, createdAt)
}

// sameMilli compares two stamps to the millisecond: a stored time carries
// microseconds, the stamp a browser echoes back only milliseconds.
func sameMilli(a, b time.Time) bool {
	return a.Truncate(time.Millisecond).Equal(b.Truncate(time.Millisecond))
}

// trim1st removes 1st param and returns only error
func trim1st(_ interface{}, err error) error {
	return err
}
