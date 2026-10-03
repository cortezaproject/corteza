package agentic

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The golden file the console's permissions.test.js reads too: the same
// operations per capability, and the same toggle plans and states for the same
// held operations, in both implementations.
const permissionVerbsGolden = "testdata/project_permission_verbs.json"

// Placeholder IDs: namespace 1, module 2, page 3, agent 4, chatbot 5, TAQ 6,
// workflow 7, custom app 8, entry application 9.
func goldenVerbs() map[string]permVerbs {
	return map[string]permVerbs{
		"app":             appVerbs("1", "9"),
		"appWithoutEntry": appVerbs("1", ""),
		"module":          recordVerbs("1", "2"),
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
		Kind  string     `json:"kind"`
		Verb  string     `json:"verb"`
		Allow bool       `json:"allow"`
		Held  []string   `json:"held"`
		Plan  []permRule `json:"plan"`
	}

	goldenStateCase struct {
		Kind  string   `json:"kind"`
		Verb  string   `json:"verb"`
		Held  []string `json:"held"`
		State string   `json:"state"`
	}

	goldenDoc struct {
		Verbs  map[string]map[string]permVerb `json:"verbs"`
		Plans  []goldenPlanCase               `json:"plans"`
		States []goldenStateCase              `json:"states"`
	}
)

// heldAccess answers allow for the "resource|op" keys given and inherit for
// everything else.
func heldAccess(held []string) accessOf {
	set := map[string]bool{}
	for _, h := range held {
		set[h] = true
	}
	return func(o permOp) (string, bool) {
		if set[o.Resource+"|"+o.Op] {
			return permAllow, true
		}
		return permInherit, true
	}
}

func keys(ops ...permOp) []string {
	out := make([]string, 0, len(ops))
	for _, o := range ops {
		out = append(out, o.Resource+"|"+o.Op)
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

	plans := []goldenPlanCase{
		{Kind: "module", Verb: "create", Allow: true},
		{Kind: "module", Verb: "edit", Allow: false, Held: keys(append(append(edit.Ops, edit.Needs...), create.Ops...)...)},
		{Kind: "module", Verb: "edit", Allow: false, Held: keys(append(edit.Ops, edit.Needs...)...)},
		{Kind: "module", Verb: "view", Allow: false, Held: keys(view.Ops...)},
		{Kind: "app", Verb: "open", Allow: true},
		{Kind: "page", Verb: "view", Allow: false, Held: keys(vv["page"].verbs["view"].Ops...)},
	}
	for i, c := range plans {
		plans[i].Plan = togglePlan(vv[c.Kind], c.Verb, c.Allow, heldAccess(c.Held))
		if plans[i].Held == nil {
			plans[i].Held = []string{}
		}
	}

	states := []goldenStateCase{
		{Kind: "module", Verb: "create", Held: keys(create.Ops...)},
		{Kind: "module", Verb: "create", Held: keys(append(create.Ops, create.Needs...)...)},
		{Kind: "module", Verb: "view", Held: keys(view.Ops[:2]...)},
		{Kind: "module", Verb: "view", Held: []string{}},
		{Kind: "chatbot", Verb: "answer", Held: keys(vv["chatbot"].verbs["answer"].Ops...)},
	}
	for i, c := range states {
		states[i].State = verbState(vv[c.Kind].verbs[c.Verb], heldAccess(c.Held))
	}

	doc.Plans, doc.States = plans, states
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
		plan := togglePlan(mod, "create", true, heldAccess(nil))
		require.Len(t, plan, 2)
		for _, r := range plan {
			assert.Equal(t, permAllow, r.Access)
		}
	})

	t.Run("revoking writes inherit, never deny", func(t *testing.T) {
		plan := togglePlan(mod, "view", false, heldAccess(nil))
		require.NotEmpty(t, plan)
		for _, r := range plan {
			assert.Equal(t, permInherit, r.Access)
		}
	})

	t.Run("a need another held capability uses is kept", func(t *testing.T) {
		held := keys(append(mod.verbs["create"].Ops, writeValues)...)
		plan := togglePlan(mod, "edit", false, heldAccess(held))
		for _, r := range plan {
			assert.NotEqual(t, writeValues.Resource+"|"+writeValues.Op, r.Resource+"|"+r.Operation)
		}

		plan = togglePlan(mod, "edit", false, heldAccess(nil))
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
	require.NoError(t, planInVersion(togglePlan(app.verbs, "open", true, heldAccess(nil)), 1, app))

	t.Run("another namespace is refused", func(t *testing.T) {
		row := &permRow{Kind: "module", verbs: recordVerbs("2", "5")}
		err := planInVersion(togglePlan(row.verbs, "view", true, heldAccess(nil)), 1, row)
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
		require.NoError(t, planInVersion(togglePlan(row.verbs, "use", true, heldAccess(nil)), 1, row))

		err := planInVersion([]permRule{{Resource: "corteza::system:agent/5", Operation: "read", Access: permAllow}}, 1, row)
		require.ErrorContains(t, err, "agent/5")
	})

	t.Run("a project with no namespace owns no compose resource", func(t *testing.T) {
		row := &permRow{Kind: "module", verbs: recordVerbs("0", "5")}
		require.Error(t, planInVersion(togglePlan(row.verbs, "view", true, heldAccess(nil)), 0, row))
	})
}

// permissionFakes stubs the version's end-user roles, one module row, RBAC
// and the writes.
type permissionFakes struct {
	held    map[string]bool // caller holds
	access  map[permOp]string
	written [][]permRule
}

func withPermissionFakes(t *testing.T) *permissionFakes {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft, Config: sysTypes.ProjectConfig{NamespaceID: 77}},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Config: sysTypes.ProjectConfig{NamespaceID: 78}},
	)
	withEndUserRoles(t, map[uint64]sysTypes.RoleSet{
		draftProjectID: {{ID: 501, ProjectID: draftProjectID, Name: "Agent", Handle: "proj_1_agent"}},
	}, nil)

	f := &permissionFakes{held: map[string]bool{}, access: map[permOp]string{}}
	orig := projectPermissions
	t.Cleanup(func() { projectPermissions = orig })

	projectPermissions.row = func(_ context.Context, p *sysTypes.Project, kind, ref string) (*permRow, error) {
		require.Equal(t, "module", kind)
		return &permRow{Kind: "module", ID: "2", Name: ref, verbs: recordVerbs(idStr(p.Config.NamespaceID), "2")}, nil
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
	projectPermissions.write = func(_ context.Context, _ uint64, rules []permRule) error {
		f.written = append(f.written, rules)
		for _, r := range rules {
			f.access[permOp{Resource: r.Resource, Op: r.Operation}] = r.Access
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

	t.Run("only what the caller holds can be allowed", func(t *testing.T) {
		f := withPermissionFakes(t)
		f.held["!corteza::compose:record/77/2/*|read"] = true
		_, err := reg.call(t, permTool(true), setArgs(draftProjectID, "Agent"))
		require.ErrorContains(t, err, `you do not hold "read" on corteza::compose:record/77/2/*`)
		assert.Empty(t, f.written, "nothing is written when one rule is refused")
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
