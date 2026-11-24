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
	BundleImportUpload struct {
		// Upload POST parameter
		//
		// The file to import
		Upload *multipart.FileHeader
	}

	BundleImportPlan struct {
		// SessionID PATH parameter
		//
		// Import session ID
		SessionID uint64 `json:",string"`

		// OnExisting POST parameter
		//
		// What happens to what this instance already holds: update (the default), skip, or copy for a workflow or TAQ
		OnExisting string

		// Prune POST parameter
		//
		// Remove what the updated namespaces hold beyond the import
		Prune bool

		// AllowUnresolved POST parameter
		//
		// Import references neither the import nor this instance holds as they are
		AllowUnresolved bool

		// NameMatches POST parameter
		//
		// What happens to each resource found here by its name alone, as its plan line's ref, = and update or skip; an apply that leaves one unanswered is refused
		NameMatches []string

		// LlmProviders POST parameter
		//
		// An LLM provider of this instance standing in for one the packages name, as the package's ref, = and the provider's handle or ID
		LlmProviders []string

		// Diff POST parameter
		//
		// List with each update the fields it changes, as they are here and as the import writes them
		Diff bool
	}

	BundleImportApply struct {
		// SessionID PATH parameter
		//
		// Import session ID
		SessionID uint64 `json:",string"`

		// OnExisting POST parameter
		//
		// What happens to what this instance already holds: update (the default), skip, or copy for a workflow or TAQ
		OnExisting string

		// Prune POST parameter
		//
		// Remove what the updated namespaces hold beyond the import
		Prune bool

		// AllowUnresolved POST parameter
		//
		// Import references neither the import nor this instance holds as they are
		AllowUnresolved bool

		// NameMatches POST parameter
		//
		// What happens to each resource found here by its name alone, as its plan line's ref, = and update or skip; an apply that leaves one unanswered is refused
		NameMatches []string

		// LlmProviders POST parameter
		//
		// An LLM provider of this instance standing in for one the packages name, as the package's ref, = and the provider's handle or ID
		LlmProviders []string

		// Diff POST parameter
		//
		// List with each update the fields it changes, as they are here and as the import writes them
		Diff bool
	}

	BundleImportFetch struct {
		// Url POST parameter
		//
		// The export link, https:// or, for a host named with http://, http://
		Url string
	}

	BundleImportDiscard struct {
		// SessionID PATH parameter
		//
		// Import session ID
		SessionID uint64 `json:",string"`
	}
)

// NewBundleImportUpload request
func NewBundleImportUpload() *BundleImportUpload {
	return &BundleImportUpload{}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportUpload) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"upload": r.Upload,
	}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportUpload) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Fill processes request and fills internal variables
func (r *BundleImportUpload) Fill(req *http.Request) (err error) {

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

			// Ignoring upload as its handled in the POST params section
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if _, r.Upload, err = req.FormFile("upload"); err != nil {
			return fmt.Errorf("error processing uploaded file: %w", err)
		}

	}

	return err
}

// NewBundleImportPlan request
func NewBundleImportPlan() *BundleImportPlan {
	return &BundleImportPlan{}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sessionID":       r.SessionID,
		"onExisting":      r.OnExisting,
		"prune":           r.Prune,
		"allowUnresolved": r.AllowUnresolved,
		"nameMatches":     r.NameMatches,
		"llmProviders":    r.LlmProviders,
		"diff":            r.Diff,
	}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetSessionID() uint64 {
	return r.SessionID
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetOnExisting() string {
	return r.OnExisting
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetPrune() bool {
	return r.Prune
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetAllowUnresolved() bool {
	return r.AllowUnresolved
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetNameMatches() []string {
	return r.NameMatches
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetLlmProviders() []string {
	return r.LlmProviders
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportPlan) GetDiff() bool {
	return r.Diff
}

// Fill processes request and fills internal variables
func (r *BundleImportPlan) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["onExisting"]; ok && len(val) > 0 {
				r.OnExisting, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["prune"]; ok && len(val) > 0 {
				r.Prune, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["allowUnresolved"]; ok && len(val) > 0 {
				r.AllowUnresolved, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["diff"]; ok && len(val) > 0 {
				r.Diff, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["onExisting"]; ok && len(val) > 0 {
			r.OnExisting, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["prune"]; ok && len(val) > 0 {
			r.Prune, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["allowUnresolved"]; ok && len(val) > 0 {
			r.AllowUnresolved, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["nameMatches[]"]; ok && len(val) > 0  {
		//    r.NameMatches, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["llmProviders[]"]; ok && len(val) > 0  {
		//    r.LlmProviders, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["diff"]; ok && len(val) > 0 {
			r.Diff, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "sessionID")
		r.SessionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewBundleImportApply request
func NewBundleImportApply() *BundleImportApply {
	return &BundleImportApply{}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sessionID":       r.SessionID,
		"onExisting":      r.OnExisting,
		"prune":           r.Prune,
		"allowUnresolved": r.AllowUnresolved,
		"nameMatches":     r.NameMatches,
		"llmProviders":    r.LlmProviders,
		"diff":            r.Diff,
	}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetSessionID() uint64 {
	return r.SessionID
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetOnExisting() string {
	return r.OnExisting
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetPrune() bool {
	return r.Prune
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetAllowUnresolved() bool {
	return r.AllowUnresolved
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetNameMatches() []string {
	return r.NameMatches
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetLlmProviders() []string {
	return r.LlmProviders
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportApply) GetDiff() bool {
	return r.Diff
}

// Fill processes request and fills internal variables
func (r *BundleImportApply) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["onExisting"]; ok && len(val) > 0 {
				r.OnExisting, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["prune"]; ok && len(val) > 0 {
				r.Prune, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["allowUnresolved"]; ok && len(val) > 0 {
				r.AllowUnresolved, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["diff"]; ok && len(val) > 0 {
				r.Diff, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["onExisting"]; ok && len(val) > 0 {
			r.OnExisting, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["prune"]; ok && len(val) > 0 {
			r.Prune, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["allowUnresolved"]; ok && len(val) > 0 {
			r.AllowUnresolved, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["nameMatches[]"]; ok && len(val) > 0  {
		//    r.NameMatches, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["llmProviders[]"]; ok && len(val) > 0  {
		//    r.LlmProviders, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["diff"]; ok && len(val) > 0 {
			r.Diff, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "sessionID")
		r.SessionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewBundleImportFetch request
func NewBundleImportFetch() *BundleImportFetch {
	return &BundleImportFetch{}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportFetch) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"url": r.Url,
	}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportFetch) GetUrl() string {
	return r.Url
}

// Fill processes request and fills internal variables
func (r *BundleImportFetch) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["url"]; ok && len(val) > 0 {
				r.Url, err = val[0], nil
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

		if val, ok := req.Form["url"]; ok && len(val) > 0 {
			r.Url, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewBundleImportDiscard request
func NewBundleImportDiscard() *BundleImportDiscard {
	return &BundleImportDiscard{}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportDiscard) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sessionID": r.SessionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r BundleImportDiscard) GetSessionID() uint64 {
	return r.SessionID
}

// Fill processes request and fills internal variables
func (r *BundleImportDiscard) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "sessionID")
		r.SessionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
