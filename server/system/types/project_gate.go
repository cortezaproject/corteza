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

	GateRequestOpen = "open"
	// A request that no longer counts: its version changed after it was
	// raised or signed, or is no longer a draft.
	GateRequestLapsed   = "lapsed"
	GateRequestClosed   = "closed"
	GateRequestSigned   = "signed"
	GateRequestSentBack = "sent-back"

	// A gate's standing on a version, as the console shows it.
	GateStateNotRequested = "not-requested"
	GateStateAwaiting     = "awaiting"
	GateStateSigned       = "signed"
	GateStateSentBack     = "sent-back"
	GateStateLapsed       = "lapsed"

	gateLapseAfter = 90 * 24 * time.Hour

	// A request whose fingerprint covers its gate's own area; one without a
	// scope was raised against the whole version.
	GateFingerprintScopeGate = "gate"

	// A gate request's change type: both are signed by the gate's own roles
	// and quorum; an emergency is decided to a shorter target.
	ChangeTypeNormal    = "normal"
	ChangeTypeEmergency = "emergency"
)

type (
	// ProjectGate is one gate as a version carries it: who signs it and where
	// its latest request stands. A gate is a stage, or one section of a stage
	// keyed "<stage>.<section>".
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

	// ProjectApprovalItem is one request as an approvals inbox lists it: the
	// request, the version it was raised on and who signs its gate there.
	ProjectApprovalItem struct {
		*ProjectApproval
		// The request's standing: open, signed, sent-back, lapsed or closed.
		State string `json:"state"`
		// The chain's root project, and the version the request was raised on.
		ProjectID     uint64              `json:"projectID,string"`
		VersionID     uint64              `json:"versionID,string"`
		Revision      int                 `json:"revision"`
		VersionStatus ProjectStatus       `json:"versionStatus"`
		Signatories   []ProjectMemberRole `json:"signatories"`
		Needed        int                 `json:"needed"`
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
	// gateSignatories are the roles appropriate to each stage, and to the
	// sections that name their own; any other section is signed by its
	// stage's.
	gateSignatories = map[string][]ProjectMemberRole{
		"build.dataLayer":  {ProjectMemberRoleDataProtectionOfficer},
		"build.agents":     {ProjectMemberRoleGovernanceOwner},
		"context.policies": {ProjectMemberRoleExecutiveAuthority},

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
	}

	// GateRequiredKey is the gate no version can drop: the conformity record.
	GateRequiredKey = ProjectStageComply
)

// DefaultProjectGates is the gate set of a version that has not chosen one:
// every stage.
func DefaultProjectGates() ProjectGates {
	return ProjectGates{
		Keys:     slices.Clone(ProjectStages),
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
		if !ValidGateKey(k) {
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

// ValidGateKey reports whether key names a gate: a stage, or one of a stage's
// sections as "<stage>.<section>".
func ValidGateKey(key string) bool {
	return ValidProjectArea(key)
}

// GateStage is the stage gate key sits in.
func GateStage(key string) string {
	stage, _, _ := strings.Cut(key, ".")
	return stage
}

// GateSection is the section gate key is on, empty for a stage's own gate.
func GateSection(key string) string {
	_, section, _ := strings.Cut(key, ".")
	return section
}

// GateCovers reports whether a part of a version that belongs to areas falls
// under gate key. The conformity gate covers the whole version; a stage gate
// its stage and every section in it; a section gate its section and whatever
// belongs to its stage as a whole. A part that belongs to no area falls under
// every gate.
func GateCovers(key string, areas []string) bool {
	if key == GateRequiredKey || len(areas) == 0 {
		return true
	}
	stage, section := GateStage(key), GateSection(key)
	for _, a := range areas {
		switch {
		case section == "" && GateStage(a) == stage:
			return true
		case section != "" && (a == key || a == stage):
			return true
		}
	}
	return false
}

// orderGateKeys deduplicates keys and orders them as the console lists them:
// each stage, then the sections inside it.
func orderGateKeys(keys []string) []string {
	out := make([]string, 0, len(keys))
	for _, stage := range ProjectStages {
		if slices.Contains(keys, stage) {
			out = append(out, stage)
		}
		for _, section := range ProjectStageSections[stage] {
			if k := stage + "." + section; slices.Contains(keys, k) {
				out = append(out, k)
			}
		}
	}
	return out
}

// Signatories are the roles that sign gate key under these settings: the one
// role named, else the roles appropriate to the gate, a section without its
// own taking its stage's.
func (g ProjectGates) Signatories(key string) []ProjectMemberRole {
	if g.Signatory != "" {
		return []ProjectMemberRole{g.Signatory}
	}
	if roles, ok := gateSignatories[key]; ok {
		return slices.Clone(roles)
	}
	return slices.Clone(gateSignatories[GateStage(key)])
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
	case GateRequestLapsed:
		return GateStateLapsed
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

// ValidChangeType reports whether t is a change type a request can carry.
func ValidChangeType(t string) bool {
	return t == ChangeTypeNormal || t == ChangeTypeEmergency
}

// Type is the request's change type; one raised before change types is
// normal.
func (r *ProjectApproval) Type() string {
	if r.ChangeType == "" {
		return ChangeTypeNormal
	}
	return r.ChangeType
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

// WaitsOn reports whether the request waits on a person: it is open, they did
// not raise it, and a role it names that they hold has not signed it. full is
// holding every role, as an organisation owner does.
func (i *ProjectApprovalItem) WaitsOn(userID uint64, held []ProjectMemberRole, full bool) bool {
	if i == nil || i.ProjectApproval == nil || i.State != GateRequestOpen || i.RequestedBy == userID {
		return false
	}
	for _, r := range i.Signatories {
		if !i.Signed(r) && (full || slices.Contains(held, r)) {
			return true
		}
	}
	return false
}
