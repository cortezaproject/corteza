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
	ConfiguredConnectionList struct {
		// ConnectionID GET parameter
		//
		// Filter by connection ID
		ConnectionID uint64 `json:",string"`

		// ProjectID GET parameter
		//
		// Filter by project ID
		ProjectID uint64 `json:",string"`

		// Status GET parameter
		//
		// Filter by status
		Status []string

		// Query GET parameter
		//
		// Search query
		Query string

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted connections
		Deleted uint

		// Labels GET parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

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

	ConfiguredConnectionRead struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`
	}

	ConfiguredConnectionDelete struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`
	}

	ConfiguredConnectionEnable struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`
	}

	ConfiguredConnectionCheck struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`
	}

	ConfiguredConnectionRefreshDiscovery struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`
	}

	ConfiguredConnectionSheetColumns struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`

		// SpreadsheetId GET parameter
		//
		// Spreadsheet ID
		SpreadsheetId string

		// Tab GET parameter
		//
		// Sheet tab name
		Tab string
	}

	ConfiguredConnectionSheetTabs struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`

		// SpreadsheetId GET parameter
		//
		// Spreadsheet ID
		SpreadsheetId string
	}

	ConfiguredConnectionCalendarEvents struct {
		// ConnectionID PATH parameter
		//
		// Connection ID
		ConnectionID uint64 `json:",string"`

		// CalendarId GET parameter
		//
		// Calendar ID
		CalendarId string
	}
)

// NewConfiguredConnectionList request
func NewConfiguredConnectionList() *ConfiguredConnectionList {
	return &ConfiguredConnectionList{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
		"projectID":    r.ProjectID,
		"status":       r.Status,
		"query":        r.Query,
		"deleted":      r.Deleted,
		"labels":       r.Labels,
		"limit":        r.Limit,
		"incTotal":     r.IncTotal,
		"pageCursor":   r.PageCursor,
		"sort":         r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["connectionID"]; ok && len(val) > 0 {
			r.ConnectionID, err = payload.ParseUint64(val[0]), nil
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

// NewConfiguredConnectionRead request
func NewConfiguredConnectionRead() *ConfiguredConnectionRead {
	return &ConfiguredConnectionRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionRead) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionDelete request
func NewConfiguredConnectionDelete() *ConfiguredConnectionDelete {
	return &ConfiguredConnectionDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionDelete) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionEnable request
func NewConfiguredConnectionEnable() *ConfiguredConnectionEnable {
	return &ConfiguredConnectionEnable{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionEnable) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionEnable) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionEnable) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionCheck request
func NewConfiguredConnectionCheck() *ConfiguredConnectionCheck {
	return &ConfiguredConnectionCheck{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionCheck) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionCheck) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionCheck) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionRefreshDiscovery request
func NewConfiguredConnectionRefreshDiscovery() *ConfiguredConnectionRefreshDiscovery {
	return &ConfiguredConnectionRefreshDiscovery{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionRefreshDiscovery) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionRefreshDiscovery) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionRefreshDiscovery) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionSheetColumns request
func NewConfiguredConnectionSheetColumns() *ConfiguredConnectionSheetColumns {
	return &ConfiguredConnectionSheetColumns{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetColumns) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID":  r.ConnectionID,
		"spreadsheetId": r.SpreadsheetId,
		"tab":           r.Tab,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetColumns) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetColumns) GetSpreadsheetId() string {
	return r.SpreadsheetId
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetColumns) GetTab() string {
	return r.Tab
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionSheetColumns) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["spreadsheetId"]; ok && len(val) > 0 {
			r.SpreadsheetId, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["tab"]; ok && len(val) > 0 {
			r.Tab, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionSheetTabs request
func NewConfiguredConnectionSheetTabs() *ConfiguredConnectionSheetTabs {
	return &ConfiguredConnectionSheetTabs{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetTabs) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID":  r.ConnectionID,
		"spreadsheetId": r.SpreadsheetId,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetTabs) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionSheetTabs) GetSpreadsheetId() string {
	return r.SpreadsheetId
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionSheetTabs) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["spreadsheetId"]; ok && len(val) > 0 {
			r.SpreadsheetId, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewConfiguredConnectionCalendarEvents request
func NewConfiguredConnectionCalendarEvents() *ConfiguredConnectionCalendarEvents {
	return &ConfiguredConnectionCalendarEvents{}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionCalendarEvents) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"connectionID": r.ConnectionID,
		"calendarId":   r.CalendarId,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionCalendarEvents) GetConnectionID() uint64 {
	return r.ConnectionID
}

// Auditable returns all auditable/loggable parameters
func (r ConfiguredConnectionCalendarEvents) GetCalendarId() string {
	return r.CalendarId
}

// Fill processes request and fills internal variables
func (r *ConfiguredConnectionCalendarEvents) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["calendarId"]; ok && len(val) > 0 {
			r.CalendarId, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "connectionID")
		r.ConnectionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
