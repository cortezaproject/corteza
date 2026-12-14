package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestCheckMessage pins the rules that exist because they were forgotten by
// hand. Each case is a message that reached, or nearly reached, this repo's
// history before the tool existed.
func TestCheckMessage(t *testing.T) {
	cases := []struct {
		name    string
		subject string
		body    string
		want    string // substring of the expected refusal; empty means accept
	}{
		{name: "ordinary subject", subject: "Fix the argument binding path"},
		{name: "subject with a one-sentence body", subject: "Resolve notification recipient IDs",
			body: "Recipient IDs now go through a lookup instead of being trusted."},

		{name: "past tense", subject: "Fixed the argument binding path", want: "not imperative"},
		{name: "third person", subject: "Fixes the argument binding path", want: "not imperative"},
		{name: "too short", subject: "Fix bug", want: "too short"},
		{name: "trailing period", subject: "Fix the argument binding path.", want: "period"},
		{name: "lowercase", subject: "fix the argument binding path", want: "capital"},
		{
			name:    "too long",
			subject: "Fix the argument binding path so that every single caller of the converter behaves",
			want:    "over the 72",
		},

		{
			name:    "co-author trailer",
			subject: "Fix the argument binding path",
			body:    "Co-Authored-By: Claude <noreply@anthropic.com>",
			want:    "AI attribution",
		},
		{
			name:    "generated-with line",
			subject: "Fix the argument binding path",
			body:    "🤖 Generated with [Claude Code](https://claude.com/claude-code)",
			want:    "AI attribution",
		},
		{
			name:    "prose body",
			subject: "Fix the argument binding path",
			body: "The converter trusted whatever the caller supplied, which meant a malformed " +
				"argument stored cleanly and then failed at execution time with nothing in the log " +
				"to say which step had gone wrong.",
			want: "over the 160",
		},
		{
			name:    "two paragraphs",
			subject: "Fix the argument binding path",
			body:    "Binds arguments by name.\n\nAlso tidies the converter.",
			want:    "more than one paragraph",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := checkMessage(c.subject, c.body)

			if c.want == "" {
				if len(got) != 0 {
					t.Fatalf("expected %q to be accepted, refused with %v", c.subject, got)
				}
				return
			}

			if len(got) == 0 {
				t.Fatalf("expected %q to be refused for %q, accepted", c.subject, c.want)
			}

			if !strings.Contains(strings.Join(got, " "), c.want) {
				t.Errorf("refusal does not mention %q: %v", c.want, got)
			}
		})
	}
}

// TestCheckAtomic covers the pairings that are fine and the ones that are not.
//
// It warns rather than refuses, so what matters is that it stays quiet on the
// combinations people legitimately commit together — otherwise it becomes noise
// to ignore, which is worse than not existing.
func TestCheckAtomic(t *testing.T) {
	quiet := [][]string{
		{"server/automation/service/workflow.go"},
		{"server/automation/service/workflow.go", "server/automation/service/workflow_test.go"},
		{"server/system/types/user.go", "server/system/types/user.gen.go"},
		{"docs/one.md", "docs/two.md"},
		// An intent doc states what the code change beside it made true, so the
		// two belong in one commit — and the lock the sync writes travels with
		// the doc.
		{"server/pkg/mcpkit/registry.go", "server/pkg/mcpkit/mcpkit.intent.md"},
		{"server/pkg/mcpkit/registry.go", "server/pkg/mcpkit/mcpkit.intent.md", ".intent/intent.lock.json"},
		{"server/pkg/mcpkit/mcpkit.intent.md", ".intent/intent.lock.json"},
		// Strings travel with the code that reads them: a commit adding a key
		// nothing uses, or using one it has not added, is broken at that commit.
		{"client/web/unify/src/sections/compose/views/Admin/Pages/Builder.vue", "locale/en/human-webapp/page.yaml"},
	}

	for _, files := range quiet {
		if got := checkAtomic(files); len(got) != 0 {
			t.Errorf("expected no warning for %v, got %v", files, got)
		}
	}

	loud := [][]string{
		{"server/automation/service/workflow.go", "README.md"},
		// An intent doc riding along does not make an unrelated prose doc fine.
		{"server/pkg/mcpkit/registry.go", "server/pkg/mcpkit/mcpkit.intent.md", "README.md"},
	}

	for _, files := range loud {
		if got := checkAtomic(files); len(got) == 0 {
			t.Errorf("expected a warning for %v, got none", files)
		}
	}
}

// TestIsIntentPath pins what counts as the intent half of a commit. The lock is
// the easy one to miss: sync writes it, and a commit that leaves it behind
// reports drift that was already reconciled.
func TestIsIntentPath(t *testing.T) {
	yes := []string{
		"server/pkg/mcpkit/mcpkit.intent.md",
		"client/web/unify/src/sections/compose/views/Admin/Modules/Edit.intent.md",
		".intent/intent.lock.json",
		".intent/SPEC.md",
	}

	for _, f := range yes {
		if !isIntentPath(f) {
			t.Errorf("expected %q to count as an intent path", f)
		}
	}

	no := []string{
		"README.md",
		"docs/intent.md",
		"server/automation/service/workflow.go",
		"client/web/unify/src/sections/compose/views/Admin/Modules/Edit.vue",
	}

	for _, f := range no {
		if isIntentPath(f) {
			t.Errorf("expected %q not to count as an intent path", f)
		}
	}
}

// TestCheckIntentPairedStaysQuiet covers the one branch that must not shell out:
// a commit already carrying an intent change needs no drift check, and running
// one would put a node subprocess in the path of every commit that did the right
// thing. A nil root would fail loudly if the short-circuit ever stopped working.
func TestCheckIntentPairedStaysQuiet(t *testing.T) {
	files := []string{"server/pkg/mcpkit/registry.go", "server/pkg/mcpkit/mcpkit.intent.md"}

	if got := checkIntentPaired(t.Context(), "/nonexistent", files); len(got) != 0 {
		t.Errorf("expected no warning when the intent change is already in the commit, got %v", got)
	}
}

// A drifted file no doc governs needs no intent change in its commit; one a
// doc governs names that doc.
func TestIntentPairingWarningNamesOnlyGoverningDocs(t *testing.T) {
	drift := parseIntentDrift("DRIFT — covered files changed:\n" +
		"  a/Shell.vue  (changed)  → update & sync: NO GOVERNING DOC\n" +
		"  b/Chat.vue  (changed)  → update & sync: b/agent.intent.md\n")
	if len(drift) != 2 || drift[0].Doc != "" || drift[1].Doc != "b/agent.intent.md" {
		t.Fatalf("parsed %+v", drift)
	}

	if got := intentPairingWarning(map[string]bool{"a/Shell.vue": true}, drift); len(got) != 0 {
		t.Errorf("expected no warning for an ungoverned file, got %v", got)
	}
	got := intentPairingWarning(map[string]bool{"a/Shell.vue": true, "b/Chat.vue": true}, drift)
	if len(got) != 1 || !strings.Contains(got[0], "governed by b/agent.intent.md,") {
		t.Errorf("expected the governing doc named, got %v", got)
	}
}

// TestCommitNamedFilesLeavesOtherStagedWork pins the shared-checkout case: a
// path staged before the call, here a deletion, is not swept into a commit
// that named other files, and a deletion that is named still commits.
func TestCommitNamedFilesLeavesOtherStagedWork(t *testing.T) {
	root := t.TempDir()
	git := gitRunner(root)
	ctx := t.Context()

	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.email", "t@example.com"},
		{"config", "user.name", "t"},
	} {
		if _, err := git(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"mine.txt", "peer.txt", "gone.txt"} {
		mustWrite(t, filepath.Join(root, f), "v1\n")
	}
	if _, err := git(ctx, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := git(ctx, "commit", "-qm", "Start the fixture repository"); err != nil {
		t.Fatal(err)
	}

	if _, err := git(ctx, "rm", "-q", "peer.txt"); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(root, "mine.txt"), "v2\n")
	if err := os.Remove(filepath.Join(root, "gone.txt")); err != nil {
		t.Fatal(err)
	}

	if _, err := commit(ctx, root, commitInput{
		Subject:    "Change my file and drop the other",
		Files:      []string{"mine.txt", "gone.txt"},
		SkipFormat: true,
	}); err != nil {
		t.Fatalf("commit: %v", err)
	}

	got, _ := git(ctx, "show", "--name-only", "--pretty=", "HEAD")
	if want := "gone.txt\nmine.txt"; strings.TrimSpace(got) != want {
		t.Fatalf("committed %q, want %q", got, want)
	}

	left, _ := git(ctx, "diff", "--cached", "--name-only")
	if strings.TrimSpace(left) != "peer.txt" {
		t.Fatalf("still staged = %q, want the peer's deletion untouched", left)
	}
}

// TestCommitFixup pins where a fixup is allowed: on a task branch the worktree
// registry names, for one of its own commits, and nowhere else.
func TestCommitFixup(t *testing.T) {
	root := t.TempDir()
	git := gitRunner(root)
	ctx := t.Context()
	must := func(args ...string) string {
		t.Helper()
		out, err := git(ctx, args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	fixup := func(sha string) commitReport {
		t.Helper()
		mustWrite(t, filepath.Join(root, "a.txt"), sha+"\n")
		res, err := commit(ctx, root, commitInput{Fixup: sha, Files: []string{"a.txt"}, SkipFormat: true})
		if err != nil {
			t.Fatalf("commit: %v", err)
		}
		var out commitReport
		if err := json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	must("init", "-q", "-b", "main")
	must("config", "user.email", "t@example.com")
	must("config", "user.name", "t")
	mustWrite(t, filepath.Join(root, "a.txt"), "v1\n")
	must("add", "a.txt")
	must("commit", "-qm", "Start the fixture repository")
	onMain := must("rev-parse", "HEAD")

	if got := fixup(onMain); got.Committed || !strings.Contains(strings.Join(got.Refusals, " "), "not a task branch") {
		t.Fatalf("fixup on main = %+v, want refused as not a task branch", got)
	}

	must("checkout", "-q", "-b", "feat")
	mustWrite(t, filepath.Join(root, "b.txt"), "v1\n")
	must("add", "b.txt")
	must("commit", "-qm", "Add the feature file")
	own := must("rev-parse", "HEAD")

	if got := fixup(own); got.Committed {
		t.Fatalf("fixup on an unregistered branch committed: %+v", got)
	}

	mustWrite(t, filepath.Join(root, "dev", "agent", ".state", "worktrees", "feat.json"),
		`{"name": "feat", "branch": "feat", "base": "main"}`)

	if got := fixup(onMain); got.Committed || !strings.Contains(strings.Join(got.Refusals, " "), "own commits") {
		t.Fatalf("fixup of the base commit = %+v, want refused as not the branch's own", got)
	}

	got := fixup(own)
	if !got.Committed || got.Subject != "fixup! Add the feature file" {
		t.Fatalf("fixup of the branch's own commit = %+v, want committed as fixup! Add the feature file", got)
	}
}
