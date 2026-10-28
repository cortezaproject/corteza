package jsenv

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRunScriptAwaitsHelpers(t *testing.T) {
	var got []any

	out := RunScript(context.Background(), Script{
		Source: `
async function exec(args, ctx) {
  const rows = await ctx.Compose.find('contact', { limit: 2 })
  ctx.log.info('found', rows.length, { first: rows[0].name })
  return { count: rows.length + args.extra, ns: ctx.namespace.slug }
}`,
		Args: map[string]any{"extra": 10},
		Ctx: map[string]any{
			"namespace": map[string]any{"slug": "crm"},
			"Compose": map[string]any{
				"find": AsyncFunc(func(_ context.Context, args []any) (any, error) {
					got = args
					return []any{map[string]any{"name": "Ann"}, map[string]any{"name": "Bob"}}, nil
				}),
			},
		},
	})

	require.Nil(t, out.Err)
	require.Equal(t, map[string]any{"count": float64(12), "ns": "crm"}, out.Result)
	require.Equal(t, []string{`INFO found 2 {"first":"Ann"}`}, out.Logs)
	require.Equal(t, "contact", got[0])
	require.Equal(t, map[string]any{"limit": int64(2)}, got[1])
}

func TestRunScriptHelperErrorRejects(t *testing.T) {
	ctx := map[string]any{
		"deny": AsyncFunc(func(context.Context, []any) (any, error) {
			return nil, fmt.Errorf("not allowed to read records")
		}),
	}

	caught := RunScript(context.Background(), Script{
		Source: `async function exec(args, ctx) {
  try { await ctx.deny() } catch (e) { return 'caught: ' + e.message }
}`,
		Ctx: ctx,
	})
	require.Nil(t, caught.Err)
	require.Equal(t, "caught: not allowed to read records", caught.Result)

	uncaught := RunScript(context.Background(), Script{
		Source: "async function exec(args, ctx) {\n  await ctx.deny()\n}",
		Ctx:    ctx,
	})
	require.NotNil(t, uncaught.Err)
	require.Equal(t, "Error: not allowed to read records", uncaught.Err.Message)
	require.Equal(t, 2, uncaught.Err.Line)
}

func TestRunScriptErrorsCarryPosition(t *testing.T) {
	for _, tc := range []struct {
		name, src, msg string
		line, col      int
	}{
		{"async throw", "async function exec() {\n  const a = 1\n  throw new Error('boom')\n}", "Error: boom", 3, 9},
		{"sync TypeError", "function exec() {\n  null.x\n}", "TypeError: Cannot read property 'x' of undefined", 2, 8},
		{"arrow", "const exec = async () => {\n\n  undefinedThing()\n}", "ReferenceError: undefinedThing is not defined", 3, 17},
		{"syntax", "async function exec(args {\n}", "SyntaxError: Unexpected token {", 1, 26},
		{"top level", "\nthrow new Error('early')\nfunction exec() {}", "Error: early", 2, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := RunScript(context.Background(), Script{Source: tc.src})
			require.NotNil(t, out.Err)
			require.Equal(t, tc.msg, out.Err.Message)
			require.Equal(t, tc.line, out.Err.Line, "line")
			require.Equal(t, tc.col, out.Err.Column, "column")
		})
	}
}

func TestRunScriptNeedsExec(t *testing.T) {
	out := RunScript(context.Background(), Script{Source: "function run() { return 1 }"})
	require.NotNil(t, out.Err)
	require.Contains(t, out.Err.Message, "no function named exec")

	out = RunScript(context.Background(), Script{Source: "return 1"})
	require.NotNil(t, out.Err)
	require.Contains(t, out.Err.Message, "Illegal return statement")
	require.Contains(t, out.Err.Message, "async function exec(args, ctx)")
}

func TestRunScriptTimeout(t *testing.T) {
	for _, src := range []string{
		"function exec() { for (;;) {} }",
		"async function exec(args, ctx) { await ctx.h(); while (true) {} }",
		"for (;;) {}\nfunction exec() {}",
	} {
		t.Run(src, func(t *testing.T) {
			start := time.Now()
			out := RunScript(context.Background(), Script{
				Source:  src,
				Timeout: 100 * time.Millisecond,
				Ctx: map[string]any{
					"h": AsyncFunc(func(context.Context, []any) (any, error) { return 1, nil }),
				},
			})

			require.Less(t, time.Since(start), 2*time.Second)
			require.NotNil(t, out.Err)
			require.Contains(t, out.Err.Message, "ran longer than its 100ms timeout")
		})
	}
}

func TestRunScriptCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)

	out := RunScript(ctx, Script{Source: "function exec() { for (;;) {} }", Timeout: 10 * time.Second})
	require.NotNil(t, out.Err)
	require.Contains(t, out.Err.Message, "cancelled")
	require.Less(t, out.Duration, 5*time.Second)
}

func TestScriptTimeoutBounds(t *testing.T) {
	require.Equal(t, ScriptDefaultTimeout, ScriptTimeout(0))
	require.Equal(t, ScriptMaxTimeout, ScriptTimeout(time.Hour))
	require.Equal(t, time.Second, ScriptTimeout(time.Second))
}

func TestRunScriptLogCaps(t *testing.T) {
	lines := RunScript(context.Background(), Script{
		Source: "function exec(args, ctx) { for (let i = 0; i < 1000; i++) ctx.log.info('line', i) }",
	})
	require.Nil(t, lines.Err)
	require.Len(t, lines.Logs, ScriptMaxLogLines+1)
	require.Equal(t, "INFO line 499", lines.Logs[ScriptMaxLogLines-1])
	require.Equal(t, "… further log lines were not kept", lines.Logs[ScriptMaxLogLines])

	long := RunScript(context.Background(), Script{
		Source: "function exec(args, ctx) { ctx.log.warn('x'.repeat(5000)) }",
	})
	require.Len(t, long.Logs, 1)
	require.Equal(t, ScriptMaxLogLine+len("…"), len(long.Logs[0]))

	bytes := RunScript(context.Background(), Script{
		Source: "function exec(args, ctx) { for (let i = 0; i < 100; i++) ctx.log.error('y'.repeat(2000)) }",
	})
	total := 0
	for _, l := range bytes.Logs {
		total += len(l)
	}
	require.Less(t, len(bytes.Logs), 100)
	require.LessOrEqual(t, total, ScriptMaxLogBytes+ScriptMaxLogLine+64)
	require.Equal(t, "… further log lines were not kept", bytes.Logs[len(bytes.Logs)-1])
}

func TestRunScriptResultCap(t *testing.T) {
	ok := RunScript(context.Background(), Script{Source: "function exec() { return 'a'.repeat(1000) }"})
	require.Nil(t, ok.Err)
	require.Equal(t, strings.Repeat("a", 1000), ok.Result)

	big := RunScript(context.Background(), Script{Source: "function exec() { return { blob: 'a'.repeat(20000) } }"})
	require.NotNil(t, big.Err)
	require.Contains(t, big.Err.Message, "a script returns at most 16 KB")
	require.Nil(t, big.Result)
}

func TestRunScriptResultIsJSONSafe(t *testing.T) {
	out := RunScript(context.Background(), Script{
		Source: "function exec() { return { n: 1.5, d: new Date(0), f: function () {}, u: undefined, a: [1, 'x', null] } }",
	})
	require.Nil(t, out.Err)
	require.Equal(t, map[string]any{
		"n": 1.5,
		"d": "1970-01-01T00:00:00.000Z",
		"a": []any{float64(1), "x", nil},
	}, out.Result)
}

func TestRunScriptSandbox(t *testing.T) {
	out := RunScript(context.Background(), Script{
		Source: `function exec() {
  return ['require', 'process', 'fetch', 'XMLHttpRequest', 'setTimeout', 'setInterval', 'module', 'console']
    .filter(function (n) { return typeof globalThis[n] !== 'undefined' })
}`,
	})
	require.Nil(t, out.Err)
	require.Equal(t, []any{}, out.Result)
}

func TestRunScriptContextIsReadOnly(t *testing.T) {
	out := RunScript(context.Background(), Script{
		Source: `function exec(args, ctx) {
  ctx.namespace.slug = 'other'
  ctx.namespace = null
  ctx.log = null
  args.mine = true
  return [ctx.namespace.slug, typeof ctx.log.info, args.mine]
}`,
		Ctx: map[string]any{"namespace": map[string]any{"slug": "crm"}},
	})
	require.Nil(t, out.Err)
	require.Equal(t, []any{"crm", "function", true}, out.Result)
}

func TestRunScriptNeverSettles(t *testing.T) {
	out := RunScript(context.Background(), Script{Source: "async function exec() { await new Promise(function () {}) }"})
	require.NotNil(t, out.Err)
	require.Contains(t, out.Err.Message, "never settles")
}
