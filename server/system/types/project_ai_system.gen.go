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
	ProjectAiSystem struct {
		ID        uint64              `json:"projectAiSystemID,string"`
		TenantID  uint64              `json:"tenantID,string,omitempty"`
		ProjectID uint64              `json:"projectID,string"`
		Handle    string              `json:"handle"`
		RiskClass string              `json:"riskClass"`
		Meta      ProjectAiSystemMeta `json:"meta"`
		CreatedAt time.Time           `json:"createdAt,omitempty"`
		UpdatedAt *time.Time          `json:"updatedAt,omitempty"`
		DeletedAt *time.Time          `json:"deletedAt,omitempty"`
	}

	ProjectAiSystemMeta struct {
		Short            string                         `json:"short"`
		Description      string                         `json:"description,omitempty"`
		IntendedPurpose  string                         `json:"intendedPurpose,omitempty"`
		ExpectedEndUsers string                         `json:"expectedEndUsers,omitempty"`
		Classification   *ProjectAiSystemClassification `json:"classification,omitempty"`
		Oversight        *ProjectAiSystemOversight      `json:"oversight,omitempty"`
		Transparency     *ProjectAiSystemTransparency   `json:"transparency,omitempty"`
		Icon             string                         `json:"icon,omitempty"`
		Color            string                         `json:"color,omitempty"`
	}

	ProjectAiSystemClassification struct {
		AI        string   `json:"ai,omitempty"`
		Excl      string   `json:"excl,omitempty"`
		Prohib    []string `json:"prohib,omitempty"`
		Annex1    string   `json:"annex1,omitempty"`
		Annex3    string   `json:"annex3,omitempty"`
		Profiling string   `json:"profiling,omitempty"`
		Derog     string   `json:"derog,omitempty"`
		Transp    []string `json:"transp,omitempty"`
		Role      string   `json:"role,omitempty"`
	}

	ProjectAiSystemOversight struct {
		Measures   string `json:"measures,omitempty"`
		Who        string `json:"who,omitempty"`
		Competence string `json:"competence,omitempty"`
		Capacity   string `json:"capacity,omitempty"`
		Interpret  string `json:"interpret,omitempty"`
		Stop       string `json:"stop,omitempty"`
		Override   string `json:"override,omitempty"`
		Bias       string `json:"bias,omitempty"`
		TwoPerson  string `json:"twoperson,omitempty"`
	}

	ProjectAiSystemTransparency struct {
		Provider        string `json:"provider,omitempty"`
		Characteristics string `json:"characteristics,omitempty"`
		Risks           string `json:"risks,omitempty"`
		Metrics         string `json:"metrics,omitempty"`
		InputData       string `json:"inputdata,omitempty"`
		OversightInfo   string `json:"oversightinfo,omitempty"`
		Lifetime        string `json:"lifetime,omitempty"`
		Logs            string `json:"logs,omitempty"`
		Disclosure      string `json:"disclosure,omitempty"`
		Marking         string `json:"marking,omitempty"`
		Emotion         string `json:"emotion,omitempty"`
	}
)

func (r ProjectAiSystem) Clone() *ProjectAiSystem {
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

func (r ProjectAiSystem) Diff(cmp *ProjectAiSystem) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectAiSystem{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectAiSystemID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.RiskClass != cmp.RiskClass {
		out = append(out, &revisions.Change{Key: "riskClass", Old: []any{cmp.RiskClass}, New: []any{r.RiskClass}})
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

	return out
}

func (r ProjectAiSystemMeta) Clone() *ProjectAiSystemMeta {
	dup := r
	if r.Classification != nil {
		dup.Classification = r.Classification.Clone()
	}

	if r.Oversight != nil {
		dup.Oversight = r.Oversight.Clone()
	}

	if r.Transparency != nil {
		dup.Transparency = r.Transparency.Clone()
	}

	return &dup
}

func (r ProjectAiSystemMeta) Diff(cmp *ProjectAiSystemMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectAiSystemMeta{}
	}
	if r.Short != cmp.Short {
		out = append(out, &revisions.Change{Key: "short", Old: []any{cmp.Short}, New: []any{r.Short}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.IntendedPurpose != cmp.IntendedPurpose {
		out = append(out, &revisions.Change{Key: "intendedPurpose", Old: []any{cmp.IntendedPurpose}, New: []any{r.IntendedPurpose}})
	}

	if r.ExpectedEndUsers != cmp.ExpectedEndUsers {
		out = append(out, &revisions.Change{Key: "expectedEndUsers", Old: []any{cmp.ExpectedEndUsers}, New: []any{r.ExpectedEndUsers}})
	}

	if (r.Classification == nil) != (cmp.Classification == nil) {
		out = append(out, &revisions.Change{Key: "classification", Old: []any{cmp.Classification}, New: []any{r.Classification}})
	} else if r.Classification != nil {
		for _, c := range r.Classification.Diff(cmp.Classification) {
			c.Key = "classification." + c.Key
			out = append(out, c)
		}
	}

	if (r.Oversight == nil) != (cmp.Oversight == nil) {
		out = append(out, &revisions.Change{Key: "oversight", Old: []any{cmp.Oversight}, New: []any{r.Oversight}})
	} else if r.Oversight != nil {
		for _, c := range r.Oversight.Diff(cmp.Oversight) {
			c.Key = "oversight." + c.Key
			out = append(out, c)
		}
	}

	if (r.Transparency == nil) != (cmp.Transparency == nil) {
		out = append(out, &revisions.Change{Key: "transparency", Old: []any{cmp.Transparency}, New: []any{r.Transparency}})
	} else if r.Transparency != nil {
		for _, c := range r.Transparency.Diff(cmp.Transparency) {
			c.Key = "transparency." + c.Key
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

func (r *ProjectAiSystemMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectAiSystemMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectAiSystemClassification) Clone() *ProjectAiSystemClassification {
	dup := r
	if r.Prohib != nil {
		dup.Prohib = make([]string, len(r.Prohib))
		copy(dup.Prohib, r.Prohib)
	}

	if r.Transp != nil {
		dup.Transp = make([]string, len(r.Transp))
		copy(dup.Transp, r.Transp)
	}

	return &dup
}

func (r ProjectAiSystemClassification) Diff(cmp *ProjectAiSystemClassification) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectAiSystemClassification{}
	}
	if r.AI != cmp.AI {
		out = append(out, &revisions.Change{Key: "ai", Old: []any{cmp.AI}, New: []any{r.AI}})
	}

	if r.Excl != cmp.Excl {
		out = append(out, &revisions.Change{Key: "excl", Old: []any{cmp.Excl}, New: []any{r.Excl}})
	}

	if !reflect.DeepEqual(r.Prohib, cmp.Prohib) {
		out = append(out, &revisions.Change{Key: "prohib", Old: []any{cmp.Prohib}, New: []any{r.Prohib}})
	}

	if r.Annex1 != cmp.Annex1 {
		out = append(out, &revisions.Change{Key: "annex1", Old: []any{cmp.Annex1}, New: []any{r.Annex1}})
	}

	if r.Annex3 != cmp.Annex3 {
		out = append(out, &revisions.Change{Key: "annex3", Old: []any{cmp.Annex3}, New: []any{r.Annex3}})
	}

	if r.Profiling != cmp.Profiling {
		out = append(out, &revisions.Change{Key: "profiling", Old: []any{cmp.Profiling}, New: []any{r.Profiling}})
	}

	if r.Derog != cmp.Derog {
		out = append(out, &revisions.Change{Key: "derog", Old: []any{cmp.Derog}, New: []any{r.Derog}})
	}

	if !reflect.DeepEqual(r.Transp, cmp.Transp) {
		out = append(out, &revisions.Change{Key: "transp", Old: []any{cmp.Transp}, New: []any{r.Transp}})
	}

	if r.Role != cmp.Role {
		out = append(out, &revisions.Change{Key: "role", Old: []any{cmp.Role}, New: []any{r.Role}})
	}

	return out
}

func (r *ProjectAiSystemClassification) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectAiSystemClassification) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectAiSystemOversight) Clone() *ProjectAiSystemOversight {
	dup := r
	return &dup
}

func (r ProjectAiSystemOversight) Diff(cmp *ProjectAiSystemOversight) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectAiSystemOversight{}
	}
	if r.Measures != cmp.Measures {
		out = append(out, &revisions.Change{Key: "measures", Old: []any{cmp.Measures}, New: []any{r.Measures}})
	}

	if r.Who != cmp.Who {
		out = append(out, &revisions.Change{Key: "who", Old: []any{cmp.Who}, New: []any{r.Who}})
	}

	if r.Competence != cmp.Competence {
		out = append(out, &revisions.Change{Key: "competence", Old: []any{cmp.Competence}, New: []any{r.Competence}})
	}

	if r.Capacity != cmp.Capacity {
		out = append(out, &revisions.Change{Key: "capacity", Old: []any{cmp.Capacity}, New: []any{r.Capacity}})
	}

	if r.Interpret != cmp.Interpret {
		out = append(out, &revisions.Change{Key: "interpret", Old: []any{cmp.Interpret}, New: []any{r.Interpret}})
	}

	if r.Stop != cmp.Stop {
		out = append(out, &revisions.Change{Key: "stop", Old: []any{cmp.Stop}, New: []any{r.Stop}})
	}

	if r.Override != cmp.Override {
		out = append(out, &revisions.Change{Key: "override", Old: []any{cmp.Override}, New: []any{r.Override}})
	}

	if r.Bias != cmp.Bias {
		out = append(out, &revisions.Change{Key: "bias", Old: []any{cmp.Bias}, New: []any{r.Bias}})
	}

	if r.TwoPerson != cmp.TwoPerson {
		out = append(out, &revisions.Change{Key: "twoperson", Old: []any{cmp.TwoPerson}, New: []any{r.TwoPerson}})
	}

	return out
}

func (r *ProjectAiSystemOversight) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectAiSystemOversight) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectAiSystemTransparency) Clone() *ProjectAiSystemTransparency {
	dup := r
	return &dup
}

func (r ProjectAiSystemTransparency) Diff(cmp *ProjectAiSystemTransparency) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectAiSystemTransparency{}
	}
	if r.Provider != cmp.Provider {
		out = append(out, &revisions.Change{Key: "provider", Old: []any{cmp.Provider}, New: []any{r.Provider}})
	}

	if r.Characteristics != cmp.Characteristics {
		out = append(out, &revisions.Change{Key: "characteristics", Old: []any{cmp.Characteristics}, New: []any{r.Characteristics}})
	}

	if r.Risks != cmp.Risks {
		out = append(out, &revisions.Change{Key: "risks", Old: []any{cmp.Risks}, New: []any{r.Risks}})
	}

	if r.Metrics != cmp.Metrics {
		out = append(out, &revisions.Change{Key: "metrics", Old: []any{cmp.Metrics}, New: []any{r.Metrics}})
	}

	if r.InputData != cmp.InputData {
		out = append(out, &revisions.Change{Key: "inputdata", Old: []any{cmp.InputData}, New: []any{r.InputData}})
	}

	if r.OversightInfo != cmp.OversightInfo {
		out = append(out, &revisions.Change{Key: "oversightinfo", Old: []any{cmp.OversightInfo}, New: []any{r.OversightInfo}})
	}

	if r.Lifetime != cmp.Lifetime {
		out = append(out, &revisions.Change{Key: "lifetime", Old: []any{cmp.Lifetime}, New: []any{r.Lifetime}})
	}

	if r.Logs != cmp.Logs {
		out = append(out, &revisions.Change{Key: "logs", Old: []any{cmp.Logs}, New: []any{r.Logs}})
	}

	if r.Disclosure != cmp.Disclosure {
		out = append(out, &revisions.Change{Key: "disclosure", Old: []any{cmp.Disclosure}, New: []any{r.Disclosure}})
	}

	if r.Marking != cmp.Marking {
		out = append(out, &revisions.Change{Key: "marking", Old: []any{cmp.Marking}, New: []any{r.Marking}})
	}

	if r.Emotion != cmp.Emotion {
		out = append(out, &revisions.Change{Key: "emotion", Old: []any{cmp.Emotion}, New: []any{r.Emotion}})
	}

	return out
}

func (r *ProjectAiSystemTransparency) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectAiSystemTransparency) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectAiSystemMeta(ss []string) (p ProjectAiSystemMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
