package types

import (
	"slices"
	"strings"
	"time"
)

const (
	GateQuorumAll = "all"
	GateQuorumTwo = "two"
	GateQuorumOne = "one"

	GateEvidenceRequired = "required"
	GateEvidenceOptional = "optional"
	GateEvidenceNone     = "none"

	GateLapseChange = "change"
	GateLapse90d    = "90d"
	GateLapseNever  = "never"

	GateRequestOpen     = "open"
	GateRequestSigned   = "signed"
	GateRequestSentBack = "sent-back"

	// A gate's standing on a version, as the console shows it.
	GateStateNotRequested = "not-requested"
	GateStateAwaiting     = "awaiting"
	GateStateSigned       = "signed"
	GateStateSentBack     = "sent-back"
	GateStateLapsed       = "lapsed"

	gateLapseAfter = 90 * 24 * time.Hour
)

type (
	// ProjectGate is one gate as a version carries it: who signs it and where
	// its latest request stands.
	ProjectGate struct {
		Key         string              `json:"key"`
		Stage       string              `json:"stage"`
		Section     string              `json:"section,omitempty"`
		Required    bool                `json:"required"`
		Signatories []ProjectMemberRole `json:"signatories"`
		Needed      int                 `json:"needed"`
		State       string              `json:"state"`
		Request     *ProjectApproval    `json:"request,omitempty"`
	}

	// ProjectGateView is a version's gates, their settings and every request
	// raised against them, newest first.
	ProjectGateView struct {
		Settings ProjectGates       `json:"settings"`
		Gates    []*ProjectGate     `json:"gates"`
		Requests []*ProjectApproval `json:"requests"`
		// Whether every gate is signed for the version as it stands.
		Ready bool `json:"ready"`
	}
)

var (
	// gateSignatories are the roles appropriate to each category, and to the
	// sections worth gating on their own; any other section takes its stage's.
	gateSignatories = map[string][]ProjectMemberRole{
		ProjectStageSetup:   {ProjectMemberRoleExecutiveAuthority, ProjectMemberRoleGovernanceOwner},
		ProjectStageContext: {ProjectMemberRoleGovernanceOwner, ProjectMemberRoleDataProtectionOfficer},
		ProjectStageBuild:   {ProjectMemberRoleGovernanceOwner},
		ProjectStageGovern:  {ProjectMemberRoleGovernanceOwner, ProjectMemberRoleExecutiveAuthority},
		ProjectStageManage:  {ProjectMemberRoleGovernanceOwner},
		ProjectStageComply: {
			ProjectMemberRoleExecutiveAuthority,
			ProjectMemberRoleGovernanceOwner,
			ProjectMemberRoleDataProtectionOfficer,
		},
		"build.dataLayer":  {ProjectMemberRoleDataProtectionOfficer},
		"build.agents":     {ProjectMemberRoleGovernanceOwner},
		"context.policies": {ProjectMemberRoleExecutiveAuthority},
	}

	// GateRequiredKey is the gate no version can drop: the conformity record.
	GateRequiredKey = ProjectStageComply
)

// DefaultProjectGates is the gate set of a version that has not chosen one:
// every category, plus the Data Layer.
func DefaultProjectGates() ProjectGates {
	return ProjectGates{
		Keys: []string{
			ProjectStageSetup, ProjectStageContext, ProjectStageBuild, "build.dataLayer",
			ProjectStageGovern, ProjectStageManage, ProjectStageComply,
		},
		Quorum:   GateQuorumAll,
		Evidence: GateEvidenceRequired,
		Lapse:    GateLapseChange,
	}
}

// GateSet is the gate set in effect on a version.
func (c ProjectConfig) GateSet() ProjectGates {
	if c.Gates == nil {
		return DefaultProjectGates()
	}
	g := *c.Gates
	g.Keys = slices.Clone(c.Gates.Keys)
	return g
}

// Normalize validates the set and returns it with comply present, keys
// deduplicated and in console order, and empty settings defaulted.
func (g ProjectGates) Normalize() (ProjectGates, bool) {
	out := g
	def := DefaultProjectGates()

	for _, k := range g.Keys {
		if !ValidProjectArea(k) {
			return g, false
		}
	}
	out.Keys = orderGateKeys(append(slices.Clone(g.Keys), GateRequiredKey))

	if out.Quorum == "" {
		out.Quorum = def.Quorum
	}
	if out.Evidence == "" {
		out.Evidence = def.Evidence
	}
	if out.Lapse == "" {
		out.Lapse = def.Lapse
	}

	switch {
	case !slices.Contains([]string{GateQuorumAll, GateQuorumTwo, GateQuorumOne}, out.Quorum),
		!slices.Contains([]string{GateEvidenceRequired, GateEvidenceOptional, GateEvidenceNone}, out.Evidence),
		!slices.Contains([]string{GateLapseChange, GateLapse90d, GateLapseNever}, out.Lapse),
		!namedRoleValid(out.Signatory),
		!namedRoleValid(out.Requester):
		return g, false
	}

	return out, true
}

func namedRoleValid(r ProjectMemberRole) bool {
	return r == "" || (r.Valid() && !r.Implicit())
}

// orderGateKeys deduplicates keys and orders them by stage, each stage before
// its sections, sections in menu order.
func orderGateKeys(keys []string) []string {
	out := make([]string, 0, len(keys))
	for _, stage := range ProjectStages {
		if slices.Contains(keys, stage) {
			out = append(out, stage)
		}
		for _, sec := range ProjectStageSections[stage] {
			if k := stage + "." + sec; slices.Contains(keys, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// Signatories are the roles that sign gate key under these settings.
func (g ProjectGates) Signatories(key string) []ProjectMemberRole {
	if g.Signatory != "" {
		return []ProjectMemberRole{g.Signatory}
	}
	if rr, ok := gateSignatories[key]; ok {
		return slices.Clone(rr)
	}
	stage, _, _ := strings.Cut(key, ".")
	return slices.Clone(gateSignatories[stage])
}

// Needed is how many of n named roles must sign under the quorum.
func (g ProjectGates) Needed(n int) int {
	switch g.Quorum {
	case GateQuorumOne:
		return min(1, n)
	case GateQuorumTwo:
		return min(2, n)
	}
	return n
}

// GateState is where request stands for a version whose fingerprint is
// currently fingerprint.
func (g ProjectGates) GateState(r *ProjectApproval, fingerprint string, now time.Time) string {
	if r == nil {
		return GateStateNotRequested
	}

	switch r.Status {
	case GateRequestSentBack:
		return GateStateSentBack
	case GateRequestOpen:
		if r.Fingerprint != fingerprint {
			return GateStateLapsed
		}
		return GateStateAwaiting
	}

	switch g.Lapse {
	case GateLapseChange:
		if r.Fingerprint != fingerprint {
			return GateStateLapsed
		}
	case GateLapse90d:
		if r.SignedAt == nil || now.Sub(*r.SignedAt) > gateLapseAfter {
			return GateStateLapsed
		}
	}
	return GateStateSigned
}

// Latest is the newest request raised against gate key.
func (a ProjectApprovals) Latest(key string) *ProjectApproval {
	for i := len(a.Requests) - 1; i >= 0; i-- {
		if a.Requests[i].Gate == key {
			return a.Requests[i]
		}
	}
	return nil
}

// Find is the request with id.
func (a ProjectApprovals) Find(id string) *ProjectApproval {
	for _, r := range a.Requests {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// Signed reports whether role has signed r.
func (r *ProjectApproval) Signed(role ProjectMemberRole) bool {
	for _, s := range r.Signatures {
		if s.Role == role {
			return true
		}
	}
	return false
}
