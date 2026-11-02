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
	ProjectCdn struct {
		ID         uint64         `json:"projectCdnID,string"`
		TenantID   uint64         `json:"tenantID,string,omitempty"`
		ProjectID  uint64         `json:"projectID,string"`
		Name       string         `json:"name"`
		Status     string         `json:"status"`
		AiSystemID uint64         `json:"aiSystemID,string"`
		Meta       ProjectCdnMeta `json:"meta"`
		CreatedAt  time.Time      `json:"createdAt,omitempty"`
		UpdatedAt  *time.Time     `json:"updatedAt,omitempty"`
		DeletedAt  *time.Time     `json:"deletedAt,omitempty"`
		CreatedBy  uint64         `json:"createdBy,string"`
		UpdatedBy  uint64         `json:"updatedBy,string,omitempty"`
		DeletedBy  uint64         `json:"deletedBy,string,omitempty"`
	}

	ProjectCdnMeta struct {
		Hosts         []string          `json:"hosts"`
		Operator      string            `json:"operator"`
		Description   string            `json:"description"`
		Purpose       string            `json:"purpose"`
		Nature        string            `json:"nature"`
		AI            bool              `json:"ai"`
		AIWhy         string            `json:"aiWhy"`
		Assets        []ProjectCdnAsset `json:"assets"`
		DataLeaves    string            `json:"dataLeaves"`
		Region        string            `json:"region"`
		ApproverID    string            `json:"approverID"`
		DecidedAt     string            `json:"decidedAt"`
		DeclineReason string            `json:"declineReason"`
	}

	ProjectCdnAsset struct {
		Name    string `json:"name"`
		Version string `json:"version"`
		Kind    string `json:"kind"`
		Pin     string `json:"pin"`
	}
)

func (r ProjectCdn) Clone() *ProjectCdn {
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

func (r ProjectCdn) Diff(cmp *ProjectCdn) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectCdn{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectCdnID", Old: []any{cmp.ID}, New: []any{r.ID}})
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

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.AiSystemID != cmp.AiSystemID {
		out = append(out, &revisions.Change{Key: "aiSystemID", Old: []any{cmp.AiSystemID}, New: []any{r.AiSystemID}})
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

func (r ProjectCdnMeta) Clone() *ProjectCdnMeta {
	dup := r
	if r.Hosts != nil {
		dup.Hosts = make([]string, len(r.Hosts))
		copy(dup.Hosts, r.Hosts)
	}

	if r.Assets != nil {
		dup.Assets = make([]ProjectCdnAsset, len(r.Assets))
		for i := range r.Assets {
			dup.Assets[i] = *r.Assets[i].Clone()
		}
	}

	return &dup
}

func (r ProjectCdnMeta) Diff(cmp *ProjectCdnMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectCdnMeta{}
	}
	if !reflect.DeepEqual(r.Hosts, cmp.Hosts) {
		out = append(out, &revisions.Change{Key: "hosts", Old: []any{cmp.Hosts}, New: []any{r.Hosts}})
	}

	if r.Operator != cmp.Operator {
		out = append(out, &revisions.Change{Key: "operator", Old: []any{cmp.Operator}, New: []any{r.Operator}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.Purpose != cmp.Purpose {
		out = append(out, &revisions.Change{Key: "purpose", Old: []any{cmp.Purpose}, New: []any{r.Purpose}})
	}

	if r.Nature != cmp.Nature {
		out = append(out, &revisions.Change{Key: "nature", Old: []any{cmp.Nature}, New: []any{r.Nature}})
	}

	if r.AI != cmp.AI {
		out = append(out, &revisions.Change{Key: "ai", Old: []any{cmp.AI}, New: []any{r.AI}})
	}

	if r.AIWhy != cmp.AIWhy {
		out = append(out, &revisions.Change{Key: "aiWhy", Old: []any{cmp.AIWhy}, New: []any{r.AIWhy}})
	}

	if !reflect.DeepEqual(r.Assets, cmp.Assets) {
		out = append(out, &revisions.Change{Key: "assets", Old: []any{cmp.Assets}, New: []any{r.Assets}})
	}

	if r.DataLeaves != cmp.DataLeaves {
		out = append(out, &revisions.Change{Key: "dataLeaves", Old: []any{cmp.DataLeaves}, New: []any{r.DataLeaves}})
	}

	if r.Region != cmp.Region {
		out = append(out, &revisions.Change{Key: "region", Old: []any{cmp.Region}, New: []any{r.Region}})
	}

	if r.ApproverID != cmp.ApproverID {
		out = append(out, &revisions.Change{Key: "approverID", Old: []any{cmp.ApproverID}, New: []any{r.ApproverID}})
	}

	if r.DecidedAt != cmp.DecidedAt {
		out = append(out, &revisions.Change{Key: "decidedAt", Old: []any{cmp.DecidedAt}, New: []any{r.DecidedAt}})
	}

	if r.DeclineReason != cmp.DeclineReason {
		out = append(out, &revisions.Change{Key: "declineReason", Old: []any{cmp.DeclineReason}, New: []any{r.DeclineReason}})
	}

	return out
}

func (r *ProjectCdnMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectCdnMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectCdnAsset) Clone() *ProjectCdnAsset {
	dup := r
	return &dup
}

func (r ProjectCdnAsset) Diff(cmp *ProjectCdnAsset) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectCdnAsset{}
	}
	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Version != cmp.Version {
		out = append(out, &revisions.Change{Key: "version", Old: []any{cmp.Version}, New: []any{r.Version}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Pin != cmp.Pin {
		out = append(out, &revisions.Change{Key: "pin", Old: []any{cmp.Pin}, New: []any{r.Pin}})
	}

	return out
}

func (r *ProjectCdnAsset) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectCdnAsset) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseProjectCdnMeta(ss []string) (p ProjectCdnMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
