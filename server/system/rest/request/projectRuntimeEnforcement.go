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
	ProjectRuntimeEnforcementList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search query (matches the title)
		Query string

		// ProjectRuntimeEnforcementID GET parameter
		//
		// Filter by runtime enforcement IDs
		ProjectRuntimeEnforcementID []string

		// Status GET parameter
		//
		// State filter (active|draft|paused)
		Status string

		// AiSystemID GET parameter
		//
		// Filter by AI system
		AiSystemID uint64 `json:",string"`

		// RiskScenarioID GET parameter
		//
		// Filter by risk scenario
		RiskScenarioID uint64 `json:",string"`

		// ResourceRef GET parameter
		//
		// Filter by the checked agent or chatbot ("<kind>/<id>")
		ResourceRef string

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

	ProjectRuntimeEnforcementCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Title POST parameter
		//
		// What the enforcement prevents; the event is logged under it
		Title string

		// Status POST parameter
		//
		// State (active|draft|paused)
		Status string

		// Stage POST parameter
		//
		// Stage of a turn checked (input|toolCall|toolResult|output)
		Stage string

		// Kind POST parameter
		//
		// Kind of check (terms|regex|pii|classifier)
		Kind string

		// Action POST parameter
		//
		// When the check hits (block|rephrase|redact|flag)
		Action string

		// Matching POST parameter
		//
		// Matching (stem|exact)
		Matching string

		// AiSystemID POST parameter
		//
		// AI system the checked agent belongs to
		AiSystemID uint64 `json:",string"`

		// RiskScenarioID POST parameter
		//
		// Risk scenario the enforcement mitigates
		RiskScenarioID uint64 `json:",string"`

		// ResourceRef POST parameter
		//
		// Agent or chatbot whose turns are checked ("<kind>/<id>")
		ResourceRef string

		// OwnerID POST parameter
		//
		// Owner (user ID of a project member)
		OwnerID uint64 `json:",string"`

		// Terms POST parameter
		//
		// Blacklist terms
		Terms []string

		// Patterns POST parameter
		//
		// Kind regex: RE2 patterns, any of which matching is a hit
		Patterns []string

		// Detectors POST parameter
		//
		// Kind pii: detectors run (email|phone|iban|card)
		Detectors []string

		// ClassifierProviderID POST parameter
		//
		// Kind classifier: the Llama Guard LLM provider asked
		ClassifierProviderID uint64 `json:",string"`

		// ClassifierCategories POST parameter
		//
		// Kind classifier: categories that count as a hit; none counts any unsafe verdict
		ClassifierCategories []string

		// Message POST parameter
		//
		// Message shown in place of a withheld message or reply
		Message string

		// RevealTerm POST parameter
		//
		// Whether the message names the term that tripped
		RevealTerm bool

		// Source POST parameter
		//
		// How the terms were entered (text|file)
		Source string

		// FileName POST parameter
		//
		// The attached list the terms were read from
		FileName string

		// Notes POST parameter
		//
		// Why this enforcement
		Notes string

		// Icon POST parameter
		//
		// Preset icon of its tile
		Icon string

		// Color POST parameter
		//
		// Palette colour of its tile
		Color string
	}

	ProjectRuntimeEnforcementRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectRuntimeEnforcementID PATH parameter
		//
		// Runtime enforcement ID
		ProjectRuntimeEnforcementID uint64 `json:",string"`
	}

	ProjectRuntimeEnforcementUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectRuntimeEnforcementID PATH parameter
		//
		// Runtime enforcement ID
		ProjectRuntimeEnforcementID uint64 `json:",string"`

		// Title POST parameter
		//
		// What the enforcement prevents; the event is logged under it
		Title string

		// Status POST parameter
		//
		// State (active|draft|paused)
		Status string

		// Stage POST parameter
		//
		// Stage of a turn checked (input|toolCall|toolResult|output)
		Stage string

		// Kind POST parameter
		//
		// Kind of check (terms|regex|pii|classifier)
		Kind string

		// Action POST parameter
		//
		// When the check hits (block|rephrase|redact|flag)
		Action string

		// Matching POST parameter
		//
		// Matching (stem|exact)
		Matching string

		// AiSystemID POST parameter
		//
		// AI system the checked agent belongs to
		AiSystemID uint64 `json:",string"`

		// RiskScenarioID POST parameter
		//
		// Risk scenario the enforcement mitigates
		RiskScenarioID uint64 `json:",string"`

		// ResourceRef POST parameter
		//
		// Agent or chatbot whose turns are checked ("<kind>/<id>")
		ResourceRef string

		// OwnerID POST parameter
		//
		// Owner (user ID of a project member)
		OwnerID uint64 `json:",string"`

		// Terms POST parameter
		//
		// Blacklist terms
		Terms []string

		// Patterns POST parameter
		//
		// Kind regex: RE2 patterns, any of which matching is a hit
		Patterns []string

		// Detectors POST parameter
		//
		// Kind pii: detectors run (email|phone|iban|card)
		Detectors []string

		// ClassifierProviderID POST parameter
		//
		// Kind classifier: the Llama Guard LLM provider asked
		ClassifierProviderID uint64 `json:",string"`

		// ClassifierCategories POST parameter
		//
		// Kind classifier: categories that count as a hit; none counts any unsafe verdict
		ClassifierCategories []string

		// Message POST parameter
		//
		// Message shown in place of a withheld message or reply
		Message string

		// RevealTerm POST parameter
		//
		// Whether the message names the term that tripped
		RevealTerm bool

		// Source POST parameter
		//
		// How the terms were entered (text|file)
		Source string

		// FileName POST parameter
		//
		// The attached list the terms were read from
		FileName string

		// Notes POST parameter
		//
		// Why this enforcement
		Notes string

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

	ProjectRuntimeEnforcementDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ProjectRuntimeEnforcementID PATH parameter
		//
		// Runtime enforcement ID
		ProjectRuntimeEnforcementID uint64 `json:",string"`
	}
)

// NewProjectRuntimeEnforcementList request
func NewProjectRuntimeEnforcementList() *ProjectRuntimeEnforcementList {
	return &ProjectRuntimeEnforcementList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                   r.ProjectID,
		"query":                       r.Query,
		"projectRuntimeEnforcementID": r.ProjectRuntimeEnforcementID,
		"status":                      r.Status,
		"aiSystemID":                  r.AiSystemID,
		"riskScenarioID":              r.RiskScenarioID,
		"resourceRef":                 r.ResourceRef,
		"ownerID":                     r.OwnerID,
		"deleted":                     r.Deleted,
		"limit":                       r.Limit,
		"incTotal":                    r.IncTotal,
		"pageCursor":                  r.PageCursor,
		"sort":                        r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetProjectRuntimeEnforcementID() []string {
	return r.ProjectRuntimeEnforcementID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetResourceRef() string {
	return r.ResourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectRuntimeEnforcementList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["projectRuntimeEnforcementID[]"]; ok {
			r.ProjectRuntimeEnforcementID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["projectRuntimeEnforcementID"]; ok {
			r.ProjectRuntimeEnforcementID, err = val, nil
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
		if val, ok := tmp["aiSystemID"]; ok && len(val) > 0 {
			r.AiSystemID, err = payload.ParseUint64(val[0]), nil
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
		if val, ok := tmp["resourceRef"]; ok && len(val) > 0 {
			r.ResourceRef, err = val[0], nil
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

// NewProjectRuntimeEnforcementCreate request
func NewProjectRuntimeEnforcementCreate() *ProjectRuntimeEnforcementCreate {
	return &ProjectRuntimeEnforcementCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":            r.ProjectID,
		"title":                r.Title,
		"status":               r.Status,
		"stage":                r.Stage,
		"kind":                 r.Kind,
		"action":               r.Action,
		"matching":             r.Matching,
		"aiSystemID":           r.AiSystemID,
		"riskScenarioID":       r.RiskScenarioID,
		"resourceRef":          r.ResourceRef,
		"ownerID":              r.OwnerID,
		"terms":                r.Terms,
		"patterns":             r.Patterns,
		"detectors":            r.Detectors,
		"classifierProviderID": r.ClassifierProviderID,
		"classifierCategories": r.ClassifierCategories,
		"message":              r.Message,
		"revealTerm":           r.RevealTerm,
		"source":               r.Source,
		"fileName":             r.FileName,
		"notes":                r.Notes,
		"icon":                 r.Icon,
		"color":                r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetStage() string {
	return r.Stage
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetAction() string {
	return r.Action
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetMatching() string {
	return r.Matching
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetResourceRef() string {
	return r.ResourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetTerms() []string {
	return r.Terms
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetPatterns() []string {
	return r.Patterns
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetDetectors() []string {
	return r.Detectors
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetClassifierProviderID() uint64 {
	return r.ClassifierProviderID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetClassifierCategories() []string {
	return r.ClassifierCategories
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetMessage() string {
	return r.Message
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetRevealTerm() bool {
	return r.RevealTerm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetFileName() string {
	return r.FileName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetNotes() string {
	return r.Notes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementCreate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectRuntimeEnforcementCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["stage"]; ok && len(val) > 0 {
				r.Stage, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["kind"]; ok && len(val) > 0 {
				r.Kind, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["action"]; ok && len(val) > 0 {
				r.Action, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["matching"]; ok && len(val) > 0 {
				r.Matching, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["riskScenarioID"]; ok && len(val) > 0 {
				r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["resourceRef"]; ok && len(val) > 0 {
				r.ResourceRef, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["classifierProviderID"]; ok && len(val) > 0 {
				r.ClassifierProviderID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["message"]; ok && len(val) > 0 {
				r.Message, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["revealTerm"]; ok && len(val) > 0 {
				r.RevealTerm, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fileName"]; ok && len(val) > 0 {
				r.FileName, err = val[0], nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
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

		if val, ok := req.Form["stage"]; ok && len(val) > 0 {
			r.Stage, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["action"]; ok && len(val) > 0 {
			r.Action, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["matching"]; ok && len(val) > 0 {
			r.Matching, err = val[0], nil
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

		if val, ok := req.Form["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["resourceRef"]; ok && len(val) > 0 {
			r.ResourceRef, err = val[0], nil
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

		//if val, ok := req.Form["terms[]"]; ok && len(val) > 0  {
		//    r.Terms, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["patterns[]"]; ok && len(val) > 0  {
		//    r.Patterns, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["detectors[]"]; ok && len(val) > 0  {
		//    r.Detectors, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["classifierProviderID"]; ok && len(val) > 0 {
			r.ClassifierProviderID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["classifierCategories[]"]; ok && len(val) > 0  {
		//    r.ClassifierCategories, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["message"]; ok && len(val) > 0 {
			r.Message, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["revealTerm"]; ok && len(val) > 0 {
			r.RevealTerm, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["fileName"]; ok && len(val) > 0 {
			r.FileName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["notes"]; ok && len(val) > 0 {
			r.Notes, err = val[0], nil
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

	}

	return err
}

// NewProjectRuntimeEnforcementRead request
func NewProjectRuntimeEnforcementRead() *ProjectRuntimeEnforcementRead {
	return &ProjectRuntimeEnforcementRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                   r.ProjectID,
		"projectRuntimeEnforcementID": r.ProjectRuntimeEnforcementID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementRead) GetProjectRuntimeEnforcementID() uint64 {
	return r.ProjectRuntimeEnforcementID
}

// Fill processes request and fills internal variables
func (r *ProjectRuntimeEnforcementRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectRuntimeEnforcementID")
		r.ProjectRuntimeEnforcementID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRuntimeEnforcementUpdate request
func NewProjectRuntimeEnforcementUpdate() *ProjectRuntimeEnforcementUpdate {
	return &ProjectRuntimeEnforcementUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                   r.ProjectID,
		"projectRuntimeEnforcementID": r.ProjectRuntimeEnforcementID,
		"title":                       r.Title,
		"status":                      r.Status,
		"stage":                       r.Stage,
		"kind":                        r.Kind,
		"action":                      r.Action,
		"matching":                    r.Matching,
		"aiSystemID":                  r.AiSystemID,
		"riskScenarioID":              r.RiskScenarioID,
		"resourceRef":                 r.ResourceRef,
		"ownerID":                     r.OwnerID,
		"terms":                       r.Terms,
		"patterns":                    r.Patterns,
		"detectors":                   r.Detectors,
		"classifierProviderID":        r.ClassifierProviderID,
		"classifierCategories":        r.ClassifierCategories,
		"message":                     r.Message,
		"revealTerm":                  r.RevealTerm,
		"source":                      r.Source,
		"fileName":                    r.FileName,
		"notes":                       r.Notes,
		"updatedAt":                   r.UpdatedAt,
		"icon":                        r.Icon,
		"color":                       r.Color,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetProjectRuntimeEnforcementID() uint64 {
	return r.ProjectRuntimeEnforcementID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetStage() string {
	return r.Stage
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetKind() string {
	return r.Kind
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetAction() string {
	return r.Action
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetMatching() string {
	return r.Matching
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetRiskScenarioID() uint64 {
	return r.RiskScenarioID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetResourceRef() string {
	return r.ResourceRef
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetOwnerID() uint64 {
	return r.OwnerID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetTerms() []string {
	return r.Terms
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetPatterns() []string {
	return r.Patterns
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetDetectors() []string {
	return r.Detectors
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetClassifierProviderID() uint64 {
	return r.ClassifierProviderID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetClassifierCategories() []string {
	return r.ClassifierCategories
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetMessage() string {
	return r.Message
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetRevealTerm() bool {
	return r.RevealTerm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetFileName() string {
	return r.FileName
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetNotes() string {
	return r.Notes
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetIcon() string {
	return r.Icon
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementUpdate) GetColor() string {
	return r.Color
}

// Fill processes request and fills internal variables
func (r *ProjectRuntimeEnforcementUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["stage"]; ok && len(val) > 0 {
				r.Stage, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["kind"]; ok && len(val) > 0 {
				r.Kind, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["action"]; ok && len(val) > 0 {
				r.Action, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["matching"]; ok && len(val) > 0 {
				r.Matching, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["riskScenarioID"]; ok && len(val) > 0 {
				r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["resourceRef"]; ok && len(val) > 0 {
				r.ResourceRef, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["classifierProviderID"]; ok && len(val) > 0 {
				r.ClassifierProviderID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["message"]; ok && len(val) > 0 {
				r.Message, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["revealTerm"]; ok && len(val) > 0 {
				r.RevealTerm, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fileName"]; ok && len(val) > 0 {
				r.FileName, err = val[0], nil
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

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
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

		if val, ok := req.Form["stage"]; ok && len(val) > 0 {
			r.Stage, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["kind"]; ok && len(val) > 0 {
			r.Kind, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["action"]; ok && len(val) > 0 {
			r.Action, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["matching"]; ok && len(val) > 0 {
			r.Matching, err = val[0], nil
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

		if val, ok := req.Form["riskScenarioID"]; ok && len(val) > 0 {
			r.RiskScenarioID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["resourceRef"]; ok && len(val) > 0 {
			r.ResourceRef, err = val[0], nil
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

		//if val, ok := req.Form["terms[]"]; ok && len(val) > 0  {
		//    r.Terms, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["patterns[]"]; ok && len(val) > 0  {
		//    r.Patterns, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["detectors[]"]; ok && len(val) > 0  {
		//    r.Detectors, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["classifierProviderID"]; ok && len(val) > 0 {
			r.ClassifierProviderID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["classifierCategories[]"]; ok && len(val) > 0  {
		//    r.ClassifierCategories, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["message"]; ok && len(val) > 0 {
			r.Message, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["revealTerm"]; ok && len(val) > 0 {
			r.RevealTerm, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["fileName"]; ok && len(val) > 0 {
			r.FileName, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["notes"]; ok && len(val) > 0 {
			r.Notes, err = val[0], nil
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

		val = chi.URLParam(req, "projectRuntimeEnforcementID")
		r.ProjectRuntimeEnforcementID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRuntimeEnforcementDelete request
func NewProjectRuntimeEnforcementDelete() *ProjectRuntimeEnforcementDelete {
	return &ProjectRuntimeEnforcementDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":                   r.ProjectID,
		"projectRuntimeEnforcementID": r.ProjectRuntimeEnforcementID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRuntimeEnforcementDelete) GetProjectRuntimeEnforcementID() uint64 {
	return r.ProjectRuntimeEnforcementID
}

// Fill processes request and fills internal variables
func (r *ProjectRuntimeEnforcementDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "projectRuntimeEnforcementID")
		r.ProjectRuntimeEnforcementID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
