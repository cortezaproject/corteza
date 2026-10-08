package agentic

import (
	"context"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The golden file the console's permissions.test.js reads too: the same
// operations per capability, and the same toggle plans and states for the same
// held operations, in both implementations.
const permissionVerbsGolden = "testdata/project_permission_verbs.json"

// Placeholder IDs: namespace 1, module 2, page 3, agent 4, chatbot 5, TAQ 6,
// workflow 7, custom app 8, entry application 9, field 10.
func goldenVerbs() map[string]permVerbs {
	return map[string]permVerbs{
		"app":             appVerbs("1", "9"),
		"appWithoutEntry": appVerbs("1", ""),
		"module":          recordVerbs("1", "2"),
		"field":           fieldVerbs("1", "2", "10"),
		"page":            pageVerbs("1", "3"),
		"agent":           agentVerbs("4"),
		"chatbot":         chatbotVerbs("5"),
		"taq":             taqVerbs("6"),
		"workflow":        workflowVerbs("7"),
		"application":     customAppVerbs("8"),
	}
}

type (
	goldenPlanCase struct {
		Kind   string     `json:"kind"`
		Verb   string     `json:"verb"`
		Allow  bool       `json:"allow"`
		Scope  string     `json:"scope,omitempty"`
		Held   []string   `json:"held"`
		Denied []string   `json:"denied,omitempty"`
		Plan   []permRule `json:"plan"`
	}

	goldenStateCase struct {
		Kind   string   `json:"kind"`
		Verb   string   `json:"verb"`
		Held   []string `json:"held"`
		Denied []string `json:"denied,omitempty"`
		State  string   `json:"state"`
		Scope  string   `json:"scope,omitempty"`
	}

	goldenDoc struct {
		Verbs  map[string]map[string]permVerb `json:"verbs"`
		Plans  []goldenPlanCase               `json:"plans"`
		States []goldenStateCase              `json:"states"`
		// The owner role condition of role 42; the console writes it too.
		OwnerRoleExpr string `json:"ownerRoleExpr"`
	}
)

// opKey is "resource|op", prefixed "own:" for the owner role's.
func opKey(o permOp) string {
	k := o.Resource + "|" + o.Op
	if o.Own {
		k = "own:" + k
	}
	return k
}

// heldAccess answers allow for the keys held, deny for the keys denied and
// inherit for everything else.
func heldAccess(held []string, denied ...string) accessOf {
	set := map[string]string{}
	for _, h := range held {
		set[h] = permAllow
	}
	for _, d := range denied {
		set[d] = permDeny
	}
	return func(o permOp) (string, bool) {
		if s, ok := set[opKey(o)]; ok {
			return s, true
		}
		return permInherit, true
	}
}

func keys(ops ...permOp) []string {
	out := make([]string, 0, len(ops))
	for _, o := range ops {
		out = append(out, opKey(o))
	}
	return out
}

func buildGolden() goldenDoc {
	vv := goldenVerbs()
	doc := goldenDoc{Verbs: map[string]map[string]permVerb{}}
	for k, v := range vv {
		doc.Verbs[k] = v.verbs
	}

	mod := vv["module"]
	create := mod.verbs["create"]
	edit := mod.verbs["edit"]
	view := mod.verbs["view"]

	field := vv["field"]
	viewOwn := opsFor(view, scopeOwn)
	editOwn := opsFor(edit, scopeOwn)

	plans := []goldenPlanCase{
		{Kind: "module", Verb: "create", Allow: true},
		{Kind: "module", Verb: "edit", Allow: false, Held: keys(append(append(edit.Ops, edit.Needs...), create.Ops...)...)},
		{Kind: "module", Verb: "edit", Allow: false, Held: keys(append(edit.Ops, edit.Needs...)...)},
		{Kind: "module", Verb: "view", Allow: false, Held: keys(view.Ops...)},
		{Kind: "module", Verb: "view", Allow: true, Scope: scopeOwn},
		{Kind: "module", Verb: "view", Allow: true, Scope: scopeAll, Held: keys(viewOwn...)},
		{Kind: "module", Verb: "view", Allow: false, Held: keys(viewOwn...)},
		{Kind: "module", Verb: "view", Allow: false, Held: keys(append(viewOwn, append(editOwn, edit.Needs...)...)...)},
		{Kind: "module", Verb: "delete", Allow: true, Scope: scopeOwn},
		{Kind: "field", Verb: "view", Allow: false},
		{Kind: "field", Verb: "edit", Allow: true, Denied: keys(field.verbs["edit"].Ops...)},
		{Kind: "app", Verb: "open", Allow: true},
		{Kind: "page", Verb: "view", Allow: false, Held: keys(vv["page"].verbs["view"].Ops...)},
	}
	for i, c := range plans {
		plans[i].Plan = togglePlan(vv[c.Kind], c.Verb, c.Allow, heldAccess(c.Held, c.Denied...), c.Scope)
		if plans[i].Held == nil {
			plans[i].Held = []string{}
		}
	}

	states := []goldenStateCase{
		{Kind: "module", Verb: "create", Held: keys(create.Ops...)},
		{Kind: "module", Verb: "create", Held: keys(append(create.Ops, create.Needs...)...)},
		{Kind: "module", Verb: "view", Held: keys(view.Ops[:2]...)},
		{Kind: "module", Verb: "view", Held: []string{}},
		{Kind: "module", Verb: "view", Held: keys(viewOwn...)},
		{Kind: "module", Verb: "view", Held: keys(append(viewOwn, view.Ops...)...)},
		{Kind: "module", Verb: "view", Held: keys(viewOwn[2])},
		{Kind: "module", Verb: "edit", Held: keys(editOwn...)},
		{Kind: "field", Verb: "view", Held: []string{}},
		{Kind: "field", Verb: "view", Held: keys(field.verbs["view"].Ops...)},
		{Kind: "field", Verb: "view", Held: []string{}, Denied: keys(field.verbs["view"].Ops...)},
		{Kind: "chatbot", Verb: "answer", Held: keys(vv["chatbot"].verbs["answer"].Ops...)},
	}
	for i, c := range states {
		access := heldAccess(c.Held, c.Denied...)
		states[i].State = verbState(vv[c.Kind].verbs[c.Verb], access)
		states[i].Scope = verbScope(vv[c.Kind].verbs[c.Verb], access)
	}

	doc.Plans, doc.States = plans, states
	doc.OwnerRoleExpr = sysService.OwnerRoleExpr(42)
	return doc
}

// TL;DR: the Go capability table and toggle plan agree with the console's.
// Regenerate with HUMAN_UPDATE_GOLDEN=1 after changing either side, then run
// the console's permissions.test.js against the same file.
func TestProjectPermissionVerbsMatchTheConsole(t *testing.T) {
	got, err := json.MarshalIndent(buildGolden(), "", "  ")
	require.NoError(t, err)
	got = append(got, '\n')

	if os.Getenv("HUMAN_UPDATE_GOLDEN") != "" {
		require.NoError(t, os.MkdirAll(filepath.Dir(permissionVerbsGolden), 0o755))
		require.NoError(t, os.WriteFile(permissionVerbsGolden, got, 0o644))
	}

	want, err := os.ReadFile(permissionVerbsGolden)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(got))
}

func TestTogglePlan(t *testing.T) {
	mod := recordVerbs("1", "2")
	writeValues := mod.verbs["create"].Needs[0]

	t.Run("allowing writes ops and needs as allow", func(t *testing.T) {
		plan := togglePlan(mod, "create", true, heldAccess(nil), "")
		require.Len(t, plan, 2)
		for _, r := range plan {
			assert.Equal(t, permAllow, r.Access)
		}
	})

	t.Run("revoking writes inherit, never deny", func(t *testing.T) {
		plan := togglePlan(mod, "view", false, heldAccess(nil), "")
		require.NotEmpty(t, plan)
		for _, r := range plan {
			assert.Equal(t, permInherit, r.Access)
		}
	})

	t.Run("a need another held capability uses is kept", func(t *testing.T) {
		held := keys(append(mod.verbs["create"].Ops, writeValues)...)
		plan := togglePlan(mod, "edit", false, heldAccess(held), "")
		for _, r := range plan {
			assert.NotEqual(t, writeValues.Resource+"|"+writeValues.Op, r.Resource+"|"+r.Operation)
		}

		plan = togglePlan(mod, "edit", false, heldAccess(nil), "")
		assert.Contains(t, plan, permRule{Resource: writeValues.Resource, Operation: writeValues.Op, Access: permInherit})
	})
}

func TestVerbState(t *testing.T) {
	mod := recordVerbs("1", "2")
	unknown := func(permOp) (string, bool) { return "", false }

	assert.Equal(t, permUnknown, verbState(mod.verbs["view"], unknown))
	assert.Equal(t, permDeny, verbState(mod.verbs["view"], heldAccess(nil)))
	assert.Equal(t, permPartial, verbState(mod.verbs["create"], heldAccess(keys(mod.verbs["create"].Ops...))))
	assert.Equal(t, permAllow, verbState(mod.verbs["delete"], heldAccess(keys(mod.verbs["delete"].Ops...))))
	assert.Equal(t, permDeny, verbState(mod.verbs["delete"], func(permOp) (string, bool) { return permDeny, true }),
		"a deny rule is not held")
}

// TL;DR: a toggle may name only the version's namespace, the resources its row
// resolved inside the version, and the two globals app → open takes.
func TestPlanInVersion(t *testing.T) {
	app := appRowFor(1, "9")
	require.NoError(t, planInVersion(togglePlan(app.verbs, "open", true, heldAccess(nil), ""), 1, app))

	t.Run("another namespace is refused", func(t *testing.T) {
		row := &permRow{Kind: "module", verbs: recordVerbs("2", "5")}
		err := planInVersion(togglePlan(row.verbs, "view", true, heldAccess(nil), ""), 1, row)
		require.ErrorContains(t, err, "outside the project version")
	})

	t.Run("only the entry application's read and access are global", func(t *testing.T) {
		err := planInVersion([]permRule{{Resource: "corteza::system:application/10", Operation: "read", Access: permAllow}}, 1, app)
		require.ErrorContains(t, err, "application/10")

		err = planInVersion([]permRule{{Resource: "corteza::system:application/9", Operation: "update", Access: permAllow}}, 1, app)
		require.ErrorContains(t, err, "update on corteza::system:application/9")

		err = planInVersion([]permRule{{Resource: "corteza::compose/", Operation: "namespace.create", Access: permAllow}}, 1, app)
		require.ErrorContains(t, err, "namespace.create")
	})

	t.Run("an owned resource is in; another of the same kind is not", func(t *testing.T) {
		row := ownedRow("agent", "4", "a", agentVerbs("4"))
		require.NoError(t, planInVersion(togglePlan(row.verbs, "use", true, heldAccess(nil), ""), 1, row))

		err := planInVersion([]permRule{{Resource: "corteza::system:agent/5", Operation: "read", Access: permAllow}}, 1, row)
		require.ErrorContains(t, err, "agent/5")
	})

	t.Run("a project with no namespace owns no compose resource", func(t *testing.T) {
		row := &permRow{Kind: "module", verbs: recordVerbs("0", "5")}
		require.Error(t, planInVersion(togglePlan(row.verbs, "view", true, heldAccess(nil), ""), 0, row))
	})
}

// permissionFakes stubs the version's end-user roles, one module row, RBAC
// and the writes.
type permissionFakes struct {
	held    map[string]bool // caller holds
	access  map[permOp]string
	written [][]permRule
	// the owner role: its ID once made, its rules, and the roles written to
	ownerID   uint64
	ownAccess map[permOp]string
	writtenTo []uint64
}

const fakeOwnerRoleID = 900

func withPermissionFakes(t *testing.T) *permissionFakes {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft, Config: sysTypes.ProjectConfig{NamespaceID: 77}},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Config: sysTypes.ProjectConfig{NamespaceID: 78}},
	)
	withEndUserRoles(t, map[uint64]sysTypes.RoleSet{
		draftProjectID: {{ID: 501, ProjectID: draftProjectID, Name: "Agent", Handle: "proj_1_agent"}},
	}, nil)

	f := &permissionFakes{held: map[string]bool{}, access: map[permOp]string{}, ownAccess: map[permOp]string{}}
	orig := projectPermissions
	t.Cleanup(func() { projectPermissions = orig })

	projectPermissions.row = func(_ context.Context, p *sysTypes.Project, arg permResourceArg) (*permRow, error) {
		ns := idStr(p.Config.NamespaceID)
		if arg.Kind == "field" {
			require.Equal(t, "ticket", arg.Module)
			return &permRow{Kind: "field", ID: "10", Module: "2", Name: arg.Ref, verbs: fieldVerbs(ns, "2", "10")}, nil
		}
		require.Equal(t, "module", arg.Kind)
		return &permRow{Kind: "module", ID: "2", Name: arg.Ref, verbs: recordVerbs(ns, "2")}, nil
	}
	projectPermissions.owner = func(_ context.Context, roleID uint64, ensure bool) (uint64, error) {
		if roleID != 501 {
			return 0, nil
		}
		if ensure {
			f.ownerID = fakeOwnerRoleID
		}
		return f.ownerID, nil
	}
	projectPermissions.rules = func(roleID uint64) map[permOp]string {
		require.Equal(t, uint64(fakeOwnerRoleID), roleID)
		return f.ownAccess
	}
	projectPermissions.rows = func(_ context.Context, p *sysTypes.Project, _ string) ([]*permRow, error) {
		return []*permRow{{Kind: "module", ID: "2", Name: "Ticket", verbs: recordVerbs(idStr(p.Config.NamespaceID), "2")}}, nil
	}
	projectPermissions.trace = func(_ context.Context, _ uint64, resources []string) (map[permOp]string, []string) {
		out := map[permOp]string{}
		for _, r := range resources {
			for _, op := range []string{"read", "records.search", "record.create", "update", "delete", "record.value.read", "record.value.update"} {
				o := permOp{Resource: r, Op: op}
				if s, ok := f.access[o]; ok {
					out[o] = s
				} else {
					out[o] = permInherit
				}
			}
		}
		return out, nil
	}
	projectPermissions.holds = func(_ context.Context, resource, op string) bool {
		return !f.held["!"+resource+"|"+op]
	}
	projectPermissions.write = func(_ context.Context, roleID uint64, rules []permRule) error {
		f.written = append(f.written, rules)
		f.writtenTo = append(f.writtenTo, roleID)
		into := f.access
		if roleID == fakeOwnerRoleID {
			into = f.ownAccess
		}
		for _, r := range rules {
			into[permOp{Resource: r.Resource, Op: r.Operation}] = r.Access
		}
		return nil
	}
	return f
}

func setArgs(project uint64, role string) map[string]any {
	return map[string]any{
		"projectID": pid(project), "role": role, "verb": "view",
		"resource": `{"kind":"module","ref":"ticket"}`,
	}
}

// permTool is the allow or the revoke tool.
func permTool(allow bool) string {
	if allow {
		return "system_project_permission_allow"
	}
	return "system_project_permission_revoke"
}

func TestProjectPermissionAllowAndRevoke(t *testing.T) {
	reg := projectTools(t)

	t.Run("allow writes the capability and reports its state", func(t *testing.T) {
		f := withPermissionFakes(t)
		out, err := reg.call(t, permTool(true), setArgs(draftProjectID, "Agent"))
		require.NoError(t, err)
		require.Len(t, f.written, 1)
		assert.Len(t, f.written[0], 4)
		assert.Equal(t, "allow", out["resource"].(map[string]any)["verbs"].(map[string]any)["view"])
	})

	t.Run("revoke removes the rules as inherit", func(t *testing.T) {
		f := withPermissionFakes(t)
		_, err := reg.call(t, permTool(true), setArgs(draftProjectID, "Agent"))
		require.NoError(t, err)
		out, err := reg.call(t, permTool(false), setArgs(draftProjectID, "Agent"))
		require.NoError(t, err)
		require.Len(t, f.written, 2)
		for _, r := range f.written[1] {
			assert.Equal(t, permInherit, r.Access)
		}
		assert.Equal(t, "deny", out["resource"].(map[string]any)["verbs"].(map[string]any)["view"])
	})

	t.Run("a non-draft version is refused", func(t *testing.T) {
		f := withPermissionFakes(t)
		_, err := reg.call(t, permTool(true), setArgs(activeProjectID, "Agent"))
		require.ErrorContains(t, err, "not a draft")
		assert.Empty(t, f.written)
	})

	t.Run("a role that is not an end-user role of the version is refused", func(t *testing.T) {
		f := withPermissionFakes(t)
		_, err := reg.call(t, permTool(true), setArgs(draftProjectID, "Administrators"))
		require.ErrorContains(t, err, "is not an end-user role of project")
		_, err = reg.call(t, permTool(true), setArgs(draftProjectID, "999"))
		require.Error(t, err)
		assert.Empty(t, f.written)
	})

	// Example: a resource copied from system_project_permission_lookup carries
	// "id", and the allow refused it for want of "ref".
	t.Run("takes the id the lookup lists as the ref", func(t *testing.T) {
		withPermissionFakes(t)
		fakeRow, got := projectPermissions.row, ""
		projectPermissions.row = func(ctx context.Context, p *sysTypes.Project, arg permResourceArg) (*permRow, error) {
			got = arg.Ref
			return fakeRow(ctx, p, arg)
		}
		args := setArgs(draftProjectID, "Agent")
		args["resource"] = `{"kind":"module","id":"ticket"}`
		_, err := reg.call(t, permTool(true), args)
		require.NoError(t, err)
		assert.Equal(t, "ticket", got)
	})

	t.Run("only what the caller holds can be allowed", func(t *testing.T) {
		f := withPermissionFakes(t)
		f.held["!corteza::compose:record/77/2/*|read"] = true
		_, err := reg.call(t, permTool(true), setArgs(draftProjectID, "Agent"))
		require.ErrorContains(t, err, `you do not hold "read" on corteza::compose:record/77/2/*`)
		var coded interface{ ToolErrorCode() string }
		require.ErrorAs(t, err, &coded)
		require.Equal(t, toolkit.CodeForbidden, coded.ToolErrorCode(), "a refusal over the caller's own rights is forbidden")
		assert.Empty(t, f.written, "nothing is written when one rule is refused")
	})

	t.Run("scope own puts the scoped op on the owner role", func(t *testing.T) {
		f := withPermissionFakes(t)
		args := setArgs(draftProjectID, "Agent")
		args["scope"] = "own"
		out, err := reg.call(t, permTool(true), args)
		require.NoError(t, err)

		require.Equal(t, []uint64{fakeOwnerRoleID, 501}, f.writtenTo)
		assert.Equal(t, []permRule{{Resource: "corteza::compose:record/77/2/*", Operation: "read", Access: permAllow, Own: true}}, f.written[0])
		assert.Contains(t, f.written[1], permRule{Resource: "corteza::compose:record/77/2/*", Operation: "read", Access: permInherit})
		res := out["resource"].(map[string]any)
		assert.Equal(t, "allow", res["verbs"].(map[string]any)["view"])
		assert.Equal(t, "own", res["scopes"].(map[string]any)["view"])

		// Back to every record: the owner role's rule goes.
		args["scope"] = "all"
		out, err = reg.call(t, permTool(true), args)
		require.NoError(t, err)
		assert.Equal(t, permInherit, f.ownAccess[permOp{Resource: "corteza::compose:record/77/2/*", Op: "read"}])
		assert.Equal(t, "all", out["resource"].(map[string]any)["scopes"].(map[string]any)["view"])
	})

	t.Run("a revoke with no owner role makes none", func(t *testing.T) {
		f := withPermissionFakes(t)
		_, err := reg.call(t, permTool(false), setArgs(draftProjectID, "Agent"))
		require.NoError(t, err)
		assert.Zero(t, f.ownerID)
		assert.Equal(t, []uint64{501}, f.writtenTo)
	})

	t.Run("scope own is refused where it means nothing", func(t *testing.T) {
		f := withPermissionFakes(t)
		args := setArgs(draftProjectID, "Agent")
		args["scope"], args["verb"] = "own", "create"
		_, err := reg.call(t, permTool(true), args)
		require.ErrorContains(t, err, "scope own is only for")

		args["scope"], args["verb"] = "own", "view"
		_, err = reg.call(t, permTool(false), args)
		require.ErrorContains(t, err, "scope is for")

		args["scope"] = "mine"
		_, err = reg.call(t, permTool(true), args)
		require.ErrorContains(t, err, "scope must be all or own")
		assert.Empty(t, f.written)
	})

	t.Run("revoking a field hides it with a deny; allowing removes the deny", func(t *testing.T) {
		f := withPermissionFakes(t)
		args := setArgs(draftProjectID, "Agent")
		args["resource"] = `{"kind":"field","module":"ticket","ref":"medical_note"}`
		out, err := reg.call(t, permTool(false), args)
		require.NoError(t, err)
		assert.Equal(t, []permRule{{Resource: "corteza::compose:module-field/77/2/10", Operation: "record.value.read", Access: permDeny}}, f.written[0])
		assert.Equal(t, permHidden, out["resource"].(map[string]any)["verbs"].(map[string]any)["view"])

		_, err = reg.call(t, permTool(true), args)
		require.NoError(t, err)
		assert.Equal(t, permInherit, f.written[1][0].Access)
	})

	t.Run("a verb the kind does not offer is refused", func(t *testing.T) {
		withPermissionFakes(t)
		args := setArgs(draftProjectID, "Agent")
		args["verb"] = "run"
		_, err := reg.call(t, "system_project_permission_allow", args)
		require.ErrorContains(t, err, "a module offers view, create, edit, delete")
	})
}

func TestProjectPermissionLookup(t *testing.T) {
	reg := projectTools(t)
	f := withPermissionFakes(t)
	for _, o := range recordVerbs("78", "2").verbs["view"].Ops {
		f.access[o] = permAllow
	}

	// Any version reads; the published one's roles are its own.
	withEndUserRoles(t, map[uint64]sysTypes.RoleSet{
		activeProjectID: {{ID: 601, ProjectID: activeProjectID, Name: "Agent", Handle: "proj_2_agent"}},
	}, nil)

	out, err := reg.call(t, "system_project_permission_lookup", map[string]any{"projectID": pid(activeProjectID)})
	require.NoError(t, err)
	roles := out["roles"].([]any)
	require.Len(t, roles, 1)
	res := roles[0].(map[string]any)["resources"].([]any)[0].(map[string]any)
	assert.Equal(t, map[string]any{"view": "allow", "create": "deny", "edit": "deny", "delete": "deny"}, res["verbs"])
	assert.NotContains(t, strings.ToLower(string(mustJSON(t, out))), "corteza::", "raw rules are never shown")
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}
