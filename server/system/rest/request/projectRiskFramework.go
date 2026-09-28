package request

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// dummy vars to prevent
// unused imports complain
var (
	_ = chi.URLParam
	_ = multipart.ErrMessageTooLarge
	_ = payload.ParseUint64s
	_ = strings.ToLower
	_ = io.EOF
	_ = fmt.Errorf
	_ = json.NewEncoder
)

type (
	// Internal API interface
	ProjectRiskFrameworkList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectRiskFrameworkID GET parameter
		//
		// Filter by risk framework IDs
		ProjectRiskFrameworkID []string

		// Handle GET parameter
		//
		// Filter by handle
		Handle string

		// Deleted GET parameter
		//
		// Deleted filter (0=exclude 1=only 2=include)
		Deleted uint

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total count
		IncTotal bool

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string

		// Sort GET parameter
		//
		// Sort
		Sort string
	}

	ProjectRiskFrameworkCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Handle POST parameter
		//
		// Handle FRIA scenarios name it by ("rights" is reserved)
		Handle string

		// Name POST parameter
		//
		// Framework name
		Name string

		// Short POST parameter
		//
		// Short name
		Short string

		// Subtitle POST parameter
		//
		// Subtitle
		Subtitle string

		// Icon POST parameter
		//
		// Icon
		Icon string

		// Color POST parameter
		//
		// Color
		Color string

		// Chapters POST parameter
		//
		// Value chapters
		Chapters []string

		// Values POST parameter
		//
		// Values the framework protects
		Values []types.ProjectRiskFrameworkValue

		// Parties POST parameter
		//
		// Impacted parties
		Parties []string

		// Groups POST parameter
		//
		// Priority groups
		Groups []types.ProjectRiskFrameworkGroup

		// TriggersHarm POST parameter
		//
		// Harm triggers
		TriggersHarm []types.ProjectRiskFrameworkOption

		// VectorsHarm POST parameter
		//
		// Harm vectors
		VectorsHarm []types.ProjectRiskFrameworkOption

		// TriggersBenefit POST parameter
		//
		// Benefit triggers
		TriggersBenefit []types.ProjectRiskFrameworkOption

		// VectorsBenefit POST parameter
		//
		// Benefit vectors
		VectorsBenefit []types.ProjectRiskFrameworkOption

		// FramingHarm POST parameter
		//
		// Harm framing
		FramingHarm string

		// FramingBenefit POST parameter
		//
		// Benefit framing
		FramingBenefit string

		// Labels POST parameter
		//
		// Framework UI copy (valuesTitle, partiesLabel, groupsNote, ...)
		Labels map[string]string
	}

	ProjectRiskFrameworkRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectRiskFrameworkID PATH parameter
		//
		// Risk framework ID
		ProjectRiskFrameworkID uint64 `json:",string"`
	}

	ProjectRiskFrameworkUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectRiskFrameworkID PATH parameter
		//
		// Risk framework ID
		ProjectRiskFrameworkID uint64 `json:",string"`

		// Handle POST parameter
		//
		// Handle FRIA scenarios name it by ("rights" is reserved)
		Handle string

		// Name POST parameter
		//
		// Framework name
		Name string

		// Short POST parameter
		//
		// Short name
		Short string

		// Subtitle POST parameter
		//
		// Subtitle
		Subtitle string

		// Icon POST parameter
		//
		// Icon
		Icon string

		// Color POST parameter
		//
		// Color
		Color string

		// Chapters POST parameter
		//
		// Value chapters
		Chapters []string

		// Values POST parameter
		//
		// Values the framework protects
		Values []types.ProjectRiskFrameworkValue

		// Parties POST parameter
		//
		// Impacted parties
		Parties []string

		// Groups POST parameter
		//
		// Priority groups
		Groups []types.ProjectRiskFrameworkGroup

		// TriggersHarm POST parameter
		//
		// Harm triggers
		TriggersHarm []types.ProjectRiskFrameworkOption

		// VectorsHarm POST parameter
		//
		// Harm vectors
		VectorsHarm []types.ProjectRiskFrameworkOption

		// TriggersBenefit POST parameter
		//
		// Benefit triggers
		TriggersBenefit []types.ProjectRiskFrameworkOption

		// VectorsBenefit POST parameter
		//
		// Benefit vectors
		VectorsBenefit []types.ProjectRiskFrameworkOption

		// FramingHarm POST parameter
		//
		// Harm framing
		FramingHarm string

		// FramingBenefit POST parameter
		//
		// Benefit framing
		FramingBenefit string

		// Labels POST parameter
		//
		// Framework UI copy (valuesTitle, partiesLabel, groupsNote, ...)
		Labels map[string]string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectRiskFrameworkDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectRiskFrameworkID PATH parameter
		//
		// Risk framework ID
		ProjectRiskFrameworkID uint64 `json:",string"`
	}
)

// NewProjectRiskFrameworkList request
func NewProjectRiskFrameworkList() *ProjectRiskFrameworkList {
	return &ProjectRiskFrameworkList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"query":                  r.Query,
		"projectRiskFrameworkID": r.ProjectRiskFrameworkID,
		"handle":                 r.Handle,
		"deleted":                r.Deleted,
		"limit":                  r.Limit,
		"incTotal":               r.IncTotal,
		"pageCursor":             r.PageCursor,
		"sort":                   r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetProjectRiskFrameworkID() []string {
	return r.ProjectRiskFrameworkID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectRiskFrameworkList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectRiskFrameworkID[]"]; ok {
			r.ProjectRiskFrameworkID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectRiskFrameworkID"]; ok {
			r.ProjectRiskFrameworkID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["deleted"]; ok && len(val) > 0 {
			r.Deleted, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incTotal"]; ok && len(val) > 0 {
			r.IncTotal, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["pageCursor"]; ok && len(val) > 0 {
			r.PageCursor, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["sort"]; ok && len(val) > 0 {
			r.Sort, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRiskFrameworkCreate request
func NewProjectRiskFrameworkCreate() *ProjectRiskFrameworkCreate {
	return &ProjectRiskFrameworkCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"handle":          r.Handle,
		"name":            r.Name,
		"short":           r.Short,
		"subtitle":        r.Subtitle,
		"icon":            r.Icon,
		"color":           r.Color,
		"chapters":        r.Chapters,
		"values":          r.Values,
		"parties":         r.Parties,
		"groups":          r.Groups,
		"triggersHarm":    r.TriggersHarm,
		"vectorsHarm":     r.VectorsHarm,
		"triggersBenefit": r.TriggersBenefit,
		"vectorsBenefit":  r.VectorsBenefit,
		"framingHarm":     r.FramingHarm,
		"framingBenefit":  r.FramingBenefit,
		"labels":          r.Labels,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetShort() string {
	return r.Short
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetSubtitle() string {
	return r.Subtitle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetColor() string {
	return r.Color
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetChapters() []string {
	return r.Chapters
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetValues() []types.ProjectRiskFrameworkValue {
	return r.Values
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetParties() []string {
	return r.Parties
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetGroups() []types.ProjectRiskFrameworkGroup {
	return r.Groups
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetTriggersHarm() []types.ProjectRiskFrameworkOption {
	return r.TriggersHarm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetVectorsHarm() []types.ProjectRiskFrameworkOption {
	return r.VectorsHarm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetTriggersBenefit() []types.ProjectRiskFrameworkOption {
	return r.TriggersBenefit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetVectorsBenefit() []types.ProjectRiskFrameworkOption {
	return r.VectorsBenefit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetFramingHarm() string {
	return r.FramingHarm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetFramingBenefit() string {
	return r.FramingBenefit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkCreate) GetLabels() map[string]string {
	return r.Labels
}

// Fill processes request and fills internal variables
func (r *ProjectRiskFrameworkCreate) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["handle"]; ok && len(val) > 0 {
				r.Handle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["short"]; ok && len(val) > 0 {
				r.Short, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["subtitle"]; ok && len(val) > 0 {
				r.Subtitle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["icon"]; ok && len(val) > 0 {
				r.Icon, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["color"]; ok && len(val) > 0 {
				r.Color, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["framingHarm"]; ok && len(val) > 0 {
				r.FramingHarm, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["framingBenefit"]; ok && len(val) > 0 {
				r.FramingBenefit, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["short"]; ok && len(val) > 0 {
			r.Short, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["subtitle"]; ok && len(val) > 0 {
			r.Subtitle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["icon"]; ok && len(val) > 0 {
			r.Icon, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["color"]; ok && len(val) > 0 {
			r.Color, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["chapters[]"]; ok && len(val) > 0  {
		//    r.Chapters, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["values[]"]; ok && len(val) > 0  {
		//    r.Values, err = []types.ProjectRiskFrameworkValue(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["parties[]"]; ok && len(val) > 0  {
		//    r.Parties, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["groups[]"]; ok && len(val) > 0  {
		//    r.Groups, err = []types.ProjectRiskFrameworkGroup(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["triggersHarm[]"]; ok && len(val) > 0  {
		//    r.TriggersHarm, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["vectorsHarm[]"]; ok && len(val) > 0  {
		//    r.VectorsHarm, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["triggersBenefit[]"]; ok && len(val) > 0  {
		//    r.TriggersBenefit, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["vectorsBenefit[]"]; ok && len(val) > 0  {
		//    r.VectorsBenefit, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["framingHarm"]; ok && len(val) > 0 {
			r.FramingHarm, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["framingBenefit"]; ok && len(val) > 0 {
			r.FramingBenefit, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRiskFrameworkRead request
func NewProjectRiskFrameworkRead() *ProjectRiskFrameworkRead {
	return &ProjectRiskFrameworkRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"projectRiskFrameworkID": r.ProjectRiskFrameworkID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkRead) GetProjectRiskFrameworkID() uint64 {
	return r.ProjectRiskFrameworkID
}

// Fill processes request and fills internal variables
func (r *ProjectRiskFrameworkRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectRiskFrameworkID")
		r.ProjectRiskFrameworkID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRiskFrameworkUpdate request
func NewProjectRiskFrameworkUpdate() *ProjectRiskFrameworkUpdate {
	return &ProjectRiskFrameworkUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"projectRiskFrameworkID": r.ProjectRiskFrameworkID,
		"handle":                 r.Handle,
		"name":                   r.Name,
		"short":                  r.Short,
		"subtitle":               r.Subtitle,
		"icon":                   r.Icon,
		"color":                  r.Color,
		"chapters":               r.Chapters,
		"values":                 r.Values,
		"parties":                r.Parties,
		"groups":                 r.Groups,
		"triggersHarm":           r.TriggersHarm,
		"vectorsHarm":            r.VectorsHarm,
		"triggersBenefit":        r.TriggersBenefit,
		"vectorsBenefit":         r.VectorsBenefit,
		"framingHarm":            r.FramingHarm,
		"framingBenefit":         r.FramingBenefit,
		"labels":                 r.Labels,
		"updatedAt":              r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetProjectRiskFrameworkID() uint64 {
	return r.ProjectRiskFrameworkID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetShort() string {
	return r.Short
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetSubtitle() string {
	return r.Subtitle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetColor() string {
	return r.Color
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetChapters() []string {
	return r.Chapters
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetValues() []types.ProjectRiskFrameworkValue {
	return r.Values
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetParties() []string {
	return r.Parties
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetGroups() []types.ProjectRiskFrameworkGroup {
	return r.Groups
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetTriggersHarm() []types.ProjectRiskFrameworkOption {
	return r.TriggersHarm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetVectorsHarm() []types.ProjectRiskFrameworkOption {
	return r.VectorsHarm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetTriggersBenefit() []types.ProjectRiskFrameworkOption {
	return r.TriggersBenefit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetVectorsBenefit() []types.ProjectRiskFrameworkOption {
	return r.VectorsBenefit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetFramingHarm() string {
	return r.FramingHarm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetFramingBenefit() string {
	return r.FramingBenefit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetLabels() map[string]string {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectRiskFrameworkUpdate) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["handle"]; ok && len(val) > 0 {
				r.Handle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["short"]; ok && len(val) > 0 {
				r.Short, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["subtitle"]; ok && len(val) > 0 {
				r.Subtitle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["icon"]; ok && len(val) > 0 {
				r.Icon, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["color"]; ok && len(val) > 0 {
				r.Color, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["framingHarm"]; ok && len(val) > 0 {
				r.FramingHarm, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["framingBenefit"]; ok && len(val) > 0 {
				r.FramingBenefit, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedAt"]; ok && len(val) > 0 {
				r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["short"]; ok && len(val) > 0 {
			r.Short, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["subtitle"]; ok && len(val) > 0 {
			r.Subtitle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["icon"]; ok && len(val) > 0 {
			r.Icon, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["color"]; ok && len(val) > 0 {
			r.Color, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["chapters[]"]; ok && len(val) > 0  {
		//    r.Chapters, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["values[]"]; ok && len(val) > 0  {
		//    r.Values, err = []types.ProjectRiskFrameworkValue(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["parties[]"]; ok && len(val) > 0  {
		//    r.Parties, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["groups[]"]; ok && len(val) > 0  {
		//    r.Groups, err = []types.ProjectRiskFrameworkGroup(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["triggersHarm[]"]; ok && len(val) > 0  {
		//    r.TriggersHarm, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["vectorsHarm[]"]; ok && len(val) > 0  {
		//    r.VectorsHarm, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["triggersBenefit[]"]; ok && len(val) > 0  {
		//    r.TriggersBenefit, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["vectorsBenefit[]"]; ok && len(val) > 0  {
		//    r.VectorsBenefit, err = []types.ProjectRiskFrameworkOption(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["framingHarm"]; ok && len(val) > 0 {
			r.FramingHarm, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["framingBenefit"]; ok && len(val) > 0 {
			r.FramingBenefit, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = types.ParseProjectRiskFrameworkLabels(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["updatedAt"]; ok && len(val) > 0 {
			r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectRiskFrameworkID")
		r.ProjectRiskFrameworkID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRiskFrameworkDelete request
func NewProjectRiskFrameworkDelete() *ProjectRiskFrameworkDelete {
	return &ProjectRiskFrameworkDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":              r.ProjectID,
		"projectRiskFrameworkID": r.ProjectRiskFrameworkID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRiskFrameworkDelete) GetProjectRiskFrameworkID() uint64 {
	return r.ProjectRiskFrameworkID
}

// Fill processes request and fills internal variables
func (r *ProjectRiskFrameworkDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectRiskFrameworkID")
		r.ProjectRiskFrameworkID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
