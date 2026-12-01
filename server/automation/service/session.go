package service

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/ctxcache"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/pkg/sentry"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/crusttech/human/server/store"
	"github.com/modern-go/reflect2"
	"go.uber.org/zap"
)

type (
	promptSender interface {
		Send(kind string, payload interface{}, userIDs ...uint64) error
	}

	session struct {
		store        store.Storer
		actionlog    actionlog.Recorder
		ac           sessionAccessController
		opt          options.WorkflowOpt
		log          *zap.Logger
		mux          sync.RWMutex
		pool         map[uint64]*types.Session
		traces       map[uint64]keptTrace
		spawnQueue   chan *spawn
		promptSender promptSender
	}

	// keptTrace is the stacktrace of a finished traced session, held in memory
	// until it expires
	keptTrace struct {
		trace   types.Stacktrace
		expires time.Time
	}

	spawn struct {
		workflowID uint64
		projectID  uint64
		session    chan *wfexec.Session
		graph      *wfexec.Graph
		invoker    auth.Identifiable
		runner     auth.Identifiable
		trace      bool
		callStack  []uint64

		// lookups the run shares with the run that started it
		cache *ctxcache.Cache

		// the action-log trace and parent action the run continues
		traceID  string
		parentID uint64
	}

	sessionAccessController interface {
		CanSearchSessions(context.Context) bool
		CanManageSessionsOnWorkflow(context.Context, *types.Workflow) bool
	}

	WaitFn func(ctx context.Context) (*expr.Vars, uint64, wfexec.SessionStatus, types.Stacktrace, error)
)

const (
	// when the state changes, state-change-handler is called and for non-fatal,
	// non-interactive or non-delay steps (that are much more frequent) we need
	// to limit how often the store is updated with the updated session info
	//
	// We use the size of the stacktrace and for every F (see the value of the constant)
	// we flush the session info to the store.
	sessionStateFlushFrequency = 1000

	// how long a run reuses the namespaces and modules it looked up
	//
	// Record steps look them up for every record they touch; a short expiry
	// keeps long-running and resumed runs close to the changes made meanwhile.
	sessionLookupCacheTTL = 10 * time.Second

	// how long a traced session's stacktrace stays readable after it finishes;
	// it is never stored, so this is the only copy
	traceRetention = 30 * time.Minute

	// how often sessions past their purge time are deleted from the store
	sessionPurgeInterval = time.Hour
)

func Session(log *zap.Logger, opt options.WorkflowOpt, ps promptSender) *session {
	return &session{
		log:          log,
		opt:          opt,
		actionlog:    DefaultActionlog,
		store:        DefaultStore,
		ac:           DefaultAccessControl,
		pool:         make(map[uint64]*types.Session),
		traces:       make(map[uint64]keptTrace),
		spawnQueue:   make(chan *spawn),
		promptSender: ps,
	}
}

func (svc *session) Search(ctx context.Context, filter types.SessionFilter) (rr types.SessionSet, f types.SessionFilter, err error) {
	var (
		sap = &sessionActionProps{filter: &filter}
	)

	err = func() (err error) {
		if !svc.ac.CanSearchSessions(ctx) && !svc.managesSessionsOfAll(ctx, filter.WorkflowID) {
			return SessionErrNotAllowedToSearch()
		}

		// sessions carry their scope and stack traces, which only whoever
		// manages a workflow's sessions reads
		manages := map[uint64]bool{}
		filter.Check = func(ses *types.Session) (bool, error) {
			ok, seen := manages[ses.WorkflowID]
			if !seen {
				wf, err := loadWorkflow(ctx, svc.store, ses.WorkflowID)
				ok = err == nil && svc.ac.CanManageSessionsOnWorkflow(ctx, wf)
				manages[ses.WorkflowID] = ok
			}
			return ok, nil
		}

		if rr, f, err = store.SearchAutomationSessions(ctx, svc.store, filter); err != nil {
			return err
		}

		for _, ses := range rr {
			if trace, ok := svc.tracedStacktrace(ses.ID); ok {
				ses.Stacktrace = trace
			}
		}

		return nil
	}()

	return rr, f, svc.recordAction(ctx, sap, SessionActionSearch, err)
}

func (svc *session) LookupByID(ctx context.Context, sessionID uint64) (res *types.Session, err error) {
	var (
		sap = &sessionActionProps{session: &types.Session{ID: sessionID}}
		wf  *types.Workflow
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if res, err = loadSession(ctx, s, sessionID); err != nil {
			return err
		}

		if wf, err = loadWorkflow(ctx, s, res.WorkflowID); err != nil {
			return err
		}

		if !svc.ac.CanManageSessionsOnWorkflow(ctx, wf) {
			return SessionErrNotAllowedToManage()
		}

		return nil
	})

	if err == nil {
		if trace, ok := svc.tracedStacktrace(sessionID); ok {
			res.Stacktrace = trace
		}
	}

	return res, svc.recordAction(ctx, sap, SessionActionLookup, err)
}

// tracedStacktrace returns the in-memory stacktrace of a traced session, while
// it runs and for traceRetention after it finishes
func (svc *session) tracedStacktrace(sessionID uint64) (types.Stacktrace, bool) {
	svc.mux.RLock()
	defer svc.mux.RUnlock()

	if ses := svc.pool[sessionID]; ses != nil && ses.IsTraced() {
		return ses.Trace(), true
	}

	if kept, ok := svc.traces[sessionID]; ok {
		return kept.trace, true
	}

	return nil, false
}

// managesSessionsOfAll answers whether a search names workflows and the caller
// manages the sessions of every one of them: who builds a project's workflows
// reads their runs without searching everybody's.
func (svc *session) managesSessionsOfAll(ctx context.Context, workflowIDs []string) bool {
	if len(workflowIDs) == 0 {
		return false
	}
	for _, raw := range workflowIDs {
		wfID, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return false
		}
		wf, err := loadWorkflow(ctx, svc.store, wfID)
		if err != nil || !svc.ac.CanManageSessionsOnWorkflow(ctx, wf) {
			return false
		}
	}
	return true
}

func (svc *session) resumeAll(ctx context.Context) error {
	// In theory we could resume active/pending/prompt sessions from persistent store
	// so that they can survive server termination

	// @todo resume active sessions from storage
	//       load all active sessions from store and load them into the pool
	//
	return nil
}

func (svc *session) suspendAll(ctx context.Context) error {
	// In theory we could suspend active/pending/prompt sessions to persistent store
	// so that they can survive server termination

	// @todo suspend active sessions to storage:
	//       stop watcher queue
	//       run gc
	//       stop worker on each session
	//       flush session to store (like we're doing in the status handler
	return nil
}

// PendingPrompts returns all prompts on all sessions owned by current user
func (svc *session) PendingPrompts(ctx context.Context) (pp []*wfexec.PendingPrompt) {
	var (
		i = auth.GetIdentityFromContext(ctx)
	)

	if i == nil {
		return
	}

	svc.mux.RLock()
	defer svc.mux.RUnlock()

	pp = make([]*wfexec.PendingPrompt, 0, len(svc.pool))
	for _, s := range svc.pool {
		pp = append(pp, s.PendingPrompts(i.Identity())...)
	}

	return
}

// Start new workflow session on a specific step with a given identity and scope
//
// # Start is an asynchronous operation
//
// Please note that context passed to the function is NOT the the one that is
// used for the execution of the workflow. See watch function!
//
// It does not check user's permissions to execute workflow(s) so it should be used only when !
func (svc *session) Start(ctx context.Context, g *wfexec.Graph, ssp types.SessionStartParams) (wait WaitFn, _ uint64, err error) {
	var (
		start wfexec.Step
	)

	if g == nil {
		return nil, 0, errors.InvalidData("cannot start workflow, uninitialized graph")
	}

	if len(ssp.CallStack) > svc.opt.CallStackSize {
		return nil, 0, WorkflowErrMaximumCallStackSizeExceeded()
	}

	ssp.CallStack = append(ssp.CallStack, ssp.WorkflowID)

	if ssp.Invoker == nil {
		return nil, 0, errors.InvalidData("cannot start workflow without user")
	}

	if ssp.Runner == nil {
		ssp.Runner = ssp.Invoker
	}

	if ssp.StepID == 0 {
		// starting step is not explicitly set
		// find orphan step
		switch oo := g.Orphans(); len(oo) {
		case 1:
			start = oo[0]
		case 0:
			return nil, 0, errors.InvalidData("could not find starting step")
		default:
			return nil, 0, errors.InvalidData("cannot start workflow session multiple starting steps found")
		}
	} else if start = g.StepByID(ssp.StepID); start == nil {
		return nil, 0, errors.InvalidData("trigger staring step references non-existing step")
	} else if len(g.Parents(g.StepByID(ssp.StepID))) > 0 {
		return nil, 0, errors.InvalidData("cannot start workflow on a step with parents")
	}

	// A workflow started from another run's step (a subworkflow, or a trigger
	// of a record the step saved) shares that run's lookups
	cache := ctxcache.From(ctx)
	if cache == nil {
		cache = ctxcache.New(sessionLookupCacheTTL)
	}

	ses, err := svc.spawn(ctx, g, ssp.WorkflowID, ssp.ProjectID, ssp.Trace, ssp.CallStack, ssp.Runner, ssp.Invoker, cache)
	if err != nil {
		return
	}

	ses.CreatedAt = *now()
	ses.CreatedBy = ssp.Invoker.Identity()
	ses.Status = types.SessionStarted
	ses.Apply(ssp)

	_ = ssp.Input.AssignFieldValue("eventType", expr.Must(expr.NewString(ssp.EventType)))
	_ = ssp.Input.AssignFieldValue("resourceType", expr.Must(expr.NewString(ssp.ResourceType)))
	_ = ssp.Input.AssignFieldValue("invoker", expr.Must(expr.NewAny(ssp.Invoker)))
	_ = ssp.Input.AssignFieldValue("runner", expr.Must(expr.NewAny(ssp.Runner)))

	if err = ses.Exec(ctx, start, ssp.Input); err != nil {
		return
	}

	return func(ctx context.Context) (scope *expr.Vars, sessionID uint64, status wfexec.SessionStatus, stacktrace types.Stacktrace, err error) {
		sessionID = ses.ID
		scope, status, stacktrace, err = ses.WaitResults(ctx)
		return
	}, ses.ID, nil
}

// Resume resumes suspended session/state
//
// Session can only be resumed by knowing session and state ID. Resume is an asynchronous operation
//
// There is minimum access-control deep inside wfexec.Session.Resume function
// that compares identity with state owner
func (svc *session) Resume(sessionID, stateID uint64, i auth.Identifiable, input *expr.Vars) error {
	var (
		ctx = auth.SetIdentityToContext(context.Background(), i)
	)

	svc.mux.RLock()
	defer svc.mux.RUnlock()
	ses := svc.pool[sessionID]
	if ses == nil {
		return errors.NotFound("session not found")
	}

	resPrompt, err := ses.Resume(ctx, stateID, input)
	if err != nil {
		return err
	}

	if err = svc.promptSender.Send("workflowSessionResumed", resPrompt, resPrompt.OwnerId); err != nil {
		svc.log.Error("failed to send prompt resume status to user", zap.Error(err))
	}

	return nil
}

// Terminates session ID
func (svc *session) Cancel(ctx context.Context, sessionID uint64) (err error) {
	svc.mux.RLock()

	var (
		wf  *types.Workflow
		ses = svc.pool[sessionID]
	)

	// unlock right away!
	// when session is canceled, handler pick it up and
	// locks it again
	svc.mux.RUnlock()

	if ses == nil {
		return errors.NotFound("session not found or already canceled")
	}

	if wf, err = loadWorkflow(ctx, svc.store, ses.WorkflowID); err != nil {
		return
	}

	if !svc.ac.CanManageSessionsOnWorkflow(ctx, wf) {
		return SessionErrNotAllowedToManage()
	}

	ses.Cancel()
	return nil
}

// spawns a new session
//
// We need initial context for the session because we want to catch all cancellations or timeouts from there
// and not from any potential HTTP requests or similar temporary context that can prematurely destroy a workflow session
func (svc *session) spawn(ctx context.Context, g *wfexec.Graph, workflowID, projectID uint64, trace bool, callStack []uint64, runner, invoker auth.Identifiable, cache *ctxcache.Cache) (ses *types.Session, err error) {
	s := &spawn{
		workflowID: workflowID,
		projectID:  projectID,
		session:    make(chan *wfexec.Session, 1),
		graph:      g,
		trace:      trace,
		callStack:  callStack,
		invoker:    invoker,
		runner:     runner,
		cache:      cache,
		traceID:    traceOf(ctx),
		parentID:   actionlog.ParentFromContext(ctx),
	}

	// Send new-session request
	svc.spawnQueue <- s

	// blocks until session is set
	ws := <-s.session
	if ws == nil {
		return nil, fmt.Errorf("could not start workflow %d session", workflowID)
	}

	ses = types.NewSession(ws)
	ses.ProjectID = s.projectID
	ses.TraceID = s.traceID
	ses.ParentActionID = s.parentID
	if !svc.opt.StackTraceEnabled {
		ses.DisableStacktrace()
	}

	if svc.opt.StackTraceFull {
		ses.FullStacktrace()
	}

	if trace {
		ses.Traced()
	}

	svc.mux.Lock()
	svc.pool[ses.ID] = ses
	svc.mux.Unlock()
	return ses, nil
}

// Watch looks over session's spawn queue
func (svc *session) Watch(ctx context.Context) {
	gcTicker := time.NewTicker(time.Second)
	lpTicker := time.NewTicker(time.Second * 30)
	purgeTicker := time.NewTicker(sessionPurgeInterval)

	go func() {
		defer sentry.Recover()
		defer gcTicker.Stop()
		defer purgeTicker.Stop()
		defer svc.log.Info("stopped")

		for {
			select {
			case <-ctx.Done():
				return
			case s := <-svc.spawnQueue:
				var ws *wfexec.Session
				svc.survive("spawn", func() { ws = svc.newExecSession(ctx, s) })
				s.session <- ws

			case <-gcTicker.C:
				svc.survive("gc", svc.gc)

			case <-lpTicker.C:
				svc.survive("logPending", svc.logPending)

			case <-purgeTicker.C:
				svc.survive("purge", func() { svc.purge(ctx) })
			}
		}

		// @todo serialize sessions & suspended states
		//svc.suspendAll(ctx)
	}()

	svc.log.Debug("watcher initialized")
}

// Builds the execution session a spawn request asks for
func (svc *session) newExecSession(ctx context.Context, s *spawn) *wfexec.Session {
	var execCtx = context.Background()

	opts := []wfexec.SessionOpt{
		wfexec.SetWorkflowID(s.workflowID),
		wfexec.SetCallStack(s.callStack...),
		wfexec.SetHandler(svc.stateChangeHandler(ctx)),
	}

	if svc.opt.ExecDebug {
		log := svc.log.
			Named("exec").
			With(logger.Uint64("workflowID", s.workflowID)).
			With(logger.Uint64("runnerID", s.runner.Identity())).
			With(logger.Uint64s("runnerRoles", s.runner.Roles()))

		opts = append(
			opts,
			wfexec.SetLogger(log),
			wfexec.SetDumpStacktraceOnPanic(true),
		)
	}

	// Encode runner into execution context
	// runner is used as identity and for access control
	execCtx = auth.SetIdentityToContext(execCtx, s.runner)
	execCtx = projectrun.With(execCtx, s.projectID)
	execCtx = actionlog.WithParent(actionlog.WithTrace(execCtx, s.traceID), s.parentID)
	execCtx = actionlog.RequestOriginToContext(execCtx, actionlog.RequestOrigin_Automation)

	// Encode invoker into execution context
	// invoker is used
	execCtx = context.WithValue(execCtx, workflowInvokerCtxKey{}, s.invoker)
	execCtx = auth.SetInvokerToContext(execCtx, s.invoker)

	if s.cache != nil {
		execCtx = ctxcache.With(execCtx, s.cache)
	}

	return wfexec.NewSession(execCtx, s.graph, opts...)
}

// Runs one watcher task; a panic is logged instead of ending the watcher
func (svc *session) survive(task string, fn func()) {
	defer func() {
		reason := recover()
		if reason == nil {
			return
		}

		sentry.Report(reason)
		svc.log.Error("workflow session watcher task panicked",
			zap.String("task", task),
			zap.Any("panic", reason),
			zap.Stack("stack"),
		)
	}()

	fn()
}

// garbage collection for stale sessions
func (svc *session) gc() {
	svc.mux.Lock()
	defer svc.mux.Unlock()

	for _, s := range svc.pool {
		if s.GC() {
			if s.IsTraced() {
				svc.traces[s.ID] = keptTrace{trace: s.Trace(), expires: now().Add(traceRetention)}
			}

			delete(svc.pool, s.ID)
		}
	}

	for id, kept := range svc.traces {
		if now().After(kept.expires) {
			delete(svc.traces, id)
		}
	}
}

// purge deletes the sessions whose purge time has passed
func (svc *session) purge(ctx context.Context) {
	if err := store.DeleteExpiredAutomationSessions(ctx, svc.store); err != nil {
		svc.log.Error("failed to purge expired sessions", zap.Error(err))
	}
}

// garbage collection for stale sessions
func (svc *session) logPending() {
	svc.mux.RLock()
	defer svc.mux.RUnlock()

	var (
		total                                    = len(svc.pool)
		pending, pending1m, pending1h, pending1d int
	)

	for _, s := range svc.pool {
		switch age := now().Sub(s.CreatedAt); {
		case age > time.Hour*24:
			pending1d++
		case age > time.Hour:
			pending1h++
		case age > time.Minute:
			pending1m++
		default:
			pending++
		}
	}

	if total > 0 {
		svc.log.Info(
			"workflow session garbage collector stats",
			zap.Int("total", total),
			zap.Int("pending", pending),
			zap.Int("pending1m", pending1m),
			zap.Int("pending1h", pending1h),
			zap.Int("pending1d", pending1d),
		)
	}
}

// stateChangeHandler keeps track of session status changes and frequently stores session into db
func (svc *session) stateChangeHandler(ctx context.Context) wfexec.StateChangeHandler {
	return func(status wfexec.SessionStatus, state *wfexec.State, s *wfexec.Session) (err error) {
		svc.mux.Lock()
		defer svc.mux.Unlock()

		// Handle potential state change handler panics and gracefully error out
		defer func() {
			reason := recover()
			if reflect2.IsNil(reason) {
				return
			}

			err = fmt.Errorf("automation/service/session.go#stateChangeHandler panic: %v", reason)
		}()

		ses := svc.pool[s.ID()]
		if ses == nil {
			log := svc.log.With(
				logger.Uint64("sessionID", s.ID()),
				zap.Stringer("status", status),
			)

			log.Warn("could not find session to update")
			return
		}

		ses.FlushCounter++

		// a session is reported as finished once, however often it is told
		wasFinished := ses.CompletedAt != nil

		var (
			// By default, we want to update session when new status is prompted, delayed, completed, canceled or failed
			// But if status is active, we'll flush it every X frames (sessionStateFlushFrequency)
			update = true

			frame *wfexec.Frame
		)

		// Building a frame deep-copies the whole scope, so only do it when the
		// variables are going to be read back: when the session is traced, or
		// when it is settling on a status someone will want explained.
		//
		// ElapsedTime is calculated on append; the oldest frames can be
		// dropped, so the session keeps track of when tracing started.
		if state != nil && svc.opt.StackTraceEnabled {
			if ses.KeepsFrameScope() || status != wfexec.SessionActive {
				frame = state.MakeFrame()
			} else {
				frame = state.MakeLightFrame()
			}

			ses.AppendRuntimeStacktrace(frame)
		}

		switch status {
		case wfexec.SessionPrompted:
			ses.SuspendedAt = now()
			ses.Status = types.SessionPrompted

			// Send the pending prompts to user
			if svc.promptSender != nil {
				for _, pp := range s.UnsentPendingPrompts() {
					// Prevent prompts from being re-sent
					//
					// This here collects all of the pending prompts and (re-)sends them.
					// The problem occurs if you display multiple prompts in parallel --
					// they get duplicated.
					//
					// Patching back-end with this simple fix, but we should probably
					// refactor the logic that handles prompting a bit.
					pp.Original.MarkSent()

					if err := svc.promptSender.Send("workflowSessionPrompt", pp, pp.OwnerId); err != nil {
						svc.log.Error("failed to send prompt to user", zap.Error(err))
					}
				}
			}

		case wfexec.SessionDelayed:
			ses.SuspendedAt = now()
			ses.Status = types.SessionSuspended

		case wfexec.SessionCompleted:
			ses.SuspendedAt = nil
			ses.CompletedAt = now()
			ses.Status = types.SessionCompleted

		case wfexec.SessionFailed:
			ses.SuspendedAt = nil
			ses.CompletedAt = now()
			if state != nil {
				ses.Error = state.Error()
			}
			ses.Status = types.SessionFailed

		case wfexec.SessionCanceled:
			ses.SuspendedAt = nil
			ses.CompletedAt = now()
			ses.Status = types.SessionCanceled

		default:
			// force update every X iterations
			update = ses.FlushCounter >= sessionStateFlushFrequency
			if !update {
				return
			}
		}

		// Reset the counter whenever we flush due to whatever scenario
		ses.FlushCounter = 0
		ses.CopyRuntimeStacktrace()
		if err := store.UpsertAutomationSession(ctx, svc.store, ses); err != nil {
			log := svc.log.With(
				logger.Uint64("sessionID", s.ID()),
				zap.Stringer("status", status),
			)

			log.Error("failed to update session", zap.Error(err))
		}

		if !wasFinished && ses.CompletedAt != nil {
			recordWorkflowRun(ctx, ses)
		}

		return
	}
}

func loadSession(ctx context.Context, s store.Storer, sessionID uint64) (res *types.Session, err error) {
	if sessionID == 0 {
		return nil, SessionErrInvalidID()
	}

	if res, err = store.LookupAutomationSessionByID(ctx, s, sessionID); errors.IsNotFound(err) {
		return nil, SessionErrNotFound()
	}

	return
}

// traceOf is the action-log trace a run continues, a new one when it was
// started outside any (a schedule).
func traceOf(ctx context.Context) string {
	if t := actionlog.TraceFromContext(ctx); t != "" {
		return t
	}
	return actionlog.NewTrace()
}
