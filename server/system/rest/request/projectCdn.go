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
	ProjectCdnList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectCdnID GET parameter
		//
		// Filter by content delivery network IDs
		ProjectCdnID []string

		// Status GET parameter
		//
		// Status filter (awaiting|approved|declined)
		Status string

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

	ProjectCdnCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the CDN
		Name string

		// Status POST parameter
		//
		// Where its approval stands (awaiting|approved|declined)
		Status string

		// AiSystemID POST parameter
		//
		// The project's AI system it serves, when it serves one; 0 for none
		AiSystemID uint64 `json:",string"`

		// Hosts POST parameter
		//
		// The https origins it is reached on, e.g. https://cdn.jsdelivr.net
		Hosts []string

		// Operator POST parameter
		//
		// Who runs it
		Operator string

		// Description POST parameter
		//
		// What it is
		Description string

		// Purpose POST parameter
		//
		// Why this project needs it
		Purpose string

		// Nature POST parameter
		//
		// What it serves and how that runs
		Nature string

		// Ai POST parameter
		//
		// Whether what it serves is an AI system
		Ai bool

		// AiWhy POST parameter
		//
		// Why it is or is not an AI system
		AiWhy string

		// Assets POST parameter
		//
		// The files it serves, each with its version, kind and pin
		Assets []types.ProjectCdnAsset

		// DataLeaves POST parameter
		//
		// What data reaches it when a file is fetched
		DataLeaves string

		// Region POST parameter
		//
		// Where it serves from
		Region string

		// ApproverID POST parameter
		//
		// The project member who approved or declined it
		ApproverID uint64 `json:",string"`

		// DeclineReason POST parameter
		//
		// Why it was declined
		DeclineReason string
	}

	ProjectCdnRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectCdnID PATH parameter
		//
		// Content delivery network ID
		ProjectCdnID uint64 `json:",string"`
	}

	ProjectCdnUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectCdnID PATH parameter
		//
		// Content delivery network ID
		ProjectCdnID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of the CDN
		Name string

		// Status POST parameter
		//
		// Where its approval stands (awaiting|approved|declined)
		Status string

		// AiSystemID POST parameter
		//
		// The project's AI system it serves, when it serves one; 0 for none
		AiSystemID uint64 `json:",string"`

		// Hosts POST parameter
		//
		// The https origins it is reached on, e.g. https://cdn.jsdelivr.net
		Hosts []string

		// Operator POST parameter
		//
		// Who runs it
		Operator string

		// Description POST parameter
		//
		// What it is
		Description string

		// Purpose POST parameter
		//
		// Why this project needs it
		Purpose string

		// Nature POST parameter
		//
		// What it serves and how that runs
		Nature string

		// Ai POST parameter
		//
		// Whether what it serves is an AI system
		Ai bool

		// AiWhy POST parameter
		//
		// Why it is or is not an AI system
		AiWhy string

		// Assets POST parameter
		//
		// The files it serves, each with its version, kind and pin
		Assets []types.ProjectCdnAsset

		// DataLeaves POST parameter
		//
		// What data reaches it when a file is fetched
		DataLeaves string

		// Region POST parameter
		//
		// Where it serves from
		Region string

		// ApproverID POST parameter
		//
		// The project member who approved or declined it
		ApproverID uint64 `json:",string"`

		// DeclineReason POST parameter
		//
		// Why it was declined
		DeclineReason string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectCdnDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectCdnID PATH parameter
		//
		// Content delivery network ID
		ProjectCdnID uint64 `json:",string"`
	}

	ProjectCdnCdnjs struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Allowed POST parameter
		//
		// Whether the version's code may load from cdnjs
		Allowed bool
	}
)

// NewProjectCdnList request
func NewProjectCdnList() *ProjectCdnList {
	return &ProjectCdnList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"query":        r.Query,
		"projectCdnID": r.ProjectCdnID,
		"status":       r.Status,
		"deleted":      r.Deleted,
		"limit":        r.Limit,
		"incTotal":     r.IncTotal,
		"pageCursor":   r.PageCursor,
		"sort":         r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetProjectCdnID() []string {
	return r.ProjectCdnID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectCdnList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectCdnID[]"]; ok {
			r.ProjectCdnID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectCdnID"]; ok {
			r.ProjectCdnID, err = val, nil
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

// NewProjectCdnCreate request
func NewProjectCdnCreate() *ProjectCdnCreate {
	return &ProjectCdnCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"name":          r.Name,
		"status":        r.Status,
		"aiSystemID":    r.AiSystemID,
		"hosts":         r.Hosts,
		"operator":      r.Operator,
		"description":   r.Description,
		"purpose":       r.Purpose,
		"nature":        r.Nature,
		"ai":            r.Ai,
		"aiWhy":         r.AiWhy,
		"assets":        r.Assets,
		"dataLeaves":    r.DataLeaves,
		"region":        r.Region,
		"approverID":    r.ApproverID,
		"declineReason": r.DeclineReason,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetHosts() []string {
	return r.Hosts
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetOperator() string {
	return r.Operator
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetPurpose() string {
	return r.Purpose
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetNature() string {
	return r.Nature
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetAi() bool {
	return r.Ai
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetAiWhy() string {
	return r.AiWhy
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetAssets() []types.ProjectCdnAsset {
	return r.Assets
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetDataLeaves() string {
	return r.DataLeaves
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetRegion() string {
	return r.Region
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetApproverID() uint64 {
	return r.ApproverID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCreate) GetDeclineReason() string {
	return r.DeclineReason
}

// Fill processes request and fills internal variables
func (r *ProjectCdnCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["aiSystemID"]; ok && len(val) > 0 {
				r.AiSystemID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["operator"]; ok && len(val) > 0 {
				r.Operator, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["description"]; ok && len(val) > 0 {
				r.Description, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["purpose"]; ok && len(val) > 0 {
				r.Purpose, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["nature"]; ok && len(val) > 0 {
				r.Nature, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ai"]; ok && len(val) > 0 {
				r.Ai, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["aiWhy"]; ok && len(val) > 0 {
				r.AiWhy, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dataLeaves"]; ok && len(val) > 0 {
				r.DataLeaves, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["region"]; ok && len(val) > 0 {
				r.Region, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["approverID"]; ok && len(val) > 0 {
				r.ApproverID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["declineReason"]; ok && len(val) > 0 {
				r.DeclineReason, err = val[0], nil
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

		if val, ok := req.Form["aiSystemID"]; ok && len(val) > 0 {
			r.AiSystemID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["hosts[]"]; ok && len(val) > 0  {
		//    r.Hosts, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["operator"]; ok && len(val) > 0 {
			r.Operator, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["description"]; ok && len(val) > 0 {
			r.Description, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["purpose"]; ok && len(val) > 0 {
			r.Purpose, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["nature"]; ok && len(val) > 0 {
			r.Nature, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ai"]; ok && len(val) > 0 {
			r.Ai, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["aiWhy"]; ok && len(val) > 0 {
			r.AiWhy, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["assets[]"]; ok && len(val) > 0  {
		//    r.Assets, err = []types.ProjectCdnAsset(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["dataLeaves"]; ok && len(val) > 0 {
			r.DataLeaves, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["region"]; ok && len(val) > 0 {
			r.Region, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["approverID"]; ok && len(val) > 0 {
			r.ApproverID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["declineReason"]; ok && len(val) > 0 {
			r.DeclineReason, err = val[0], nil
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

// NewProjectCdnRead request
func NewProjectCdnRead() *ProjectCdnRead {
	return &ProjectCdnRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"projectCdnID": r.ProjectCdnID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnRead) GetProjectCdnID() uint64 {
	return r.ProjectCdnID
}

// Fill processes request and fills internal variables
func (r *ProjectCdnRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectCdnID")
		r.ProjectCdnID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectCdnUpdate request
func NewProjectCdnUpdate() *ProjectCdnUpdate {
	return &ProjectCdnUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"projectCdnID":  r.ProjectCdnID,
		"name":          r.Name,
		"status":        r.Status,
		"aiSystemID":    r.AiSystemID,
		"hosts":         r.Hosts,
		"operator":      r.Operator,
		"description":   r.Description,
		"purpose":       r.Purpose,
		"nature":        r.Nature,
		"ai":            r.Ai,
		"aiWhy":         r.AiWhy,
		"assets":        r.Assets,
		"dataLeaves":    r.DataLeaves,
		"region":        r.Region,
		"approverID":    r.ApproverID,
		"declineReason": r.DeclineReason,
		"updatedAt":     r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetProjectCdnID() uint64 {
	return r.ProjectCdnID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetHosts() []string {
	return r.Hosts
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetOperator() string {
	return r.Operator
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetDescription() string {
	return r.Description
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetPurpose() string {
	return r.Purpose
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetNature() string {
	return r.Nature
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetAi() bool {
	return r.Ai
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetAiWhy() string {
	return r.AiWhy
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetAssets() []types.ProjectCdnAsset {
	return r.Assets
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetDataLeaves() string {
	return r.DataLeaves
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetRegion() string {
	return r.Region
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetApproverID() uint64 {
	return r.ApproverID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetDeclineReason() string {
	return r.DeclineReason
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectCdnUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["aiSystemID"]; ok && len(val) > 0 {
				r.AiSystemID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["operator"]; ok && len(val) > 0 {
				r.Operator, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["description"]; ok && len(val) > 0 {
				r.Description, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["purpose"]; ok && len(val) > 0 {
				r.Purpose, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["nature"]; ok && len(val) > 0 {
				r.Nature, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["ai"]; ok && len(val) > 0 {
				r.Ai, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["aiWhy"]; ok && len(val) > 0 {
				r.AiWhy, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dataLeaves"]; ok && len(val) > 0 {
				r.DataLeaves, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["region"]; ok && len(val) > 0 {
				r.Region, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["approverID"]; ok && len(val) > 0 {
				r.ApproverID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["declineReason"]; ok && len(val) > 0 {
				r.DeclineReason, err = val[0], nil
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

		if val, ok := req.Form["aiSystemID"]; ok && len(val) > 0 {
			r.AiSystemID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["hosts[]"]; ok && len(val) > 0  {
		//    r.Hosts, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["operator"]; ok && len(val) > 0 {
			r.Operator, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["description"]; ok && len(val) > 0 {
			r.Description, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["purpose"]; ok && len(val) > 0 {
			r.Purpose, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["nature"]; ok && len(val) > 0 {
			r.Nature, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["ai"]; ok && len(val) > 0 {
			r.Ai, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["aiWhy"]; ok && len(val) > 0 {
			r.AiWhy, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["assets[]"]; ok && len(val) > 0  {
		//    r.Assets, err = []types.ProjectCdnAsset(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["dataLeaves"]; ok && len(val) > 0 {
			r.DataLeaves, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["region"]; ok && len(val) > 0 {
			r.Region, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["approverID"]; ok && len(val) > 0 {
			r.ApproverID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["declineReason"]; ok && len(val) > 0 {
			r.DeclineReason, err = val[0], nil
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

		val = chi.URLParam(req, "projectCdnID")
		r.ProjectCdnID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectCdnDelete request
func NewProjectCdnDelete() *ProjectCdnDelete {
	return &ProjectCdnDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"projectCdnID": r.ProjectCdnID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnDelete) GetProjectCdnID() uint64 {
	return r.ProjectCdnID
}

// Fill processes request and fills internal variables
func (r *ProjectCdnDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectCdnID")
		r.ProjectCdnID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectCdnCdnjs request
func NewProjectCdnCdnjs() *ProjectCdnCdnjs {
	return &ProjectCdnCdnjs{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCdnjs) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"allowed":   r.Allowed,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCdnjs) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCdnCdnjs) GetAllowed() bool {
	return r.Allowed
}

// Fill processes request and fills internal variables
func (r *ProjectCdnCdnjs) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["allowed"]; ok && len(val) > 0 {
				r.Allowed, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["allowed"]; ok && len(val) > 0 {
			r.Allowed, err = payload.ParseBool(val[0]), nil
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
