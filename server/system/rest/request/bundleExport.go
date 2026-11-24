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
	BundleExportLink struct {
		// Select POST parameter
		//
		// What to export, as the namespace bundle export takes it, and project:<handle> for a project's live version as its package; the whole instance when empty
		Select []string

		// Depth POST parameter
		//
		// How much goes in, as the namespace bundle export takes it
		Depth string

		// Without POST parameter
		//
		// What to leave out even when referred to, as the namespace bundle export takes it
		Without []string
	}
)

// NewBundleExportLink request
func NewBundleExportLink() *BundleExportLink {
	return &BundleExportLink{}
}

// Auditable returns all auditable/loggable parameters
func (r BundleExportLink) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"select":  r.Select,
		"depth":   r.Depth,
		"without": r.Without,
	}
}

// Auditable returns all auditable/loggable parameters
func (r BundleExportLink) GetSelect() []string {
	return r.Select
}

// Auditable returns all auditable/loggable parameters
func (r BundleExportLink) GetDepth() string {
	return r.Depth
}

// Auditable returns all auditable/loggable parameters
func (r BundleExportLink) GetWithout() []string {
	return r.Without
}

// Fill processes request and fills internal variables
func (r *BundleExportLink) Fill(req *http.Request) (err error) {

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

			if val, ok := req.MultipartForm.Value["depth"]; ok && len(val) > 0 {
				r.Depth, err = val[0], nil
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

		//if val, ok := req.Form["select[]"]; ok && len(val) > 0  {
		//    r.Select, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["depth"]; ok && len(val) > 0 {
			r.Depth, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["without[]"]; ok && len(val) > 0  {
		//    r.Without, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	return err
}
