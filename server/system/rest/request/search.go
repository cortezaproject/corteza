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
	SearchList struct {
		// Query GET parameter
		//
		// Text to match names against; empty finds nothing
		Query string

		// Kinds GET parameter
		//
		// Kinds to search (application, project, namespace, module, page, chart, workflow, taq, agent, chatbot, user, role, policy, request, aiSystem); empty searches all of them
		Kinds []string

		// Limit GET parameter
		//
		// Most results per kind; defaults to 8, at most 50
		Limit uint
	}
)

// NewSearchList request
func NewSearchList() *SearchList {
	return &SearchList{}
}

// Auditable returns all auditable/loggable parameters
func (r SearchList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"query": r.Query,
		"kinds": r.Kinds,
		"limit": r.Limit,
	}
}

// Auditable returns all auditable/loggable parameters
func (r SearchList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r SearchList) GetKinds() []string {
	return r.Kinds
}

// Auditable returns all auditable/loggable parameters
func (r SearchList) GetLimit() uint {
	return r.Limit
}

// Fill processes request and fills internal variables
func (r *SearchList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["kinds[]"]; ok {
			r.Kinds, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["kinds"]; ok {
			r.Kinds, err = val, nil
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
	}

	return err
}
