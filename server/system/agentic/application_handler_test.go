package agentic

import (
	"strings"
	"testing"
	"unicode/utf8"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/skills"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleApp = `<!doctype html>
<html><body><div id="app"></div>
<script src="https://cdnjs.cloudflare.com/ajax/libs/chart.js/4.4.1/chart.umd.min.js"></script>
<script>
window.SAMPLE = { 'records.list': () => ({ records: [], refs: {} }) }
window.human = window.human || (() => { return {} })()
</script>
</body></html>`

func TestApplicationSourcePatchReplacesTheOneMatch(t *testing.T) {
	out, err := applyApplicationSourcePatch("<h1>Leads</h1><p>Leads by owner</p>", "<h1>Leads</h1>", "<h1>Deals</h1>")
	require.NoError(t, err)
	assert.Equal(t, "<h1>Deals</h1><p>Leads by owner</p>", out)
}

func TestApplicationSourcePatchDeletesOnAnEmptyReplacement(t *testing.T) {
	out, err := applyApplicationSourcePatch("<h1>Leads</h1><hr>", "<hr>", "")
	require.NoError(t, err)
	assert.Equal(t, "<h1>Leads</h1>", out)
}

func TestApplicationSourcePatchRefusesNoMatch(t *testing.T) {
	_, err := applyApplicationSourcePatch(sampleApp, "<h1>Missing</h1>", "x")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not appear")
	assert.Contains(t, err.Error(), "system_application_source_get")
}

// The count is in the message because it is the only thing that tells the
// caller how much more surrounding text to include.
func TestApplicationSourcePatchRefusesSeveralMatchesAndSaysHowMany(t *testing.T) {
	_, err := applyApplicationSourcePatch("<td>-</td><td>-</td><td>-</td>", "<td>-</td>", "<td>0</td>")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "matches 3 times")
}

func TestApplicationSourcePatchRefusesAnEmptyOldString(t *testing.T) {
	_, err := applyApplicationSourcePatch(sampleApp, "", "x")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "old_string is empty")
}

func TestApplicationSourcePatchRefusesAnApplicationWithNoSource(t *testing.T) {
	_, err := applyApplicationSourcePatch("", "<h1>Leads</h1>", "x")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no source stored yet")
}

func TestCustomApplicationNeedsURL(t *testing.T) {
	custom := func(url string) *sysTypes.Application {
		return &sysTypes.Application{
			ID:    42,
			Unify: &sysTypes.ApplicationUnify{Kind: sysService.ApplicationKindCustom, Url: url},
		}
	}

	assert.True(t, customApplicationNeedsURL(custom("")))
	assert.False(t, customApplicationNeedsURL(custom("app/7")), "an explicit url is the caller's")
	assert.False(t, customApplicationNeedsURL(&sysTypes.Application{ID: 42, Unify: &sysTypes.ApplicationUnify{}}))
	assert.False(t, customApplicationNeedsURL(&sysTypes.Application{ID: 42}))
	assert.Equal(t, "app/42", sysService.CustomApplicationPath(42))
}

func TestApplicationHandlerRegistersTheSourceTools(t *testing.T) {
	reg := &stubRegistrar{}
	ApplicationHandler(reg)

	get, ok := reg.byName("system_application_source_get")
	require.True(t, ok)
	assert.Equal(t, hmcp.RiskRead, hmcp.RiskOf(get))
	assert.Equal(t, []hmcp.Group{hmcp.GroupConfiguring}, hmcp.GroupsOf(get))

	set, ok := reg.byName("system_application_source_set")
	require.True(t, ok)
	assert.Equal(t, hmcp.RiskWrite, hmcp.RiskOf(set))
	assert.Equal(t, []hmcp.Group{hmcp.GroupConfiguring}, hmcp.GroupsOf(set))

	// Every argument the handler reads has to be declared, or
	// rejectUnknownArguments refuses the call before it arrives.
	for _, arg := range []string{"application", "source", "old_string", "new_string", "namespace", "modules"} {
		assert.Containsf(t, set.InputSchema.Properties, arg, "system_application_source_set must declare %q", arg)
	}
}

func TestApplicationHandlerRegistersThePublicTools(t *testing.T) {
	reg := &stubRegistrar{}
	ApplicationHandler(reg)

	set, ok := reg.byName("system_application_public_set")
	require.True(t, ok)
	assert.Equal(t, hmcp.RiskWrite, hmcp.RiskOf(set))
	assert.Equal(t, []hmcp.Group{hmcp.GroupConfiguring}, hmcp.GroupsOf(set))
	for _, arg := range []string{"application", "enabled", "run_as", "calls_per_minute", "writes_per_minute", "regenerate"} {
		assert.Containsf(t, set.InputSchema.Properties, arg, "system_application_public_set must declare %q", arg)
	}

	// A check reads, so a session capped at read can still ask what visitors
	// would be able to do.
	check, ok := reg.byName("system_application_public_check")
	require.True(t, ok)
	assert.Equal(t, hmcp.RiskRead, hmcp.RiskOf(check))
	for _, arg := range []string{"application", "run_as"} {
		assert.Containsf(t, check.InputSchema.Properties, arg, "system_application_public_check must declare %q", arg)
	}
}

func TestLimitArg(t *testing.T) {
	for _, ok := range []any{float64(1), float64(600), "30"} {
		n, err := limitArg(map[string]any{"x": ok}, "x")
		require.NoError(t, err)
		assert.Positive(t, n)
	}
	for _, bad := range []any{float64(0), float64(-3), float64(2.5), "ten", nil} {
		_, err := limitArg(map[string]any{"x": bad}, "x")
		assert.Errorf(t, err, "%v", bad)
	}
}

// indentedBlockContaining returns the run of indented lines holding marker.
func indentedBlockContaining(body, marker string) string {
	var block []string
	for _, line := range strings.Split(body, "\n") {
		switch {
		case strings.HasPrefix(line, "    "):
			block = append(block, strings.TrimPrefix(line, "    "))
		case strings.TrimSpace(line) == "" && len(block) > 0:
			block = append(block, "")
		default:
			if joined := strings.Join(block, "\n"); strings.Contains(joined, marker) {
				return joined
			}
			block = nil
		}
	}
	if joined := strings.Join(block, "\n"); strings.Contains(joined, marker) {
		return joined
	}
	return ""
}

func TestTheSkillsBridgeSnippetSurvivesTheSourceGuard(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	var skill *skills.Skill
	for _, s := range lib.All() {
		if s.Name == "custom_app" {
			skill = s
		}
	}
	require.NotNil(t, skill, "the custom_app skill is missing from the library")
	// The application tools reach the skill; the public tools open an app to
	// visitors. Modelling and page building do not carry it: an MCP client is
	// told to read it at initialize, and anyone else asks for it by name.
	assert.ElementsMatch(t, []string{
		"system_application_create",
		"system_application_update",
		"system_application_source_set",
		"system_application_source_get",
		"system_application_public_set",
		"system_application_public_check",
	}, skill.Triggers)

	require.NotNil(t, skill.Reference("bridge"), "custom_app keeps its bridge in a reference")
	snippet := indentedBlockContaining(skill.Reference("bridge").Body, "human:hello")
	require.NotEmpty(t, snippet,
		"the bridge snippet was not found in the custom_app skill as an indented block; "+
			"this test is asserting nothing until it is")

	require.NoError(t, sysService.CheckApplicationSource("<script>\n"+snippet+"\n</script>", nil, sysService.ApplicationSourceMaxSize))
}

// Read part by part, a page comes back whole, each part fits one result
// however much of it encoding/json escapes, and no part splits a character.
func TestSourcePartsJoinBackAndFitOneResult(t *testing.T) {
	for name, source := range map[string]string{
		"escaped":   strings.Repeat("<a href=\"x\">&</a>\n", 60*1024),
		"multibyte": strings.Repeat("čšž—😀", 50*1024),
		"plain":     strings.Repeat("x", 3*1024*1024),
	} {
		t.Run(name, func(t *testing.T) {
			var (
				joined strings.Builder
				offset = 0
				parts  = 0
			)
			for {
				part, start, next, err := sourcePart(source, offset, 0, sourcePartBudget)
				require.NoError(t, err)
				require.Equal(t, offset, start)
				require.True(t, utf8.ValidString(part))

				res, err := toolkit.JSONResult(applicationSourcePayload{Source: part, SourceMeta: &sysTypes.ApplicationSourceMeta{}})
				require.NoError(t, err, "part %d at %d", parts, offset)
				require.NotNil(t, res)

				joined.WriteString(part)
				parts++
				if next < 0 {
					break
				}
				require.Greater(t, next, offset)
				offset = next
			}
			require.Equal(t, source, joined.String())
			require.Greater(t, parts, 1)
		})
	}
}

func TestSourcePartWholeWhenItFits(t *testing.T) {
	part, start, next, err := sourcePart(sampleApp, 0, 0, sourcePartBudget)
	require.NoError(t, err)
	assert.Equal(t, sampleApp, part)
	assert.Equal(t, 0, start)
	assert.Equal(t, -1, next)

	part, _, next, err = sourcePart("", 0, 0, sourcePartBudget)
	require.NoError(t, err)
	assert.Equal(t, "", part)
	assert.Equal(t, -1, next)
}

func TestSourcePartLengthAndOffsets(t *testing.T) {
	part, _, next, err := sourcePart("abcdef", 1, 2, sourcePartBudget)
	require.NoError(t, err)
	assert.Equal(t, "bc", part)
	assert.Equal(t, 3, next)

	// an offset inside a character starts at that character
	part, start, _, err := sourcePart("ač", 2, 0, sourcePartBudget)
	require.NoError(t, err)
	assert.Equal(t, 1, start)
	assert.Equal(t, "č", part)

	// a length shorter than the character still returns it
	part, _, next, err = sourcePart("čx", 0, 1, sourcePartBudget)
	require.NoError(t, err)
	assert.Equal(t, "č", part)
	assert.Equal(t, 2, next)

	_, _, _, err = sourcePart("abc", 3, 0, sourcePartBudget)
	assert.ErrorContains(t, err, "outside the page")
	_, _, _, err = sourcePart("abc", -1, 0, sourcePartBudget)
	assert.ErrorContains(t, err, "outside the page")
}

func TestSourceGetDeclaresItsRangeArguments(t *testing.T) {
	reg := &stubRegistrar{}
	ApplicationHandler(reg)
	get, ok := reg.byName("system_application_source_get")
	require.True(t, ok)
	for _, arg := range []string{"application", "offset", "length"} {
		assert.Containsf(t, get.InputSchema.Properties, arg, "system_application_source_get must declare %q", arg)
	}
}

func TestApplyApplicationMeta(t *testing.T) {
	app := &sysTypes.Application{}
	require.NoError(t, applyApplicationMeta(app, map[string]any{"icon": "pi pi-box", "color": "teal", "description": "Guides for **readers**"}))
	require.Equal(t, "pi pi-box", app.Meta.Icon)
	require.Equal(t, "teal", app.Meta.Color)
	require.Equal(t, "Guides for **readers**", app.Meta.Description)

	require.NoError(t, applyApplicationMeta(app, map[string]any{"icon": ""}))
	require.Empty(t, app.Meta.Icon)
	require.Equal(t, "teal", app.Meta.Color)
	require.Equal(t, "Guides for **readers**", app.Meta.Description, "a description not given is kept")

	require.NoError(t, applyApplicationMeta(app, map[string]any{"description": ""}))
	require.Empty(t, app.Meta.Description, "an empty description clears it")

	require.Error(t, applyApplicationMeta(app, map[string]any{"color": "not-a-hue"}))
}

func TestApplicationToolsTakeADescription(t *testing.T) {
	reg := &stubRegistrar{}
	ApplicationHandler(reg)
	for _, name := range []string{"system_application_create", "system_application_update"} {
		tool, ok := reg.byName(name)
		require.True(t, ok, name)
		assert.Containsf(t, tool.InputSchema.Properties, "description", "%s must declare description", name)
	}
}
