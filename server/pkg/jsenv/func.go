package jsenv

import (
	"context"
	"errors"
	"fmt"

	"github.com/dop251/goja"
)

type (
	Fn struct {
		f  goja.Callable
		rt *goja.Runtime
	}
)

// Exec calls the function; it is stopped when ctx ends or after
// ScriptDefaultTimeout, whichever comes first
func (f Fn) Exec(ctx context.Context, i ...goja.Value) (interface{}, error) {
	ret, err := runLimited(ctx, f.rt, func() (goja.Value, error) {
		return f.f(goja.Undefined(), i...)
	})

	if err != nil {
		return nil, fmt.Errorf("could not run function: %s", err)
	}

	return ret.Export(), nil
}

// runLimited runs fn on rt and interrupts it when ctx ends or after
// ScriptDefaultTimeout, the limit a TAQ Script step gets by default. It
// returns only once rt is free of the interrupt again.
func runLimited(ctx context.Context, rt *goja.Runtime, fn func() (goja.Value, error)) (goja.Value, error) {
	runCtx, cancel := context.WithTimeout(ctx, ScriptDefaultTimeout)
	defer cancel()

	fired := make(chan struct{})
	stop := context.AfterFunc(runCtx, func() {
		rt.Interrupt(runCtx.Err())
		close(fired)
	})

	v, err := fn()

	if !stop() {
		<-fired
		rt.ClearInterrupt()
	}

	var interrupted *goja.InterruptedError
	if errors.As(err, &interrupted) {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("the run was cancelled before the script finished")
		}
		return nil, fmt.Errorf("the script ran longer than its %s timeout and was stopped", ScriptDefaultTimeout)
	}

	return v, err
}
