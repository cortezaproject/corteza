// Package systemagents is the catalogue of agents that ship with @Human, and the
// provisioning that keeps each instance's copies in step with it.
package systemagents

import (
	_ "embed"

	"github.com/crusttech/human/server/system/types"
)

// Definition is one shipped agent as the release describes it.
type Definition struct {
	Handle      string
	Name        string
	Description string
	Prompt      string
	Tools       []types.AgentAccessTool
}

//go:embed assistant.md
var assistantPrompt string

// AssistantHandle is the handle of the @Human Assistant.
const AssistantHandle = "human_assistant"

// Catalogue is every agent @Human ships.
var Catalogue = []Definition{
	{
		Handle:      AssistantHandle,
		Name:        "@Human Assistant",
		Description: "Helps with whatever is open on screen: explains it, finds things, changes them and builds what comes next. Anything that changes data asks first.",
		Prompt:      assistantPrompt,
		// Every tool the person could use themselves. Reads run without
		// asking; anything that writes or deletes asks every time.
		Tools: []types.AgentAccessTool{
			{Group: "usage", MaxRisk: "destructive"},
			{Group: "configuring", MaxRisk: "destructive"},
			{Group: "project", MaxRisk: "destructive"},
		},
	},
}
