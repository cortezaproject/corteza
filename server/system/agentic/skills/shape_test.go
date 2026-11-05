package skills

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// TestLibraryShape holds every skill to the shape a reader can rely on: its
// name is its file or folder name, its description is one sentence a listing
// can show, its body has a title and sections and is long enough to carry
// rules rather than a slogan. Content is reviewed by hand against the tools it
// names; this is the part a test can hold.
func TestLibraryShape(t *testing.T) {
	entries, err := fs.ReadDir(libraryFS, "library")
	require.NoError(t, err)

	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		t.Run(name, func(t *testing.T) {
			path := "library/" + e.Name()
			if e.IsDir() {
				path += "/" + SkillFile
			}
			data, err := fs.ReadFile(libraryFS, path)
			require.NoError(t, err)
			s, err := parseSkill(data)
			require.NoError(t, err)

			require.Equal(t, name, s.Name, "the skill's name is its file or folder name, so system_skill_lookup and the library agree")
			require.GreaterOrEqual(t, len(s.Description), 40, "the description is what a listing shows; one line that says what the skill decides")
			require.LessOrEqual(t, len(s.Description), 260, "a description longer than a sentence is body text")
			require.True(t, strings.HasPrefix(s.Body, "# "), "the body opens with its title")
			require.Contains(t, s.Body, "\n## ", "a skill has sections; one paragraph is a tool description, not a skill")
			require.GreaterOrEqual(t, len(s.Body), 600, "a skill carries working rules; under 600 characters it is a hint")
			for _, text := range append([]string{s.Body}, referenceBodies(t, e)...) {
				require.NotContains(t, text, "TODO")
				require.NotRegexp(t, `[a-z0-9]\*[a-z_]`, text,
					"an asterisk inside a name is prettier pairing a prose underscore with a `name_*` glob — put the underscored words in code spans")
			}
			for _, tr := range s.Triggers {
				require.Regexp(t, `^[a-z][a-z0-9]*(_[a-z0-9]+)+$`, tr, "triggers are tool names")
			}
		})
	}
}

// What a tool's result carries is held to the Agent Skills standard of
// progressive disclosure: a skill's own text stays under 500 lines and about
// 5k tokens, and what is longer moves to references beside its SKILL.md, one
// level deep, each named in the skill's text with when to read it, each
// opening with its title, and a long one with its contents.
func TestLibraryDisclosesProgressively(t *testing.T) {
	reg, err := LoadLibrary()
	require.NoError(t, err)

	for _, s := range reg.All() {
		t.Run(s.Name, func(t *testing.T) {
			require.LessOrEqual(t, strings.Count(s.Body, "\n")+1, 500, "a skill's own text stays under 500 lines; move detail to a reference")
			require.LessOrEqual(t, len(s.Body), 20000, "a skill's own text stays near 5k tokens; move detail to a reference")

			if len(s.References) == 0 {
				return
			}
			_, refs, ok := strings.Cut(s.Body, "\n## References\n")
			require.True(t, ok, "a skill with references names them under ## References, last")
			require.Contains(t, refs, `"skill": "`+s.Name+`", "file": "<name>"`, "the References section says how to read one")
			for _, r := range s.References {
				require.Contains(t, refs, "- `"+r.Name+"` — ", "every reference is named, with when to read it")
				require.True(t, strings.HasPrefix(r.Body, "# "), r.Name+" opens with its title")
				require.NotEmpty(t, r.Title)
				require.NotContains(t, r.Body, "\n## "+r.Title+"\n", r.Name+" names its title once")
				if lines := strings.Count(r.Body, "\n") + 1; lines > 100 {
					subs := regexp.MustCompile(`(?m)^#{2,3} (.+)$`).FindAllStringSubmatch(r.Body, -1)
					if len(subs) < 2 {
						continue
					}
					contents := regexp.MustCompile(`(?m)^Contents: .+$`).FindString(r.Body)
					require.NotEmpty(t, contents, r.Name+" is over 100 lines with sections, so it lists them up front")
					for _, sub := range subs {
						require.Contains(t, contents, sub[1], r.Name+": the contents names every section")
					}
				}
			}
		})
	}
}

func referenceBodies(t *testing.T, e fs.DirEntry) (out []string) {
	if !e.IsDir() {
		return nil
	}
	refs, err := fs.ReadDir(libraryFS, "library/"+e.Name())
	require.NoError(t, err)
	for _, r := range refs {
		if r.Name() == SkillFile {
			continue
		}
		data, err := fs.ReadFile(libraryFS, "library/"+e.Name()+"/"+r.Name())
		require.NoError(t, err)
		out = append(out, string(data))
	}
	return out
}

// A folder skill's references are .md files beside its SKILL.md, never in a
// folder of their own: a reference of a reference is a read the model skips.
func TestLoadFolderRefusesNestedReferences(t *testing.T) {
	fsys := fstest.MapFS{
		"lib/a_b/SKILL.md":    {Data: []byte("---\nname: a_b\n---\n# A\n\n## B\n")},
		"lib/a_b/deeper/x.md": {Data: []byte("# X\n")},
		"lib/c_d/SKILL.md":    {Data: []byte("---\nname: c_d\n---\n# C\n\n## D\n")},
		"lib/c_d/one_more.md": {Data: []byte("# One more\n\nText.\n")},
	}
	_, err := load(fsys, "lib")
	require.ErrorContains(t, err, "deeper")

	delete(fsys, "lib/a_b/deeper/x.md")
	reg, err := load(fsys, "lib")
	require.NoError(t, err)
	var cd *Skill
	for _, s := range reg.All() {
		if s.Name == "c_d" {
			cd = s
		}
	}
	require.NotNil(t, cd)
	require.Equal(t, "# C\n\n## D", cd.Body)
	require.Equal(t, "One more", cd.Reference("one_more").Title)
	require.Nil(t, cd.Reference("nope"))
}

// TestParseSkillRejectsUnknownFrontmatter: a field the loader does not read
// fails the load rather than being carried as decoration.
func TestParseSkillRejectsUnknownFrontmatter(t *testing.T) {
	_, err := parseSkill([]byte("---\nname: x\nimportance: high\ntriggers: [a_b]\n---\n# x\n\n## y\n"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "importance")
}
