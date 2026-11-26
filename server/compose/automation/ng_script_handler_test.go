package automation

import (
	"context"
	"fmt"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/projectrun"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type (
	scriptConstructs struct{ ff []atypes.ConstructFunction }

	scriptNamespaces struct {
		namespaceService
		set types.NamespaceSet
	}

	scriptModules struct {
		moduleService
		set types.ModuleSet
	}

	// scriptRecords keeps every record in memory and counts the writes
	scriptRecords struct {
		recordService
		set      types.RecordSet
		searched []types.RecordFilter
		writes   []string
		denied   error
	}

	scriptNotifications struct{ sent []*systemTypes.Notification }

	scriptUsers struct{ set systemTypes.UserSet }
)

func (c *scriptConstructs) AddFunctions(ff ...atypes.ConstructFunction) { c.ff = append(c.ff, ff...) }
func (c *scriptConstructs) AddTriggers(...atypes.ConstructTrigger)      {}

func (s scriptNamespaces) FindByID(_ context.Context, id uint64) (*types.Namespace, error) {
	for _, n := range s.set {
		if n.ID == id {
			return n, nil
		}
	}
	return nil, fmt.Errorf("namespace not found")
}

func (s scriptNamespaces) FindByHandle(_ context.Context, h string) (*types.Namespace, error) {
	for _, n := range s.set {
		if n.Slug == h {
			return n, nil
		}
	}
	return nil, fmt.Errorf("namespace not found")
}

func (s scriptModules) FindByID(_ context.Context, nsID, id uint64) (*types.Module, error) {
	for _, m := range s.set {
		if m.ID == id && m.NamespaceID == nsID {
			return m, nil
		}
	}
	return nil, fmt.Errorf("module not found")
}

func (s scriptModules) FindByHandle(_ context.Context, nsID uint64, h string) (*types.Module, error) {
	for _, m := range s.set {
		if m.Handle == h && m.NamespaceID == nsID {
			return m, nil
		}
	}
	return nil, fmt.Errorf("module not found")
}

func (s *scriptRecords) Search(_ context.Context, f types.RecordFilter) (types.RecordSet, types.RecordFilter, error) {
	s.searched = append(s.searched, f)
	if s.denied != nil {
		return nil, f, s.denied
	}

	var out types.RecordSet
	for _, r := range s.set {
		if r.ModuleID == f.ModuleID && r.NamespaceID == f.NamespaceID {
			out = append(out, r)
		}
	}
	return out, f, nil
}

func (s *scriptRecords) FindByID(_ context.Context, nsID, modID, id uint64) (*types.Record, *types.RecordValueErrorSet, error) {
	for _, r := range s.set {
		if r.ID == id && r.ModuleID == modID && r.NamespaceID == nsID {
			c := *r
			c.Values = r.Values.Clone()
			return &c, nil, nil
		}
	}
	return nil, nil, fmt.Errorf("record not found")
}

func (s *scriptRecords) Create(_ context.Context, r *types.Record) (*types.Record, *types.RecordValueErrorSet, error) {
	s.writes = append(s.writes, "create")
	r.ID = 999
	return r, nil, nil
}

func (s *scriptRecords) Update(_ context.Context, r *types.Record) (*types.Record, *types.RecordValueErrorSet, error) {
	s.writes = append(s.writes, fmt.Sprintf("update %d", r.ID))
	return r, nil, nil
}

func (s *scriptRecords) DeleteByID(_ context.Context, _, _ uint64, ids ...uint64) error {
	s.writes = append(s.writes, fmt.Sprintf("delete %v", ids))
	return nil
}

func (s *scriptRecords) Validate(context.Context, *types.Record) error { return nil }

func (s *scriptNotifications) Create(_ context.Context, n *systemTypes.Notification) (*systemTypes.Notification, error) {
	s.sent = append(s.sent, n)
	return n, nil
}

func (s scriptUsers) FindByID(_ context.Context, id uint64) (*systemTypes.User, error) {
	for _, u := range s.set {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (s scriptUsers) FindByHandle(_ context.Context, h string) (*systemTypes.User, error) {
	for _, u := range s.set {
		if u.Handle == h {
			return u, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

func (s scriptUsers) FindByEmail(_ context.Context, e string) (*systemTypes.User, error) {
	for _, u := range s.set {
		if u.Email == e {
			return u, nil
		}
	}
	return nil, fmt.Errorf("user not found")
}

type scriptFixture struct {
	h    *ngScriptHandler
	reg  *scriptConstructs
	recs *scriptRecords
	ntf  *scriptNotifications
}

// Two namespaces with a contact module each: crm (outside any project) and
// the project version's acme-rev2 (project 5).
func newScriptFixture() scriptFixture {
	f := scriptFixture{
		reg: &scriptConstructs{},
		recs: &scriptRecords{set: types.RecordSet{
			{ID: 101, NamespaceID: 1, ModuleID: 11, Values: types.RecordValueSet{
				{Name: "name", Value: "Ann"}, {Name: "status", Value: "lead"},
				{Name: "tags", Value: "a", Place: 0}, {Name: "tags", Value: "b", Place: 1},
			}},
			{ID: 201, NamespaceID: 2, ModuleID: 21, Values: types.RecordValueSet{{Name: "name", Value: "Bob"}}},
		}},
		ntf: &scriptNotifications{},
	}

	f.h = NgScriptHandler(
		f.reg,
		scriptNamespaces{set: types.NamespaceSet{
			{ID: 1, Slug: "crm", Name: "CRM"},
			{ID: 2, Slug: "acme-rev2", Name: "Acme", ProjectID: 5},
		}},
		scriptModules{set: types.ModuleSet{
			{ID: 11, NamespaceID: 1, Handle: "contact", Fields: types.ModuleFieldSet{{Name: "name"}, {Name: "status"}, {Name: "tags", Multi: true}}},
			{ID: 21, NamespaceID: 2, Handle: "contact", Fields: types.ModuleFieldSet{{Name: "name"}}},
		}},
		f.recs,
		f.ntf,
		scriptUsers{set: systemTypes.UserSet{{ID: 7, Handle: "ann", Email: "ann@example.com"}}},
		func(_ context.Context, id uint64) (*systemTypes.Project, error) {
			if id != 5 {
				return nil, fmt.Errorf("project not found")
			}
			return &systemTypes.Project{ID: 5, Handle: "acme", Config: systemTypes.ProjectConfig{NamespaceID: 2}}, nil
		},
	)

	return f
}

func (f scriptFixture) step(t *testing.T, ctx context.Context, source string, args map[string]expr.TypedValue) (*expr.Vars, error) {
	t.Helper()
	require.Len(t, f.reg.ff, 1)
	require.Equal(t, "scriptRun", f.reg.ff[0].Ref)

	in := map[string]expr.TypedValue{"source": expr.Must(expr.NewString(source))}
	if args != nil {
		in["args"] = expr.Must(expr.NewVars(args))
	}

	vars, err := expr.NewVars(in)
	require.NoError(t, err)

	return f.reg.ff[0].Handler(ctx, vars)
}

// TL;DR: a script in a project reaches its own version's namespace by module
// handle and nothing else; outside a project each call names the namespace.
func TestScriptNamespaceResolution(t *testing.T) {
	const source = `async function exec(args, ctx) {
  const rows = await ctx.Compose.findRecords('contact', '', args.opts)
  return { ns: ctx.namespace && ctx.namespace.slug, project: ctx.project && ctx.project.handle, names: rows.map(r => r.values.name) }
}`

	t.Run("in a project", func(t *testing.T) {
		f := newScriptFixture()
		ctx := projectrun.With(context.Background(), 5)

		out, err := f.step(t, ctx, source, nil)
		require.NoError(t, err)
		require.Equal(t,
			map[string]any{"ns": "acme-rev2", "project": "acme", "names": []any{"Bob"}},
			untypedDeep(expr.Must(expr.Select(out, "result"))))
		require.Equal(t, uint64(2), f.recs.searched[0].NamespaceID)

		_, err = f.step(t, ctx, source, map[string]expr.TypedValue{
			"opts": expr.Must(expr.NewVars(map[string]any{"namespace": "crm"})),
		})
		require.ErrorContains(t, err, "reaches only the project's namespace (acme-rev2)")
	})

	t.Run("outside a project", func(t *testing.T) {
		f := newScriptFixture()

		_, err := f.step(t, context.Background(), source, nil)
		require.ErrorContains(t, err, "outside a project, name the namespace")

		out, err := f.step(t, context.Background(), source, map[string]expr.TypedValue{
			"opts": expr.Must(expr.NewVars(map[string]any{"namespace": "crm"})),
		})
		require.NoError(t, err)
		require.Equal(t,
			map[string]any{"ns": nil, "project": nil, "names": []any{"Ann"}},
			untypedDeep(expr.Must(expr.Select(out, "result"))))
	})
}

// TL;DR: a refusal from the record service rejects the helper's promise; a
// script may catch it, and uncaught it fails the step with its message.
func TestScriptHelperErrors(t *testing.T) {
	f := newScriptFixture()
	f.recs.denied = fmt.Errorf("not allowed to search records")
	ctx := projectrun.With(context.Background(), 5)

	_, err := f.step(t, ctx, "async function exec(args, ctx) {\n  await ctx.Compose.findRecords('contact')\n}", nil)
	require.ErrorContains(t, err, "Error: not allowed to search records (line 2:")

	out, err := f.step(t, ctx, `async function exec(args, ctx) {
  try { await ctx.Compose.findRecords('contact') } catch (e) { return 'caught: ' + e.message }
}`, nil)
	require.NoError(t, err)
	require.Equal(t, "caught: not allowed to search records", expr.Must(expr.Select(out, "result")).Get())

	_, err = f.step(t, ctx, "async function exec(args, ctx) { await ctx.Compose.findRecords('nope') }", nil)
	require.ErrorContains(t, err, "module nope: module not found")
}

// TL;DR: the result and the log lines are the step's results, and a record
// argument arrives as a plain object.
func TestScriptStepResults(t *testing.T) {
	f := newScriptFixture()
	rec := expr.Must(NewComposeRecord(f.recs.set[0]))

	out, err := f.step(t, context.Background(), `async function exec(args, ctx) {
  ctx.log.info('record', args.record.recordID, args.record.values.tags)
  ctx.log.warn('half way')
  return { count: args.record.values.tags.length, module: args.record.module }
}`, map[string]expr.TypedValue{"record": rec})
	require.NoError(t, err)

	result := expr.Must(expr.Select(out, "result"))
	require.IsType(t, &expr.Vars{}, result)
	require.Equal(t, int64(2), expr.Must(expr.Select(result.(*expr.Vars), "count")).Get())
	require.Equal(t, map[string]any{"count": int64(2), "module": "contact"}, untypedDeep(result))

	logs := expr.Must(expr.Select(out, "logs"))
	require.IsType(t, &expr.Array{}, logs)
	require.Equal(t, []any{`INFO record 101 ["a","b"]`, "WARN half way"}, untypedDeep(logs))
}

func TestScriptStepTimeoutArgument(t *testing.T) {
	f := newScriptFixture()
	in := expr.Must(expr.NewVars(map[string]expr.TypedValue{
		"source":  expr.Must(expr.NewString("function exec() {}")),
		"timeout": expr.Must(expr.NewInteger(31)),
	}))

	_, err := f.reg.ff[0].Handler(context.Background(), in.(*expr.Vars))
	require.ErrorContains(t, err, "timeout is at most 30 seconds")
}

// TL;DR: a test run reads for real but writes nothing: saves, deletes and
// notifications log what they would do and return the record as it would be.
func TestScriptTestIsDryRun(t *testing.T) {
	f := newScriptFixture()

	res, err := f.h.TestScript(context.Background(), ScriptTestRequest{
		Source: `async function exec(args, ctx) {
  const opts = { namespace: 'crm' }
  const r = args.record
  r.values.status = 'customer'
  const saved = await ctx.Compose.saveRecord(r)
  const created = await ctx.Compose.saveRecord({ module: 'contact', namespace: 'crm', values: { name: 'Cid', tags: ['x', 'y'] } })
  await ctx.Compose.deleteRecord(saved)
  await ctx.System.notify('ann', { title: 'Hello' })
  const found = await ctx.Compose.findRecords('contact', '', opts)
  return { saved: saved.values, savedID: saved.recordID, created: created.values, createdID: created.recordID || null, found: found.length }
}`,
		Records: map[string]ScriptTestRecord{"record": {NamespaceID: 1, ModuleID: 11, RecordID: 101}},
	})
	require.NoError(t, err)
	require.Empty(t, res.Error)
	require.True(t, res.DryRun)

	require.Empty(t, f.recs.writes, "a test run writes no record")
	require.Empty(t, f.ntf.sent, "a test run sends no notification")

	require.Equal(t, map[string]any{
		"saved":     map[string]any{"name": "Ann", "status": "customer", "tags": []any{"a", "b"}},
		"savedID":   "101",
		"created":   map[string]any{"name": "Cid", "tags": []any{"x", "y"}},
		"createdID": nil,
		"found":     float64(1),
	}, res.Result)

	require.Equal(t, []string{
		`INFO would save contact record 101: {"name":"Ann","status":"customer","tags":["a","b"]}`,
		`INFO would save a new contact record: {"name":"Cid","tags":["x","y"]}`,
		"INFO would delete contact record 101",
		"INFO would notify ann: Hello",
	}, res.Logs)
}

// TL;DR: outside a test the same calls write.
func TestScriptStepWrites(t *testing.T) {
	f := newScriptFixture()

	_, err := f.step(t, context.Background(), `async function exec(args, ctx) {
  const r = await ctx.Compose.findRecordByID('contact', '101', { namespace: 'crm' })
  r.values.status = 'customer'
  await ctx.Compose.saveRecord(r)
  await ctx.Compose.deleteRecord(r)
  await ctx.System.notify('ann@example.com', { title: 'Hi', link: '/x' })
}`, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"update 101", "delete [101]"}, f.recs.writes)
	require.Len(t, f.ntf.sent, 1)
	require.Equal(t, uint64(7), f.ntf.sent[0].Recipient)
	require.Equal(t, "/x", f.ntf.sent[0].Config.Simple.Link)
	require.Equal(t, systemTypes.NotificationSourceAutomation, f.ntf.sent[0].Source)
}

func TestScriptTestReportsFailureInResult(t *testing.T) {
	f := newScriptFixture()

	res, err := f.h.TestScript(context.Background(), ScriptTestRequest{
		Source: "async function exec(args, ctx) {\n  ctx.log.info('before')\n  throw new Error('nope')\n}",
	})
	require.NoError(t, err)
	require.Equal(t, "Error: nope (line 3:9)", res.Error)
	require.Equal(t, []string{"INFO before"}, res.Logs)

	_, err = f.h.TestScript(context.Background(), ScriptTestRequest{Source: " "})
	require.Error(t, err, "an empty source is bad input")

	_, err = f.h.TestScript(context.Background(), ScriptTestRequest{
		Source:  "function exec() {}",
		Records: map[string]ScriptTestRecord{"record": {NamespaceID: 1, ModuleID: 11, RecordID: 404}},
	})
	require.ErrorContains(t, err, "could not load record 404 for record")
}

// untypedDeep is a typed value with every nested typed value unwrapped
func untypedDeep(v any) any {
	switch v := expr.UntypedValue(v).(type) {
	case map[string]expr.TypedValue:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = untypedDeep(item)
		}
		return out
	case []expr.TypedValue:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = untypedDeep(item)
		}
		return out
	default:
		return v
	}
}

func TestScriptStepFailureCarriesItsLogs(t *testing.T) {
	f := newScriptFixture()

	_, err := f.step(t, context.Background(), `async function exec(args, ctx) {
  ctx.log.info('started')
  ctx.log.warn('about to fail')
  throw new Error('boom')
}`, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "Error: boom")
	require.Contains(t, err.Error(), "it logged:\nINFO started\nWARN about to fail", "a failed step keeps nothing but its error")

	_, err = f.step(t, context.Background(), `async function exec(args, ctx) {
  for (let i = 1; i <= 25; i++) ctx.log.info('line', i)
  throw new Error('late')
}`, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "the last 20 of its 25 log lines")
	require.NotContains(t, err.Error(), "INFO line 5\n")
	require.Contains(t, err.Error(), "INFO line 25")
}

// TL;DR: ctx.randomToken() hands a script a secret from a secure source, 43
// URL-safe characters by default, a different one each call; a size too
// small for a secret is refused.
func TestScriptRandomToken(t *testing.T) {
	f := newScriptFixture()

	res, err := f.h.TestScript(context.Background(), ScriptTestRequest{
		Source: `async function exec(args, ctx) {
  const a = await ctx.randomToken()
  const b = await ctx.randomToken()
  const short = await ctx.randomToken(16)
  return { a, b, short }
}`,
	})
	require.NoError(t, err)
	require.Empty(t, res.Error)

	out := res.Result.(map[string]any)
	require.Regexp(t, `^[A-Za-z0-9_-]{43}$`, out["a"])
	require.NotEqual(t, out["a"], out["b"])
	require.Len(t, out["short"], 22)

	res, err = f.h.TestScript(context.Background(), ScriptTestRequest{
		Source: "async function exec(args, ctx) {\n  return await ctx.randomToken(8)\n}",
	})
	require.NoError(t, err)
	require.Contains(t, res.Error, "16 to 64 bytes")
}
