package jsenv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
)

// A script is JavaScript run in a fresh goja runtime: no require, no process,
// no timers, no network and no file system. Its source must define a function
// named exec — `async function exec(args, ctx) { … }`, a plain function, or a
// `const exec = async (args, ctx) => …` — which is called once with the
// arguments and the context the caller builds. Anything else at the top level
// runs once before exec. What exec returns (or its promise settles with) is
// the run's result, exported as JSON-safe values.
//
// The timeout is the only guard: a script's memory is not bounded.

const (
	ScriptDefaultTimeout = 5 * time.Second
	ScriptMaxTimeout     = 30 * time.Second

	// what a run keeps of its logs and result; the numbers Corredor runs keep
	ScriptMaxLogLines   = 500
	ScriptMaxLogLine    = 2 << 10
	ScriptMaxLogBytes   = 64 << 10
	ScriptMaxResultSize = 16 << 10

	scriptFile         = "script.js"
	scriptMaxCallDepth = 2048

	// evaluates to exec, however the source declared it
	scriptEpilogue = "\n;typeof exec === 'function' ? exec : undefined"
)

type (
	// AsyncFunc is a helper a script calls and awaits: its promise fulfils with
	// what the function returns and rejects with the error's message. ctx ends
	// with the run, so a helper's I/O stops at the timeout too.
	AsyncFunc func(ctx context.Context, args []any) (any, error)

	// Script is one run: the source, the args exec receives, and the context
	// object it receives as ctx.
	//
	// Ctx is built into a frozen object: nested maps become nested objects, an
	// AsyncFunc becomes a function returning a promise, anything else is copied
	// in through JSON. ctx.log is added and writes to Log.
	Script struct {
		Source  string
		Args    map[string]any
		Ctx     map[string]any
		Log     *ScriptLog
		Timeout time.Duration
	}

	ScriptOutcome struct {
		Result   any
		Logs     []string
		Err      *ScriptError
		Duration time.Duration
	}

	// ScriptError is a failed run: the JS message, and where in the source it
	// was thrown when that is known (Line 0 otherwise).
	ScriptError struct {
		Message string
		Line    int
		Column  int
	}

	// ScriptLog collects a run's log lines, capped as they come in.
	ScriptLog struct {
		mu    sync.Mutex
		lines []string
		bytes int
		full  bool
	}

	scriptEnv struct {
		rt        *goja.Runtime
		ctx       context.Context
		parse     goja.Callable
		stringify goja.Callable
		freeze    goja.Callable
	}
)

var (
	scriptPosition = regexp.MustCompile(regexp.QuoteMeta(scriptFile) + `:(\d+):(\d+)`)
	syntaxPosition = regexp.MustCompile(`Line (\d+):(\d+) (.*?)(?: \(and \d+ more errors?\))?$`)
)

// ScriptTimeout is the timeout a run gets for d: the default when d is not
// set, never more than the maximum.
func ScriptTimeout(d time.Duration) time.Duration {
	switch {
	case d <= 0:
		return ScriptDefaultTimeout
	case d > ScriptMaxTimeout:
		return ScriptMaxTimeout
	}
	return d
}

func (e *ScriptError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s (line %d:%d)", e.Message, e.Line, e.Column)
	}
	return e.Message
}

func NewScriptLog() *ScriptLog { return &ScriptLog{} }

func (l *ScriptLog) Info(msg string)  { l.add("INFO", msg) }
func (l *ScriptLog) Warn(msg string)  { l.add("WARN", msg) }
func (l *ScriptLog) Error(msg string) { l.add("ERROR", msg) }

// Lines are the lines kept so far
func (l *ScriptLog) Lines() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append(make([]string, 0, len(l.lines)), l.lines...)
}

func (l *ScriptLog) add(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.full {
		return
	}

	if len(l.lines) == ScriptMaxLogLines || l.bytes >= ScriptMaxLogBytes {
		l.lines = append(l.lines, "… further log lines were not kept")
		l.full = true
		return
	}

	line := level + " " + msg
	if len(line) > ScriptMaxLogLine {
		line = line[:ScriptMaxLogLine] + "…"
	}

	l.bytes += len(line)
	l.lines = append(l.lines, line)
}

// RunScript runs s and reports what it returned or why it failed. It never
// returns before the script has stopped.
func RunScript(ctx context.Context, s Script) (out ScriptOutcome) {
	var (
		start   = time.Now()
		log     = s.Log
		timeout = ScriptTimeout(s.Timeout)
	)

	if log == nil {
		log = NewScriptLog()
	}

	defer func() {
		out.Logs = log.Lines()
		out.Duration = time.Since(start)
	}()

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	rt := goja.New()
	rt.SetMaxCallStackSize(scriptMaxCallDepth)

	stop := context.AfterFunc(runCtx, func() { rt.Interrupt(runCtx.Err()) })
	defer stop()

	env, err := newScriptEnv(runCtx, rt)
	if err != nil {
		out.Err = &ScriptError{Message: err.Error()}
		return
	}

	fail := func(err error) {
		out.Err = env.failure(ctx, err, timeout)
	}

	prg, err := goja.Compile(scriptFile, s.Source+scriptEpilogue, false)
	if err != nil {
		out.Err = syntaxError(err, s.Source)
		return
	}

	execV, err := rt.RunProgram(prg)
	if err != nil {
		fail(err)
		return
	}

	exec, ok := goja.AssertFunction(execV)
	if !ok {
		out.Err = &ScriptError{Message: "the script defines no function named exec; write it as async function exec(args, ctx) { … }"}
		return
	}

	args := s.Args
	if args == nil {
		args = map[string]any{}
	}

	argsV, err := env.value(args)
	if err != nil {
		out.Err = &ScriptError{Message: fmt.Sprintf("could not pass the arguments to the script: %v", err)}
		return
	}

	ctxV, err := env.object(s.Ctx)
	if err != nil {
		out.Err = &ScriptError{Message: fmt.Sprintf("could not build the script's context: %v", err)}
		return
	}

	if err = env.addLog(ctxV, log); err != nil {
		out.Err = &ScriptError{Message: err.Error()}
		return
	}

	if _, err = env.freeze(goja.Undefined(), ctxV); err != nil {
		fail(err)
		return
	}

	ret, err := exec(goja.Undefined(), argsV, ctxV)
	if err != nil {
		fail(err)
		return
	}

	if p, ok := ret.Export().(*goja.Promise); ok {
		switch p.State() {
		case goja.PromiseStateRejected:
			out.Err = env.thrown(p.Result())
			return
		case goja.PromiseStatePending:
			if runCtx.Err() != nil {
				fail(runCtx.Err())
			} else {
				out.Err = &ScriptError{Message: "exec returned a promise that never settles; await only the helpers on ctx"}
			}
			return
		}

		ret = p.Result()
	}

	if out.Result, err = env.export(ret); err != nil {
		if se, ok := err.(*ScriptError); ok {
			out.Err = se
		} else {
			fail(err)
		}
	}

	return
}

func newScriptEnv(ctx context.Context, rt *goja.Runtime) (*scriptEnv, error) {
	env := &scriptEnv{rt: rt, ctx: ctx}

	fn := func(obj, name string) (goja.Callable, error) {
		f, ok := goja.AssertFunction(rt.Get(obj).ToObject(rt).Get(name))
		if !ok {
			return nil, fmt.Errorf("the runtime has no %s.%s", obj, name)
		}
		return f, nil
	}

	var err error
	if env.parse, err = fn("JSON", "parse"); err != nil {
		return nil, err
	}
	if env.stringify, err = fn("JSON", "stringify"); err != nil {
		return nil, err
	}

	// freezes an object and everything it holds
	deepFreeze, err := rt.RunString(`(function deepFreeze(o) {
		if (o && typeof o === 'object' && !Object.isFrozen(o)) {
			Object.freeze(o)
			Object.getOwnPropertyNames(o).forEach(function (k) { deepFreeze(o[k]) })
		}
		return o
	})`)
	if err != nil {
		return nil, err
	}

	var ok bool
	if env.freeze, ok = goja.AssertFunction(deepFreeze); !ok {
		return nil, fmt.Errorf("could not build the freezer")
	}

	return env, nil
}

// value copies v into the runtime through JSON, so the script gets plain
// objects and arrays rather than wrapped Go values
func (env *scriptEnv) value(v any) (goja.Value, error) {
	if v == nil {
		return goja.Null(), nil
	}

	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	return env.parse(goja.Undefined(), env.rt.ToValue(string(b)))
}

// object builds the script's context object from m
func (env *scriptEnv) object(m map[string]any) (*goja.Object, error) {
	o := env.rt.NewObject()

	for k, v := range m {
		var (
			jv  goja.Value
			err error
		)

		switch v := v.(type) {
		case AsyncFunc:
			jv = env.rt.ToValue(env.async(v))
		case func(ctx context.Context, args []any) (any, error):
			jv = env.rt.ToValue(env.async(v))
		case map[string]any:
			jv, err = env.object(v)
		default:
			jv, err = env.value(v)
		}

		if err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}

		if err = o.Set(k, jv); err != nil {
			return nil, err
		}
	}

	return o, nil
}

// async wraps fn as a function that returns a settled promise
func (env *scriptEnv) async(fn AsyncFunc) func(goja.FunctionCall) goja.Value {
	return func(call goja.FunctionCall) goja.Value {
		p, resolve, reject := env.rt.NewPromise()

		args := make([]any, len(call.Arguments))
		for i, a := range call.Arguments {
			if a == nil || goja.IsUndefined(a) || goja.IsNull(a) {
				continue
			}
			args[i] = a.Export()
		}

		res, err := env.call(fn, args)
		if err == nil {
			var v goja.Value
			if v, err = env.value(res); err == nil {
				resolve(v)
				return env.rt.ToValue(p)
			}
		}

		reject(env.newError(err.Error()))
		return env.rt.ToValue(p)
	}
}

func (env *scriptEnv) call(fn AsyncFunc, args []any) (res any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()

	return fn(env.ctx, args)
}

func (env *scriptEnv) newError(msg string) goja.Value {
	o, err := env.rt.New(env.rt.Get("Error"), env.rt.ToValue(msg))
	if err != nil {
		return env.rt.ToValue(msg)
	}
	return o
}

// addLog puts ctx.log on o, writing to log
func (env *scriptEnv) addLog(o *goja.Object, log *ScriptLog) error {
	lo := env.rt.NewObject()

	for name, write := range map[string]func(string){"info": log.Info, "warn": log.Warn, "error": log.Error} {
		write := write
		err := lo.Set(name, func(call goja.FunctionCall) goja.Value {
			parts := make([]string, len(call.Arguments))
			for i, a := range call.Arguments {
				parts[i] = env.logPart(a)
			}
			write(strings.Join(parts, " "))
			return goja.Undefined()
		})
		if err != nil {
			return err
		}
	}

	return o.Set("log", lo)
}

func (env *scriptEnv) logPart(v goja.Value) string {
	switch {
	case v == nil || goja.IsUndefined(v):
		return "undefined"
	case goja.IsNull(v):
		return "null"
	}

	if s, ok := v.Export().(string); ok {
		return s
	}

	if o, ok := v.(*goja.Object); ok {
		if _, isFn := goja.AssertFunction(o); !isFn && o.ClassName() != "Error" {
			if js, err := env.stringify(goja.Undefined(), v); err == nil && !goja.IsUndefined(js) {
				return js.String()
			}
		}
	}

	return v.String()
}

// export is the result as JSON-safe values
func (env *scriptEnv) export(v goja.Value) (any, error) {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return nil, nil
	}

	js, err := env.stringify(goja.Undefined(), v)
	if err != nil {
		return nil, err
	}

	if goja.IsUndefined(js) {
		return nil, nil
	}

	raw := js.String()
	if len(raw) > ScriptMaxResultSize {
		return nil, &ScriptError{Message: fmt.Sprintf(
			"the result is %d KB as JSON; a script returns at most %d KB",
			(len(raw)+1023)/1024, ScriptMaxResultSize>>10,
		)}
	}

	var out any
	if err = json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}

	return out, nil
}

// failure is the error a run that stopped with err reports
func (env *scriptEnv) failure(parent context.Context, err error, timeout time.Duration) *ScriptError {
	var (
		interrupted *goja.InterruptedError
		overflow    *goja.StackOverflowError
		exception   *goja.Exception
	)

	switch {
	case errors.As(err, &interrupted) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled):
		se := &ScriptError{Message: fmt.Sprintf("the script ran longer than its %s timeout and was stopped", timeout)}
		if parent.Err() != nil {
			se.Message = "the run was cancelled before the script finished"
		}
		se.Line, se.Column = scriptPos(err.Error())
		return se

	case errors.As(err, &overflow):
		se := &ScriptError{Message: "RangeError: maximum call stack size exceeded"}
		se.Line, se.Column = scriptPos(err.Error())
		return se

	case errors.As(err, &exception):
		se := env.thrown(exception.Value())
		if se.Line == 0 {
			se.Line, se.Column = scriptPos(err.Error())
		}
		return se
	}

	return &ScriptError{Message: err.Error()}
}

// thrown is the error for a value the script threw or rejected with
func (env *scriptEnv) thrown(v goja.Value) *ScriptError {
	if v == nil || goja.IsUndefined(v) {
		return &ScriptError{Message: "the script threw undefined"}
	}

	se := &ScriptError{}

	if o, ok := v.(*goja.Object); ok {
		if st := o.Get("stack"); st != nil && !goja.IsUndefined(st) {
			se.Line, se.Column = scriptPos(st.String())
		}

		if msg := o.Get("message"); msg != nil && !goja.IsUndefined(msg) {
			se.Message = v.String()
			return se
		}

		se.Message = env.logPart(v)
		return se
	}

	se.Message = v.String()
	return se
}

func syntaxError(err error, source string) *ScriptError {
	var (
		cse *goja.CompilerSyntaxError
		se  = &ScriptError{Message: err.Error()}
	)

	if !errors.As(err, &cse) {
		se.Line, se.Column = scriptPos(se.Message)
		return se
	}

	se.Message = "SyntaxError: " + cse.Message
	if m := syntaxPosition.FindStringSubmatch(cse.Message); m != nil {
		se.Line, _ = strconv.Atoi(m[1])
		se.Column, _ = strconv.Atoi(m[2])
		se.Message = "SyntaxError: " + m[3]
	}

	switch {
	case strings.Contains(se.Message, "Illegal return statement"):
		se.Message += "; the source defines async function exec(args, ctx) { … } and returns from it"
	case strings.HasPrefix(strings.TrimSpace(sourceLine(source, se.Line)), "export"):
		se.Message += "; write async function exec(args, ctx) { … } without export"
	}

	return se
}

func sourceLine(source string, line int) string {
	ll := strings.Split(source, "\n")
	if line < 1 || line > len(ll) {
		return ""
	}
	return ll[line-1]
}

// scriptPos is the first source position s names
func scriptPos(s string) (line, col int) {
	m := scriptPosition.FindStringSubmatch(s)
	if m == nil {
		return 0, 0
	}

	line, _ = strconv.Atoi(m[1])
	col, _ = strconv.Atoi(m[2])
	return
}
