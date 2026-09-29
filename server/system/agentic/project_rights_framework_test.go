package agentic

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRightsFrameworkMatchesWebapp holds the embedded copy of the built-in
// framework to the webapp's taxonomy keys, per taxonomy and in order, in every
// section that carries the taxonomy. The webapp files are outside the Go
// module, so run with -count=1 after editing them.
func TestRightsFrameworkMatchesWebapp(t *testing.T) {
	sections := filepath.Join("..", "..", "..", "client", "web", "unify", "src", "sections")
	var found bool
	for _, section := range []string{"project", "project_old"} {
		path := filepath.Join(sections, section, "config", "friaTaxonomies.js")
		body, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		found = true
		t.Run(section, func(t *testing.T) { assertRightsKeys(t, path, body) })
	}
	if !found {
		t.Skip("webapp taxonomies are not in this checkout")
	}
}

func assertRightsKeys(t *testing.T, path string, body []byte) {
	keyRe := regexp.MustCompile(`key: '([^']+)'`)
	webKeys := func(name string) []string {
		m := regexp.MustCompile(`(?s)export const ` + name + ` = \[(.*?)\n\]`).FindSubmatch(body)
		require.NotNil(t, m, "no exported array %s in %s", name, path)
		var out []string
		for _, k := range keyRe.FindAllSubmatch(m[1], -1) {
			out = append(out, string(k[1]))
		}
		return out
	}
	optionKeys := func(oo []rightsOption) (out []string) {
		for _, o := range oo {
			out = append(out, o.Key)
		}
		return
	}

	var rightKeys []string
	chapters := map[string]bool{}
	for _, c := range rightsChapters {
		chapters[c.Key] = true
	}
	for _, v := range rightsValues {
		rightKeys = append(rightKeys, v.Key)
		assert.True(t, chapters[v.Chapter], "right %s files under unknown chapter %q", v.Key, v.Chapter)
	}

	assert.Equal(t, webKeys("RIGHTS_CHAPTERS"), optionKeys(rightsChapters), "RIGHTS_CHAPTERS")
	assert.Equal(t, webKeys("FUNDAMENTAL_RIGHTS"), rightKeys, "FUNDAMENTAL_RIGHTS")
	assert.Equal(t, webKeys("VULNERABLE_GROUPS"), optionKeys(rightsGroups), "VULNERABLE_GROUPS")
	assert.Equal(t, webKeys("AI_HARM_VECTORS"), optionKeys(rightsVectors), "AI_HARM_VECTORS")
	assert.Equal(t, webKeys("TRIGGER_CONDITIONS"), optionKeys(rightsTriggers), "TRIGGER_CONDITIONS")
	assert.Equal(t, webKeys("IMPACTED_PARTIES"), optionKeys(rightsParties), "IMPACTED_PARTIES")

	// Benefit taxonomies are plain key lists mapped into options.
	listKeys := func(name string) []string {
		m := regexp.MustCompile(`(?s)export const ` + name + ` = \[(.*?)\]\.map`).FindSubmatch(body)
		if m == nil {
			return nil
		}
		var out []string
		for _, k := range regexp.MustCompile(`'([^']+)'`).FindAllSubmatch(m[1], -1) {
			out = append(out, string(k[1]))
		}
		return out
	}
	if web := listKeys("BENEFIT_ENABLERS"); web != nil {
		assert.Equal(t, web, optionKeys(rightsBenefitEnablers), "BENEFIT_ENABLERS")
		assert.Equal(t, listKeys("BENEFIT_VECTORS"), optionKeys(rightsBenefitVectors), "BENEFIT_VECTORS")
	}
}

func TestRiskFrameworkLookupServesOptionKeys(t *testing.T) {
	t.Run("handle rights returns the built-in framework with taxonomy keys", func(t *testing.T) {
		withRecordFakes(t)
		out, err := projectTools(t).call(t, "system_project_risk_framework_lookup", map[string]any{
			"projectID": pid(draftProjectID), "handle": "rights",
		})
		require.NoError(t, err)

		assert.Equal(t, "rights", out["handle"])
		assert.Equal(t, true, out["builtIn"])
		assert.Contains(t, out["values"], map[string]any{
			"key": "humanDignity", "chapter": "Dignity", "label": "Human Dignity", "ref": "Charter Art. 1 · ECHR Preamble",
		})
		assert.Contains(t, out["groups"], map[string]any{"key": "childrenMinors", "label": "Children & Minors"})
		assert.Contains(t, out["parties"], map[string]any{"key": "employeesWorkers", "label": "Employees / Workers"})
		assert.Contains(t, out["triggersHarm"], map[string]any{"key": "modelDrift", "label": "Model Drift"})
		assert.Contains(t, out["vectorsHarm"], map[string]any{"key": "scaleAutomation", "label": "Scale & Automation"})
		assert.Contains(t, out["triggersBenefit"], map[string]any{"key": "consistencyAtScale", "label": "Consistency at Scale"})
		assert.Contains(t, out["vectorsBenefit"], map[string]any{"key": "scaleReach", "label": "Scale & Reach"})
		assert.Len(t, out["chapters"], len(rightsChapters))
	})

	t.Run("a list starts with the built-in framework", func(t *testing.T) {
		withRecordFakes(t)
		out, err := projectTools(t).call(t, "system_project_risk_framework_lookup", map[string]any{
			"projectID": pid(draftProjectID),
		})
		require.NoError(t, err)

		items := out["riskFrameworks"].([]any)
		require.NotEmpty(t, items)
		first := items[0].(map[string]any)
		assert.Equal(t, "rights", first["handle"])
		assert.Equal(t, true, first["builtIn"])
		assert.NotContains(t, first, "riskFrameworkID")
		assert.Equal(t, "cbd", items[1].(map[string]any)["handle"])
	})

	t.Run("a custom framework's options carry their label as key", func(t *testing.T) {
		fakes := withRecordFakes(t)
		fakes.frameworks.rows[41].Meta.Parties = []string{"Local communities"}
		out, err := projectTools(t).call(t, "system_project_risk_framework_lookup", map[string]any{
			"projectID": pid(draftProjectID), "riskFrameworkID": pid(41),
		})
		require.NoError(t, err)

		assert.Equal(t, []any{map[string]any{"key": "Habitat", "chapter": "Conservation", "label": "Habitat", "ref": "Art. 8"}}, out["values"])
		assert.Equal(t, []any{map[string]any{"key": "Local communities", "label": "Local communities"}}, out["parties"])
		assert.NotContains(t, out, "builtIn")
	})
}

func TestRiskScenarioOptionsAreCheckedAgainstTheFramework(t *testing.T) {
	// cbdFakes gives the draft project's custom framework "cbd" (ID 41) an
	// option in every list a scenario picks from.
	cbdFakes := func(t *testing.T) recordFakes {
		f := withRecordFakes(t)
		f.frameworks.rows[41].Meta = sysTypes.ProjectRiskFrameworkMeta{
			Chapters:        []string{"Conservation"},
			Values:          []sysTypes.ProjectRiskFrameworkValue{{Chapter: "Conservation", Label: "Habitat", Ref: "Art. 8"}},
			Parties:         []string{"Local communities"},
			Groups:          []sysTypes.ProjectRiskFrameworkGroup{{Label: "Indigenous peoples"}},
			TriggersHarm:    []sysTypes.ProjectRiskFrameworkOption{{Label: "Land clearing"}},
			VectorsHarm:     []sysTypes.ProjectRiskFrameworkOption{{Label: "Runoff"}},
			TriggersBenefit: []sysTypes.ProjectRiskFrameworkOption{{Label: "Restoration funding"}},
			VectorsBenefit:  []sysTypes.ProjectRiskFrameworkOption{{Label: "Rewilding"}},
		}
		return f
	}

	accepted := []struct {
		name string
		args map[string]any
	}{
		{"rights: taxonomy keys in every list", map[string]any{
			"rights": []any{"humanDignity", "nonDiscrimination"}, "vulnerableGroups": `["childrenMinors"]`,
			"impactedParties": []any{"employeesWorkers"}, "triggerTypes": []any{"modelDrift"}, "harmVectors": []any{"scaleAutomation"},
		}},
		{"rights: benefit enablers and vectors", map[string]any{
			"kind": "benefit", "triggerTypes": []any{"consistencyAtScale"}, "harmVectors": []any{"scaleReach"},
		}},
		{"custom harm: option labels", map[string]any{
			"framework": "cbd", "rights": []any{"Habitat"}, "vulnerableGroups": []any{"Indigenous peoples"},
			"impactedParties": []any{"Local communities"}, "triggerTypes": []any{"Land clearing"}, "harmVectors": []any{"Runoff"},
		}},
		{"custom benefit: benefit enablers and vectors", map[string]any{
			"framework": "cbd", "kind": "benefit", "triggerTypes": []any{"Restoration funding"}, "harmVectors": []any{"Rewilding"},
		}},
	}
	for _, c := range accepted {
		t.Run("accepts "+c.name, func(t *testing.T) {
			fakes := cbdFakes(t)
			args := map[string]any{"projectID": pid(draftProjectID), "title": "Scenario"}
			for k, v := range c.args {
				args[k] = v
			}
			_, err := projectTools(t).call(t, "system_project_risk_scenario_create", args)
			require.NoError(t, err)
			require.Len(t, fakes.scenarios.created, 1)
		})
	}

	refused := []struct {
		name string
		args map[string]any
		msg  string
	}{
		{"rights: an unknown key", map[string]any{"rights": []any{"humanDignity", "made-up"}},
			`rights holds "made-up", not an option key of the "rights" framework's values; call system_project_risk_framework_lookup with handle "rights"`},
		{"rights: a name that is neither key nor label", map[string]any{"vulnerableGroups": []any{"Minors in general"}},
			`vulnerableGroups holds "Minors in general"`},
		{"rights: a harm trigger on a benefit scenario", map[string]any{"kind": "benefit", "triggerTypes": []any{"modelDrift"}},
			`the "rights" framework's triggersBenefit`},
		{"custom: a built-in key", map[string]any{"framework": "cbd", "rights": []any{"humanDignity"}},
			`rights holds "humanDignity", not an option key of the "cbd" framework's values; call system_project_risk_framework_lookup with riskFrameworkID "41"`},
		{"custom: a harm trigger on a benefit", map[string]any{"framework": "cbd", "kind": "benefit", "triggerTypes": []any{"Land clearing"}},
			`the "cbd" framework's triggersBenefit`},
		{"an unknown framework", map[string]any{"framework": "nope", "rights": []any{"Habitat"}},
			`framework "nope" is not a framework of project 1; call system_project_risk_framework_lookup`},
	}
	for _, c := range refused {
		t.Run("refuses "+c.name, func(t *testing.T) {
			fakes := cbdFakes(t)
			args := map[string]any{"projectID": pid(draftProjectID), "title": "Scenario"}
			for k, v := range c.args {
				args[k] = v
			}
			_, err := projectTools(t).call(t, "system_project_risk_scenario_create", args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.msg)
			assert.Zero(t, fakes.writes())
		})
	}

	t.Run("update: moving a scenario to another framework re-checks its stored lists", func(t *testing.T) {
		fakes := cbdFakes(t)
		fakes.scenarios.rows[31].Meta.VulnerableGroups = nil
		fakes.scenarios.rows[31].Meta.HarmVectors = nil

		_, err := projectTools(t).call(t, "system_project_risk_scenario_update", map[string]any{
			"projectID": pid(draftProjectID), "riskScenarioID": pid(31), "framework": "cbd",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `rights holds "humanDignity"`)

		_, err = projectTools(t).call(t, "system_project_risk_scenario_update", map[string]any{
			"projectID": pid(draftProjectID), "riskScenarioID": pid(31), "framework": "cbd", "rights": []any{"Habitat"},
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"Habitat"}, fakes.scenarios.updated[0].Meta.Rights)
	})

	t.Run("update: a list sent is checked, one left alone is not", func(t *testing.T) {
		fakes := cbdFakes(t)
		// Scenario 31 stores groups and vectors that are not taxonomy keys.
		_, err := projectTools(t).call(t, "system_project_risk_scenario_update", map[string]any{
			"projectID": pid(draftProjectID), "riskScenarioID": pid(31), "rights": []any{"rightToLife"},
		})
		require.NoError(t, err)

		_, err = projectTools(t).call(t, "system_project_risk_scenario_update", map[string]any{
			"projectID": pid(draftProjectID), "riskScenarioID": pid(31), "rights": []any{"Right to Everything"},
		})
		require.Error(t, err)
		assert.Len(t, fakes.scenarios.updated, 1)
	})
}

func TestSetNameList_AcceptsLookupOutput(t *testing.T) {
	var got []string
	err := setNameList(map[string]any{"parties": `["Residents", {"key":"Farmers","label":"Farmers"}, {"key":"Only key"}]`}, "parties", &got)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Residents", "Farmers", "Only key"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
