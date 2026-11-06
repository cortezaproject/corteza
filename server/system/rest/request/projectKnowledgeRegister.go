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
	ProjectKnowledgeRegisterList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectKnowledgeRegisterID GET parameter
		//
		// Filter by knowledge register entry IDs
		ProjectKnowledgeRegisterID []string

		// Status GET parameter
		//
		// Status filter (draft|approved|archived|deprecated)
		Status string

		// IntendedUse GET parameter
		//
		// Intended use filter (informational|decision-support|automated-decision)
		IntendedUse string

		// KnowledgeBaseID GET parameter
		//
		// Filter by the Build knowledge base governed
		KnowledgeBaseID uint64 `json:",string"`

		// OwnerID GET parameter
		//
		// Filter by owner (user ID)
		OwnerID uint64 `json:",string"`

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

	ProjectKnowledgeRegisterCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the knowledge base
		Name string

		// Status POST parameter
		//
		// Status (draft|approved|archived|deprecated)
		Status string

		// IntendedUse POST parameter
		//
		// Intended use (informational|decision-support|automated-decision)
		IntendedUse string

		// KnowledgeBaseID POST parameter
		//
		// The Build knowledge base it governs (0 for none)
		KnowledgeBaseID uint64 `json:",string"`

		// OwnerID POST parameter
		//
		// Business owner (user ID of a project member)
		OwnerID uint64 `json:",string"`

		// ModuleIDs POST parameter
		//
		// Modules the knowledge base is built on
		ModuleIDs []string

		// DocTypes POST parameter
		//
		// Document types stored
		DocTypes string

		// ThirdParty POST parameter
		//
		// Third-party connection (yes|no|empty)
		ThirdParty string

		// ThirdPartyCategory POST parameter
		//
		// Third-party AI system category (high|limited|prohibited|minimal|not-applicable)
		ThirdPartyCategory string

		// Provenance POST parameter
		//
		// Data provenance
		Provenance string

		// CreatedOn POST parameter
		//
		// Creation date of the material
		CreatedOn *time.Time

		// UpdatedOn POST parameter
		//
		// Last update of the material
		UpdatedOn *time.Time

		// ImportDates POST parameter
		//
		// Data import dates (RFC 3339)
		ImportDates []string

		// Country POST parameter
		//
		// Country
		Country string

		// BusinessUnit POST parameter
		//
		// Business unit
		BusinessUnit string

		// LegalDomain POST parameter
		//
		// Legal domain
		LegalDomain string

		// Languages POST parameter
		//
		// Languages
		Languages []string

		// Notes POST parameter
		//
		// Other notes
		Notes string

		// Reviews POST parameter
		//
		// Reviews of the knowledge base
		Reviews []types.ProjectKnowledgeRegisterReview

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectKnowledgeRegisterRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectKnowledgeRegisterID PATH parameter
		//
		// Knowledge register entry ID
		ProjectKnowledgeRegisterID uint64 `json:",string"`
	}

	ProjectKnowledgeRegisterUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectKnowledgeRegisterID PATH parameter
		//
		// Knowledge register entry ID
		ProjectKnowledgeRegisterID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the knowledge base
		Name string

		// Status POST parameter
		//
		// Status (draft|approved|archived|deprecated)
		Status string

		// IntendedUse POST parameter
		//
		// Intended use (informational|decision-support|automated-decision)
		IntendedUse string

		// KnowledgeBaseID POST parameter
		//
		// The Build knowledge base it governs (0 for none)
		KnowledgeBaseID uint64 `json:",string"`

		// OwnerID POST parameter
		//
		// Business owner (user ID of a project member)
		OwnerID uint64 `json:",string"`

		// ModuleIDs POST parameter
		//
		// Modules the knowledge base is built on
		ModuleIDs []string

		// DocTypes POST parameter
		//
		// Document types stored
		DocTypes string

		// ThirdParty POST parameter
		//
		// Third-party connection (yes|no|empty)
		ThirdParty string

		// ThirdPartyCategory POST parameter
		//
		// Third-party AI system category (high|limited|prohibited|minimal|not-applicable)
		ThirdPartyCategory string

		// Provenance POST parameter
		//
		// Data provenance
		Provenance string

		// CreatedOn POST parameter
		//
		// Creation date of the material
		CreatedOn *time.Time

		// UpdatedOn POST parameter
		//
		// Last update of the material
		UpdatedOn *time.Time

		// ImportDates POST parameter
		//
		// Data import dates (RFC 3339)
		ImportDates []string

		// Country POST parameter
		//
		// Country
		Country string

		// BusinessUnit POST parameter
		//
		// Business unit
		BusinessUnit string

		// LegalDomain POST parameter
		//
		// Legal domain
		LegalDomain string

		// Languages POST parameter
		//
		// Languages
		Languages []string

		// Notes POST parameter
		//
		// Other notes
		Notes string

		// Reviews POST parameter
		//
		// Reviews of the knowledge base
		Reviews []types.ProjectKnowledgeRegisterReview

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectKnowledgeRegisterDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectKnowledgeRegisterID PATH parameter
		//
		// Knowledge register entry ID
		ProjectKnowledgeRegisterID uint64 `json:",string"`
	}
)

// NewProjectKnowledgeRegisterList request
func NewProjectKnowledgeRegisterList() *ProjectKnowledgeRegisterList {
	return &ProjectKnowledgeRegisterList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"query":                      r.Query,
		"projectKnowledgeRegisterID": r.ProjectKnowledgeRegisterID,
		"status":                     r.Status,
		"intendedUse":                r.IntendedUse,
		"knowledgeBaseID":            r.KnowledgeBaseID,
		"ownerID":                    r.OwnerID,
		"deleted":                    r.Deleted,
		"limit":                      r.Limit,
		"incTotal":                   r.IncTotal,
		"pageCursor":                 r.PageCursor,
		"sort":                       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetProjectKnowledgeRegisterID() []string {
	return r.ProjectKnowledgeRegisterID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetIntendedUse() string {
	return r.IntendedUse
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectKnowledgeRegisterList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectKnowledgeRegisterID[]"]; ok {
			r.ProjectKnowledgeRegisterID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectKnowledgeRegisterID"]; ok {
			r.ProjectKnowledgeRegisterID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["intendedUse"]; ok && len(val) > 0 {
			r.IntendedUse, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["knowledgeBaseID"]; ok && len(val) > 0 {
			r.KnowledgeBaseID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["ownerID"]; ok && len(val) > 0 {
			r.OwnerID, err = payload.ParseUint64(val[0]), nil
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

// NewProjectKnowledgeRegisterCreate request
func NewProjectKnowledgeRegisterCreate() *ProjectKnowledgeRegisterCreate {
	return &ProjectKnowledgeRegisterCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":          r.ProjectID,
		"name":               r.Name,
		"status":             r.Status,
		"intendedUse":        r.IntendedUse,
		"knowledgeBaseID":    r.KnowledgeBaseID,
		"ownerID":            r.OwnerID,
		"moduleIDs":          r.ModuleIDs,
		"docTypes":           r.DocTypes,
		"thirdParty":         r.ThirdParty,
		"thirdPartyCategory": r.ThirdPartyCategory,
		"provenance":         r.Provenance,
		"createdOn":          r.CreatedOn,
		"updatedOn":          r.UpdatedOn,
		"importDates":        r.ImportDates,
		"country":            r.Country,
		"businessUnit":       r.BusinessUnit,
		"legalDomain":        r.LegalDomain,
		"languages":          r.Languages,
		"notes":              r.Notes,
		"reviews":            r.Reviews,
		"icon":               r.Icon,
		"color":              r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetIntendedUse() string {
	return r.IntendedUse
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetModuleIDs() []string {
	return r.ModuleIDs
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetDocTypes() string {
	return r.DocTypes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetThirdParty() string {
	return r.ThirdParty
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetThirdPartyCategory() string {
	return r.ThirdPartyCategory
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetProvenance() string {
	return r.Provenance
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetCreatedOn() *time.Time {
	return r.CreatedOn
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetUpdatedOn() *time.Time {
	return r.UpdatedOn
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetImportDates() []string {
	return r.ImportDates
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetCountry() string {
	return r.Country
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetBusinessUnit() string {
	return r.BusinessUnit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetLegalDomain() string {
	return r.LegalDomain
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetLanguages() []string {
	return r.Languages
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetNotes() string {
	return r.Notes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetReviews() []types.ProjectKnowledgeRegisterReview {
	return r.Reviews
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectKnowledgeRegisterCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["intendedUse"]; ok && len(val) > 0 {
				r.IntendedUse, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["knowledgeBaseID"]; ok && len(val) > 0 {
				r.KnowledgeBaseID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ownerID"]; ok && len(val) > 0 {
				r.OwnerID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["docTypes"]; ok && len(val) > 0 {
				r.DocTypes, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["thirdParty"]; ok && len(val) > 0 {
				r.ThirdParty, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["thirdPartyCategory"]; ok && len(val) > 0 {
				r.ThirdPartyCategory, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["provenance"]; ok && len(val) > 0 {
				r.Provenance, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["createdOn"]; ok && len(val) > 0 {
				r.CreatedOn, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedOn"]; ok && len(val) > 0 {
				r.UpdatedOn, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["country"]; ok && len(val) > 0 {
				r.Country, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["businessUnit"]; ok && len(val) > 0 {
				r.BusinessUnit, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["legalDomain"]; ok && len(val) > 0 {
				r.LegalDomain, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["notes"]; ok && len(val) > 0 {
				r.Notes, err = val[0], nil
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
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["intendedUse"]; ok && len(val) > 0 {
			r.IntendedUse, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["knowledgeBaseID"]; ok && len(val) > 0 {
			r.KnowledgeBaseID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ownerID"]; ok && len(val) > 0 {
			r.OwnerID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["moduleIDs[]"]; ok && len(val) > 0  {
		//    r.ModuleIDs, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["docTypes"]; ok && len(val) > 0 {
			r.DocTypes, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["thirdParty"]; ok && len(val) > 0 {
			r.ThirdParty, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["thirdPartyCategory"]; ok && len(val) > 0 {
			r.ThirdPartyCategory, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["provenance"]; ok && len(val) > 0 {
			r.Provenance, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["createdOn"]; ok && len(val) > 0 {
			r.CreatedOn, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["updatedOn"]; ok && len(val) > 0 {
			r.UpdatedOn, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["importDates[]"]; ok && len(val) > 0  {
		//    r.ImportDates, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["country"]; ok && len(val) > 0 {
			r.Country, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["businessUnit"]; ok && len(val) > 0 {
			r.BusinessUnit, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["legalDomain"]; ok && len(val) > 0 {
			r.LegalDomain, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["languages[]"]; ok && len(val) > 0  {
		//    r.Languages, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["notes"]; ok && len(val) > 0 {
			r.Notes, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["reviews[]"]; ok && len(val) > 0  {
		//    r.Reviews, err = []types.ProjectKnowledgeRegisterReview(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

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

// NewProjectKnowledgeRegisterRead request
func NewProjectKnowledgeRegisterRead() *ProjectKnowledgeRegisterRead {
	return &ProjectKnowledgeRegisterRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"projectKnowledgeRegisterID": r.ProjectKnowledgeRegisterID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterRead) GetProjectKnowledgeRegisterID() uint64 {
	return r.ProjectKnowledgeRegisterID
}

// Fill processes request and fills internal variables
func (r *ProjectKnowledgeRegisterRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectKnowledgeRegisterID")
		r.ProjectKnowledgeRegisterID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectKnowledgeRegisterUpdate request
func NewProjectKnowledgeRegisterUpdate() *ProjectKnowledgeRegisterUpdate {
	return &ProjectKnowledgeRegisterUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"projectKnowledgeRegisterID": r.ProjectKnowledgeRegisterID,
		"name":                       r.Name,
		"status":                     r.Status,
		"intendedUse":                r.IntendedUse,
		"knowledgeBaseID":            r.KnowledgeBaseID,
		"ownerID":                    r.OwnerID,
		"moduleIDs":                  r.ModuleIDs,
		"docTypes":                   r.DocTypes,
		"thirdParty":                 r.ThirdParty,
		"thirdPartyCategory":         r.ThirdPartyCategory,
		"provenance":                 r.Provenance,
		"createdOn":                  r.CreatedOn,
		"updatedOn":                  r.UpdatedOn,
		"importDates":                r.ImportDates,
		"country":                    r.Country,
		"businessUnit":               r.BusinessUnit,
		"legalDomain":                r.LegalDomain,
		"languages":                  r.Languages,
		"notes":                      r.Notes,
		"reviews":                    r.Reviews,
		"updatedAt":                  r.UpdatedAt,
		"icon":                       r.Icon,
		"color":                      r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetProjectKnowledgeRegisterID() uint64 {
	return r.ProjectKnowledgeRegisterID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetIntendedUse() string {
	return r.IntendedUse
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetKnowledgeBaseID() uint64 {
	return r.KnowledgeBaseID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetModuleIDs() []string {
	return r.ModuleIDs
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetDocTypes() string {
	return r.DocTypes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetThirdParty() string {
	return r.ThirdParty
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetThirdPartyCategory() string {
	return r.ThirdPartyCategory
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetProvenance() string {
	return r.Provenance
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetCreatedOn() *time.Time {
	return r.CreatedOn
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetUpdatedOn() *time.Time {
	return r.UpdatedOn
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetImportDates() []string {
	return r.ImportDates
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetCountry() string {
	return r.Country
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetBusinessUnit() string {
	return r.BusinessUnit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetLegalDomain() string {
	return r.LegalDomain
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetLanguages() []string {
	return r.Languages
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetNotes() string {
	return r.Notes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetReviews() []types.ProjectKnowledgeRegisterReview {
	return r.Reviews
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectKnowledgeRegisterUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["intendedUse"]; ok && len(val) > 0 {
				r.IntendedUse, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["knowledgeBaseID"]; ok && len(val) > 0 {
				r.KnowledgeBaseID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ownerID"]; ok && len(val) > 0 {
				r.OwnerID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["docTypes"]; ok && len(val) > 0 {
				r.DocTypes, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["thirdParty"]; ok && len(val) > 0 {
				r.ThirdParty, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["thirdPartyCategory"]; ok && len(val) > 0 {
				r.ThirdPartyCategory, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["provenance"]; ok && len(val) > 0 {
				r.Provenance, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["createdOn"]; ok && len(val) > 0 {
				r.CreatedOn, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedOn"]; ok && len(val) > 0 {
				r.UpdatedOn, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["country"]; ok && len(val) > 0 {
				r.Country, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["businessUnit"]; ok && len(val) > 0 {
				r.BusinessUnit, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["legalDomain"]; ok && len(val) > 0 {
				r.LegalDomain, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["notes"]; ok && len(val) > 0 {
				r.Notes, err = val[0], nil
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
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["intendedUse"]; ok && len(val) > 0 {
			r.IntendedUse, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["knowledgeBaseID"]; ok && len(val) > 0 {
			r.KnowledgeBaseID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ownerID"]; ok && len(val) > 0 {
			r.OwnerID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["moduleIDs[]"]; ok && len(val) > 0  {
		//    r.ModuleIDs, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["docTypes"]; ok && len(val) > 0 {
			r.DocTypes, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["thirdParty"]; ok && len(val) > 0 {
			r.ThirdParty, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["thirdPartyCategory"]; ok && len(val) > 0 {
			r.ThirdPartyCategory, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["provenance"]; ok && len(val) > 0 {
			r.Provenance, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["createdOn"]; ok && len(val) > 0 {
			r.CreatedOn, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["updatedOn"]; ok && len(val) > 0 {
			r.UpdatedOn, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["importDates[]"]; ok && len(val) > 0  {
		//    r.ImportDates, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["country"]; ok && len(val) > 0 {
			r.Country, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["businessUnit"]; ok && len(val) > 0 {
			r.BusinessUnit, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["legalDomain"]; ok && len(val) > 0 {
			r.LegalDomain, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["languages[]"]; ok && len(val) > 0  {
		//    r.Languages, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["notes"]; ok && len(val) > 0 {
			r.Notes, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["reviews[]"]; ok && len(val) > 0  {
		//    r.Reviews, err = []types.ProjectKnowledgeRegisterReview(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["updatedAt"]; ok && len(val) > 0 {
			r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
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
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectKnowledgeRegisterID")
		r.ProjectKnowledgeRegisterID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectKnowledgeRegisterDelete request
func NewProjectKnowledgeRegisterDelete() *ProjectKnowledgeRegisterDelete {
	return &ProjectKnowledgeRegisterDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                  r.ProjectID,
		"projectKnowledgeRegisterID": r.ProjectKnowledgeRegisterID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectKnowledgeRegisterDelete) GetProjectKnowledgeRegisterID() uint64 {
	return r.ProjectKnowledgeRegisterID
}

// Fill processes request and fills internal variables
func (r *ProjectKnowledgeRegisterDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectKnowledgeRegisterID")
		r.ProjectKnowledgeRegisterID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
