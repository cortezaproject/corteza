package types

import (
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/projectaccess"
)

type (
	ApplicationFilter struct {
		ApplicationID []string `json:"applicationID"`
		ProjectID     uint64   `json:"projectID,string,omitempty"`
		Name          string   `json:"name"`
		Query         string   `json:"query"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		FlaggedIDs []uint64 `json:"-"`
		Flags      []string `json:"flags,omitempty"`
		IncFlags   uint     `json:"-"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Application) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}
)

func (a *Application) Valid() bool {
	return a.ID > 0 && a.DeletedAt == nil
}

// Dict exposes the fields a contextual role's expression may test, so a rule
// such as "resource.ownerID == userID" can scope editing to the author.
func (a Application) Dict() map[string]interface{} {
	dict := map[string]interface{}{
		"ID":        a.ID,
		"name":      a.Name,
		"enabled":   a.Enabled,
		"ownerID":   a.OwnerID,
		"createdAt": a.CreatedAt,
		"updatedAt": a.UpdatedAt,
		"deletedAt": a.DeletedAt,
	}

	if a.Unify != nil {
		dict["kind"] = a.Unify.Kind
	}

	// The project section's, the Service Desk's and Compliance's applications
	// open to whoever works on some project; a project's custom app to that
	// project's members.
	if a.IsProjectsApplication() {
		return projectaccess.DictOfAll(dict)
	}
	return projectaccess.Dict(a.ProjectID, dict)
}

// The unify URLs of the registry applications that govern the webapp's
// project section, its Service Desk and its Compliance dashboard.
const (
	ProjectsApplicationURL   = "project/"
	DeskApplicationURL       = "desk/"
	ComplianceApplicationURL = "compliance/"
)

// IsProjectsApplication tells the registry application of the project
// section, the Service Desk or Compliance by its unify URL, read as the webapp
// reads it: case and surrounding slashes aside.
func (a *Application) IsProjectsApplication() bool {
	if a.Unify == nil {
		return false
	}
	switch bareAppURL(a.Unify.Url) {
	case bareAppURL(ProjectsApplicationURL),
		bareAppURL(DeskApplicationURL),
		bareAppURL(ComplianceApplicationURL):
		return true
	}
	return false
}

// SectionURL is the webapp section a registry application governs, read as
// the webapp reads it; empty for a custom application, which is opened by its
// own ID at app/<id>.
func (a *Application) SectionURL() string {
	if a.Unify == nil || a.Unify.Kind == "custom" {
		return ""
	}
	url := bareAppURL(a.Unify.Url)
	if url == "app" || strings.HasPrefix(url, "app/") {
		return ""
	}
	return url
}

func bareAppURL(url string) string {
	return strings.Trim(strings.ToLower(strings.TrimSpace(url)), "/")
}

// // // These will get generated later on

// SetFlags adds new label to label map
func (a *Application) SetFlags(flags []string) {
	a.Flags = flags
}

// GetFlags returns current flags on the resource
func (a *Application) GetFlags() []string {
	return a.Flags
}

// FlagResourceKind returns the resource kind for the flag
func (*Application) FlagResourceKind() string {
	return "system:application"
}

// GetLabels adds new label to label map
func (a *Application) FlagResourceID() uint64 {
	return a.ID
}

// The tile of an application that picked no icon and has no logo of its own
// (lib/vue RESOURCE_KINDS 'system:application').
const (
	DefaultApplicationIcon  = "pi pi-window-maximize"
	DefaultApplicationColor = "teal"
)

// SetDefaultTile gives an application with neither an icon nor a logo the
// default tile; a colour it already has stays.
func (a *Application) SetDefaultTile() {
	if a.Meta == nil {
		a.Meta = &ApplicationMeta{}
	}
	if a.Meta.Icon != "" || (a.Unify != nil && (a.Unify.Logo != "" || a.Unify.LogoID != 0)) {
		return
	}
	a.Meta.Icon = DefaultApplicationIcon
	if a.Meta.Color == "" {
		a.Meta.Color = DefaultApplicationColor
	}
}
