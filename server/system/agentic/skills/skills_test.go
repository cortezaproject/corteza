package skills

import (
	"testing"
)

func TestLoadLibrary(t *testing.T) {
	reg, err := LoadLibrary()
	if err != nil {
		t.Fatalf("load library: %v", err)
	}

	all := reg.All()
	if len(all) == 0 {
		t.Fatal("expected at least one skill")
	}

	found := false
	for _, s := range all {
		if s.Name == "page_building" {
			found = true
		}
	}
	if !found {
		t.Fatal("page_building skill missing")
	}

	hits := reg.ForTool("compose_page_create")
	if len(hits) == 0 {
		t.Fatal("compose_page_create should activate at least one skill")
	}
}

func TestParseSkill(t *testing.T) {
	src := []byte(`---
name: demo
description: A test
triggers:
  - foo_tool
---

Body text here.`)

	s, err := parseSkill(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if s.Name != "demo" {
		t.Errorf("name = %q, want demo", s.Name)
	}
	if len(s.Triggers) != 1 || s.Triggers[0] != "foo_tool" {
		t.Errorf("triggers = %v", s.Triggers)
	}
	if s.Body != "Body text here." {
		t.Errorf("body = %q", s.Body)
	}
}

func TestParseSkillRejectsMissingName(t *testing.T) {
	src := []byte(`---
triggers:
  - foo
---

body`)
	if _, err := parseSkill(src); err == nil {
		t.Fatal("expected error for missing name")
	}
}

func TestParseSkillRejectsNoTriggers(t *testing.T) {
	src := []byte(`---
name: x
---

body`)
	if _, err := parseSkill(src); err == nil {
		t.Fatal("expected error for missing triggers")
	}
}

// custom_app is written before any of its trigger tools runs, so it has to be
// announced at initialize; a skill with no announce line stays out of it.
func TestAnnounceIsParsedAndOptional(t *testing.T) {
	reg, err := LoadLibrary()
	if err != nil {
		t.Fatalf("load library: %v", err)
	}

	byName := map[string]*Skill{}
	for _, s := range reg.All() {
		byName[s.Name] = s
	}

	if app := byName["custom_app"]; app == nil || app.Announce == "" {
		t.Fatal("custom_app must carry an announce line")
	}
	if layout := byName["page_layout"]; layout == nil || layout.Announce != "" {
		t.Fatal("page_layout carries no announce line")
	}
}

func TestForToolFollowsAnAlias(t *testing.T) {
	lib, err := LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	AliasTool("system_project_module_create", "compose_module_create")
	t.Cleanup(func() { delete(toolAliases, "system_project_module_create") })

	var names []string
	for _, s := range lib.ForTool("system_project_module_create") {
		names = append(names, s.Name)
	}
	for _, want := range []string{"project_setup", "module_building"} {
		found := false
		for _, n := range names {
			found = found || n == want
		}
		if !found {
			t.Fatalf("skills for the project module tool = %v, missing %s", names, want)
		}
	}
}
