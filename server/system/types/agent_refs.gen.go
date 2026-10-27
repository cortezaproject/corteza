package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/resourceref"
)

// ResourceRefs returns configuration-level references to other resources
func (r Agent) ResourceRefs() (out []resourceref.Ref) {
	for _, id := range r.Behavior.KnowledgeBases {
		out = resourceref.Append(out, resourceref.Make(
			resourceref.KindKnowledgeBase, id, resourceref.ReasonAgentKnowledgeBase,
		))
	}
	out = resourceref.Append(out, resourceref.Make(
		resourceref.KindLlmProvider, r.Execution.Model.LLMProviderID, resourceref.ReasonAgentLlmProvider,
	))
	return r.resourceRefsExt(out)
}
