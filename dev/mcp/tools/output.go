package tools

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// The point of this package is to hand back less than a shell would, so the
// trimming rules live in one place rather than being re-invented per tool.
const (
	// maxOutputLines is what is kept of a single failure. Go's failure output
	// is the assertion plus a stack; the assertion is at the top and is what
	// identifies the problem, so keeping the head is right.
	maxOutputLines = 40

	// maxErrors bounds unparseable noise. Past a handful it is never the
	// signal, and an unbounded list would defeat the purpose of the tool.
	maxErrors = 10

	// maxAlsoFailing bounds the roll-call of tests that fell to an error
	// already printed. The names are one line each against a stack's forty, so
	// the cap is generous; past it the count says the rest.
	maxAlsoFailing = 25
)

// failurePrefix matches the file:line a runner stamps on a failure. It is the
// one part of an otherwise identical message that differs per test, so it comes
// off before two failures are compared.
var failurePrefix = regexp.MustCompile(`^\s*[\w./-]+\.(go|ts|tsx|js|jsx|mjs|vue):\d+(:\d+)?:?\s*`)

// fileRef matches the file:line prefix Go puts on a failure, so a caller gets
// somewhere to go without reading the whole output.
var fileRef = regexp.MustCompile(`(?m)^\s*([\w./-]+\.go):(\d+):`)

func trimOutput(b *strings.Builder) string {
	if b == nil {
		return ""
	}
	return trimString(b.String())
}

func trimString(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return ""
	}

	lines := strings.Split(s, "\n")
	if len(lines) <= maxOutputLines {
		return s
	}

	kept := append(lines[:maxOutputLines:maxOutputLines],
		"... truncated, re-run this one test with the 'run' argument for the rest")

	return strings.Join(kept, "\n")
}

func firstFileRef(b *strings.Builder) string {
	if b == nil {
		return ""
	}
	if m := fileRef.FindStringSubmatch(b.String()); m != nil {
		return m[1] + ":" + m[2]
	}
	return ""
}

func firstLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[:n], "\n") + "\n... truncated"
}

func appendCapped(dst []string, v string) []string {
	if v == "" || len(dst) >= maxErrors {
		return dst
	}
	return append(dst, v)
}

// failureSignature reduces a failure to the line that identifies it: the first
// non-empty line, with any file:line prefix removed.
func failureSignature(output string) string {
	for _, line := range strings.Split(output, "\n") {
		if line = strings.TrimSpace(failurePrefix.ReplaceAllString(line, "")); line != "" {
			return line
		}
	}
	return ""
}

// collapseFailures folds failures that share one error into the first of them.
//
// One broken import, mock or fixture takes down every test that touches it, and
// each arrives carrying a full copy of the same stack — fifteen copies of one
// message, which is the largest avoidable cost this tool had left. The error is
// worth reading once; what the other fourteen add is their names, so that is
// all they keep.
func collapseFailures(ff []testFail) []testFail {
	if len(ff) < 2 {
		return ff
	}
	out := make([]testFail, 0, len(ff))
	at := map[string]int{}

	for _, f := range ff {
		sig := failureSignature(f.Output)
		if sig == "" {
			// Nothing to compare on: a failure with no output is kept as its
			// own entry rather than folded into an unrelated one.
			out = append(out, f)
			continue
		}

		key := f.Package + "\x00" + sig

		i, seen := at[key]
		if !seen {
			at[key] = len(out)
			out = append(out, f)
			continue
		}

		if len(out[i].AlsoFailing) < maxAlsoFailing {
			out[i].AlsoFailing = append(out[i].AlsoFailing, failureName(f))
		} else {
			out[i].AlsoFailingMore++
		}
	}

	return out
}

// failureName is what a folded failure is listed as.
func failureName(f testFail) string {
	if f.Test != "" {
		return f.Test
	}
	return f.File
}

func hasFailureIn(ff []testFail, pkg string) bool {
	for _, f := range ff {
		if f.Package == pkg {
			return true
		}
	}
	return false
}

func addSeconds(t *testTimings, s float64) *testTimings {
	if t == nil {
		t = &testTimings{}
	}
	t.Seconds += s
	return t
}

// splitWorkspace separates the package directory from an optional spec path.
//
// The workspace is where npx has to run, since that is where vitest and its
// config live; anything after it is passed through as a filter.
func splitWorkspace(target string) (dir, spec string) {
	target = strings.Trim(target, "/")

	for _, ws := range jsWorkspaces {
		if target == ws {
			return ws, ""
		}
		if strings.HasPrefix(target, ws+"/") {
			return ws, strings.TrimPrefix(target, ws+"/")
		}
	}

	return target, ""
}

// normaliseTarget takes `target` as written: one path, or a JS workspace and
// a spec separated by a space instead of a slash. Several paths are refused by
// name rather than handed to a runner that answers "produced no report".
func normaliseTarget(target string) (string, error) {
	fields := strings.Fields(target)

	switch {
	case len(fields) == 0:
		return "", fmt.Errorf("target is empty")
	case len(fields) == 1:
		return fields[0], nil
	}

	if ws := strings.Trim(fields[0], "/"); len(fields) == 2 && slices.Contains(jsWorkspaces, ws) {
		return ws + "/" + strings.TrimPrefix(fields[1], "/"), nil
	}

	return "", fmt.Errorf("target takes one path (a workspace may be followed by one spec), got %d: %q — "+
		"call dev_test_run once per path, or run `npx vitest run <paths…>` in the package", len(fields), target)
}

var jsWorkspaces = []string{"client/web/unify", "lib/vue", "lib/js"}

// extractJSON finds the report object in output that also carries progress
// chatter. vitest prints both to stdout, so taking the whole stream would fail
// to parse.
func extractJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start < 0 || end <= start {
		return ""
	}
	return s[start : end+1]
}

func relativeTo(root, path string) string {
	return strings.TrimPrefix(strings.TrimPrefix(path, root), "/")
}

func sortedStrings(in []string) []string {
	sort.Strings(in)
	return in
}

// readFirstMatch pulls the text between two markers out of a file, for reading
// a default out of a config rather than duplicating it here.
func readFirstMatch(path, open, close string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	_, rest, ok := strings.Cut(string(raw), open)
	if !ok {
		return "", nil
	}

	value, _, ok := strings.Cut(rest, close)
	if !ok {
		return "", nil
	}

	return value, nil
}
