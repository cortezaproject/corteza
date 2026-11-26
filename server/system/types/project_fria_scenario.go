package types

import (
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
)

type (
	// ProjectFriaScenarioFilter is the hand-written counterpart of the
	// filter.struct block in system/project_fria_scenario.cue — the store's
	// generated query builder reads exactly these fields.
	ProjectFriaScenarioFilter struct {
		ProjectFriaScenarioID id.Uint64s `json:"projectFriaScenarioID"`
		TenantID              uint64     `json:"tenantID,string,omitempty"`
		ProjectID             uint64     `json:"projectID,string,omitempty"`
		// AiSystemID keeps the scenarios linked to that AI system; the
		// store does not read it, the caller filters the fetched set.
		AiSystemID uint64 `json:"aiSystemID,string,omitempty"`
		Severity   string `json:"severity,omitempty"`
		Query      string `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectFriaScenario) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// LinksAiSystem reports whether the scenario is considered against the AI
// system: linked to it, or linked to none and so to every system.
func (s *ProjectFriaScenario) LinksAiSystem(aiSystemID uint64) bool {
	if len(s.Meta.AiSystemIDs) == 0 {
		return true
	}
	for _, v := range s.Meta.AiSystemIDs {
		if v == aiSystemID {
			return true
		}
	}
	return false
}

// SoleAiSystemID is the one AI system the scenario is linked to, 0 when it is
// linked to none or to several.
func (s *ProjectFriaScenario) SoleAiSystemID() uint64 {
	if len(s.Meta.AiSystemIDs) != 1 {
		return 0
	}
	return s.Meta.AiSystemIDs[0]
}

// LinkedTo keeps the scenarios linked to the AI system by name, leaving out
// those linked to none; 0 keeps the whole set.
func (set ProjectFriaScenarioSet) LinkedTo(aiSystemID uint64) ProjectFriaScenarioSet {
	if aiSystemID == 0 {
		return set
	}
	out := make(ProjectFriaScenarioSet, 0, len(set))
	for _, s := range set {
		if len(s.Meta.AiSystemIDs) > 0 && s.LinksAiSystem(aiSystemID) {
			out = append(out, s)
		}
	}
	return out
}
