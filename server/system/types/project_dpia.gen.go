package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"database/sql/driver"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/sql"
	"reflect"
	"time"
)

type (
	ProjectDpia struct {
		ID        uint64          `json:"projectDpiaID,string"`
		TenantID  uint64          `json:"tenantID,string,omitempty"`
		ProjectID uint64          `json:"projectID,string"`
		Name      string          `json:"name"`
		Basis     string          `json:"basis"`
		Result    string          `json:"result"`
		Meta      ProjectDpiaMeta `json:"meta"`
		CreatedAt time.Time       `json:"createdAt,omitempty"`
		UpdatedAt *time.Time      `json:"updatedAt,omitempty"`
		DeletedAt *time.Time      `json:"deletedAt,omitempty"`
		CreatedBy uint64          `json:"createdBy,string"`
		UpdatedBy uint64          `json:"updatedBy,string,omitempty"`
		DeletedBy uint64          `json:"deletedBy,string,omitempty"`
	}

	ProjectDpiaMeta struct {
		Purpose        string                     `json:"purpose"`
		Subjects       string                     `json:"subjects"`
		Resources      []string                   `json:"resources"`
		Classification *ProjectDpiaClassification `json:"classification,omitempty"`
		Icon           string                     `json:"icon,omitempty"`
		Color          string                     `json:"color,omitempty"`
	}

	ProjectDpiaClassification struct {
		PdCats []string `json:"pdCats,omitempty"`
		Mand   []string `json:"mand,omitempty"`
		List   string   `json:"list,omitempty"`
		Crit   []string `json:"crit,omitempty"`
		Exempt string   `json:"exempt,omitempty"`
	}
)

func (r ProjectDpia) Clone() *ProjectDpia {
	dup := r
	dup.Meta = *r.Meta.Clone()

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.DeletedAt != nil {
		v := *r.DeletedAt
		dup.DeletedAt = &v
	}

	return &dup
}

func (r ProjectDpia) Diff(cmp *ProjectDpia) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectDpia{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectDpiaID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Basis != cmp.Basis {
		out = append(out, &revisions.Change{Key: "basis", Old: []any{cmp.Basis}, New: []any{r.Basis}})
	}

	if r.Result != cmp.Result {
		out = append(out, &revisions.Change{Key: "result", Old: []any{cmp.Result}, New: []any{r.Result}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	if !reflect.DeepEqual(r.DeletedAt, cmp.DeletedAt) {
		out = append(out, &revisions.Change{Key: "deletedAt", Old: []any{cmp.DeletedAt}, New: []any{r.DeletedAt}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	if r.UpdatedBy != cmp.UpdatedBy {
		out = append(out, &revisions.Change{Key: "updatedBy", Old: []any{cmp.UpdatedBy}, New: []any{r.UpdatedBy}})
	}

	if r.DeletedBy != cmp.DeletedBy {
		out = append(out, &revisions.Change{Key: "deletedBy", Old: []any{cmp.DeletedBy}, New: []any{r.DeletedBy}})
	}

	return out
}

func (r ProjectDpiaMeta) Clone() *ProjectDpiaMeta {
	dup := r
	if r.Resources != nil {
		dup.Resources = make([]string, len(r.Resources))
		copy(dup.Resources, r.Resources)
	}

	if r.Classification != nil {
		dup.Classification = r.Classification.Clone()
	}

	return &dup
}

func (r ProjectDpiaMeta) Diff(cmp *ProjectDpiaMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectDpiaMeta{}
	}
	if r.Purpose != cmp.Purpose {
		out = append(out, &revisions.Change{Key: "purpose", Old: []any{cmp.Purpose}, New: []any{r.Purpose}})
	}

	if r.Subjects != cmp.Subjects {
		out = append(out, &revisions.Change{Key: "subjects", Old: []any{cmp.Subjects}, New: []any{r.Subjects}})
	}

	if !reflect.DeepEqual(r.Resources, cmp.Resources) {
		out = append(out, &revisions.Change{Key: "resources", Old: []any{cmp.Resources}, New: []any{r.Resources}})
	}

	if (r.Classification == nil) != (cmp.Classification == nil) {
		out = append(out, &revisions.Change{Key: "classification", Old: []any{cmp.Classification}, New: []any{r.Classification}})
	} else if r.Classification != nil {
		for _, c := range r.Classification.Diff(cmp.Classification) {
			c.Key = "classification." + c.Key
			out = append(out, c)
		}
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	return out
}

func (r *ProjectDpiaMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectDpiaMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectDpiaClassification) Clone() *ProjectDpiaClassification {
	dup := r
	if r.PdCats != nil {
		dup.PdCats = make([]string, len(r.PdCats))
		copy(dup.PdCats, r.PdCats)
	}

	if r.Mand != nil {
		dup.Mand = make([]string, len(r.Mand))
		copy(dup.Mand, r.Mand)
	}

	if r.Crit != nil {
		dup.Crit = make([]string, len(r.Crit))
		copy(dup.Crit, r.Crit)
	}

	return &dup
}

func (r ProjectDpiaClassification) Diff(cmp *ProjectDpiaClassification) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectDpiaClassification{}
	}
	if !reflect.DeepEqual(r.PdCats, cmp.PdCats) {
		out = append(out, &revisions.Change{Key: "pdCats", Old: []any{cmp.PdCats}, New: []any{r.PdCats}})
	}

	if !reflect.DeepEqual(r.Mand, cmp.Mand) {
		out = append(out, &revisions.Change{Key: "mand", Old: []any{cmp.Mand}, New: []any{r.Mand}})
	}

	if r.List != cmp.List {
		out = append(out, &revisions.Change{Key: "list", Old: []any{cmp.List}, New: []any{r.List}})
	}

	if !reflect.DeepEqual(r.Crit, cmp.Crit) {
		out = append(out, &revisions.Change{Key: "crit", Old: []any{cmp.Crit}, New: []any{r.Crit}})
	}

	if r.Exempt != cmp.Exempt {
		out = append(out, &revisions.Change{Key: "exempt", Old: []any{cmp.Exempt}, New: []any{r.Exempt}})
	}

	return out
}

func (r *ProjectDpiaClassification) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectDpiaClassification) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectDpiaMeta(ss []string) (p ProjectDpiaMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
