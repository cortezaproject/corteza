package tools

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// brandRulesJSON is the one list of exceptions to "the product is written
// @Human", shared with client/web/unify/src/brand-name.test.js.
//
//go:embed brand-name.json
var brandRulesJSON []byte

type brandRules struct {
	// Words after "Human" that make it mean a person; one starting with "-"
	// follows directly, any other after whitespace.
	Person []string `json:"person"`
	// Files where "Human:" is the chat-transcript role label.
	RoleLabelFiles  []string `json:"roleLabelFiles"`
	SkippedRoots    []string `json:"skippedRoots"`
	SkippedSegments []string `json:"skippedSegments"`
	// The checks themselves, which quote what they look for.
	CheckerFiles []string `json:"checkerFiles"`
}

var brand = func() brandRules {
	var r brandRules
	if err := json.Unmarshal(brandRulesJSON, &r); err != nil {
		panic(fmt.Sprintf("brand-name.json: %v", err))
	}
	return r
}()

const webappLocale = "locale/en/human-webapp/"

func (r brandRules) skipped(file string) bool {
	if slices.Contains(r.CheckerFiles, file) {
		return true
	}
	for _, p := range r.SkippedRoots {
		if strings.HasPrefix(file, p) {
			return true
		}
	}
	for _, seg := range strings.Split(file, "/") {
		if slices.Contains(r.SkippedSegments, seg) {
			return true
		}
	}
	return false
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// mentionProof is the @ of @Human split by an empty HTML comment, the form
// GitHub renders without linking the user named Human.
const mentionProof = "@<!-- -->"

// bareHuman reports whether line names the product as a bare "Human".
func (r brandRules) bareHuman(file, line string) bool {
	for from := 0; ; {
		i := strings.Index(line[from:], "Human")
		if i < 0 {
			return false
		}
		i += from
		end := i + len("Human")
		from = end

		if i > 0 && (isWordByte(line[i-1]) || line[i-1] == '@' || line[i-1] == '}') {
			continue
		}
		if end < len(line) && isWordByte(line[end]) {
			continue
		}

		before, after := line[:i], line[end:]
		if strings.HasSuffix(before, mentionProof) {
			continue
		}
		if r.personSense(after) {
			continue
		}
		if (strings.HasSuffix(before, "/") || strings.HasSuffix(before, "~")) && strings.HasPrefix(after, "/") {
			continue // a directory on disk
		}
		if slices.Contains(r.RoleLabelFiles, file) && (strings.HasPrefix(after, ":") || strings.HasSuffix(before, "|")) {
			continue
		}
		return true
	}
}

func (r brandRules) personSense(after string) bool {
	spaced := strings.TrimLeft(after, " \t")
	for _, w := range r.Person {
		if strings.HasPrefix(w, "-") {
			if strings.HasPrefix(after, w) {
				return true
			}
		} else if len(spaced) < len(after) && strings.HasPrefix(spaced, w) {
			return true
		}
	}
	return false
}

// rawAt reports whether a webapp message line holds an @ vue-i18n would read
// as a linked message: any @ not written {'@'} (or {”@”} in a single-quoted
// YAML value).
func rawAt(line string) bool {
	rest := strings.NewReplacer(`{'@'}`, "", `{''@''}`, "").Replace(line)
	return strings.Contains(rest, "@")
}

// checkBrandName names each line this commit adds that writes the product as
// a bare "Human", or puts a raw @ in a webapp message.
func checkBrandName(ctx context.Context, root string, files []string) []string {
	git := gitRunner(root)
	diff, err := git(ctx, append([]string{"diff", "--cached", "-U0", "--no-color", "--"}, files...)...)
	if err != nil {
		return nil
	}
	return brandFindings(diff)
}

func brandFindings(diff string) []string {
	var (
		found []string
		file  string
		line  int
	)
	for _, l := range strings.Split(diff, "\n") {
		switch {
		case strings.HasPrefix(l, "+++ "):
			file = strings.TrimPrefix(strings.TrimPrefix(l, "+++ "), "b/")
		case strings.HasPrefix(l, "@@ "):
			// @@ -a,b +c,d @@: added lines count up from c.
			if plus := strings.Index(l, " +"); plus >= 0 {
				num := l[plus+2:]
				if j := strings.IndexAny(num, ", "); j >= 0 {
					num = num[:j]
				}
				line, _ = strconv.Atoi(num)
			}
		case strings.HasPrefix(l, "+"):
			text := l[1:]
			if file != "/dev/null" && !brand.skipped(file) {
				if brand.bareHuman(file, text) {
					found = append(found, fmt.Sprintf("%s:%d writes the product as a bare \"Human\"; it is @Human", file, line))
				}
				if strings.HasPrefix(file, webappLocale) && strings.HasSuffix(file, ".yaml") && rawAt(text) {
					found = append(found, fmt.Sprintf("%s:%d has a raw @, which vue-i18n reads as a linked message; write {'@'}", file, line))
				}
			}
			line++
		}
	}
	return found
}
