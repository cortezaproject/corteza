package types

import (
	"encoding/json"
)

type (
	// ProjectAIProvider is an LLM provider as Setup › AI Providers lists it:
	// whether the project permits it, whether it is the default a new agent
	// starts on, and how many of the version's agents run on it. A permit
	// whose provider is gone or inactive is listed as missing.
	ProjectAIProvider struct {
		ID          string `json:"llmProviderID"`
		Handle      string `json:"handle"`
		Name        string `json:"name"`
		Provider    string `json:"provider"`
		Model       string `json:"model,omitempty"`
		Description string `json:"description,omitempty"`
		Icon        string `json:"icon,omitempty"`
		Color       string `json:"color,omitempty"`
		Permitted   bool   `json:"permitted"`
		Default     bool   `json:"default"`
		Agents      int    `json:"agents"`
		Missing     bool   `json:"missing,omitempty"`
	}

	ProjectAIProviderSet []*ProjectAIProvider

	ProjectInfrastructureEntrySet []*ProjectInfrastructureEntry
)

func ParseProjectInfrastructureEntrySet(ss []string) (set ProjectInfrastructureEntrySet, err error) {
	if len(ss) == 0 {
		return
	}
	return set, json.Unmarshal([]byte(ss[0]), &set)
}
