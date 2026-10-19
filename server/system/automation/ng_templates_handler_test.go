package automation

import (
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

type fakeTemplatesConstructReg struct {
	funcs []atypes.ConstructFunction
}

func (r *fakeTemplatesConstructReg) AddFunctions(ff ...atypes.ConstructFunction) {
	r.funcs = append(r.funcs, ff...)
}

func (r *fakeTemplatesConstructReg) AddTriggers(tt ...atypes.ConstructTrigger) {}

func templateConstructRefs(ff []atypes.ConstructFunction) []string {
	out := make([]string, len(ff))
	for i := range ff {
		out[i] = ff[i].Ref
	}
	return out
}

// Find Template and Render Template (plus the Email-group Send From Template)
// are exposed in the TAQ picker; the template CRUD functions stay out of the
// catalogue.
func TestNgTemplatesHandler_RegistersFunctions(t *testing.T) {
	req := require.New(t)

	reg := &fakeTemplatesConstructReg{}
	NgTemplatesHandler(reg, nil, nil, nil)

	refs := templateConstructRefs(reg.funcs)
	req.ElementsMatch([]string{"templatesLookup", "templatesRender", "ngEmailSendFromTemplate"}, refs)
	req.NotContains(refs, "templatesCreate")
	req.NotContains(refs, "templatesUpdate")
	req.NotContains(refs, "templatesDelete")
	req.NotContains(refs, "templatesSearch")
}

// Find Template takes the template dropdown and returns the resolved template.
func TestNgTemplatesHandler_LookupDropdownAndOutput(t *testing.T) {
	req := require.New(t)

	fn := ngTemplatesHandler{}.Lookup()

	var outs []string
	for _, r := range fn.Results {
		outs = append(outs, r.ArgumentName)
	}
	req.ElementsMatch([]string{"template"}, outs)

	byArg := map[string]atypes.SectionElementInput{}
	for _, el := range fn.Segments[0].Sections[0].Elements {
		byArg[el.Input.Argument] = el.Input
	}
	req.Equal("TemplateSelector", byArg["lookup"].Type)
}

// Render Template exposes the rendered document, the variables, and the resolved
// template as outputs, and its lookup field renders as the template dropdown.
func TestNgTemplatesHandler_RenderOutputsAndDropdown(t *testing.T) {
	req := require.New(t)

	fn := ngTemplatesHandler{}.Render()

	var outs []string
	for _, r := range fn.Results {
		outs = append(outs, r.ArgumentName)
	}
	req.ElementsMatch([]string{"content", "document", "variables", "template"}, outs)

	byArg := map[string]atypes.SectionElementInput{}
	for _, el := range fn.Segments[0].Sections[0].Elements {
		byArg[el.Input.Argument] = el.Input
	}
	req.Equal("TemplateSelector", byArg["lookup"].Type)
	req.Equal("DocumentType", byArg["documentType"].Type)
	req.Equal("TemplateVariables", byArg["variables"].Type)
	req.Equal("lookup", byArg["variables"].Context.DependsOn["templateId"])
	req.Equal("RenderOptions", byArg["options"].Type)
	// Options knows the chosen output type so it can show only for PDF.
	req.Equal("documentType", byArg["options"].Context.DependsOn["documentType"])
}
