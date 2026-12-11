package jsenv

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func Test_execStopsAtDefaultTimeout(t *testing.T) {
	var (
		req = require.New(t)
		vm  = New(NewTransformer(LoaderJS, TargetNoop))
	)

	loop, err := vm.RegisterFunction(`while(true){}`)
	req.NoError(err)

	start := time.Now()
	_, err = loop.Exec(context.Background())
	req.EqualError(err, "could not run function: the script ran longer than its 5s timeout and was stopped")
	req.Less(time.Since(start), ScriptDefaultTimeout+2*time.Second)

	// the runtime runs again after an interrupt
	ok, err := vm.RegisterFunction(`return 42`)
	req.NoError(err)

	out, err := ok.Exec(context.Background())
	req.NoError(err)
	req.EqualValues(42, out)
}

func Test_execStopsWhenContextEnds(t *testing.T) {
	var (
		req = require.New(t)
		vm  = New(NewTransformer(LoaderJS, TargetNoop))
	)

	loop, err := vm.RegisterFunction(`while(true){}`)
	req.NoError(err)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err = loop.Exec(ctx)
	req.EqualError(err, "could not run function: the run was cancelled before the script finished")
	req.Less(time.Since(start), 2*time.Second)
}

func Test_registerStopsLoopOutsideFunction(t *testing.T) {
	var (
		req = require.New(t)
		vm  = New(NewTransformer(LoaderJS, TargetNoop))
	)

	start := time.Now()
	_, err := vm.RegisterFunction(`}; while(true){}; function after() {`)
	req.EqualError(err, "the script ran longer than its 5s timeout and was stopped")
	req.Less(time.Since(start), ScriptDefaultTimeout+2*time.Second)
}
