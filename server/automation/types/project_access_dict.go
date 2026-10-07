package types

import "github.com/crusttech/human/server/pkg/projectaccess"

// The Dict of the automation kinds a project owns: who works on it, for the
// contextual project-member and project-builder roles (pkg/projectaccess).

func (r NgAutomation) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r Trigger) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}
