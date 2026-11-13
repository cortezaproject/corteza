package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func added(file string, lines ...string) string {
	var b strings.Builder
	b.WriteString("diff --git a/" + file + " b/" + file + "\n--- a/" + file + "\n+++ b/" + file + "\n")
	b.WriteString("@@ -0,0 +7," + string(rune('0'+len(lines))) + " @@\n")
	for _, l := range lines {
		b.WriteString("+" + l + "\n")
	}
	return b.String()
}

func TestBrandFindingsNamesBareHuman(t *testing.T) {
	got := brandFindings(added("docs/platform/home.md", "Welcome to @Human.", "Ask Human anything."))
	if len(got) != 1 || !strings.HasPrefix(got[0], "docs/platform/home.md:8 ") {
		t.Fatalf("findings = %q, want one on line 8", got)
	}
}

func TestBrandFindingsLetsThroughWhatIsNotTheProduct(t *testing.T) {
	for _, tc := range []struct{ file, line string }{
		{"docs/a.md", "Run @Human, and @Human's agents."},
		{"docs/a.md", "On GitHub it is @<!-- -->Human."},
		{"server/x.go", `title: "Human oversight of this AI system"`},
		{"server/x.go", "// Human-readable name for the key"},
		{"server/x.go", `"Human Dignity", "Human fallback", "Human override rate"`},
		{"server/x.go", "cd ~/Human/human && /home/dev/Human/human/server"},
		{"server/x.go", "HumanAPI and humanTypes are identifiers"},
		{"server/pkg/inputguard/patterns.go", "(SYSTEM|ASSISTANT|USER|Human|AI) and \"Human: new prompt\""},
		{"extra/server-discovery/x.go", "r.Human = true"},
		{"server/vendor/x/y.go", "Human"},
		{"dev/mcp/tools/brandname.go", `"Human"`},
	} {
		if got := brandFindings(added(tc.file, tc.line)); len(got) != 0 {
			t.Errorf("%s %q: findings %q, want none", tc.file, tc.line, got)
		}
	}
}

func TestBrandFindingsRoleLabelOnlyInListedFiles(t *testing.T) {
	if got := brandFindings(added("server/system/notes.go", `"Human: please review"`)); len(got) != 1 {
		t.Fatalf("findings = %q, want the role label flagged outside the listed files", got)
	}
}

func TestBrandFindingsNamesRawAtInWebappMessages(t *testing.T) {
	got := brandFindings(added("locale/en/human-webapp/project.yaml",
		"  app: In @Human",
		`  ok: "Told in {'@'}Human"`,
		`  single: 'Powered by {''@''}Human'`,
	))
	if len(got) != 1 || !strings.Contains(got[0], "project.yaml:7 has a raw @") {
		t.Fatalf("findings = %q, want only line 7's raw @", got)
	}

	if got := brandFindings(added("locale/en/human-server/compose/module.yaml", "  x: In @Human")); len(got) != 0 {
		t.Fatalf("server locale: findings %q, want none (not vue-i18n)", got)
	}
}

func TestBrandFindingsReadsOnlyAddedLines(t *testing.T) {
	diff := "diff --git a/a.md b/a.md\n--- a/a.md\n+++ b/a.md\n@@ -3 +3 @@\n-Old Human line\n+New @Human line\n"
	if got := brandFindings(diff); len(got) != 0 {
		t.Fatalf("findings = %q, want none for a removed line", got)
	}
}

func TestCommitWarnsOnBareHumanAndStillCommits(t *testing.T) {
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
	mustWrite(t, filepath.Join(root, "page.md"), "Old Human text\n")
	if _, err := git(ctx, "add", "."); err != nil {
		t.Fatal(err)
	}
	if _, err := git(ctx, "commit", "-qm", "Start the fixture repository"); err != nil {
		t.Fatal(err)
	}

	mustWrite(t, filepath.Join(root, "page.md"), "Old Human text\nWelcome to Human\n")
	res, err := commit(ctx, root, commitInput{
		Subject:    "Welcome people on the page",
		Files:      []string{"page.md"},
		SkipFormat: true,
	})
	if err != nil {
		t.Fatalf("commit: %v", err)
	}

	out := resultText(t, res)
	if !strings.Contains(out, `page.md:2 writes the product as a bare \"Human\"`) {
		t.Fatalf("report %s: want a warning naming page.md:2 only", out)
	}
	if strings.Contains(out, "page.md:1 ") {
		t.Fatalf("report %s: line 1 was not added by this commit", out)
	}
	if !strings.Contains(out, `"committed":true`) {
		t.Fatalf("report %s: a warning must not stop the commit", out)
	}
	if _, err := os.Stat(filepath.Join(root, "page.md")); err != nil {
		t.Fatal(err)
	}
}
