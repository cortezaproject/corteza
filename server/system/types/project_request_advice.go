package types

import "time"

type (
	// ProjectRequestAdvice is the triage advisor's recommendation for a
	// request awaiting triage: where it is worked, how it is classified, who
	// works it and why; or, when Error is set, why there is none.
	ProjectRequestAdvice struct {
		Queue      string `json:"queue,omitempty"`
		Impact     string `json:"impact,omitempty"`
		Urgency    string `json:"urgency,omitempty"`
		AssigneeID uint64 `json:"assigneeID,string,omitempty"`
		Why        string `json:"why,omitempty"`
		// The priority impact and urgency gave when it was recommended.
		Priority string `json:"priority,omitempty"`

		ProviderID uint64    `json:"providerID,string,omitempty"`
		Model      string    `json:"model,omitempty"`
		At         time.Time `json:"at"`

		// Why there is no recommendation: one of the ProjectRequestAdvice*
		// codes.
		Error string `json:"error,omitempty"`
	}

	// DeskAdvisorSettings are the triage advisor's: whether it runs, whether
	// it reads privacy requests, and the provider and model it runs on; none
	// named is the default provider and its model.
	DeskAdvisorSettings struct {
		On bool `json:"on"`
		// Privacy requests and breach assessments go to the model only when
		// this is set.
		Privacy    bool   `json:"privacy,omitempty"`
		ProviderID string `json:"providerID,omitempty"`
		Model      string `json:"model,omitempty"`
	}
)

// Why the advisor gave no recommendation.
const (
	// No active LLM provider to run on: none named and none is the default.
	ProjectRequestAdviceNoProvider = "no_provider"
	// The request's project does not permit the provider.
	ProjectRequestAdviceNotPermitted = "not_permitted"
	// The call failed or ran out of time.
	ProjectRequestAdviceFailed = "failed"
	// The answer named no queue, level or member it could have.
	ProjectRequestAdviceUnusable = "unusable"
	// A privacy request, with the advisor not reading privacy requests.
	ProjectRequestAdvicePrivacyOff = "privacy_off"
)

// Valid is whether a is a recommendation rather than a reason for none.
func (a *ProjectRequestAdvice) Valid() bool {
	return a != nil && a.Error == "" && a.Queue != "" && IsLevel(a.Impact) && IsLevel(a.Urgency)
}
