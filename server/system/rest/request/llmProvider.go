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
	LlmProviderTokenUsageTotals struct {
		// From GET parameter
		//
		// Start of the range (inclusive); defaults to 30 days before `to`
		From *time.Time

		// To GET parameter
		//
		// End of the range (exclusive); defaults to now
		To *time.Time
	}

	LlmProviderTokenUsage struct {
		// LlmProviderID PATH parameter
		//
		// LLM Provider ID
		LlmProviderID uint64 `json:",string"`

		// From GET parameter
		//
		// Start of the range (inclusive); defaults to 30 days before `to`
		From *time.Time

		// To GET parameter
		//
		// End of the range (exclusive); defaults to now
		To *time.Time

		// Bucket GET parameter
		//
		// Series granularity (day
		Bucket string
	}

	LlmProviderList struct {
		// Provider GET parameter
		//
		// Filter by provider type
		Provider string

		// Status GET parameter
		//
		// Filter by status
		Status string

		// Query GET parameter
		//
		// Search query
		Query string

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

	LlmProviderCreate struct {
		// Handle POST parameter
		//
		// Handle
		Handle string

		// Provider POST parameter
		//
		// Provider type
		Provider string

		// Status POST parameter
		//
		// Status
		Status string

		// ApiKey POST parameter
		//
		// API key
		ApiKey string

		// Meta POST parameter
		//
		// Meta
		Meta types.LLMProviderMeta

		// Config POST parameter
		//
		// Config
		Config types.LLMProviderConfig
	}

	LlmProviderRead struct {
		// LlmProviderID PATH parameter
		//
		// LLM Provider ID
		LlmProviderID uint64 `json:",string"`
	}

	LlmProviderUpdate struct {
		// LlmProviderID PATH parameter
		//
		// LLM Provider ID
		LlmProviderID uint64 `json:",string"`

		// Handle POST parameter
		//
		// Handle
		Handle string

		// Provider POST parameter
		//
		// Provider type
		Provider string

		// Status POST parameter
		//
		// Status
		Status string

		// ApiKey POST parameter
		//
		// API key
		ApiKey string

		// Meta POST parameter
		//
		// Meta
		Meta types.LLMProviderMeta

		// Config POST parameter
		//
		// Config
		Config types.LLMProviderConfig
	}

	LlmProviderDelete struct {
		// LlmProviderID PATH parameter
		//
		// LLM Provider ID
		LlmProviderID uint64 `json:",string"`
	}

	LlmProviderModels struct {
		// LlmProviderID PATH parameter
		//
		// LLM Provider ID
		LlmProviderID uint64 `json:",string"`
	}

	LlmProviderValidate struct {
		// LlmProviderID PATH parameter
		//
		// LLM Provider ID
		LlmProviderID uint64 `json:",string"`
	}
)

// NewLlmProviderTokenUsageTotals request
func NewLlmProviderTokenUsageTotals() *LlmProviderTokenUsageTotals {
	return &LlmProviderTokenUsageTotals{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsageTotals) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"from": r.From,
		"to":   r.To,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsageTotals) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsageTotals) GetTo() *time.Time {
	return r.To
}

// Fill processes request and fills internal variables
func (r *LlmProviderTokenUsageTotals) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["to"]; ok && len(val) > 0 {
			r.To, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewLlmProviderTokenUsage request
func NewLlmProviderTokenUsage() *LlmProviderTokenUsage {
	return &LlmProviderTokenUsage{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"llmProviderID": r.LlmProviderID,
		"from":          r.From,
		"to":            r.To,
		"bucket":        r.Bucket,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsage) GetLlmProviderID() uint64 {
	return r.LlmProviderID
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsage) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsage) GetTo() *time.Time {
	return r.To
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderTokenUsage) GetBucket() string {
	return r.Bucket
}

// Fill processes request and fills internal variables
func (r *LlmProviderTokenUsage) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["to"]; ok && len(val) > 0 {
			r.To, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["bucket"]; ok && len(val) > 0 {
			r.Bucket, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "llmProviderID")
		r.LlmProviderID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLlmProviderList request
func NewLlmProviderList() *LlmProviderList {
	return &LlmProviderList{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"provider":   r.Provider,
		"status":     r.Status,
		"query":      r.Query,
		"limit":      r.Limit,
		"incTotal":   r.IncTotal,
		"pageCursor": r.PageCursor,
		"sort":       r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetProvider() string {
	return r.Provider
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *LlmProviderList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["provider"]; ok && len(val) > 0 {
			r.Provider, err = val[0], nil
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
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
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

// NewLlmProviderCreate request
func NewLlmProviderCreate() *LlmProviderCreate {
	return &LlmProviderCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"handle":   r.Handle,
		"provider": r.Provider,
		"status":   r.Status,
		"apiKey":   r.ApiKey,
		"meta":     r.Meta,
		"config":   r.Config,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) GetProvider() string {
	return r.Provider
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) GetApiKey() string {
	return r.ApiKey
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) GetMeta() types.LLMProviderMeta {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderCreate) GetConfig() types.LLMProviderConfig {
	return r.Config
}

// Fill processes request and fills internal variables
func (r *LlmProviderCreate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["provider"]; ok && len(val) > 0 {
				r.Provider, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["apiKey"]; ok && len(val) > 0 {
				r.ApiKey, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta[]"]; ok {
				r.Meta, err = types.ParseLLMProviderMeta(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["meta"]; ok {
				r.Meta, err = types.ParseLLMProviderMeta(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["config[]"]; ok {
				r.Config, err = types.ParseLLMProviderConfig(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["config"]; ok {
				r.Config, err = types.ParseLLMProviderConfig(val)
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

		if val, ok := req.Form["provider"]; ok && len(val) > 0 {
			r.Provider, err = val[0], nil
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

		if val, ok := req.Form["apiKey"]; ok && len(val) > 0 {
			r.ApiKey, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta[]"]; ok {
			r.Meta, err = types.ParseLLMProviderMeta(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["meta"]; ok {
			r.Meta, err = types.ParseLLMProviderMeta(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["config[]"]; ok {
			r.Config, err = types.ParseLLMProviderConfig(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["config"]; ok {
			r.Config, err = types.ParseLLMProviderConfig(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewLlmProviderRead request
func NewLlmProviderRead() *LlmProviderRead {
	return &LlmProviderRead{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"llmProviderID": r.LlmProviderID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderRead) GetLlmProviderID() uint64 {
	return r.LlmProviderID
}

// Fill processes request and fills internal variables
func (r *LlmProviderRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "llmProviderID")
		r.LlmProviderID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLlmProviderUpdate request
func NewLlmProviderUpdate() *LlmProviderUpdate {
	return &LlmProviderUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"llmProviderID": r.LlmProviderID,
		"handle":        r.Handle,
		"provider":      r.Provider,
		"status":        r.Status,
		"apiKey":        r.ApiKey,
		"meta":          r.Meta,
		"config":        r.Config,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetLlmProviderID() uint64 {
	return r.LlmProviderID
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetProvider() string {
	return r.Provider
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetApiKey() string {
	return r.ApiKey
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetMeta() types.LLMProviderMeta {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderUpdate) GetConfig() types.LLMProviderConfig {
	return r.Config
}

// Fill processes request and fills internal variables
func (r *LlmProviderUpdate) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["provider"]; ok && len(val) > 0 {
				r.Provider, err = val[0], nil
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

			if val, ok := req.MultipartForm.Value["apiKey"]; ok && len(val) > 0 {
				r.ApiKey, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta[]"]; ok {
				r.Meta, err = types.ParseLLMProviderMeta(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["meta"]; ok {
				r.Meta, err = types.ParseLLMProviderMeta(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["config[]"]; ok {
				r.Config, err = types.ParseLLMProviderConfig(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["config"]; ok {
				r.Config, err = types.ParseLLMProviderConfig(val)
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

		if val, ok := req.Form["provider"]; ok && len(val) > 0 {
			r.Provider, err = val[0], nil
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

		if val, ok := req.Form["apiKey"]; ok && len(val) > 0 {
			r.ApiKey, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta[]"]; ok {
			r.Meta, err = types.ParseLLMProviderMeta(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["meta"]; ok {
			r.Meta, err = types.ParseLLMProviderMeta(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["config[]"]; ok {
			r.Config, err = types.ParseLLMProviderConfig(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["config"]; ok {
			r.Config, err = types.ParseLLMProviderConfig(val)
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "llmProviderID")
		r.LlmProviderID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLlmProviderDelete request
func NewLlmProviderDelete() *LlmProviderDelete {
	return &LlmProviderDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"llmProviderID": r.LlmProviderID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderDelete) GetLlmProviderID() uint64 {
	return r.LlmProviderID
}

// Fill processes request and fills internal variables
func (r *LlmProviderDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "llmProviderID")
		r.LlmProviderID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLlmProviderModels request
func NewLlmProviderModels() *LlmProviderModels {
	return &LlmProviderModels{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderModels) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"llmProviderID": r.LlmProviderID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderModels) GetLlmProviderID() uint64 {
	return r.LlmProviderID
}

// Fill processes request and fills internal variables
func (r *LlmProviderModels) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "llmProviderID")
		r.LlmProviderID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewLlmProviderValidate request
func NewLlmProviderValidate() *LlmProviderValidate {
	return &LlmProviderValidate{}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderValidate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"llmProviderID": r.LlmProviderID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r LlmProviderValidate) GetLlmProviderID() uint64 {
	return r.LlmProviderID
}

// Fill processes request and fills internal variables
func (r *LlmProviderValidate) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "llmProviderID")
		r.LlmProviderID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
