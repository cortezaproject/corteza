package skills

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed library
var libraryFS embed.FS

type (
	Skill struct {
		Name        string
		Description string
		// Triggers are the tools whose first result carries the skill; a
		// skill with none is read only by name, through system_skill_lookup.
		Triggers []string
		// Announce is one sentence a client reads at initialize, for a skill
		// that must be read before any of its trigger tools is called.
		Announce string
		// Body is what a tool's result carries: the whole skill, or for a
		// skill kept as a folder its SKILL.md, which names its references.
		Body string
		// References are a folder skill's other files, read on request.
		References []*Reference
	}

	// Reference is one file of a folder skill beside its SKILL.md.
	Reference struct {
		Name  string
		Title string
		Body  string
	}

	Registry interface {
		ForTool(toolName string) []*Skill
		All() []*Skill
	}

	registry struct {
		skills    []*Skill
		byTrigger map[string][]*Skill
	}

	frontmatter struct {
		Name        string   `yaml:"name"`
		Description string   `yaml:"description"`
		Triggers    []string `yaml:"triggers"`
		Announce    string   `yaml:"announce"`
	}
)

func LoadLibrary() (Registry, error) {
	return load(libraryFS, "library")
}

// toolAliases maps a tool to the tool whose skills it shares: a project-scoped
// build tool is governed by the same rules as the tool it wraps.
var toolAliases = map[string]string{}

// AliasTool makes alias load source's skills too. Called at registration.
func AliasTool(alias, source string) { toolAliases[alias] = source }

func (r *registry) ForTool(toolName string) []*Skill {
	own := r.byTrigger[toolName]
	src, ok := toolAliases[toolName]
	if !ok {
		return own
	}
	out := append([]*Skill(nil), own...)
	for _, sk := range r.byTrigger[src] {
		dup := false
		for _, o := range own {
			dup = dup || o == sk
		}
		if !dup {
			out = append(out, sk)
		}
	}
	return out
}

func (r *registry) All() []*Skill {
	return r.skills
}

// Reference is the skill's reference of that name, or nil.
func (s *Skill) Reference(name string) *Reference {
	for _, r := range s.References {
		if r.Name == name {
			return r
		}
	}
	return nil
}

// SkillFile is the file that holds a folder skill's own text.
const SkillFile = "SKILL.md"

// load reads a library: each <name>.md is a skill, and each <name>/ folder is
// one whose SKILL.md is its body and whose other .md files are its
// references, one level deep.
func load(fsys fs.FS, dir string) (*registry, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read skill dir: %w", err)
	}

	reg := &registry{byTrigger: make(map[string][]*Skill)}
	seen := make(map[string]bool)

	for _, e := range entries {
		var (
			s   *Skill
			err error
		)
		switch {
		case e.IsDir():
			s, err = loadFolder(fsys, dir+"/"+e.Name())
		case strings.HasSuffix(e.Name(), ".md"):
			s, err = loadFile(fsys, dir+"/"+e.Name())
		default:
			continue
		}
		if err != nil {
			return nil, err
		}
		if seen[s.Name] {
			return nil, fmt.Errorf("duplicate skill name %q", s.Name)
		}
		seen[s.Name] = true
		reg.skills = append(reg.skills, s)
		for _, t := range s.Triggers {
			reg.byTrigger[t] = append(reg.byTrigger[t], s)
		}
	}

	sort.Slice(reg.skills, func(i, j int) bool { return reg.skills[i].Name < reg.skills[j].Name })
	return reg, nil
}

func loadFile(fsys fs.FS, path string) (*Skill, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	s, err := parseSkill(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return s, nil
}

func loadFolder(fsys fs.FS, dir string) (*Skill, error) {
	s, err := loadFile(fsys, dir+"/"+SkillFile)
	if err != nil {
		return nil, err
	}

	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.Name() == SkillFile {
			continue
		}
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			return nil, fmt.Errorf("%s/%s: a skill's references are .md files beside its %s", dir, e.Name(), SkillFile)
		}
		data, err := fs.ReadFile(fsys, dir+"/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("read %s/%s: %w", dir, e.Name(), err)
		}
		body := strings.TrimSpace(string(data))
		title, _, _ := strings.Cut(body, "\n")
		s.References = append(s.References, &Reference{
			Name:  strings.TrimSuffix(e.Name(), ".md"),
			Title: strings.TrimSpace(strings.TrimPrefix(title, "# ")),
			Body:  body,
		})
	}
	return s, nil
}

func parseSkill(data []byte) (*Skill, error) {
	text := string(data)
	if !strings.HasPrefix(text, "---") {
		return nil, fmt.Errorf("missing frontmatter delimiter")
	}
	rest := strings.TrimPrefix(text[3:], "\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, fmt.Errorf("frontmatter not terminated")
	}

	var fm frontmatter
	dec := yaml.NewDecoder(strings.NewReader(rest[:end]))
	// A key the struct does not carry is a typo or a stale field, and either
	// would otherwise load as if it meant something.
	dec.KnownFields(true)
	if err := dec.Decode(&fm); err != nil {
		return nil, fmt.Errorf("frontmatter yaml: %w", err)
	}
	if fm.Name == "" {
		return nil, fmt.Errorf("skill missing name")
	}

	body := strings.TrimSpace(strings.TrimPrefix(rest[end+4:], "\n"))

	return &Skill{
		Name:        fm.Name,
		Description: fm.Description,
		Triggers:    fm.Triggers,
		Announce:    strings.TrimSpace(fm.Announce),
		Body:        body,
	}, nil
}
