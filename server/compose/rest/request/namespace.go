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
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/go-chi/chi/v5"
	sqlxTypes "github.com/jmoiron/sqlx/types"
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
	NamespaceList struct {
		// Query GET parameter
		//
		// Search query
		Query string

		// Slug GET parameter
		//
		// Search by namespace slug
		Slug string

		// Disabled GET parameter
		//
		// Exclude (0), include (1) or return only (2) disabled namespaces; omitted, all are returned
		Disabled string

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total counter
		IncTotal bool

		// Labels GET parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string

		// Sort GET parameter
		//
		// Sort items
		Sort string
	}

	NamespaceCreate struct {
		// Name POST parameter
		//
		// Name
		Name string

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// Slug POST parameter
		//
		// Slug (url path part)
		Slug string

		// Enabled POST parameter
		//
		// Enabled
		Enabled bool

		// Meta POST parameter
		//
		// Meta data
		Meta sqlxTypes.JSONText
	}

	NamespaceRead struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`
	}

	NamespaceUpdate struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name
		Name string

		// Slug POST parameter
		//
		// Slug (url path part)
		Slug string

		// Enabled POST parameter
		//
		// Enabled
		Enabled bool

		// Meta POST parameter
		//
		// Meta data
		Meta sqlxTypes.JSONText

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// UpdatedAt POST parameter
		//
		// Last update (or creation) date
		UpdatedAt *time.Time
	}

	NamespaceDelete struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`
	}

	NamespaceUpload struct {
		// Upload POST parameter
		//
		// File to upload
		Upload *multipart.FileHeader
	}

	NamespaceClone struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`

		// Name POST parameter
		//
		// Duplicate name
		Name string

		// Slug POST parameter
		//
		// Duplicate slug
		Slug string
	}

	NamespaceExport struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`

		// Filename PATH parameter
		//
		// Output file name
		Filename string

		// Ext PATH parameter
		//
		// Output file ext
		Ext string
	}

	NamespaceExportBundle struct {
		// Select GET parameter
		//
		// What to export, each as kind:handle for a namespace, workflow, role, template or report, kind:name for an application, kind:namespace/handle for a module, page or chart
		Select []string

		// Depth GET parameter
		//
		// How much goes in: bare (a namespace without what it holds), alone, related (the default, with what the chosen resources refer to) or everything (the whole namespace; for a role, application, template or report as related)
		Depth string

		// Without GET parameter
		//
		// What to leave out even when referred to, written as select is
		Without []string
	}

	NamespaceExportPlan struct {
		// Select GET parameter
		//
		// What to export, each as kind:handle for a namespace, workflow, role, template or report, kind:name for an application, kind:namespace/handle for a module, page or chart
		Select []string

		// Depth GET parameter
		//
		// How much goes in: bare (a namespace without what it holds), alone, related (the default, with what the chosen resources refer to) or everything (the whole namespace; for a role, application, template or report as related)
		Depth string

		// Without GET parameter
		//
		// What to leave out even when referred to, written as select is
		Without []string
	}

	NamespaceImportInit struct {
		// Upload POST parameter
		//
		// File import
		Upload *multipart.FileHeader
	}

	NamespaceImportRun struct {
		// SessionID PATH parameter
		//
		// Import session
		SessionID uint64 `json:",string"`

		// Name POST parameter
		//
		// Imported namespace name
		Name string

		// Slug POST parameter
		//
		// Imported namespace slug
		Slug string

		// Update POST parameter
		//
		// Update the namespace the slug names instead of refusing it
		Update bool

		// Prune POST parameter
		//
		// Remove what the updated namespace holds that the import does not carry
		Prune bool

		// AllowUnresolved POST parameter
		//
		// Import references this instance does not hold as they are
		AllowUnresolved bool
	}

	NamespaceImportCheck struct {
		// SessionID PATH parameter
		//
		// Import session
		SessionID uint64 `json:",string"`

		// Name POST parameter
		//
		// Imported namespace name
		Name string

		// Slug POST parameter
		//
		// Imported namespace slug
		Slug string
	}

	NamespaceTriggerScript struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`

		// Script POST parameter
		//
		// Script to execute
		Script string

		// Args POST parameter
		//
		// Arguments to pass to the script
		Args map[string]interface{}
	}

	NamespaceListTranslations struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`
	}

	NamespaceUpdateTranslations struct {
		// NamespaceID PATH parameter
		//
		// ID
		NamespaceID uint64 `json:",string"`

		// Translations POST parameter
		//
		// Resource translation to upsert
		Translations locale.ResourceTranslationSet
	}
)

// NewNamespaceList request
func NewNamespaceList() *NamespaceList {
	return &NamespaceList{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"query":      r.Query,
		"slug":       r.Slug,
		"disabled":   r.Disabled,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"labels":     r.Labels,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetSlug() string {
	return r.Slug
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetDisabled() string {
	return r.Disabled
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *NamespaceList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["slug"]; ok && len(val) > 0 {
			r.Slug, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["disabled"]; ok && len(val) > 0 {
			r.Disabled, err = val[0], nil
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
		if val, ok := tmp["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := tmp["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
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

	return err
}

// NewNamespaceCreate request
func NewNamespaceCreate() *NamespaceCreate {
	return &NamespaceCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"name":    r.Name,
		"labels":  r.Labels,
		"slug":    r.Slug,
		"enabled": r.Enabled,
		"meta":    r.Meta,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceCreate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceCreate) GetSlug() string {
	return r.Slug
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceCreate) GetEnabled() bool {
	return r.Enabled
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceCreate) GetMeta() sqlxTypes.JSONText {
	return r.Meta
}

// Fill processes request and fills internal variables
func (r *NamespaceCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["slug"]; ok && len(val) > 0 {
				r.Slug, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["enabled"]; ok && len(val) > 0 {
				r.Enabled, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta"]; ok && len(val) > 0 {
				r.Meta, err = payload.ParseJSONTextWithErr(val[0])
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

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["slug"]; ok && len(val) > 0 {
			r.Slug, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["enabled"]; ok && len(val) > 0 {
			r.Enabled, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta"]; ok && len(val) > 0 {
			r.Meta, err = payload.ParseJSONTextWithErr(val[0])
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewNamespaceRead request
func NewNamespaceRead() *NamespaceRead {
	return &NamespaceRead{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceRead) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Fill processes request and fills internal variables
func (r *NamespaceRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceUpdate request
func NewNamespaceUpdate() *NamespaceUpdate {
	return &NamespaceUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
		"name":        r.Name,
		"slug":        r.Slug,
		"enabled":     r.Enabled,
		"meta":        r.Meta,
		"labels":      r.Labels,
		"updatedAt":   r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetSlug() string {
	return r.Slug
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetEnabled() bool {
	return r.Enabled
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetMeta() sqlxTypes.JSONText {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *NamespaceUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["slug"]; ok && len(val) > 0 {
				r.Slug, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["enabled"]; ok && len(val) > 0 {
				r.Enabled, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta"]; ok && len(val) > 0 {
				r.Meta, err = payload.ParseJSONTextWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = label.ParseStrings(val)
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

		if val, ok := req.Form["slug"]; ok && len(val) > 0 {
			r.Slug, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["enabled"]; ok && len(val) > 0 {
			r.Enabled, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta"]; ok && len(val) > 0 {
			r.Meta, err = payload.ParseJSONTextWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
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

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceDelete request
func NewNamespaceDelete() *NamespaceDelete {
	return &NamespaceDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceDelete) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Fill processes request and fills internal variables
func (r *NamespaceDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceUpload request
func NewNamespaceUpload() *NamespaceUpload {
	return &NamespaceUpload{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpload) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"upload": r.Upload,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpload) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Fill processes request and fills internal variables
func (r *NamespaceUpload) Fill(req *http.Request) (err error) {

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

// NewNamespaceClone request
func NewNamespaceClone() *NamespaceClone {
	return &NamespaceClone{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceClone) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
		"name":        r.Name,
		"slug":        r.Slug,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceClone) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceClone) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceClone) GetSlug() string {
	return r.Slug
}

// Fill processes request and fills internal variables
func (r *NamespaceClone) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["slug"]; ok && len(val) > 0 {
				r.Slug, err = val[0], nil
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

		if val, ok := req.Form["slug"]; ok && len(val) > 0 {
			r.Slug, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceExport request
func NewNamespaceExport() *NamespaceExport {
	return &NamespaceExport{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExport) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
		"filename":    r.Filename,
		"ext":         r.Ext,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExport) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExport) GetFilename() string {
	return r.Filename
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExport) GetExt() string {
	return r.Ext
}

// Fill processes request and fills internal variables
func (r *NamespaceExport) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "filename")
		r.Filename, err = val, nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "ext")
		r.Ext, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceExportBundle request
func NewNamespaceExportBundle() *NamespaceExportBundle {
	return &NamespaceExportBundle{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportBundle) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"select":  r.Select,
		"depth":   r.Depth,
		"without": r.Without,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportBundle) GetSelect() []string {
	return r.Select
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportBundle) GetDepth() string {
	return r.Depth
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportBundle) GetWithout() []string {
	return r.Without
}

// Fill processes request and fills internal variables
func (r *NamespaceExportBundle) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["select[]"]; ok {
			r.Select, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["select"]; ok {
			r.Select, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["depth"]; ok && len(val) > 0 {
			r.Depth, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["without[]"]; ok {
			r.Without, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["without"]; ok {
			r.Without, err = val, nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewNamespaceExportPlan request
func NewNamespaceExportPlan() *NamespaceExportPlan {
	return &NamespaceExportPlan{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportPlan) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"select":  r.Select,
		"depth":   r.Depth,
		"without": r.Without,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportPlan) GetSelect() []string {
	return r.Select
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportPlan) GetDepth() string {
	return r.Depth
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceExportPlan) GetWithout() []string {
	return r.Without
}

// Fill processes request and fills internal variables
func (r *NamespaceExportPlan) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["select[]"]; ok {
			r.Select, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["select"]; ok {
			r.Select, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["depth"]; ok && len(val) > 0 {
			r.Depth, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["without[]"]; ok {
			r.Without, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["without"]; ok {
			r.Without, err = val, nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewNamespaceImportInit request
func NewNamespaceImportInit() *NamespaceImportInit {
	return &NamespaceImportInit{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportInit) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"upload": r.Upload,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportInit) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Fill processes request and fills internal variables
func (r *NamespaceImportInit) Fill(req *http.Request) (err error) {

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

// NewNamespaceImportRun request
func NewNamespaceImportRun() *NamespaceImportRun {
	return &NamespaceImportRun{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sessionID":       r.SessionID,
		"name":            r.Name,
		"slug":            r.Slug,
		"update":          r.Update,
		"prune":           r.Prune,
		"allowUnresolved": r.AllowUnresolved,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) GetSessionID() uint64 {
	return r.SessionID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) GetSlug() string {
	return r.Slug
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) GetUpdate() bool {
	return r.Update
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) GetPrune() bool {
	return r.Prune
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportRun) GetAllowUnresolved() bool {
	return r.AllowUnresolved
}

// Fill processes request and fills internal variables
func (r *NamespaceImportRun) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["slug"]; ok && len(val) > 0 {
				r.Slug, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["update"]; ok && len(val) > 0 {
				r.Update, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["slug"]; ok && len(val) > 0 {
			r.Slug, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["update"]; ok && len(val) > 0 {
			r.Update, err = payload.ParseBool(val[0]), nil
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

// NewNamespaceImportCheck request
func NewNamespaceImportCheck() *NamespaceImportCheck {
	return &NamespaceImportCheck{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportCheck) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"sessionID": r.SessionID,
		"name":      r.Name,
		"slug":      r.Slug,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportCheck) GetSessionID() uint64 {
	return r.SessionID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportCheck) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceImportCheck) GetSlug() string {
	return r.Slug
}

// Fill processes request and fills internal variables
func (r *NamespaceImportCheck) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["slug"]; ok && len(val) > 0 {
				r.Slug, err = val[0], nil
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

		if val, ok := req.Form["slug"]; ok && len(val) > 0 {
			r.Slug, err = val[0], nil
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

// NewNamespaceTriggerScript request
func NewNamespaceTriggerScript() *NamespaceTriggerScript {
	return &NamespaceTriggerScript{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceTriggerScript) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
		"script":      r.Script,
		"args":        r.Args,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceTriggerScript) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceTriggerScript) GetScript() string {
	return r.Script
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceTriggerScript) GetArgs() map[string]interface{} {
	return r.Args
}

// Fill processes request and fills internal variables
func (r *NamespaceTriggerScript) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["script"]; ok && len(val) > 0 {
				r.Script, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["args[]"]; ok {
				r.Args, err = parseMapStringInterface(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["args"]; ok {
				r.Args, err = parseMapStringInterface(val)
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

		if val, ok := req.Form["script"]; ok && len(val) > 0 {
			r.Script, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["args[]"]; ok {
			r.Args, err = parseMapStringInterface(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["args"]; ok {
			r.Args, err = parseMapStringInterface(val)
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceListTranslations request
func NewNamespaceListTranslations() *NamespaceListTranslations {
	return &NamespaceListTranslations{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceListTranslations) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceListTranslations) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Fill processes request and fills internal variables
func (r *NamespaceListTranslations) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewNamespaceUpdateTranslations request
func NewNamespaceUpdateTranslations() *NamespaceUpdateTranslations {
	return &NamespaceUpdateTranslations{}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdateTranslations) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID":  r.NamespaceID,
		"translations": r.Translations,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdateTranslations) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NamespaceUpdateTranslations) GetTranslations() locale.ResourceTranslationSet {
	return r.Translations
}

// Fill processes request and fills internal variables
func (r *NamespaceUpdateTranslations) Fill(req *http.Request) (err error) {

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

		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		//if val, ok := req.Form["translations[]"]; ok && len(val) > 0  {
		//    r.Translations, err = locale.ResourceTranslationSet(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "namespaceID")
		r.NamespaceID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
