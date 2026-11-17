package corredor

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TL;DR: A script that fails a save says which script and event it failed
// on, unless it threw a plain Error or aborted: that message is the script's.
// Example: `throw new Error('Name is required')` refuses the save with exactly
// that; a TypeError reads `script "Probe" failed before a record was created:
// x is undefined`.
func TestScriptTriggerFailure(t *testing.T) {
	var (
		script = &ServerScript{Name: "/server-scripts/probe.js:default", Label: "Probe"}
		args   = &testScriptArgs{resourceType: "compose:record", eventType: "beforeCreate"}
		ctx    = auth.SetIdentityToContext(context.Background(), auth.Authenticated(5))

		saved = func(f fakeScripts) error {
			svc, _ := runService(f)
			return scriptTriggerFailure(script, args, svc.exec(ctx, script.Name, "", args))
		}
	)

	t.Run("a plain Error", func(t *testing.T) {
		err := saved(fakeScripts{err: status.Error(codes.Unknown, "Name is required"), class: "Error"})
		require.EqualError(t, err, "Name is required")
	})

	t.Run("an abort", func(t *testing.T) {
		err := saved(fakeScripts{err: status.Error(codes.Aborted, "Aborted")})
		require.ErrorIs(t, err, ScriptExecAborted)
		require.EqualError(t, err, "aborted")
	})

	t.Run("a TypeError", func(t *testing.T) {
		err := saved(fakeScripts{err: status.Error(codes.Unknown, "x is undefined"), class: "TypeError"})
		require.EqualError(t, err, `script "Probe" failed before a record was created: x is undefined`)
	})

	t.Run("a failed API call", func(t *testing.T) {
		err := saved(fakeScripts{err: status.Error(codes.Unknown, "invalid ID")})
		require.EqualError(t, err, `script "Probe" failed before a record was created: invalid ID`)
	})

	t.Run("a script Corredor does not have", func(t *testing.T) {
		err := saved(fakeScripts{err: status.Error(codes.NotFound, "script not found")})
		require.EqualError(t, err, `script "Probe" failed before a record was created: script not found`)
	})

	t.Run("a script without a label", func(t *testing.T) {
		svc, _ := runService(fakeScripts{err: status.Error(codes.Unknown, "boom")})
		unlabelled := &ServerScript{Name: script.Name}
		err := scriptTriggerFailure(unlabelled, args, svc.exec(ctx, script.Name, "", args))
		require.EqualError(t, err, `script "/server-scripts/probe.js:default" failed before a record was created: boom`)
	})
}
