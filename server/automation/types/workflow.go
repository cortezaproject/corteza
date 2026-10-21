package types

import (
	"fmt"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/spf13/cast"
)

type (
	WorkflowFilter struct {
		WorkflowID []string `json:"workflowID"`
		ProjectID  uint64   `json:"projectID,string,omitempty"`

		Handle string `json:"handle"`

		Query string `json:"query"`

		Deleted  filter.State `json:"deleted"`
		Disabled filter.State `json:"disabled"`

		// include sub-workflows
		SubWorkflow filter.State `json:"subWorkflow"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Workflow) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}

	// WorkflowIODef declares a single named input or output field of a workflow
	WorkflowIODef struct {
		Name     string   `json:"name"`
		Label    string   `json:"label,omitempty"`
		Types    []string `json:"types,omitempty"`
		Required bool     `json:"required,omitempty"`
	}
)

// CheckDeferred returns true if any of the steps is deferred.
//
// Workflow is considered deferred when delay or prompt step types are used.
// Deferred workflows cannot short-circuit triggers or prevent creation/update on before triggers
//
// @todo add flag on workflow to explicitly mark workflow as deferred even when there are no delay or prompt steps
func (r Workflow) CheckDeferred() bool {
	return r.Steps.HasDeferred()
}

// Executable returns true if workflow is valid and enabled
func (r Workflow) Executable() bool {
	return r.DeletedAt == nil && r.Enabled
}

func (r Workflow) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{
		"ID":         r.ID,
		"workflowID": r.ID,
		"labels":     r.Labels,
		"ownedBy":    r.OwnedBy,
		"createdAt":  r.CreatedAt,
		"createdBy":  r.CreatedBy,
		"updatedAt":  r.UpdatedAt,
		"updatedBy":  r.UpdatedBy,
		"deletedAt":  r.DeletedAt,
		"deletedBy":  r.DeletedBy,
	}, AutomationSections...)
}

// setValue handles path-style field keys for nested step argument refs.
// Called by the generated SetValue via its default: branch.
// Key format: "Steps.{stepIdx}.Arguments.{argTarget}"
func (w *Workflow) setValue(name string, pos uint, value any) (err error) {
	pp := strings.SplitN(name, ".", 4)
	if len(pp) != 4 || pp[0] != "Steps" || pp[2] != "Arguments" {
		return
	}
	idx := cast.ToInt(pp[1])
	if idx < 0 || idx >= len(w.Steps) || w.Steps[idx] == nil {
		return
	}
	id := cast.ToUint64(value)
	if id == 0 {
		return
	}
	target := pp[3]
	for _, a := range w.Steps[idx].Arguments {
		if a == nil || a.Target != target {
			continue
		}
		a.Value = id
		return
	}
	return
}

func (issue *WorkflowIssue) String() string {
	return fmt.Sprintf("%s [%v]", issue.Description, issue.Culprit)
}

func (set WorkflowIssueSet) Error() string {
	switch len(set) {
	case 0:
		return fmt.Sprintf("no workflow issue found")
	case 1:
		return fmt.Sprintf("1 workflow issue found")
	default:
		return fmt.Sprintf("%d workflow issues found", len(set))
	}
}

func (set WorkflowIssueSet) Append(err error, culprit map[string]int) WorkflowIssueSet {
	if culprit == nil {
		culprit = make(map[string]int)
	}

	return append(set, &WorkflowIssue{
		Culprit:     culprit,
		Description: err.Error(),
	})
}

// Distinct returns set of issues without duplicates
func (set WorkflowIssueSet) Distinct() (out WorkflowIssueSet) {
	idx := make(map[string]bool)
	out = make([]*WorkflowIssue, 0, len(set))

	for i := range set {
		if idx[set[i].String()] {
			continue
		}

		out = append(out, set[i])
		idx[set[i].String()] = true
	}

	return
}

func (set WorkflowIssueSet) SetCulprit(name string, pos int) WorkflowIssueSet {
	for i := range set {
		set[i].Culprit[name] = pos
	}

	return set
}
