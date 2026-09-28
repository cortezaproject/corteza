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
	ProjectRiskFramework struct {
		ID        uint64                   `json:"projectRiskFrameworkID,string"`
		TenantID  uint64                   `json:"tenantID,string,omitempty"`
		ProjectID uint64                   `json:"projectID,string"`
		Handle    string                   `json:"handle"`
		Name      string                   `json:"name"`
		Meta      ProjectRiskFrameworkMeta `json:"meta"`
		CreatedAt time.Time                `json:"createdAt,omitempty"`
		UpdatedAt *time.Time               `json:"updatedAt,omitempty"`
		DeletedAt *time.Time               `json:"deletedAt,omitempty"`
		CreatedBy uint64                   `json:"createdBy,string"`
		UpdatedBy uint64                   `json:"updatedBy,string,omitempty"`
		DeletedBy uint64                   `json:"deletedBy,string,omitempty"`
	}

	ProjectRiskFrameworkMeta struct {
		Short           string                       `json:"short,omitempty"`
		Subtitle        string                       `json:"subtitle,omitempty"`
		Icon            string                       `json:"icon,omitempty"`
		Color           string                       `json:"color,omitempty"`
		Chapters        []string                     `json:"chapters,omitempty"`
		Values          []ProjectRiskFrameworkValue  `json:"values,omitempty"`
		Parties         []string                     `json:"parties,omitempty"`
		Groups          []ProjectRiskFrameworkGroup  `json:"groups,omitempty"`
		TriggersHarm    []ProjectRiskFrameworkOption `json:"triggersHarm,omitempty"`
		VectorsHarm     []ProjectRiskFrameworkOption `json:"vectorsHarm,omitempty"`
		TriggersBenefit []ProjectRiskFrameworkOption `json:"triggersBenefit,omitempty"`
		VectorsBenefit  []ProjectRiskFrameworkOption `json:"vectorsBenefit,omitempty"`
		FramingHarm     string                       `json:"framingHarm,omitempty"`
		FramingBenefit  string                       `json:"framingBenefit,omitempty"`
		Labels          map[string]string            `json:"labels,omitempty"`
	}

	ProjectRiskFrameworkValue struct {
		Chapter string `json:"chapter,omitempty"`
		Label   string `json:"label,omitempty"`
		Ref     string `json:"ref,omitempty"`
	}

	ProjectRiskFrameworkGroup struct {
		Label string `json:"label,omitempty"`
		Note  string `json:"note,omitempty"`
	}

	ProjectRiskFrameworkOption struct {
		Label string `json:"label,omitempty"`
		Blurb string `json:"blurb,omitempty"`
		Icon  string `json:"icon,omitempty"`
	}
)

func (r ProjectRiskFramework) Clone() *ProjectRiskFramework {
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

func (r ProjectRiskFramework) Diff(cmp *ProjectRiskFramework) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRiskFramework{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectRiskFrameworkID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Handle != cmp.Handle {
		out = append(out, &revisions.Change{Key: "handle", Old: []any{cmp.Handle}, New: []any{r.Handle}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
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

func (r ProjectRiskFrameworkMeta) Clone() *ProjectRiskFrameworkMeta {
	dup := r
	if r.Chapters != nil {
		dup.Chapters = make([]string, len(r.Chapters))
		copy(dup.Chapters, r.Chapters)
	}

	if r.Values != nil {
		dup.Values = make([]ProjectRiskFrameworkValue, len(r.Values))
		for i := range r.Values {
			dup.Values[i] = *r.Values[i].Clone()
		}
	}

	if r.Parties != nil {
		dup.Parties = make([]string, len(r.Parties))
		copy(dup.Parties, r.Parties)
	}

	if r.Groups != nil {
		dup.Groups = make([]ProjectRiskFrameworkGroup, len(r.Groups))
		for i := range r.Groups {
			dup.Groups[i] = *r.Groups[i].Clone()
		}
	}

	if r.TriggersHarm != nil {
		dup.TriggersHarm = make([]ProjectRiskFrameworkOption, len(r.TriggersHarm))
		for i := range r.TriggersHarm {
			dup.TriggersHarm[i] = *r.TriggersHarm[i].Clone()
		}
	}

	if r.VectorsHarm != nil {
		dup.VectorsHarm = make([]ProjectRiskFrameworkOption, len(r.VectorsHarm))
		for i := range r.VectorsHarm {
			dup.VectorsHarm[i] = *r.VectorsHarm[i].Clone()
		}
	}

	if r.TriggersBenefit != nil {
		dup.TriggersBenefit = make([]ProjectRiskFrameworkOption, len(r.TriggersBenefit))
		for i := range r.TriggersBenefit {
			dup.TriggersBenefit[i] = *r.TriggersBenefit[i].Clone()
		}
	}

	if r.VectorsBenefit != nil {
		dup.VectorsBenefit = make([]ProjectRiskFrameworkOption, len(r.VectorsBenefit))
		for i := range r.VectorsBenefit {
			dup.VectorsBenefit[i] = *r.VectorsBenefit[i].Clone()
		}
	}

	if r.Labels != nil {
		dup.Labels = make(map[string]string, len(r.Labels))
		for k, v := range r.Labels {
			dup.Labels[k] = v
		}
	}

	return &dup
}

func (r ProjectRiskFrameworkMeta) Diff(cmp *ProjectRiskFrameworkMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRiskFrameworkMeta{}
	}
	if r.Short != cmp.Short {
		out = append(out, &revisions.Change{Key: "short", Old: []any{cmp.Short}, New: []any{r.Short}})
	}

	if r.Subtitle != cmp.Subtitle {
		out = append(out, &revisions.Change{Key: "subtitle", Old: []any{cmp.Subtitle}, New: []any{r.Subtitle}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	if !reflect.DeepEqual(r.Chapters, cmp.Chapters) {
		out = append(out, &revisions.Change{Key: "chapters", Old: []any{cmp.Chapters}, New: []any{r.Chapters}})
	}

	if !reflect.DeepEqual(r.Values, cmp.Values) {
		out = append(out, &revisions.Change{Key: "values", Old: []any{cmp.Values}, New: []any{r.Values}})
	}

	if !reflect.DeepEqual(r.Parties, cmp.Parties) {
		out = append(out, &revisions.Change{Key: "parties", Old: []any{cmp.Parties}, New: []any{r.Parties}})
	}

	if !reflect.DeepEqual(r.Groups, cmp.Groups) {
		out = append(out, &revisions.Change{Key: "groups", Old: []any{cmp.Groups}, New: []any{r.Groups}})
	}

	if !reflect.DeepEqual(r.TriggersHarm, cmp.TriggersHarm) {
		out = append(out, &revisions.Change{Key: "triggersHarm", Old: []any{cmp.TriggersHarm}, New: []any{r.TriggersHarm}})
	}

	if !reflect.DeepEqual(r.VectorsHarm, cmp.VectorsHarm) {
		out = append(out, &revisions.Change{Key: "vectorsHarm", Old: []any{cmp.VectorsHarm}, New: []any{r.VectorsHarm}})
	}

	if !reflect.DeepEqual(r.TriggersBenefit, cmp.TriggersBenefit) {
		out = append(out, &revisions.Change{Key: "triggersBenefit", Old: []any{cmp.TriggersBenefit}, New: []any{r.TriggersBenefit}})
	}

	if !reflect.DeepEqual(r.VectorsBenefit, cmp.VectorsBenefit) {
		out = append(out, &revisions.Change{Key: "vectorsBenefit", Old: []any{cmp.VectorsBenefit}, New: []any{r.VectorsBenefit}})
	}

	if r.FramingHarm != cmp.FramingHarm {
		out = append(out, &revisions.Change{Key: "framingHarm", Old: []any{cmp.FramingHarm}, New: []any{r.FramingHarm}})
	}

	if r.FramingBenefit != cmp.FramingBenefit {
		out = append(out, &revisions.Change{Key: "framingBenefit", Old: []any{cmp.FramingBenefit}, New: []any{r.FramingBenefit}})
	}

	if !reflect.DeepEqual(r.Labels, cmp.Labels) {
		out = append(out, &revisions.Change{Key: "labels", Old: []any{cmp.Labels}, New: []any{r.Labels}})
	}

	return out
}

func (r *ProjectRiskFrameworkMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRiskFrameworkMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectRiskFrameworkValue) Clone() *ProjectRiskFrameworkValue {
	dup := r
	return &dup
}

func (r ProjectRiskFrameworkValue) Diff(cmp *ProjectRiskFrameworkValue) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRiskFrameworkValue{}
	}
	if r.Chapter != cmp.Chapter {
		out = append(out, &revisions.Change{Key: "chapter", Old: []any{cmp.Chapter}, New: []any{r.Chapter}})
	}

	if r.Label != cmp.Label {
		out = append(out, &revisions.Change{Key: "label", Old: []any{cmp.Label}, New: []any{r.Label}})
	}

	if r.Ref != cmp.Ref {
		out = append(out, &revisions.Change{Key: "ref", Old: []any{cmp.Ref}, New: []any{r.Ref}})
	}

	return out
}

func (r *ProjectRiskFrameworkValue) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRiskFrameworkValue) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectRiskFrameworkGroup) Clone() *ProjectRiskFrameworkGroup {
	dup := r
	return &dup
}

func (r ProjectRiskFrameworkGroup) Diff(cmp *ProjectRiskFrameworkGroup) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRiskFrameworkGroup{}
	}
	if r.Label != cmp.Label {
		out = append(out, &revisions.Change{Key: "label", Old: []any{cmp.Label}, New: []any{r.Label}})
	}

	if r.Note != cmp.Note {
		out = append(out, &revisions.Change{Key: "note", Old: []any{cmp.Note}, New: []any{r.Note}})
	}

	return out
}

func (r *ProjectRiskFrameworkGroup) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRiskFrameworkGroup) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectRiskFrameworkOption) Clone() *ProjectRiskFrameworkOption {
	dup := r
	return &dup
}

func (r ProjectRiskFrameworkOption) Diff(cmp *ProjectRiskFrameworkOption) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectRiskFrameworkOption{}
	}
	if r.Label != cmp.Label {
		out = append(out, &revisions.Change{Key: "label", Old: []any{cmp.Label}, New: []any{r.Label}})
	}

	if r.Blurb != cmp.Blurb {
		out = append(out, &revisions.Change{Key: "blurb", Old: []any{cmp.Blurb}, New: []any{r.Blurb}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	return out
}

func (r *ProjectRiskFrameworkOption) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectRiskFrameworkOption) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectRiskFrameworkMeta(ss []string) (p ProjectRiskFrameworkMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
