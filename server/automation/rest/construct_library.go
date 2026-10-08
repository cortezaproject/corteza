package rest

import (
	"context"

	"github.com/crusttech/human/server/automation/rest/request"
	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
)

type (
	ConstructLibrary struct {
		reg interface {
			Functions() []types.ConstructFunction
			Triggers() []types.ConstructTrigger
		}
	}

	cFunctionSetPayload struct {
		Set []types.ConstructFunction `json:"set"`
	}
	cTriggerSetPayload struct {
		Set []types.ConstructTrigger `json:"set"`
	}
)

func (ConstructLibrary) New() *ConstructLibrary {
	ctrl := &ConstructLibrary{reg: service.ConstructLibrary()}
	return ctrl
}

// Functions are the library's functions, offering only the configured
// connections of the project asked for.
func (ctrl *ConstructLibrary) Functions(_ context.Context, r *request.ConstructLibraryFunctions) (interface{}, error) {
	set := append([]types.ConstructFunction(nil), ctrl.reg.Functions()...)
	for i := range set {
		set[i].Segments = types.ScopeSegments(set[i].Segments, r.ProjectID)
	}
	return cFunctionSetPayload{Set: set}, nil
}

// Triggers are the library's triggers, offering only the configured
// connections of the project asked for.
func (ctrl *ConstructLibrary) Triggers(_ context.Context, r *request.ConstructLibraryTriggers) (interface{}, error) {
	set := append([]types.ConstructTrigger(nil), ctrl.reg.Triggers()...)
	for i := range set {
		set[i].Segments = types.ScopeSegments(set[i].Segments, r.ProjectID)
	}
	return cTriggerSetPayload{Set: set}, nil
}
