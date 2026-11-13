package types

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	ProjectMemberFilter struct {
		ProjectMemberID []string          `json:"projectMemberID"`
		ProjectID       uint64            `json:"projectID,string,omitempty"`
		ProjectIDs      []uint64          `json:"-"`
		UserID          uint64            `json:"userID,string,omitempty"`
		Role            ProjectMemberRole `json:"role,omitempty"`

		Deleted filter.State `json:"deleted"`

		LabeledIDs []uint64 `json:"-"`

		Check func(*ProjectMember) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}

	// ProjectRoleMatrix maps an area to the capabilities held on it. An area is
	// a stage ("build") or a section of one ("build.dataLayer"); a section with
	// no entry inherits its stage.
	ProjectRoleMatrix map[string][]ProjectCapability

	// ProjectRole is one role as a project sees it: the matrix in effect, the
	// default it departs from, and who holds it.
	ProjectRole struct {
		Role         ProjectMemberRole `json:"role"`
		Capabilities ProjectRoleMatrix `json:"capabilities"`
		Defaults     ProjectRoleMatrix `json:"defaults"`
		Customised   bool              `json:"customised"`
		Implicit     bool              `json:"implicit"`
		UserIDs      []string          `json:"userIDs"`
		// When the role last changed on the project: a holder added or removed,
		// or its matrix changed. Empty for the implicit role and an untouched one.
		UpdatedAt *time.Time `json:"updatedAt,omitempty"`
		// When its matrix last changed on this version, else when the version
		// was made: the stamp a matrix save sends back. Empty for the implicit
		// role.
		CapabilitiesChangedAt *time.Time `json:"capabilitiesChangedAt,omitempty"`
	}

	ProjectRoleSet []*ProjectRole

	// ProjectAccess is what one person holds on a project: the matrices of
	// every role they have there, or everything.
	ProjectAccess struct {
		Full     bool
		Matrices []ProjectRoleMatrix
	}
)

// Project stages, in console order.
const (
	ProjectStageSetup   = "setup"
	ProjectStageContext = "context"
	ProjectStageBuild   = "build"
	ProjectStageGovern  = "govern"
	ProjectStageManage  = "manage"
	ProjectStageComply  = "comply"
)

var (
	ProjectStages = []string{
		ProjectStageSetup,
		ProjectStageContext,
		ProjectStageBuild,
		ProjectStageGovern,
		ProjectStageManage,
		ProjectStageComply,
	}

	// ProjectMemberRoles lists every project role in display order.
	ProjectMemberRoles = []ProjectMemberRole{
		ProjectMemberRoleOrganisationOwner,
		ProjectMemberRoleProjectOwner,
		ProjectMemberRoleBuilder,
		ProjectMemberRoleGovernanceOwner,
		ProjectMemberRoleExecutiveAuthority,
		ProjectMemberRoleDataProtectionOfficer,
	}

	// ProjectCapabilities lists every capability in canonical order.
	ProjectCapabilities = []ProjectCapability{
		ProjectCapabilityRead,
		ProjectCapabilityEdit,
		ProjectCapabilityRequest,
		ProjectCapabilityGrant,
	}

	// ProjectStageSections are each stage's sections, as the console's
	// config/stages.js lists them; an area names a stage or one of these.
	ProjectStageSections = map[string][]string{
		ProjectStageSetup: {
			"summary", "members", "gates", "auth", "encryption", "aiProviders", "infraProviders", "cdn",
			"connections", "labels", "history",
		},
		ProjectStageContext: {"policies", "sensitiveData", "privacyNotice", "riskScenarios"},
		ProjectStageBuild: {
			"dataLayer", "connections", "automations", "agents", "roles", "permissions", "users", "userGroups", "clients",
			"pages", "customApp", "chatbots", "externalForms", "pwa", "guide",
		},
		ProjectStageGovern: {
			"sensitiveData", "dpia", "privacyNotice", "knowledgeBases", "aiSystems", "riskScenarios",
			"runtimeEnforcement", "monitoringRules", "residualRisk",
		},
		ProjectStageManage: {
			"approvals", "incidents", "features", "privacy", "tasks", "reviews", "backlog", "eventLog",
		},
		ProjectStageComply: {"euAiAct", "iso42001", "gdpr", "nistAiRmf"},
	}

	projectRoleDefaults = map[ProjectMemberRole]ProjectRoleMatrix{
		ProjectMemberRoleOrganisationOwner: {
			ProjectStageSetup:   capsRERG,
			ProjectStageContext: capsRERG,
			ProjectStageBuild:   capsRERG,
			ProjectStageGovern:  capsRERG,
			ProjectStageManage:  capsRERG,
			ProjectStageComply:  capsRERG,
		},
		ProjectMemberRoleProjectOwner: {
			ProjectStageSetup:   capsRERG,
			ProjectStageContext: capsRERG,
			ProjectStageBuild:   capsRERG,
			ProjectStageGovern:  capsRR,
			ProjectStageManage:  capsRER,
			ProjectStageComply:  capsRR,
		},
		ProjectMemberRoleBuilder: {
			ProjectStageSetup:   capsR,
			ProjectStageContext: capsRER,
			ProjectStageBuild:   capsRER,
			ProjectStageGovern:  capsR,
			ProjectStageManage:  capsR,
			ProjectStageComply:  capsR,
		},
		// Grant wherever the gate catalogue names the role a signatory.
		ProjectMemberRoleGovernanceOwner: {
			ProjectStageSetup:   capsRG,
			ProjectStageContext: capsRERG,
			ProjectStageBuild:   capsRG,
			ProjectStageGovern:  capsRERG,
			ProjectStageManage:  capsRERG,
			ProjectStageComply:  capsRERG,
		},
		ProjectMemberRoleExecutiveAuthority: {
			ProjectStageSetup:   capsRG,
			ProjectStageContext: capsRG,
			ProjectStageBuild:   capsRG,
			ProjectStageGovern:  capsRG,
			ProjectStageManage:  capsRG,
			ProjectStageComply:  capsRG,
		},
		ProjectMemberRoleDataProtectionOfficer: {
			ProjectStageSetup:   capsR,
			ProjectStageContext: capsRRG,
			ProjectStageBuild:   capsR,
			ProjectStageGovern:  capsRRG,
			ProjectStageManage:  capsR,
			ProjectStageComply:  capsRERG,
			"build.dataLayer":   capsRG,
			"manage.privacy":    capsRE,
		},
	}

	capsR    = []ProjectCapability{ProjectCapabilityRead}
	capsRR   = []ProjectCapability{ProjectCapabilityRead, ProjectCapabilityRequest}
	capsRG   = []ProjectCapability{ProjectCapabilityRead, ProjectCapabilityGrant}
	capsRE   = []ProjectCapability{ProjectCapabilityRead, ProjectCapabilityEdit}
	capsRER  = []ProjectCapability{ProjectCapabilityRead, ProjectCapabilityEdit, ProjectCapabilityRequest}
	capsRRG  = []ProjectCapability{ProjectCapabilityRead, ProjectCapabilityRequest, ProjectCapabilityGrant}
	capsRERG = []ProjectCapability{ProjectCapabilityRead, ProjectCapabilityEdit, ProjectCapabilityRequest, ProjectCapabilityGrant}
)

// Valid reports whether r is one of the six project roles.
func (r ProjectMemberRole) Valid() bool {
	_, ok := projectRoleDefaults[r]
	return ok
}

// Implicit reports whether r is held through the bypass roles rather than a
// membership row.
func (r ProjectMemberRole) Implicit() bool {
	return r == ProjectMemberRoleOrganisationOwner
}

// DefaultMatrix is the role's matrix on a project that has not customised it.
func (r ProjectMemberRole) DefaultMatrix() ProjectRoleMatrix {
	return projectRoleDefaults[r].Clone()
}

// Valid reports whether c is one of the four capabilities.
func (c ProjectCapability) Valid() bool {
	for _, v := range ProjectCapabilities {
		if v == c {
			return true
		}
	}
	return false
}

// ValidProjectArea reports whether area is a stage or "<stage>.<section>" of
// one of its sections.
func ValidProjectArea(area string) bool {
	stage, section, isSection := strings.Cut(area, ".")
	sections, ok := ProjectStageSections[stage]
	if !ok {
		return false
	}
	return !isSection || slices.Contains(sections, section)
}

// retiredProjectAreas are areas a stored matrix may still name: a section
// that moved, by the area that now holds it, or one that is gone, by "".
var retiredProjectAreas = map[string]string{
	"govern.dataGovernance": "govern.knowledgeBases",
	"setup.clients":         "build.clients",
	"govern.foundation":     "",
	"build.other":           "",
	"manage.overview":       "",
	"manage.board":          "",
	"manage.activity":       "",
	"manage.reports":        "",
	"comply.uk":             "",
}

// UnmarshalJSON reads a matrix with each retired area under the area that
// replaced it, its capabilities joined to any that area already holds.
func (m *ProjectRoleMatrix) UnmarshalJSON(b []byte) error {
	var raw map[string][]ProjectCapability
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if raw == nil {
		*m = nil
		return nil
	}

	out := make(ProjectRoleMatrix, len(raw))
	for area, cc := range raw {
		if to, retired := retiredProjectAreas[area]; retired {
			if to == "" {
				continue
			}
			area = to
		}
		out[area] = append(out[area], cc...)
	}
	*m = out
	return nil
}

func ParseProjectRoleMatrix(ss []string) (m ProjectRoleMatrix, err error) {
	if len(ss) == 0 {
		return
	}
	return m, json.Unmarshal([]byte(ss[0]), &m)
}

func (m ProjectRoleMatrix) Clone() ProjectRoleMatrix {
	if m == nil {
		return nil
	}

	dup := make(ProjectRoleMatrix, len(m))
	for area, cc := range m {
		dup[area] = append([]ProjectCapability{}, cc...)
	}
	return dup
}

// Normalize validates every area and capability and returns the matrix with
// each area's capabilities deduplicated and in canonical order.
func (m ProjectRoleMatrix) Normalize() (ProjectRoleMatrix, error) {
	out := make(ProjectRoleMatrix, len(m))
	for area, cc := range m {
		if !ValidProjectArea(area) {
			return nil, fmt.Errorf("invalid area %q", area)
		}

		held := make(map[ProjectCapability]bool, len(cc))
		for _, c := range cc {
			if !c.Valid() {
				return nil, fmt.Errorf("invalid capability %q on area %q", c, area)
			}
			held[c] = true
		}

		out[area] = make([]ProjectCapability, 0, len(held))
		for _, c := range ProjectCapabilities {
			if held[c] {
				out[area] = append(out[area], c)
			}
		}
	}

	return out, nil
}

// Equal reports whether both matrices grant the same capabilities on the same
// areas; both are expected to be normalized.
func (m ProjectRoleMatrix) Equal(o ProjectRoleMatrix) bool {
	if len(m) != len(o) {
		return false
	}
	for area, cc := range m {
		oc, ok := o[area]
		if !ok || len(cc) != len(oc) {
			return false
		}
		for i := range cc {
			if cc[i] != oc[i] {
				return false
			}
		}
	}
	return true
}

// Allows reports whether the matrix grants c on area. A section with no entry
// of its own answers with its stage's capabilities. Edit and grant include
// read: a role changes or signs only what it can see.
func (m ProjectRoleMatrix) Allows(area string, c ProjectCapability) bool {
	cc, ok := m[area]
	if !ok {
		stage, _, isSection := strings.Cut(area, ".")
		if !isSection {
			return false
		}
		if cc, ok = m[stage]; !ok {
			return false
		}
	}

	for _, held := range cc {
		if held == c || (c == ProjectCapabilityRead && (held == ProjectCapabilityEdit || held == ProjectCapabilityGrant)) {
			return true
		}
	}
	return false
}

// ProjectSectionAreas are every section of every stage, as "<stage>.<section>".
func ProjectSectionAreas() []string {
	out := make([]string, 0, 64)
	for _, stage := range ProjectStages {
		for _, section := range ProjectStageSections[stage] {
			out = append(out, stage+"."+section)
		}
	}
	return out
}

// AllowsAnywhere reports whether the matrix grants c on any area.
func (m ProjectRoleMatrix) AllowsAnywhere(c ProjectCapability) bool {
	for area := range m {
		if m.Allows(area, c) {
			return true
		}
	}
	return false
}

// RoleMatrix is the matrix in effect for r on this project and whether the
// project customised it.
func (c ProjectConfig) RoleMatrix(r ProjectMemberRole) (ProjectRoleMatrix, bool) {
	if !r.Implicit() {
		if m, ok := c.Roles[r]; ok {
			return m.Clone(), true
		}
	}
	return r.DefaultMatrix(), false
}

// Can reports whether any of the held roles grants c on area.
func (a ProjectAccess) Can(area string, c ProjectCapability) bool {
	if a.Full {
		return true
	}
	for _, m := range a.Matrices {
		if m.Allows(area, c) {
			return true
		}
	}
	return false
}

// CanAnywhere reports whether any of the held roles grants c on any area.
func (a ProjectAccess) CanAnywhere(c ProjectCapability) bool {
	if a.Full {
		return true
	}
	for _, m := range a.Matrices {
		if m.AllowsAnywhere(c) {
			return true
		}
	}
	return false
}
