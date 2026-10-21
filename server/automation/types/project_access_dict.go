package types

import "github.com/crusttech/human/server/pkg/projectaccess"

// The Dict of the automation kinds a project owns: who works on it, for the
// contextual project-member and project-builder roles (pkg/projectaccess).

// AutomationSections are the console sections workflows and TAQs are shown
// in; read on one of them lets a project role see them.
var AutomationSections = []string{"build.automations"}

func (r NgAutomation) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, AutomationSections...)
}

func (r Trigger) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}
