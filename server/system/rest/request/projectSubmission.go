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
	ProjectSubmissionList struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Regime GET parameter
		//
		// Regime (eu_ai_act, iso_42001, gdpr or nist_ai_rmf)
		Regime string

		// Obligation GET parameter
		//
		// Obligation, by catalogue key (annex4, art73, …)
		Obligation string

		// Status GET parameter
		//
		// Status filter (auto|draft|review|submitted|ack|overdue)
		Status []string

		// RevisionID GET parameter
		//
		// Only those reporting on this version
		RevisionID uint64 `json:",string"`

		// AiSystemID GET parameter
		//
		// Only those reporting on this AI system
		AiSystemID uint64 `json:",string"`

		// RequestID GET parameter
		//
		// Only those a Manage request opened
		RequestID uint64 `json:",string"`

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

	ProjectSubmissionCatalogue struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Regime GET parameter
		//
		// Regime (eu_ai_act, iso_42001, gdpr or nist_ai_rmf)
		Regime string
	}

	ProjectSubmissionCreate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Regime POST parameter
		//
		// Regime (eu_ai_act, iso_42001, gdpr or nist_ai_rmf)
		Regime string

		// Obligation POST parameter
		//
		// Obligation, by catalogue key (annex4, art73, …)
		Obligation string

		// RevisionID POST parameter
		//
		// The version it reports on (default: the project version in the path)
		RevisionID uint64 `json:",string"`

		// AiSystemID POST parameter
		//
		// An AI system of that version
		AiSystemID uint64 `json:",string"`

		// Scope POST parameter
		//
		// What it covers, in a line
		Scope string

		// DueAt POST parameter
		//
		// When it is due
		DueAt *time.Time

		// DueNote POST parameter
		//
		// Why it is due then
		DueNote string
	}

	ProjectSubmissionRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`
	}

	ProjectSubmissionUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`

		// Scope POST parameter
		//
		// What it covers, in a line
		Scope string

		// DueAt POST parameter
		//
		// When it is due
		DueAt *time.Time

		// DueNote POST parameter
		//
		// Why it is due then
		DueNote string

		// UpdatedAt POST parameter
		//
		// Last update timestamp
		UpdatedAt *time.Time
	}

	ProjectSubmissionRegenerate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`
	}

	ProjectSubmissionAnswer struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`

		// Section POST parameter
		//
		// The section's title
		Section string

		// Requirement POST parameter
		//
		// The requirement
		Requirement string

		// Written POST parameter
		//
		// The answer
		Written string

		// Accept POST parameter
		//
		// Accept it, counting it as filled; false takes an acceptance back
		Accept bool
	}

	ProjectSubmissionAdvance struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`
	}

	ProjectSubmissionExport struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`
	}

	ProjectSubmissionDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SubmissionID PATH parameter
		//
		// Submission ID
		SubmissionID uint64 `json:",string"`
	}
)

// NewProjectSubmissionList request
func NewProjectSubmissionList() *ProjectSubmissionList {
	return &ProjectSubmissionList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"regime":     r.Regime,
		"obligation": r.Obligation,
		"status":     r.Status,
		"revisionID": r.RevisionID,
		"aiSystemID": r.AiSystemID,
		"requestID":  r.RequestID,
		"deleted":    r.Deleted,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetRegime() string {
	return r.Regime
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetObligation() string {
	return r.Obligation
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetRevisionID() uint64 {
	return r.RevisionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetRequestID() uint64 {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["regime"]; ok && len(val) > 0 {
			r.Regime, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["obligation"]; ok && len(val) > 0 {
			r.Obligation, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["status[]"]; ok {
			r.Status, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["status"]; ok {
			r.Status, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["revisionID"]; ok && len(val) > 0 {
			r.RevisionID, err = payload.ParseUint64(val[0]), nil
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
		if val, ok := tmp["requestID"]; ok && len(val) > 0 {
			r.RequestID, err = payload.ParseUint64(val[0]), nil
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

// NewProjectSubmissionCatalogue request
func NewProjectSubmissionCatalogue() *ProjectSubmissionCatalogue {
	return &ProjectSubmissionCatalogue{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCatalogue) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"regime":    r.Regime,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCatalogue) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCatalogue) GetRegime() string {
	return r.Regime
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionCatalogue) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["regime"]; ok && len(val) > 0 {
			r.Regime, err = val[0], nil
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

// NewProjectSubmissionCreate request
func NewProjectSubmissionCreate() *ProjectSubmissionCreate {
	return &ProjectSubmissionCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"regime":     r.Regime,
		"obligation": r.Obligation,
		"revisionID": r.RevisionID,
		"aiSystemID": r.AiSystemID,
		"scope":      r.Scope,
		"dueAt":      r.DueAt,
		"dueNote":    r.DueNote,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetRegime() string {
	return r.Regime
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetObligation() string {
	return r.Obligation
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetRevisionID() uint64 {
	return r.RevisionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetAiSystemID() uint64 {
	return r.AiSystemID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetScope() string {
	return r.Scope
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetDueAt() *time.Time {
	return r.DueAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionCreate) GetDueNote() string {
	return r.DueNote
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["regime"]; ok && len(val) > 0 {
				r.Regime, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["obligation"]; ok && len(val) > 0 {
				r.Obligation, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["revisionID"]; ok && len(val) > 0 {
				r.RevisionID, err = payload.ParseUint64(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["scope"]; ok && len(val) > 0 {
				r.Scope, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dueAt"]; ok && len(val) > 0 {
				r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dueNote"]; ok && len(val) > 0 {
				r.DueNote, err = val[0], nil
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

		if val, ok := req.Form["regime"]; ok && len(val) > 0 {
			r.Regime, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["obligation"]; ok && len(val) > 0 {
			r.Obligation, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["revisionID"]; ok && len(val) > 0 {
			r.RevisionID, err = payload.ParseUint64(val[0]), nil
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

		if val, ok := req.Form["scope"]; ok && len(val) > 0 {
			r.Scope, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["dueAt"]; ok && len(val) > 0 {
			r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["dueNote"]; ok && len(val) > 0 {
			r.DueNote, err = val[0], nil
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

// NewProjectSubmissionRead request
func NewProjectSubmissionRead() *ProjectSubmissionRead {
	return &ProjectSubmissionRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionRead) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSubmissionUpdate request
func NewProjectSubmissionUpdate() *ProjectSubmissionUpdate {
	return &ProjectSubmissionUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
		"scope":        r.Scope,
		"dueAt":        r.DueAt,
		"dueNote":      r.DueNote,
		"updatedAt":    r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) GetScope() string {
	return r.Scope
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) GetDueAt() *time.Time {
	return r.DueAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) GetDueNote() string {
	return r.DueNote
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["scope"]; ok && len(val) > 0 {
				r.Scope, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dueAt"]; ok && len(val) > 0 {
				r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["dueNote"]; ok && len(val) > 0 {
				r.DueNote, err = val[0], nil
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

		if val, ok := req.Form["scope"]; ok && len(val) > 0 {
			r.Scope, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["dueAt"]; ok && len(val) > 0 {
			r.DueAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["dueNote"]; ok && len(val) > 0 {
			r.DueNote, err = val[0], nil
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

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSubmissionRegenerate request
func NewProjectSubmissionRegenerate() *ProjectSubmissionRegenerate {
	return &ProjectSubmissionRegenerate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionRegenerate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionRegenerate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionRegenerate) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionRegenerate) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSubmissionAnswer request
func NewProjectSubmissionAnswer() *ProjectSubmissionAnswer {
	return &ProjectSubmissionAnswer{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
		"section":      r.Section,
		"requirement":  r.Requirement,
		"written":      r.Written,
		"accept":       r.Accept,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) GetSection() string {
	return r.Section
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) GetRequirement() string {
	return r.Requirement
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) GetWritten() string {
	return r.Written
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAnswer) GetAccept() bool {
	return r.Accept
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionAnswer) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["section"]; ok && len(val) > 0 {
				r.Section, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requirement"]; ok && len(val) > 0 {
				r.Requirement, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["written"]; ok && len(val) > 0 {
				r.Written, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["accept"]; ok && len(val) > 0 {
				r.Accept, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["section"]; ok && len(val) > 0 {
			r.Section, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requirement"]; ok && len(val) > 0 {
			r.Requirement, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["written"]; ok && len(val) > 0 {
			r.Written, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["accept"]; ok && len(val) > 0 {
			r.Accept, err = payload.ParseBool(val[0]), nil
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

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSubmissionAdvance request
func NewProjectSubmissionAdvance() *ProjectSubmissionAdvance {
	return &ProjectSubmissionAdvance{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAdvance) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAdvance) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionAdvance) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionAdvance) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSubmissionExport request
func NewProjectSubmissionExport() *ProjectSubmissionExport {
	return &ProjectSubmissionExport{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionExport) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionExport) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionExport) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionExport) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSubmissionDelete request
func NewProjectSubmissionDelete() *ProjectSubmissionDelete {
	return &ProjectSubmissionDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"submissionID": r.SubmissionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSubmissionDelete) GetSubmissionID() uint64 {
	return r.SubmissionID
}

// Fill processes request and fills internal variables
func (r *ProjectSubmissionDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "submissionID")
		r.SubmissionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
