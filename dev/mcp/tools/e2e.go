package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// e2eReport is what dev_e2e_run returns: counts, and each failure with the
// first lines of its error and where its trace and screenshot were kept.
type e2eReport struct {
	Specs     string       `json:"specs"`
	Passed    bool         `json:"passed"`
	Ran       int          `json:"ran"`
	Failed    int          `json:"failed,omitempty"`
	Skipped   int          `json:"skipped,omitempty"`
	DidNotRun int          `json:"didNotRun,omitempty"`
	Flaky     []string     `json:"flaky,omitempty"`
	Failures  []e2eFailure `json:"failures,omitempty"`
	Errors    []string     `json:"errors,omitempty"`
	Note      string       `json:"note,omitempty"`
	Timing    *testTimings `json:"timing,omitempty"`
}

type e2eFailure struct {
	Test       string `json:"test"`
	Spec       string `json:"spec"`
	Status     string `json:"status"`
	Output     string `json:"output"`
	Trace      string `json:"trace,omitempty"`
	Screenshot string `json:"screenshot,omitempty"`
}

// The parts of playwright's JSON reporter this tool reads.
type pwReport struct {
	Suites []pwSuite `json:"suites"`
	Errors []pwError `json:"errors"`
	Stats  pwStats   `json:"stats"`
}

type pwStats struct {
	Expected   int     `json:"expected"`
	Unexpected int     `json:"unexpected"`
	Flaky      int     `json:"flaky"`
	Skipped    int     `json:"skipped"`
	Duration   float64 `json:"duration"`
}

type pwSuite struct {
	Title  string    `json:"title"`
	File   string    `json:"file"`
	Specs  []pwSpec  `json:"specs"`
	Suites []pwSuite `json:"suites"`
}

type pwSpec struct {
	Title string   `json:"title"`
	File  string   `json:"file"`
	Line  int      `json:"line"`
	Tests []pwTest `json:"tests"`
}

type pwTest struct {
	ProjectName string     `json:"projectName"`
	Status      string     `json:"status"`
	Results     []pwResult `json:"results"`
}

type pwResult struct {
	Status      string         `json:"status"`
	Errors      []pwError      `json:"errors"`
	Attachments []pwAttachment `json:"attachments"`
}

type pwError struct {
	Message string `json:"message"`
}

type pwAttachment struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// e2eKept is where failure artifacts are copied, since playwright empties its
// own output directory at the start of every run; e2eKeepRuns is how many
// runs' worth survive.
const (
	e2eKept     = "dev/mcp/.state/e2e"
	e2eKeepRuns = 10
)

func registerE2ERun(reg *mcpkit.Registry, root string) {
	reg.RegisterTool(
		mcp.NewTool("dev_e2e_run",
			mcp.WithDescription(
				"Run unify e2e specs (playwright, client/web/unify/e2e) against this checkout's own running "+
					"webapp and get back only what failed: each failing test with its spec line, the first "+
					"lines of its error, and the paths of its trace and screenshot, copied out of e2e/.results "+
					"so the next run does not delete them. Named specs run on the dev server with one worker, and "+
					"nothing runs if it is not answering; 'all' runs this checkout's code on a stack of its own "+
					"(its API and Corredor built from the working tree, an empty database) with four workers, "+
					"and there a test skipped for a missing service fails. Tests "+
					"that never ran because auth.setup failed are counted apart, since that is the stack, not "+
					"the specs. Use it rather than npx playwright test, whose output has to be scrolled and "+
					"whose artifacts vanish on the next run.",
			),
			mcp.WithString("specs", mcp.Required(), mcp.Description(
				"Whitespace-separated specs: file names ('users.spec.ts'), paths under e2e/ or repo-relative "+
					"paths. Each is a playwright file filter, so a bare name matches every spec path containing "+
					"it. 'all' runs the whole suite, which takes about ten minutes.")),
			mcp.WithString("grep", mcp.Description(
				"Only run tests whose title matches this regular expression (playwright -g).")),
			checkoutOption(),
			mcpkit.InGroup(mcpkit.GroupDevelopment),
			mcpkit.WithRisk(mcpkit.RiskWrite),
		),
		"Run e2e specs",
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			args, err := toolkit.Args(req)
			if err != nil {
				return nil, err
			}

			specs, err := toolkit.ReqStr(args, "specs")
			if err != nil {
				return nil, err
			}

			at, err := checkoutFor(ctx, root, req)
			if err != nil {
				return nil, err
			}

			// The whole suite brings its own stack up; named specs need vite.
			if !e2eWholeSuite(specs) {
				webapp := webappURL(at)
				if err := reachable(ctx, webapp); err != nil {
					return nil, fmt.Errorf("the webapp is not answering at %s (%v); nothing ran. Start this "+
						"checkout's stack (worktree.sh up, or make watch in the primary) and run again", webapp, err)
				}
			}

			report, err := runE2E(ctx, at, specs, toolkit.Str(args, "grep"))
			if err != nil {
				return nil, err
			}

			return toolkit.JSONResult(report)
		},
	)
}

func reachable(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	_ = res.Body.Close()
	return nil
}

// e2eWholeSuite reports whether the specs argument asks for every spec.
func e2eWholeSuite(specs string) bool {
	return strings.TrimSpace(specs) == "all"
}

// e2eCommand is the command a run executes in client/web/unify. Named specs
// are playwright against the checkout's dev server. The whole suite goes
// through dev/agent/e2e-stack.sh, which runs playwright against a build of the
// webapp and the run's own API on an empty database.
func e2eCommand(root, specs, grep string) (string, []string) {
	argv := e2eArgv(specs, grep)
	if !e2eWholeSuite(specs) {
		return "npx", argv
	}
	stack := filepath.Join(root, "dev", "agent", "e2e-stack.sh")
	return stack, append([]string{"run", "npx"}, argv...)
}

// e2eArgv turns the specs argument into playwright file filters.
func e2eArgv(specs, grep string) []string {
	argv := []string{"playwright", "test", "--reporter=json"}
	if !e2eWholeSuite(specs) {
		for _, s := range splitPaths(specs) {
			argv = append(argv, strings.TrimPrefix(s, "client/web/unify/"))
		}
	}
	if grep != "" {
		argv = append(argv, "-g", grep)
	}
	return argv
}

func runE2E(ctx context.Context, root, specs, grep string) (e2eReport, error) {
	unify := filepath.Join(root, "client", "web", "unify")

	out, err := os.CreateTemp("", "dev-e2e-*.json")
	if err != nil {
		return e2eReport{}, err
	}
	_ = out.Close()
	defer os.Remove(out.Name())

	name, argv := e2eCommand(root, specs, grep)
	cmd := exec.CommandContext(ctx, name, argv...)
	cmd.Dir = unify
	cmd.Env = append(os.Environ(), "PLAYWRIGHT_JSON_OUTPUT_NAME="+out.Name())

	var console strings.Builder
	cmd.Stdout = &console
	cmd.Stderr = &console
	_ = cmd.Run()

	raw, _ := os.ReadFile(out.Name())
	if len(strings.TrimSpace(string(raw))) == 0 {
		return e2eReport{}, fmt.Errorf("playwright produced no report: %s",
			firstLines(strings.TrimSpace(console.String()), 20))
	}

	report, err := parseE2EReport(raw, root, specs)
	if err != nil {
		return report, err
	}

	if warned := stackWarnings(console.String()); warned != "" {
		report.Note = strings.TrimSpace(report.Note + " " + warned)
	}

	keepE2EArtifacts(root, &report)
	return report, nil
}

// stackWarnings is what e2e-stack.sh warned about in a run's output: what it
// could not start, and so which tests the run went without.
func stackWarnings(console string) string {
	const mark = "e2e-stack: WARNING: "
	seen := map[string]bool{}
	var out []string
	for _, line := range strings.Split(console, "\n") {
		i := strings.Index(line, mark)
		if i < 0 {
			continue
		}
		w := strings.TrimSpace(line[i+len(mark):])
		if w != "" && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// parseE2EReport reads playwright's JSON report into the tool's answer.
func parseE2EReport(raw []byte, root, specs string) (e2eReport, error) {
	out := e2eReport{Specs: specs}

	var pw pwReport
	if err := json.Unmarshal(raw, &pw); err != nil {
		return out, fmt.Errorf("cannot read the playwright report: %w", err)
	}

	setupFailed := false
	var walk func(s pwSuite, titles []string)
	walk = func(s pwSuite, titles []string) {
		if s.Title != "" && s.Title != s.File {
			titles = append(titles, s.Title)
		}
		for _, sp := range s.Specs {
			name := strings.Join(append(append([]string{}, titles...), sp.Title), " › ")
			for _, t := range sp.Tests {
				if len(t.Results) == 0 {
					out.DidNotRun++
					continue
				}
				last := t.Results[len(t.Results)-1]
				switch t.Status {
				case "skipped":
					out.Skipped++
					continue
				case "flaky":
					out.Flaky = append(out.Flaky, name)
				}
				out.Ran++
				if t.Status != "unexpected" {
					continue
				}
				out.Failed++
				if t.ProjectName == "setup" {
					setupFailed = true
				}

				var msgs []string
				for _, e := range last.Errors {
					msgs = append(msgs, stripANSI(e.Message))
				}
				f := e2eFailure{
					Test:   name,
					Spec:   e2eSpecPath(sp.File) + ":" + strconv.Itoa(sp.Line),
					Status: last.Status,
					Output: firstLines(strings.ReplaceAll(strings.TrimSpace(strings.Join(msgs, "\n")), root+"/", ""), 15),
				}
				for _, a := range last.Attachments {
					switch {
					case a.Name == "trace" && f.Trace == "":
						f.Trace = a.Path
					case a.Name == "screenshot" && f.Screenshot == "":
						f.Screenshot = a.Path
					}
				}
				out.Failures = append(out.Failures, f)
			}
		}
		for _, child := range s.Suites {
			walk(child, titles)
		}
	}
	for _, s := range pw.Suites {
		walk(s, nil)
	}

	for _, e := range pw.Errors {
		out.Errors = appendCapped(out.Errors, firstLines(stripANSI(strings.TrimSpace(e.Message)), 10))
	}

	out.Timing = &testTimings{Seconds: float64(int(pw.Stats.Duration/100)) / 10}
	out.Passed = out.Failed == 0 && len(out.Errors) == 0 && out.Ran > 0 && out.DidNotRun == 0

	switch {
	case setupFailed:
		out.Note = "auth.setup failed, so the specs after it did not run. That is the stack, not the " +
			"specs: check dev_server_status (a restarting server) before the auth rate limit " +
			"(60 logins a minute per IP)."
	case out.Ran == 0 && len(out.Errors) == 0:
		out.Note = "no tests ran: nothing matched " + specs + " (and grep, if given). Check the spec name."
	}

	return out, nil
}

// e2eSpecPath is a spec's path as the repo names it; the report gives it
// relative to the e2e directory.
func e2eSpecPath(file string) string {
	return "client/web/unify/e2e/" + strings.TrimPrefix(file, "/")
}

// keepE2EArtifacts copies each failure's trace and screenshot into a
// directory of its own for this run and repoints the report at the copies.
// A copy that fails leaves the original path, which still holds until the
// next run.
func keepE2EArtifacts(root string, r *e2eReport) {
	if len(r.Failures) == 0 {
		return
	}

	base := filepath.Join(root, e2eKept)
	dir := filepath.Join(base, strconv.FormatInt(time.Now().UnixMilli(), 10)+"-"+strconv.Itoa(os.Getpid()))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}

	for i := range r.Failures {
		f := &r.Failures[i]
		for _, p := range []*string{&f.Trace, &f.Screenshot} {
			if *p == "" {
				continue
			}
			kept := filepath.Join(dir, fmt.Sprintf("%d-%s", i+1, filepath.Base(*p)))
			if copyFile(*p, kept) == nil {
				*p = relativeTo(root, kept)
			}
		}
	}

	pruneE2ERuns(base, e2eKeepRuns)
}

func copyFile(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return err
	}
	return dst.Close()
}

// pruneE2ERuns keeps the newest keep run directories under base. Run
// directories are named by their start time, so name order is age order.
func pruneE2ERuns(base string, keep int) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}

	var runs []string
	for _, e := range entries {
		if e.IsDir() {
			runs = append(runs, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(runs)))

	for _, name := range runs[min(keep, len(runs)):] {
		_ = os.RemoveAll(filepath.Join(base, name))
	}
}

// ansi matches terminal colour codes, which playwright puts in error messages.
var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansi.ReplaceAllString(s, "")
}
