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
	ApplicationList struct {
		// Name GET parameter
		//
		// Application name
		Name string

		// Query GET parameter
		//
		// Filter applications
		Query string

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted roles
		Deleted uint

		// ProjectID GET parameter
		//
		// Only the applications of this project version
		ProjectID uint64 `json:",string"`

		// Labels GET parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// Flags GET parameter
		//
		// Flags
		Flags []string

		// IncFlags GET parameter
		//
		// Calculated (0, default), global (1) or return only (2) own flags
		IncFlags uint

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total counter
		IncTotal bool

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string

		// Sort GET parameter
		//
		// Sort items
		Sort string
	}

	ApplicationCreate struct {
		// Name POST parameter
		//
		// Application name
		Name string

		// Enabled POST parameter
		//
		// Enabled
		Enabled bool

		// Weight POST parameter
		//
		// Weight for sorting
		Weight int

		// Meta POST parameter
		//
		// Application meta data
		Meta sqlxTypes.JSONText

		// Unify POST parameter
		//
		// Unify properties
		Unify sqlxTypes.JSONText

		// Config POST parameter
		//
		// Arbitrary JSON holding application configuration
		Config sqlxTypes.JSONText

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// ProjectID POST parameter
		//
		// Project version the custom application belongs to; only a draft takes one
		ProjectID uint64 `json:",string"`
	}

	ApplicationUpdate struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// Name POST parameter
		//
		// Email
		Name string

		// Enabled POST parameter
		//
		// Enabled
		Enabled bool

		// Weight POST parameter
		//
		// Weight for sorting
		Weight int

		// Meta POST parameter
		//
		// Application meta data
		Meta sqlxTypes.JSONText

		// Unify POST parameter
		//
		// Unify properties
		Unify sqlxTypes.JSONText

		// Config POST parameter
		//
		// Arbitrary JSON holding application configuration
		Config sqlxTypes.JSONText

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// UpdatedAt POST parameter
		//
		// Last update (or creation) date
		UpdatedAt *time.Time
	}

	ApplicationSourceRead struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`
	}

	ApplicationSourceSet struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// Source POST parameter
		//
		// The whole HTML document
		Source string

		// Namespace POST parameter
		//
		// Namespace the app may read through the bridge
		Namespace string

		// Modules POST parameter
		//
		// Module handles the app may read through the bridge
		Modules []string

		// Writes POST parameter
		//
		// Declared module handles the app may also create and change records in
		Writes []string

		// Deletes POST parameter
		//
		// Declared module handles the app may also delete records from
		Deletes []string

		// Origins POST parameter
		//
		// Exact https origins the app may load scripts, styles, fonts and images from, besides cdnjs
		Origins []string

		// Automations POST parameter
		//
		// Handles of the workflows and TAQs the app may run
		Automations []string

		// Chatbots POST parameter
		//
		// Handles of the chatbots the app may open
		Chatbots []string

		// AskWrites POST parameter
		//
		// When the viewer is asked before the app changes records — once (per open page, the default), always (every call) or never
		AskWrites string

		// AskDeletes POST parameter
		//
		// When the viewer is asked before the app deletes records — once, always or never
		AskDeletes string

		// AskAutomations POST parameter
		//
		// When the viewer is asked before the app runs automations — once, always or never
		AskAutomations string

		// Links POST parameter
		//
		// Whether links in the app can be clicked — off (the default) leaves every link doing nothing
		Links bool

		// AskLinks POST parameter
		//
		// Whether the viewer is warned before a link in the app opens another site — always (the default) or never
		AskLinks string

		// Fullscreen POST parameter
		//
		// Whether the app opens without the topbar, over the whole window — off (the default) keeps the topbar
		Fullscreen bool
	}

	ApplicationBridge struct {
		// Op POST parameter
		//
		// The bridge operation
		Op string

		// Args POST parameter
		//
		// The operation's arguments
		Args json.RawMessage

		// Meta POST parameter
		//
		// What the page declares, resolved to IDs
		Meta json.RawMessage

		// Where POST parameter
		//
		// The record the page is shown on, as {moduleID, recordID}; an automation it runs gets it as its record input
		Where json.RawMessage
	}

	ApplicationPublicRead struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`
	}

	ApplicationPublicCheck struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// RunAs GET parameter
		//
		// Check this user instead of the stored one; one the caller may impersonate
		RunAs uint64 `json:",string"`
	}

	ApplicationPublicSet struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// Enabled POST parameter
		//
		// Whether anyone with the link may open the application
		Enabled bool

		// RunAs POST parameter
		//
		// User every visitor runs as; one the caller may impersonate
		RunAs uint64 `json:",string"`

		// CallsPerMinute POST parameter
		//
		// Calls one visitor address may make a minute (default 30)
		CallsPerMinute int

		// WritesPerMinute POST parameter
		//
		// Of those, calls that change data (default 10)
		WritesPerMinute int

		// Regenerate POST parameter
		//
		// Replace the link's key, so every link given out before stops working
		Regenerate bool
	}

	ApplicationLink struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// ProjectID POST parameter
		//
		// Draft project version the application joins
		ProjectID uint64 `json:",string"`
	}

	ApplicationUnlink struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`
	}

	ApplicationUpload struct {
		// Upload POST parameter
		//
		// File to upload
		Upload *multipart.FileHeader
	}

	ApplicationFlagCreate struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// Flag PATH parameter
		//
		// Flag
		Flag string

		// OwnedBy PATH parameter
		//
		// Owner; 0 = everyone
		OwnedBy uint64 `json:",string"`
	}

	ApplicationFlagDelete struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// Flag PATH parameter
		//
		// Flag
		Flag string

		// OwnedBy PATH parameter
		//
		// Owner; 0 = everyone
		OwnedBy uint64 `json:",string"`
	}

	ApplicationRead struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`

		// IncFlags GET parameter
		//
		// Calculated (0, default), global (1) or return only (2) own flags
		IncFlags uint
	}

	ApplicationDelete struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`
	}

	ApplicationUndelete struct {
		// ApplicationID PATH parameter
		//
		// Application ID
		ApplicationID uint64 `json:",string"`
	}

	ApplicationTriggerScript struct {
		// ApplicationID PATH parameter
		//
		// ID
		ApplicationID uint64 `json:",string"`

		// Script POST parameter
		//
		// Script to execute
		Script string

		// Args POST parameter
		//
		// Arguments to pass to the script
		Args map[string]interface{}
	}

	ApplicationReorder struct {
		// ApplicationIDs POST parameter
		//
		// Application order
		ApplicationIDs []string
	}
)

// NewApplicationList request
func NewApplicationList() *ApplicationList {
	return &ApplicationList{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"name":       r.Name,
		"query":      r.Query,
		"deleted":    r.Deleted,
		"projectID":  r.ProjectID,
		"labels":     r.Labels,
		"flags":      r.Flags,
		"incFlags":   r.IncFlags,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetFlags() []string {
	return r.Flags
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetIncFlags() uint {
	return r.IncFlags
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ApplicationList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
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
		if val, ok := tmp["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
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
		if val, ok := tmp["flags[]"]; ok {
			r.Flags, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["flags"]; ok {
			r.Flags, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incFlags"]; ok && len(val) > 0 {
			r.IncFlags, err = payload.ParseUint(val[0]), nil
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

	return err
}

// NewApplicationCreate request
func NewApplicationCreate() *ApplicationCreate {
	return &ApplicationCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"name":      r.Name,
		"enabled":   r.Enabled,
		"weight":    r.Weight,
		"meta":      r.Meta,
		"unify":     r.Unify,
		"config":    r.Config,
		"labels":    r.Labels,
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetEnabled() bool {
	return r.Enabled
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetWeight() int {
	return r.Weight
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetMeta() sqlxTypes.JSONText {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetUnify() sqlxTypes.JSONText {
	return r.Unify
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetConfig() sqlxTypes.JSONText {
	return r.Config
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationCreate) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ApplicationCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["enabled"]; ok && len(val) > 0 {
				r.Enabled, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["weight"]; ok && len(val) > 0 {
				r.Weight, err = payload.ParseInt(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["unify"]; ok && len(val) > 0 {
				r.Unify, err = payload.ParseJSONTextWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["config"]; ok && len(val) > 0 {
				r.Config, err = payload.ParseJSONTextWithErr(val[0])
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

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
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

		if val, ok := req.Form["enabled"]; ok && len(val) > 0 {
			r.Enabled, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["weight"]; ok && len(val) > 0 {
			r.Weight, err = payload.ParseInt(val[0]), nil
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

		if val, ok := req.Form["unify"]; ok && len(val) > 0 {
			r.Unify, err = payload.ParseJSONTextWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["config"]; ok && len(val) > 0 {
			r.Config, err = payload.ParseJSONTextWithErr(val[0])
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

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewApplicationUpdate request
func NewApplicationUpdate() *ApplicationUpdate {
	return &ApplicationUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"name":          r.Name,
		"enabled":       r.Enabled,
		"weight":        r.Weight,
		"meta":          r.Meta,
		"unify":         r.Unify,
		"config":        r.Config,
		"labels":        r.Labels,
		"updatedAt":     r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetEnabled() bool {
	return r.Enabled
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetWeight() int {
	return r.Weight
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetMeta() sqlxTypes.JSONText {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetUnify() sqlxTypes.JSONText {
	return r.Unify
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetConfig() sqlxTypes.JSONText {
	return r.Config
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ApplicationUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["enabled"]; ok && len(val) > 0 {
				r.Enabled, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["weight"]; ok && len(val) > 0 {
				r.Weight, err = payload.ParseInt(val[0]), nil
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

			if val, ok := req.MultipartForm.Value["unify"]; ok && len(val) > 0 {
				r.Unify, err = payload.ParseJSONTextWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["config"]; ok && len(val) > 0 {
				r.Config, err = payload.ParseJSONTextWithErr(val[0])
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

		if val, ok := req.Form["enabled"]; ok && len(val) > 0 {
			r.Enabled, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["weight"]; ok && len(val) > 0 {
			r.Weight, err = payload.ParseInt(val[0]), nil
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

		if val, ok := req.Form["unify"]; ok && len(val) > 0 {
			r.Unify, err = payload.ParseJSONTextWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["config"]; ok && len(val) > 0 {
			r.Config, err = payload.ParseJSONTextWithErr(val[0])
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

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationSourceRead request
func NewApplicationSourceRead() *ApplicationSourceRead {
	return &ApplicationSourceRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceRead) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Fill processes request and fills internal variables
func (r *ApplicationSourceRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationSourceSet request
func NewApplicationSourceSet() *ApplicationSourceSet {
	return &ApplicationSourceSet{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID":  r.ApplicationID,
		"source":         r.Source,
		"namespace":      r.Namespace,
		"modules":        r.Modules,
		"writes":         r.Writes,
		"deletes":        r.Deletes,
		"origins":        r.Origins,
		"automations":    r.Automations,
		"chatbots":       r.Chatbots,
		"askWrites":      r.AskWrites,
		"askDeletes":     r.AskDeletes,
		"askAutomations": r.AskAutomations,
		"links":          r.Links,
		"askLinks":       r.AskLinks,
		"fullscreen":     r.Fullscreen,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetSource() string {
	return r.Source
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetNamespace() string {
	return r.Namespace
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetModules() []string {
	return r.Modules
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetWrites() []string {
	return r.Writes
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetDeletes() []string {
	return r.Deletes
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetOrigins() []string {
	return r.Origins
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetAutomations() []string {
	return r.Automations
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetChatbots() []string {
	return r.Chatbots
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetAskWrites() string {
	return r.AskWrites
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetAskDeletes() string {
	return r.AskDeletes
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetAskAutomations() string {
	return r.AskAutomations
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetLinks() bool {
	return r.Links
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetAskLinks() string {
	return r.AskLinks
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationSourceSet) GetFullscreen() bool {
	return r.Fullscreen
}

// Fill processes request and fills internal variables
func (r *ApplicationSourceSet) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["source"]; ok && len(val) > 0 {
				r.Source, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["namespace"]; ok && len(val) > 0 {
				r.Namespace, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["askWrites"]; ok && len(val) > 0 {
				r.AskWrites, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["askDeletes"]; ok && len(val) > 0 {
				r.AskDeletes, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["askAutomations"]; ok && len(val) > 0 {
				r.AskAutomations, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["links"]; ok && len(val) > 0 {
				r.Links, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["askLinks"]; ok && len(val) > 0 {
				r.AskLinks, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["fullscreen"]; ok && len(val) > 0 {
				r.Fullscreen, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["source"]; ok && len(val) > 0 {
			r.Source, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["namespace"]; ok && len(val) > 0 {
			r.Namespace, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["modules[]"]; ok && len(val) > 0  {
		//    r.Modules, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["writes[]"]; ok && len(val) > 0  {
		//    r.Writes, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["deletes[]"]; ok && len(val) > 0  {
		//    r.Deletes, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["origins[]"]; ok && len(val) > 0  {
		//    r.Origins, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["automations[]"]; ok && len(val) > 0  {
		//    r.Automations, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["chatbots[]"]; ok && len(val) > 0  {
		//    r.Chatbots, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["askWrites"]; ok && len(val) > 0 {
			r.AskWrites, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["askDeletes"]; ok && len(val) > 0 {
			r.AskDeletes, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["askAutomations"]; ok && len(val) > 0 {
			r.AskAutomations, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["links"]; ok && len(val) > 0 {
			r.Links, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["askLinks"]; ok && len(val) > 0 {
			r.AskLinks, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["fullscreen"]; ok && len(val) > 0 {
			r.Fullscreen, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationBridge request
func NewApplicationBridge() *ApplicationBridge {
	return &ApplicationBridge{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationBridge) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"op":    r.Op,
		"args":  r.Args,
		"meta":  r.Meta,
		"where": r.Where,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationBridge) GetOp() string {
	return r.Op
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationBridge) GetArgs() json.RawMessage {
	return r.Args
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationBridge) GetMeta() json.RawMessage {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationBridge) GetWhere() json.RawMessage {
	return r.Where
}

// Fill processes request and fills internal variables
func (r *ApplicationBridge) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["op"]; ok && len(val) > 0 {
				r.Op, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["args"]; ok && len(val) > 0 {
				r.Args, err = json.RawMessage(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta"]; ok && len(val) > 0 {
				r.Meta, err = json.RawMessage(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["where"]; ok && len(val) > 0 {
				r.Where, err = json.RawMessage(val[0]), nil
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

		if val, ok := req.Form["op"]; ok && len(val) > 0 {
			r.Op, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["args"]; ok && len(val) > 0 {
			r.Args, err = json.RawMessage(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta"]; ok && len(val) > 0 {
			r.Meta, err = json.RawMessage(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["where"]; ok && len(val) > 0 {
			r.Where, err = json.RawMessage(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewApplicationPublicRead request
func NewApplicationPublicRead() *ApplicationPublicRead {
	return &ApplicationPublicRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicRead) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Fill processes request and fills internal variables
func (r *ApplicationPublicRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationPublicCheck request
func NewApplicationPublicCheck() *ApplicationPublicCheck {
	return &ApplicationPublicCheck{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicCheck) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"runAs":         r.RunAs,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicCheck) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicCheck) GetRunAs() uint64 {
	return r.RunAs
}

// Fill processes request and fills internal variables
func (r *ApplicationPublicCheck) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["runAs"]; ok && len(val) > 0 {
			r.RunAs, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationPublicSet request
func NewApplicationPublicSet() *ApplicationPublicSet {
	return &ApplicationPublicSet{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID":   r.ApplicationID,
		"enabled":         r.Enabled,
		"runAs":           r.RunAs,
		"callsPerMinute":  r.CallsPerMinute,
		"writesPerMinute": r.WritesPerMinute,
		"regenerate":      r.Regenerate,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) GetEnabled() bool {
	return r.Enabled
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) GetRunAs() uint64 {
	return r.RunAs
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) GetCallsPerMinute() int {
	return r.CallsPerMinute
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) GetWritesPerMinute() int {
	return r.WritesPerMinute
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationPublicSet) GetRegenerate() bool {
	return r.Regenerate
}

// Fill processes request and fills internal variables
func (r *ApplicationPublicSet) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["enabled"]; ok && len(val) > 0 {
				r.Enabled, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["runAs"]; ok && len(val) > 0 {
				r.RunAs, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["callsPerMinute"]; ok && len(val) > 0 {
				r.CallsPerMinute, err = payload.ParseInt(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["writesPerMinute"]; ok && len(val) > 0 {
				r.WritesPerMinute, err = payload.ParseInt(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["regenerate"]; ok && len(val) > 0 {
				r.Regenerate, err = payload.ParseBool(val[0]), nil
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

		if val, ok := req.Form["enabled"]; ok && len(val) > 0 {
			r.Enabled, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["runAs"]; ok && len(val) > 0 {
			r.RunAs, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["callsPerMinute"]; ok && len(val) > 0 {
			r.CallsPerMinute, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["writesPerMinute"]; ok && len(val) > 0 {
			r.WritesPerMinute, err = payload.ParseInt(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["regenerate"]; ok && len(val) > 0 {
			r.Regenerate, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationLink request
func NewApplicationLink() *ApplicationLink {
	return &ApplicationLink{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationLink) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"projectID":     r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationLink) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationLink) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ApplicationLink) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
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

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationUnlink request
func NewApplicationUnlink() *ApplicationUnlink {
	return &ApplicationUnlink{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUnlink) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUnlink) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Fill processes request and fills internal variables
func (r *ApplicationUnlink) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationUpload request
func NewApplicationUpload() *ApplicationUpload {
	return &ApplicationUpload{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpload) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"upload": r.Upload,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUpload) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Fill processes request and fills internal variables
func (r *ApplicationUpload) Fill(req *http.Request) (err error) {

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

// NewApplicationFlagCreate request
func NewApplicationFlagCreate() *ApplicationFlagCreate {
	return &ApplicationFlagCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"flag":          r.Flag,
		"ownedBy":       r.OwnedBy,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagCreate) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagCreate) GetFlag() string {
	return r.Flag
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagCreate) GetOwnedBy() uint64 {
	return r.OwnedBy
}

// Fill processes request and fills internal variables
func (r *ApplicationFlagCreate) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "flag")
		r.Flag, err = val, nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "ownedBy")
		r.OwnedBy, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationFlagDelete request
func NewApplicationFlagDelete() *ApplicationFlagDelete {
	return &ApplicationFlagDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"flag":          r.Flag,
		"ownedBy":       r.OwnedBy,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagDelete) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagDelete) GetFlag() string {
	return r.Flag
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationFlagDelete) GetOwnedBy() uint64 {
	return r.OwnedBy
}

// Fill processes request and fills internal variables
func (r *ApplicationFlagDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "flag")
		r.Flag, err = val, nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "ownedBy")
		r.OwnedBy, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationRead request
func NewApplicationRead() *ApplicationRead {
	return &ApplicationRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"incFlags":      r.IncFlags,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationRead) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationRead) GetIncFlags() uint {
	return r.IncFlags
}

// Fill processes request and fills internal variables
func (r *ApplicationRead) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["incFlags"]; ok && len(val) > 0 {
			r.IncFlags, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationDelete request
func NewApplicationDelete() *ApplicationDelete {
	return &ApplicationDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationDelete) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Fill processes request and fills internal variables
func (r *ApplicationDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationUndelete request
func NewApplicationUndelete() *ApplicationUndelete {
	return &ApplicationUndelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUndelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationUndelete) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Fill processes request and fills internal variables
func (r *ApplicationUndelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationTriggerScript request
func NewApplicationTriggerScript() *ApplicationTriggerScript {
	return &ApplicationTriggerScript{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationTriggerScript) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationID": r.ApplicationID,
		"script":        r.Script,
		"args":          r.Args,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationTriggerScript) GetApplicationID() uint64 {
	return r.ApplicationID
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationTriggerScript) GetScript() string {
	return r.Script
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationTriggerScript) GetArgs() map[string]interface{} {
	return r.Args
}

// Fill processes request and fills internal variables
func (r *ApplicationTriggerScript) Fill(req *http.Request) (err error) {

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

		val = chi.URLParam(req, "applicationID")
		r.ApplicationID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewApplicationReorder request
func NewApplicationReorder() *ApplicationReorder {
	return &ApplicationReorder{}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationReorder) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"applicationIDs": r.ApplicationIDs,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ApplicationReorder) GetApplicationIDs() []string {
	return r.ApplicationIDs
}

// Fill processes request and fills internal variables
func (r *ApplicationReorder) Fill(req *http.Request) (err error) {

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

		//if val, ok := req.Form["applicationIDs[]"]; ok && len(val) > 0  {
		//    r.ApplicationIDs, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	return err
}
