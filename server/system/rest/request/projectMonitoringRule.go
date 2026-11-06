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
	ProjectMonitoringRuleList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the name)
		Query string

		// ProjectMonitoringRuleID GET parameter
		//
		// Filter by monitoring rule IDs
		ProjectMonitoringRuleID []string

		// Status GET parameter
		//
		// State filter (active|draft|paused)
		Status string

		// Pattern GET parameter
		//
		// Pattern filter
		Pattern string

		// RiskScenarioID GET parameter
		//
		// Filter by risk scenario
		RiskScenarioID uint64 `json:",string"`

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

	ProjectMonitoringRuleEvents struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectMonitoringRuleCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// What the rule would tell you
		Name string

		// Status POST parameter
		//
		// State (active|draft|paused)
		Status string

		// Pattern POST parameter
		//
		// Rule pattern (single|single-window|count|any-seq|strict-seq)
		Pattern string

		// RiskScenarioID POST parameter
		//
		// Risk scenario the rule watches for
		RiskScenarioID uint64 `json:",string"`

		// OwnerID POST parameter
		//
		// Owner (user ID of a project member)
		OwnerID uint64 `json:",string"`

		// WindowN POST parameter
		//
		// Length of the period the pattern must complete in
		WindowN int

		// WindowUnit POST parameter
		//
		// Unit of the period (minutes|hours|days|weeks)
		WindowUnit string

		// Count POST parameter
		//
		// Occurrences needed inside the period
		Count int

		// Steps POST parameter
		//
		// The events the pattern is made of
		Steps []types.ProjectMonitoringRuleStep

		// Notes POST parameter
		//
		// Why this pattern
		Notes string

		// Actions POST parameter
		//
		// What the rule files in Manage each time it fires
		Actions []types.ProjectMonitoringRuleAction

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectMonitoringRuleRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectMonitoringRuleID PATH parameter
		//
		// Monitoring rule ID
		ProjectMonitoringRuleID uint64 `json:",string"`
	}

	ProjectMonitoringRuleUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectMonitoringRuleID PATH parameter
		//
		// Monitoring rule ID
		ProjectMonitoringRuleID uint64 `json:",string"`

		// Name POST parameter
		//
		// What the rule would tell you
		Name string

		// Status POST parameter
		//
		// State (active|draft|paused)
		Status string

		// Pattern POST parameter
		//
		// Rule pattern (single|single-window|count|any-seq|strict-seq)
		Pattern string

		// RiskScenarioID POST parameter
		//
		// Risk scenario the rule watches for
		RiskScenarioID uint64 `json:",string"`

		// OwnerID POST parameter
		//
		// Owner (user ID of a project member)
		OwnerID uint64 `json:",string"`

		// WindowN POST parameter
		//
		// Length of the period the pattern must complete in
		WindowN int

		// WindowUnit POST parameter
		//
		// Unit of the period (minutes|hours|days|weeks)
		WindowUnit string

		// Count POST parameter
		//
		// Occurrences needed inside the period
		Count int

		// Steps POST parameter
		//
		// The events the pattern is made of
		Steps []types.ProjectMonitoringRuleStep

		// Notes POST parameter
		//
		// Why this pattern
		Notes string

		// Actions POST parameter
		//
		// What the rule files in Manage each time it fires
		Actions []types.ProjectMonitoringRuleAction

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

	ProjectMonitoringRuleDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectMonitoringRuleID PATH parameter
		//
		// Monitoring rule ID
		ProjectMonitoringRuleID uint64 `json:",string"`
	}

	ProjectMonitoringRuleFirings struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectMonitoringRuleID PATH parameter
		//
		// Monitoring rule ID
		ProjectMonitoringRuleID uint64 `json:",string"`

		// Limit GET parameter
		//
		// Limit (default 50, at most 200)
		Limit uint
	}

	ProjectMonitoringRuleEvidence struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectMonitoringRuleID PATH parameter
		//
		// Monitoring rule ID
		ProjectMonitoringRuleID uint64 `json:",string"`

		// FiringID PATH parameter
		//
		// Firing ID
		FiringID uint64 `json:",string"`

		// Around GET parameter
		//
		// Also list everything the project logged within this many minutes of the firing (1-30; 0 for none)
		Around uint

		// Related GET parameter
		//
		// Also list what the rule's AI system did within this many minutes of the firing (1-30; 0 for none)
		Related uint

		// Scope GET parameter
		//
		// With related: both (default), system for its components only, or automation for the automation runs that touched one
		Scope string
	}
)

// NewProjectMonitoringRuleList request
func NewProjectMonitoringRuleList() *ProjectMonitoringRuleList {
	return &ProjectMonitoringRuleList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":               r.ProjectID,
		"query":                   r.Query,
		"projectMonitoringRuleID": r.ProjectMonitoringRuleID,
		"status":                  r.Status,
		"pattern":                 r.Pattern,
		"riskScenarioID":          r.RiskScenarioID,
		"ownerID":                 r.OwnerID,
		"deleted":                 r.Deleted,
		"limit":                   r.Limit,
		"incTotal":                r.IncTotal,
		"pageCursor":              r.PageCursor,
		"sort":                    r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetProjectMonitoringRuleID() []string {
	return r.ProjectMonitoringRuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetPattern() string {
	return r.Pattern
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectMonitoringRuleID[]"]; ok {
			r.ProjectMonitoringRuleID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectMonitoringRuleID"]; ok {
			r.ProjectMonitoringRuleID, err = val, nil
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
		if val, ok := tmp["pattern"]; ok && len(val) > 0 {
			r.Pattern, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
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

// NewProjectMonitoringRuleEvents request
func NewProjectMonitoringRuleEvents() *ProjectMonitoringRuleEvents {
	return &ProjectMonitoringRuleEvents{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvents) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvents) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleEvents) Fill(req *http.Request) (err error) {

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

// NewProjectMonitoringRuleCreate request
func NewProjectMonitoringRuleCreate() *ProjectMonitoringRuleCreate {
	return &ProjectMonitoringRuleCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":      r.ProjectID,
		"name":           r.Name,
		"status":         r.Status,
		"pattern":        r.Pattern,
		"riskScenarioID": r.RiskScenarioID,
		"ownerID":        r.OwnerID,
		"windowN":        r.WindowN,
		"windowUnit":     r.WindowUnit,
		"count":          r.Count,
		"steps":          r.Steps,
		"notes":          r.Notes,
		"actions":        r.Actions,
		"icon":           r.Icon,
		"color":          r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetPattern() string {
	return r.Pattern
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetWindowN() int {
	return r.WindowN
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetWindowUnit() string {
	return r.WindowUnit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetCount() int {
	return r.Count
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetSteps() []types.ProjectMonitoringRuleStep {
	return r.Steps
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetNotes() string {
	return r.Notes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetActions() []types.ProjectMonitoringRuleAction {
	return r.Actions
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["pattern"]; ok && len(val) > 0 {
				r.Pattern, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["riskScenarioID"]; ok && len(val) > 0 {
				r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["windowN"]; ok && len(val) > 0 {
				r.WindowN, err = payload.ParseInt(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["windowUnit"]; ok && len(val) > 0 {
				r.WindowUnit, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["count"]; ok && len(val) > 0 {
				r.Count, err = payload.ParseInt(val[0]), nil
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

		if val, ok := req.Form["pattern"]; ok && len(val) > 0 {
			r.Pattern, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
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

		if val, ok := req.Form["windowN"]; ok && len(val) > 0 {
			r.WindowN, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["windowUnit"]; ok && len(val) > 0 {
			r.WindowUnit, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["count"]; ok && len(val) > 0 {
			r.Count, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["steps[]"]; ok && len(val) > 0  {
		//    r.Steps, err = []types.ProjectMonitoringRuleStep(val), nil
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

		//if val, ok := req.Form["actions[]"]; ok && len(val) > 0  {
		//    r.Actions, err = []types.ProjectMonitoringRuleAction(val), nil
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

// NewProjectMonitoringRuleRead request
func NewProjectMonitoringRuleRead() *ProjectMonitoringRuleRead {
	return &ProjectMonitoringRuleRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":               r.ProjectID,
		"projectMonitoringRuleID": r.ProjectMonitoringRuleID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleRead) GetProjectMonitoringRuleID() uint64 {
	return r.ProjectMonitoringRuleID
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectMonitoringRuleID")
		r.ProjectMonitoringRuleID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMonitoringRuleUpdate request
func NewProjectMonitoringRuleUpdate() *ProjectMonitoringRuleUpdate {
	return &ProjectMonitoringRuleUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":               r.ProjectID,
		"projectMonitoringRuleID": r.ProjectMonitoringRuleID,
		"name":                    r.Name,
		"status":                  r.Status,
		"pattern":                 r.Pattern,
		"riskScenarioID":          r.RiskScenarioID,
		"ownerID":                 r.OwnerID,
		"windowN":                 r.WindowN,
		"windowUnit":              r.WindowUnit,
		"count":                   r.Count,
		"steps":                   r.Steps,
		"notes":                   r.Notes,
		"actions":                 r.Actions,
		"updatedAt":               r.UpdatedAt,
		"icon":                    r.Icon,
		"color":                   r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetProjectMonitoringRuleID() uint64 {
	return r.ProjectMonitoringRuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetPattern() string {
	return r.Pattern
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetWindowN() int {
	return r.WindowN
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetWindowUnit() string {
	return r.WindowUnit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetCount() int {
	return r.Count
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetSteps() []types.ProjectMonitoringRuleStep {
	return r.Steps
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetNotes() string {
	return r.Notes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetActions() []types.ProjectMonitoringRuleAction {
	return r.Actions
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["pattern"]; ok && len(val) > 0 {
				r.Pattern, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["riskScenarioID"]; ok && len(val) > 0 {
				r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["windowN"]; ok && len(val) > 0 {
				r.WindowN, err = payload.ParseInt(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["windowUnit"]; ok && len(val) > 0 {
				r.WindowUnit, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["count"]; ok && len(val) > 0 {
				r.Count, err = payload.ParseInt(val[0]), nil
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

		if val, ok := req.Form["pattern"]; ok && len(val) > 0 {
			r.Pattern, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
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

		if val, ok := req.Form["windowN"]; ok && len(val) > 0 {
			r.WindowN, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["windowUnit"]; ok && len(val) > 0 {
			r.WindowUnit, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["count"]; ok && len(val) > 0 {
			r.Count, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["steps[]"]; ok && len(val) > 0  {
		//    r.Steps, err = []types.ProjectMonitoringRuleStep(val), nil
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

		//if val, ok := req.Form["actions[]"]; ok && len(val) > 0  {
		//    r.Actions, err = []types.ProjectMonitoringRuleAction(val), nil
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

		val = chi.URLParam(req, "projectMonitoringRuleID")
		r.ProjectMonitoringRuleID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMonitoringRuleDelete request
func NewProjectMonitoringRuleDelete() *ProjectMonitoringRuleDelete {
	return &ProjectMonitoringRuleDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":               r.ProjectID,
		"projectMonitoringRuleID": r.ProjectMonitoringRuleID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleDelete) GetProjectMonitoringRuleID() uint64 {
	return r.ProjectMonitoringRuleID
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectMonitoringRuleID")
		r.ProjectMonitoringRuleID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMonitoringRuleFirings request
func NewProjectMonitoringRuleFirings() *ProjectMonitoringRuleFirings {
	return &ProjectMonitoringRuleFirings{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleFirings) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":               r.ProjectID,
		"projectMonitoringRuleID": r.ProjectMonitoringRuleID,
		"limit":                   r.Limit,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleFirings) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleFirings) GetProjectMonitoringRuleID() uint64 {
	return r.ProjectMonitoringRuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleFirings) GetLimit() uint {
	return r.Limit
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleFirings) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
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

		val = chi.URLParam(req, "projectMonitoringRuleID")
		r.ProjectMonitoringRuleID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMonitoringRuleEvidence request
func NewProjectMonitoringRuleEvidence() *ProjectMonitoringRuleEvidence {
	return &ProjectMonitoringRuleEvidence{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":               r.ProjectID,
		"projectMonitoringRuleID": r.ProjectMonitoringRuleID,
		"firingID":                r.FiringID,
		"around":                  r.Around,
		"related":                 r.Related,
		"scope":                   r.Scope,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) GetProjectMonitoringRuleID() uint64 {
	return r.ProjectMonitoringRuleID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) GetFiringID() uint64 {
	return r.FiringID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) GetAround() uint {
	return r.Around
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) GetRelated() uint {
	return r.Related
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMonitoringRuleEvidence) GetScope() string {
	return r.Scope
}

// Fill processes request and fills internal variables
func (r *ProjectMonitoringRuleEvidence) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["around"]; ok && len(val) > 0 {
			r.Around, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["related"]; ok && len(val) > 0 {
			r.Related, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["scope"]; ok && len(val) > 0 {
			r.Scope, err = val[0], nil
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

		val = chi.URLParam(req, "projectMonitoringRuleID")
		r.ProjectMonitoringRuleID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "firingID")
		r.FiringID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
