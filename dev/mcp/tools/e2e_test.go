package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// testdata/e2e-report.json is a real playwright JSON report of a probe spec,
// paths rewritten to /ROOT: auth.setup passing, then one test passing, one
// failing and one skipped.
func loadE2EFixture(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("testdata/e2e-report.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func parseFixture(t *testing.T, doc map[string]any) e2eReport {
	t.Helper()
	raw, _ := json.Marshal(doc)
	r, err := parseE2EReport(raw, "/ROOT", "probe")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestE2EReportCountsAndNamesTheFailure(t *testing.T) {
	raw, _ := os.ReadFile("testdata/e2e-report.json")
	r, err := parseE2EReport(raw, "/ROOT", "zz-devtool-probe.spec.ts")
	if err != nil {
		t.Fatal(err)
	}

	if r.Passed || r.Ran != 3 || r.Failed != 1 || r.Skipped != 1 || r.DidNotRun != 0 {
		t.Fatalf("counts: passed=%v ran=%d failed=%d skipped=%d didNotRun=%d",
			r.Passed, r.Ran, r.Failed, r.Skipped, r.DidNotRun)
	}

	f := r.Failures[0]
	if f.Test != "devtool probe › fails on purpose" {
		t.Errorf("test = %q", f.Test)
	}
	if f.Spec != "client/web/unify/e2e/sections/shell/zz-devtool-probe.spec.ts:9" {
		t.Errorf("spec = %q", f.Spec)
	}
	if !strings.HasPrefix(f.Output, "Error: expect(locator).toBeVisible()") {
		t.Errorf("output keeps colour codes or lost its head: %q", firstLines(f.Output, 2))
	}
	if strings.Contains(f.Output, "/ROOT/") {
		t.Errorf("output names absolute paths: %q", f.Output)
	}
	if f.Trace == "" || f.Screenshot == "" {
		t.Errorf("trace %q screenshot %q", f.Trace, f.Screenshot)
	}
	if r.Note != "" {
		t.Errorf("note on an ordinary failure: %q", r.Note)
	}
}

func TestE2EReportSetupFailureIsTheStack(t *testing.T) {
	doc := loadE2EFixture(t)

	// auth.setup fails; every spec after it never runs, so has no results.
	suites := doc["suites"].([]any)
	setup := suites[0].(map[string]any)["specs"].([]any)[0].(map[string]any)["tests"].([]any)[0].(map[string]any)
	setup["status"] = "unexpected"
	res := setup["results"].([]any)[0].(map[string]any)
	res["status"] = "timedOut"
	res["errors"] = []any{map[string]any{"message": "page.waitForURL: Timeout 30000ms exceeded."}}

	var clear func(s map[string]any)
	clear = func(s map[string]any) {
		for _, sp := range asList(s["specs"]) {
			for _, tt := range asList(sp.(map[string]any)["tests"]) {
				tt.(map[string]any)["results"] = []any{}
			}
		}
		for _, c := range asList(s["suites"]) {
			clear(c.(map[string]any))
		}
	}
	clear(suites[1].(map[string]any))

	r := parseFixture(t, doc)
	if r.Passed || r.DidNotRun != 3 || r.Failed != 1 || r.Ran != 1 {
		t.Fatalf("passed=%v didNotRun=%d failed=%d ran=%d", r.Passed, r.DidNotRun, r.Failed, r.Ran)
	}
	if !strings.Contains(r.Note, "auth.setup failed") {
		t.Errorf("note = %q", r.Note)
	}
}

func TestE2EReportNothingMatchedIsNotAPass(t *testing.T) {
	r, err := parseE2EReport([]byte(`{"suites":[],"errors":[],"stats":{}}`), "/ROOT", "nosuch.spec.ts")
	if err != nil {
		t.Fatal(err)
	}
	if r.Passed || !strings.Contains(r.Note, "no tests ran") {
		t.Fatalf("passed=%v note=%q", r.Passed, r.Note)
	}
}

func TestE2EReportCarriesGlobalErrors(t *testing.T) {
	raw := `{"suites":[],"errors":[{"message":"\u001b[31mError: No tests found\u001b[39m"}],"stats":{}}`
	r, err := parseE2EReport([]byte(raw), "/ROOT", "x")
	if err != nil {
		t.Fatal(err)
	}
	if r.Passed || len(r.Errors) != 1 || r.Errors[0] != "Error: No tests found" {
		t.Fatalf("passed=%v errors=%q", r.Passed, r.Errors)
	}
}

func TestE2EArgv(t *testing.T) {
	for _, c := range []struct {
		specs, grep string
		want        []string
	}{
		{"all", "", []string{"playwright", "test", "--reporter=json"}},
		{"users.spec.ts client/web/unify/e2e/sections/home/home.spec.ts", "",
			[]string{"playwright", "test", "--reporter=json", "users.spec.ts", "e2e/sections/home/home.spec.ts"}},
		{"users.spec.ts", "creates", []string{"playwright", "test", "--reporter=json", "users.spec.ts", "-g", "creates"}},
	} {
		if got := e2eArgv(c.specs, c.grep); !reflect.DeepEqual(got, c.want) {
			t.Errorf("e2eArgv(%q, %q) = %q", c.specs, c.grep, got)
		}
	}
}

func TestE2EWholeSuiteRunsThroughTheStackScript(t *testing.T) {
	name, argv := e2eCommand("/repo", " all ", "")
	if name != "/repo/dev/agent/e2e-stack.sh" || !reflect.DeepEqual(argv[:2], []string{"run", "npx"}) {
		t.Errorf("e2eCommand(all) = %q %q, want the stack script running npx", name, argv)
	}
	for _, specs := range []string{"users.spec.ts", "all.spec.ts", "e2e/sections/admin"} {
		if name, _ := e2eCommand("/repo", specs, ""); name != "npx" {
			t.Errorf("e2eCommand(%q) runs %q, want playwright on the dev server", specs, name)
		}
	}
}

func TestPruneE2ERunsKeepsTheNewest(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"100-1", "300-1", "200-1"} {
		if err := os.Mkdir(filepath.Join(base, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	pruneE2ERuns(base, 2)

	entries, _ := os.ReadDir(base)
	var left []string
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if !reflect.DeepEqual(left, []string{"200-1", "300-1"}) {
		t.Fatalf("left %q", left)
	}
}

func TestReachableRefusesAClosedPort(t *testing.T) {
	if err := reachable(context.Background(), "http://127.0.0.1:1"); err == nil {
		t.Fatal("a closed port answered")
	}
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

func TestStackWarningsReachTheReport(t *testing.T) {
	console := "e2e-stack: up: API :1093\n" +
		"e2e-stack: WARNING: the PDF export tests will be skipped in this run.\n" +
		"Running 425 tests\n" +
		"e2e-stack: WARNING: the PDF export tests will be skipped in this run.\n"
	if got := stackWarnings(console); got != "the PDF export tests will be skipped in this run." {
		t.Errorf("stackWarnings = %q", got)
	}
	if got := stackWarnings("Running 3 tests\n"); got != "" {
		t.Errorf("stackWarnings without a warning = %q", got)
	}
}
