package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"database/sql/driver"
	"encoding/json"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/sql"
	"reflect"
	"time"
)

type (
	Project struct {
		ID               uint64                           `json:"projectID,string"`
		TenantID         uint64                           `json:"tenantID,string,omitempty"`
		Handle           string                           `json:"handle"`
		Status           ProjectStatus                    `json:"status"`
		Config           ProjectConfig                    `json:"config"`
		Meta             ProjectMeta                      `json:"meta"`
		ProjectID        uint64                           `json:"rootProjectID,string,omitempty"`
		ParentRevisionID uint64                           `json:"parentRevisionID,string,omitempty"`
		Revision         int                              `json:"revision,omitempty"`
		ArchivedAt       *time.Time                       `json:"archivedAt,omitempty"`
		Approvals        ProjectApprovals                 `json:"approvals"`
		CreatedAt        time.Time                        `json:"createdAt,omitempty"`
		UpdatedAt        *time.Time                       `json:"updatedAt,omitempty"`
		DeletedAt        *time.Time                       `json:"deletedAt,omitempty"`
		CreatedBy        uint64                           `json:"createdBy,string"`
		UpdatedBy        uint64                           `json:"updatedBy,string,omitempty"`
		DeletedBy        uint64                           `json:"deletedBy,string,omitempty"`
		Labels           map[string]labelTypes.LabelValue `json:"labels,omitempty"`
	}

	ProjectConfig struct {
		FeatureFlags                map[string]bool                         `json:"featureFlags,omitempty"`
		NamespaceID                 uint64                                  `json:"namespaceID,string,omitempty"`
		ResourceManagement          ProjectResourceManagement               `json:"resourceManagement,omitempty"`
		RestoreNamespaceOnUnarchive bool                                    `json:"restoreNamespaceOnUnarchive,omitempty"`
		Roles                       map[ProjectMemberRole]ProjectRoleMatrix `json:"roles,omitempty"`
		RolesChangedAt              map[ProjectMemberRole]time.Time         `json:"rolesChangedAt,omitempty"`
		RolesPerVersion             bool                                    `json:"rolesPerVersion,omitempty"`
		Gates                       *ProjectGates                           `json:"gates,omitempty"`
		CdnjsOff                    bool                                    `json:"cdnjsOff,omitempty"`
	}

	ProjectGates struct {
		Keys      []string          `json:"keys"`
		Signatory ProjectMemberRole `json:"signatory,omitempty"`
		Quorum    string            `json:"quorum"`
		Requester ProjectMemberRole `json:"requester,omitempty"`
		Evidence  string            `json:"evidence"`
		Lapse     string            `json:"lapse"`
	}

	ProjectApprovals struct {
		Requests []*ProjectApproval `json:"requests,omitempty"`
	}

	ProjectApproval struct {
		ID               string                      `json:"id"`
		Gate             string                      `json:"gate"`
		Status           string                      `json:"status"`
		Note             string                      `json:"note,omitempty"`
		RequestedBy      uint64                      `json:"requestedBy,string"`
		RequestedAt      *time.Time                  `json:"requestedAt,omitempty"`
		Fingerprint      string                      `json:"fingerprint,omitempty"`
		FingerprintScope string                      `json:"fingerprintScope,omitempty"`
		Signatures       []*ProjectApprovalSignature `json:"signatures,omitempty"`
		SignedAt         *time.Time                  `json:"signedAt,omitempty"`
		SentBackBy       uint64                      `json:"sentBackBy,string,omitempty"`
		SentBackAt       *time.Time                  `json:"sentBackAt,omitempty"`
		SentBackNote     string                      `json:"sentBackNote,omitempty"`
		ChangeType       string                      `json:"changeType,omitempty"`
		DecideBy         *time.Time                  `json:"decideBy,omitempty"`
	}

	ProjectApprovalSignature struct {
		Role ProjectMemberRole `json:"role"`
		By   uint64            `json:"by,string"`
		At   *time.Time        `json:"at,omitempty"`
		Note string            `json:"note,omitempty"`
	}

	ProjectResourceManagement struct {
		AI          *ProjectAIProviders           `json:"ai,omitempty"`
		Infra       *ProjectInfrastructure        `json:"infra,omitempty"`
		Connections []*ProjectPermittedConnection `json:"connections,omitempty"`
	}

	ProjectAIProviders struct {
		Providers []string `json:"providers"`
		Default   string   `json:"default,omitempty"`
	}

	ProjectInfrastructure struct {
		Entries  []*ProjectInfrastructureEntry `json:"entries"`
		Backup   bool                          `json:"backup"`
		BackupAt []string                      `json:"backupAt"`
	}

	ProjectInfrastructureEntry struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Production bool   `json:"production"`
		SelfHosted bool   `json:"selfHosted"`
		Failover   string `json:"failover,omitempty"`
	}

	ProjectMeta struct {
		Short        string          `json:"short,omitempty"`
		Description  string          `json:"description,omitempty"`
		Icon         string          `json:"icon,omitempty"`
		Color        string          `json:"color,omitempty"`
		Tags         []string        `json:"tags,omitempty"`
		Domain       string          `json:"domain,omitempty"`
		Privacy      *ProjectPrivacy `json:"privacy,omitempty"`
		Qms          string          `json:"qms,omitempty"`
		QmsUpdatedAt *time.Time      `json:"qmsUpdatedAt,omitempty"`
		QmsUpdatedBy uint64          `json:"qmsUpdatedBy,string,omitempty"`
	}

	ProjectPrivacy struct {
		GdprRole   string `json:"gdprRole,omitempty"`
		DpoUserID  uint64 `json:"dpoUserID,string,omitempty"`
		DpoEmail   string `json:"dpoEmail,omitempty"`
		DpoPhone   string `json:"dpoPhone,omitempty"`
		DpoAddress string `json:"dpoAddress,omitempty"`
	}

	ProjectPermittedConnection struct {
		ID                  string `json:"id"`
		Name                string `json:"name"`
		Connector           string `json:"connector,omitempty"`
		Type                string `json:"type,omitempty"`
		Description         string `json:"description,omitempty"`
		ActionIfUnavailable string `json:"actionIfUnavailable,omitempty"`
		Replacement         string `json:"replacement,omitempty"`
		IsAiSystem          string `json:"isAiSystem,omitempty"`
	}

	ProjectStatus string

	ProjectMemberRole string

	ProjectCapability string
)

func (r Project) Clone() *Project {
	dup := r
	dup.Config = *r.Config.Clone()

	dup.Meta = *r.Meta.Clone()

	if r.ArchivedAt != nil {
		v := *r.ArchivedAt
		dup.ArchivedAt = &v
	}

	dup.Approvals = *r.Approvals.Clone()

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.DeletedAt != nil {
		v := *r.DeletedAt
		dup.DeletedAt = &v
	}

	if r.Labels != nil {
		dup.Labels = make(map[string]labelTypes.LabelValue, len(r.Labels))
		for k, v := range r.Labels {
			dup.Labels[k] = v
		}
	}
	return &dup
}

func (r Project) Diff(cmp *Project) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &Project{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.Handle != cmp.Handle {
		out = append(out, &revisions.Change{Key: "handle", Old: []any{cmp.Handle}, New: []any{r.Handle}})
	}

	if !reflect.DeepEqual(r.Status, cmp.Status) {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	for _, c := range r.Config.Diff(&cmp.Config) {
		c.Key = "config." + c.Key
		out = append(out, c)
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "rootProjectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.ParentRevisionID != cmp.ParentRevisionID {
		out = append(out, &revisions.Change{Key: "parentRevisionID", Old: []any{cmp.ParentRevisionID}, New: []any{r.ParentRevisionID}})
	}

	if r.Revision != cmp.Revision {
		out = append(out, &revisions.Change{Key: "revision", Old: []any{cmp.Revision}, New: []any{r.Revision}})
	}

	if !reflect.DeepEqual(r.ArchivedAt, cmp.ArchivedAt) {
		out = append(out, &revisions.Change{Key: "archivedAt", Old: []any{cmp.ArchivedAt}, New: []any{r.ArchivedAt}})
	}

	for _, c := range r.Approvals.Diff(&cmp.Approvals) {
		c.Key = "approvals." + c.Key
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

	if !reflect.DeepEqual(r.Labels, cmp.Labels) {
		out = append(out, &revisions.Change{Key: "labels", Old: []any{cmp.Labels}, New: []any{r.Labels}})
	}
	return out
}

func (r ProjectConfig) Clone() *ProjectConfig {
	dup := r
	if r.FeatureFlags != nil {
		dup.FeatureFlags = make(map[string]bool, len(r.FeatureFlags))
		for k, v := range r.FeatureFlags {
			dup.FeatureFlags[k] = v
		}
	}

	dup.ResourceManagement = *r.ResourceManagement.Clone()

	if r.Roles != nil {
		dup.Roles = make(map[ProjectMemberRole]ProjectRoleMatrix, len(r.Roles))
		for k, v := range r.Roles {
			dup.Roles[k] = v
		}
	}

	if r.RolesChangedAt != nil {
		dup.RolesChangedAt = make(map[ProjectMemberRole]time.Time, len(r.RolesChangedAt))
		for k, v := range r.RolesChangedAt {
			dup.RolesChangedAt[k] = v
		}
	}

	if r.Gates != nil {
		dup.Gates = r.Gates.Clone()
	}

	return &dup
}

func (r ProjectConfig) Diff(cmp *ProjectConfig) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectConfig{}
	}
	if !reflect.DeepEqual(r.FeatureFlags, cmp.FeatureFlags) {
		out = append(out, &revisions.Change{Key: "featureFlags", Old: []any{cmp.FeatureFlags}, New: []any{r.FeatureFlags}})
	}

	if r.NamespaceID != cmp.NamespaceID {
		out = append(out, &revisions.Change{Key: "namespaceID", Old: []any{cmp.NamespaceID}, New: []any{r.NamespaceID}})
	}

	for _, c := range r.ResourceManagement.Diff(&cmp.ResourceManagement) {
		c.Key = "resourceManagement." + c.Key
		out = append(out, c)
	}

	if r.RestoreNamespaceOnUnarchive != cmp.RestoreNamespaceOnUnarchive {
		out = append(out, &revisions.Change{Key: "restoreNamespaceOnUnarchive", Old: []any{cmp.RestoreNamespaceOnUnarchive}, New: []any{r.RestoreNamespaceOnUnarchive}})
	}

	if !reflect.DeepEqual(r.Roles, cmp.Roles) {
		out = append(out, &revisions.Change{Key: "roles", Old: []any{cmp.Roles}, New: []any{r.Roles}})
	}

	if !reflect.DeepEqual(r.RolesChangedAt, cmp.RolesChangedAt) {
		out = append(out, &revisions.Change{Key: "rolesChangedAt", Old: []any{cmp.RolesChangedAt}, New: []any{r.RolesChangedAt}})
	}

	if r.RolesPerVersion != cmp.RolesPerVersion {
		out = append(out, &revisions.Change{Key: "rolesPerVersion", Old: []any{cmp.RolesPerVersion}, New: []any{r.RolesPerVersion}})
	}

	if (r.Gates == nil) != (cmp.Gates == nil) {
		out = append(out, &revisions.Change{Key: "gates", Old: []any{cmp.Gates}, New: []any{r.Gates}})
	} else if r.Gates != nil {
		for _, c := range r.Gates.Diff(cmp.Gates) {
			c.Key = "gates." + c.Key
			out = append(out, c)
		}
	}

	if r.CdnjsOff != cmp.CdnjsOff {
		out = append(out, &revisions.Change{Key: "cdnjsOff", Old: []any{cmp.CdnjsOff}, New: []any{r.CdnjsOff}})
	}

	return out
}

func (r *ProjectConfig) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectConfig) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectGates) Clone() *ProjectGates {
	dup := r
	if r.Keys != nil {
		dup.Keys = make([]string, len(r.Keys))
		copy(dup.Keys, r.Keys)
	}

	return &dup
}

func (r ProjectGates) Diff(cmp *ProjectGates) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectGates{}
	}
	if !reflect.DeepEqual(r.Keys, cmp.Keys) {
		out = append(out, &revisions.Change{Key: "keys", Old: []any{cmp.Keys}, New: []any{r.Keys}})
	}

	if !reflect.DeepEqual(r.Signatory, cmp.Signatory) {
		out = append(out, &revisions.Change{Key: "signatory", Old: []any{cmp.Signatory}, New: []any{r.Signatory}})
	}

	if r.Quorum != cmp.Quorum {
		out = append(out, &revisions.Change{Key: "quorum", Old: []any{cmp.Quorum}, New: []any{r.Quorum}})
	}

	if !reflect.DeepEqual(r.Requester, cmp.Requester) {
		out = append(out, &revisions.Change{Key: "requester", Old: []any{cmp.Requester}, New: []any{r.Requester}})
	}

	if r.Evidence != cmp.Evidence {
		out = append(out, &revisions.Change{Key: "evidence", Old: []any{cmp.Evidence}, New: []any{r.Evidence}})
	}

	if r.Lapse != cmp.Lapse {
		out = append(out, &revisions.Change{Key: "lapse", Old: []any{cmp.Lapse}, New: []any{r.Lapse}})
	}

	return out
}

func (r *ProjectGates) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectGates) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectApprovals) Clone() *ProjectApprovals {
	dup := r
	if r.Requests != nil {
		dup.Requests = make([]*ProjectApproval, len(r.Requests))
		copy(dup.Requests, r.Requests)
	}

	return &dup
}

func (r ProjectApprovals) Diff(cmp *ProjectApprovals) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectApprovals{}
	}
	if !reflect.DeepEqual(r.Requests, cmp.Requests) {
		out = append(out, &revisions.Change{Key: "requests", Old: []any{cmp.Requests}, New: []any{r.Requests}})
	}

	return out
}

func (r *ProjectApprovals) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectApprovals) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectApproval) Clone() *ProjectApproval {
	dup := r
	if r.RequestedAt != nil {
		v := *r.RequestedAt
		dup.RequestedAt = &v
	}

	if r.Signatures != nil {
		dup.Signatures = make([]*ProjectApprovalSignature, len(r.Signatures))
		copy(dup.Signatures, r.Signatures)
	}

	if r.SignedAt != nil {
		v := *r.SignedAt
		dup.SignedAt = &v
	}

	if r.SentBackAt != nil {
		v := *r.SentBackAt
		dup.SentBackAt = &v
	}

	if r.DecideBy != nil {
		v := *r.DecideBy
		dup.DecideBy = &v
	}

	return &dup
}

func (r ProjectApproval) Diff(cmp *ProjectApproval) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectApproval{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Gate != cmp.Gate {
		out = append(out, &revisions.Change{Key: "gate", Old: []any{cmp.Gate}, New: []any{r.Gate}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Note != cmp.Note {
		out = append(out, &revisions.Change{Key: "note", Old: []any{cmp.Note}, New: []any{r.Note}})
	}

	if r.RequestedBy != cmp.RequestedBy {
		out = append(out, &revisions.Change{Key: "requestedBy", Old: []any{cmp.RequestedBy}, New: []any{r.RequestedBy}})
	}

	if !reflect.DeepEqual(r.RequestedAt, cmp.RequestedAt) {
		out = append(out, &revisions.Change{Key: "requestedAt", Old: []any{cmp.RequestedAt}, New: []any{r.RequestedAt}})
	}

	if r.Fingerprint != cmp.Fingerprint {
		out = append(out, &revisions.Change{Key: "fingerprint", Old: []any{cmp.Fingerprint}, New: []any{r.Fingerprint}})
	}

	if r.FingerprintScope != cmp.FingerprintScope {
		out = append(out, &revisions.Change{Key: "fingerprintScope", Old: []any{cmp.FingerprintScope}, New: []any{r.FingerprintScope}})
	}

	if !reflect.DeepEqual(r.Signatures, cmp.Signatures) {
		out = append(out, &revisions.Change{Key: "signatures", Old: []any{cmp.Signatures}, New: []any{r.Signatures}})
	}

	if !reflect.DeepEqual(r.SignedAt, cmp.SignedAt) {
		out = append(out, &revisions.Change{Key: "signedAt", Old: []any{cmp.SignedAt}, New: []any{r.SignedAt}})
	}

	if r.SentBackBy != cmp.SentBackBy {
		out = append(out, &revisions.Change{Key: "sentBackBy", Old: []any{cmp.SentBackBy}, New: []any{r.SentBackBy}})
	}

	if !reflect.DeepEqual(r.SentBackAt, cmp.SentBackAt) {
		out = append(out, &revisions.Change{Key: "sentBackAt", Old: []any{cmp.SentBackAt}, New: []any{r.SentBackAt}})
	}

	if r.SentBackNote != cmp.SentBackNote {
		out = append(out, &revisions.Change{Key: "sentBackNote", Old: []any{cmp.SentBackNote}, New: []any{r.SentBackNote}})
	}

	if r.ChangeType != cmp.ChangeType {
		out = append(out, &revisions.Change{Key: "changeType", Old: []any{cmp.ChangeType}, New: []any{r.ChangeType}})
	}

	if !reflect.DeepEqual(r.DecideBy, cmp.DecideBy) {
		out = append(out, &revisions.Change{Key: "decideBy", Old: []any{cmp.DecideBy}, New: []any{r.DecideBy}})
	}

	return out
}

func (r *ProjectApproval) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectApproval) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectApprovalSignature) Clone() *ProjectApprovalSignature {
	dup := r
	if r.At != nil {
		v := *r.At
		dup.At = &v
	}

	return &dup
}

func (r ProjectApprovalSignature) Diff(cmp *ProjectApprovalSignature) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectApprovalSignature{}
	}
	if !reflect.DeepEqual(r.Role, cmp.Role) {
		out = append(out, &revisions.Change{Key: "role", Old: []any{cmp.Role}, New: []any{r.Role}})
	}

	if r.By != cmp.By {
		out = append(out, &revisions.Change{Key: "by", Old: []any{cmp.By}, New: []any{r.By}})
	}

	if !reflect.DeepEqual(r.At, cmp.At) {
		out = append(out, &revisions.Change{Key: "at", Old: []any{cmp.At}, New: []any{r.At}})
	}

	if r.Note != cmp.Note {
		out = append(out, &revisions.Change{Key: "note", Old: []any{cmp.Note}, New: []any{r.Note}})
	}

	return out
}

func (r *ProjectApprovalSignature) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectApprovalSignature) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectResourceManagement) Clone() *ProjectResourceManagement {
	dup := r
	if r.AI != nil {
		dup.AI = r.AI.Clone()
	}

	if r.Infra != nil {
		dup.Infra = r.Infra.Clone()
	}

	if r.Connections != nil {
		dup.Connections = make([]*ProjectPermittedConnection, len(r.Connections))
		copy(dup.Connections, r.Connections)
	}

	return &dup
}

func (r ProjectResourceManagement) Diff(cmp *ProjectResourceManagement) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectResourceManagement{}
	}
	if (r.AI == nil) != (cmp.AI == nil) {
		out = append(out, &revisions.Change{Key: "ai", Old: []any{cmp.AI}, New: []any{r.AI}})
	} else if r.AI != nil {
		for _, c := range r.AI.Diff(cmp.AI) {
			c.Key = "ai." + c.Key
			out = append(out, c)
		}
	}

	if (r.Infra == nil) != (cmp.Infra == nil) {
		out = append(out, &revisions.Change{Key: "infra", Old: []any{cmp.Infra}, New: []any{r.Infra}})
	} else if r.Infra != nil {
		for _, c := range r.Infra.Diff(cmp.Infra) {
			c.Key = "infra." + c.Key
			out = append(out, c)
		}
	}

	if !reflect.DeepEqual(r.Connections, cmp.Connections) {
		out = append(out, &revisions.Change{Key: "connections", Old: []any{cmp.Connections}, New: []any{r.Connections}})
	}

	return out
}

func (r *ProjectResourceManagement) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectResourceManagement) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectAIProviders) Clone() *ProjectAIProviders {
	dup := r
	if r.Providers != nil {
		dup.Providers = make([]string, len(r.Providers))
		copy(dup.Providers, r.Providers)
	}

	return &dup
}

func (r ProjectAIProviders) Diff(cmp *ProjectAIProviders) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectAIProviders{}
	}
	if !reflect.DeepEqual(r.Providers, cmp.Providers) {
		out = append(out, &revisions.Change{Key: "providers", Old: []any{cmp.Providers}, New: []any{r.Providers}})
	}

	if r.Default != cmp.Default {
		out = append(out, &revisions.Change{Key: "default", Old: []any{cmp.Default}, New: []any{r.Default}})
	}

	return out
}

func (r *ProjectAIProviders) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectAIProviders) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectInfrastructure) Clone() *ProjectInfrastructure {
	dup := r
	if r.Entries != nil {
		dup.Entries = make([]*ProjectInfrastructureEntry, len(r.Entries))
		copy(dup.Entries, r.Entries)
	}

	if r.BackupAt != nil {
		dup.BackupAt = make([]string, len(r.BackupAt))
		copy(dup.BackupAt, r.BackupAt)
	}

	return &dup
}

func (r ProjectInfrastructure) Diff(cmp *ProjectInfrastructure) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectInfrastructure{}
	}
	if !reflect.DeepEqual(r.Entries, cmp.Entries) {
		out = append(out, &revisions.Change{Key: "entries", Old: []any{cmp.Entries}, New: []any{r.Entries}})
	}

	if r.Backup != cmp.Backup {
		out = append(out, &revisions.Change{Key: "backup", Old: []any{cmp.Backup}, New: []any{r.Backup}})
	}

	if !reflect.DeepEqual(r.BackupAt, cmp.BackupAt) {
		out = append(out, &revisions.Change{Key: "backupAt", Old: []any{cmp.BackupAt}, New: []any{r.BackupAt}})
	}

	return out
}

func (r *ProjectInfrastructure) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectInfrastructure) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectInfrastructureEntry) Clone() *ProjectInfrastructureEntry {
	dup := r
	return &dup
}

func (r ProjectInfrastructureEntry) Diff(cmp *ProjectInfrastructureEntry) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectInfrastructureEntry{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Production != cmp.Production {
		out = append(out, &revisions.Change{Key: "production", Old: []any{cmp.Production}, New: []any{r.Production}})
	}

	if r.SelfHosted != cmp.SelfHosted {
		out = append(out, &revisions.Change{Key: "selfHosted", Old: []any{cmp.SelfHosted}, New: []any{r.SelfHosted}})
	}

	if r.Failover != cmp.Failover {
		out = append(out, &revisions.Change{Key: "failover", Old: []any{cmp.Failover}, New: []any{r.Failover}})
	}

	return out
}

func (r *ProjectInfrastructureEntry) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectInfrastructureEntry) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectMeta) Clone() *ProjectMeta {
	dup := r
	if r.Tags != nil {
		dup.Tags = make([]string, len(r.Tags))
		copy(dup.Tags, r.Tags)
	}

	if r.Privacy != nil {
		dup.Privacy = r.Privacy.Clone()
	}

	if r.QmsUpdatedAt != nil {
		v := *r.QmsUpdatedAt
		dup.QmsUpdatedAt = &v
	}

	return &dup
}

func (r ProjectMeta) Diff(cmp *ProjectMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectMeta{}
	}
	if r.Short != cmp.Short {
		out = append(out, &revisions.Change{Key: "short", Old: []any{cmp.Short}, New: []any{r.Short}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	if !reflect.DeepEqual(r.Tags, cmp.Tags) {
		out = append(out, &revisions.Change{Key: "tags", Old: []any{cmp.Tags}, New: []any{r.Tags}})
	}

	if r.Domain != cmp.Domain {
		out = append(out, &revisions.Change{Key: "domain", Old: []any{cmp.Domain}, New: []any{r.Domain}})
	}

	if (r.Privacy == nil) != (cmp.Privacy == nil) {
		out = append(out, &revisions.Change{Key: "privacy", Old: []any{cmp.Privacy}, New: []any{r.Privacy}})
	} else if r.Privacy != nil {
		for _, c := range r.Privacy.Diff(cmp.Privacy) {
			c.Key = "privacy." + c.Key
			out = append(out, c)
		}
	}

	if r.Qms != cmp.Qms {
		out = append(out, &revisions.Change{Key: "qms", Old: []any{cmp.Qms}, New: []any{r.Qms}})
	}

	if !reflect.DeepEqual(r.QmsUpdatedAt, cmp.QmsUpdatedAt) {
		out = append(out, &revisions.Change{Key: "qmsUpdatedAt", Old: []any{cmp.QmsUpdatedAt}, New: []any{r.QmsUpdatedAt}})
	}

	if r.QmsUpdatedBy != cmp.QmsUpdatedBy {
		out = append(out, &revisions.Change{Key: "qmsUpdatedBy", Old: []any{cmp.QmsUpdatedBy}, New: []any{r.QmsUpdatedBy}})
	}

	return out
}

func (r *ProjectMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectPrivacy) Clone() *ProjectPrivacy {
	dup := r
	return &dup
}

func (r ProjectPrivacy) Diff(cmp *ProjectPrivacy) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPrivacy{}
	}
	if r.GdprRole != cmp.GdprRole {
		out = append(out, &revisions.Change{Key: "gdprRole", Old: []any{cmp.GdprRole}, New: []any{r.GdprRole}})
	}

	if r.DpoUserID != cmp.DpoUserID {
		out = append(out, &revisions.Change{Key: "dpoUserID", Old: []any{cmp.DpoUserID}, New: []any{r.DpoUserID}})
	}

	if r.DpoEmail != cmp.DpoEmail {
		out = append(out, &revisions.Change{Key: "dpoEmail", Old: []any{cmp.DpoEmail}, New: []any{r.DpoEmail}})
	}

	if r.DpoPhone != cmp.DpoPhone {
		out = append(out, &revisions.Change{Key: "dpoPhone", Old: []any{cmp.DpoPhone}, New: []any{r.DpoPhone}})
	}

	if r.DpoAddress != cmp.DpoAddress {
		out = append(out, &revisions.Change{Key: "dpoAddress", Old: []any{cmp.DpoAddress}, New: []any{r.DpoAddress}})
	}

	return out
}

func (r *ProjectPrivacy) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPrivacy) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ProjectPermittedConnection) Clone() *ProjectPermittedConnection {
	dup := r
	return &dup
}

func (r ProjectPermittedConnection) Diff(cmp *ProjectPermittedConnection) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ProjectPermittedConnection{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "id", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Connector != cmp.Connector {
		out = append(out, &revisions.Change{Key: "connector", Old: []any{cmp.Connector}, New: []any{r.Connector}})
	}

	if r.Type != cmp.Type {
		out = append(out, &revisions.Change{Key: "type", Old: []any{cmp.Type}, New: []any{r.Type}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if r.ActionIfUnavailable != cmp.ActionIfUnavailable {
		out = append(out, &revisions.Change{Key: "actionIfUnavailable", Old: []any{cmp.ActionIfUnavailable}, New: []any{r.ActionIfUnavailable}})
	}

	if r.Replacement != cmp.Replacement {
		out = append(out, &revisions.Change{Key: "replacement", Old: []any{cmp.Replacement}, New: []any{r.Replacement}})
	}

	if r.IsAiSystem != cmp.IsAiSystem {
		out = append(out, &revisions.Change{Key: "isAiSystem", Old: []any{cmp.IsAiSystem}, New: []any{r.IsAiSystem}})
	}

	return out
}

func (r *ProjectPermittedConnection) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ProjectPermittedConnection) Value() (driver.Value, error) { return json.Marshal(r) }

const (
	ProjectStatusDraft      ProjectStatus = "draft"
	ProjectStatusActive     ProjectStatus = "active"
	ProjectStatusPublished  ProjectStatus = "published"
	ProjectStatusArchived   ProjectStatus = "archived"
	ProjectStatusSuspended  ProjectStatus = "suspended"
	ProjectStatusDeprecated ProjectStatus = "deprecated"
)

const (
	ProjectMemberRoleOrganisationOwner     ProjectMemberRole = "organisation-owner"
	ProjectMemberRoleProjectOwner          ProjectMemberRole = "project-owner"
	ProjectMemberRoleBuilder               ProjectMemberRole = "builder"
	ProjectMemberRoleGovernanceOwner       ProjectMemberRole = "governance-owner"
	ProjectMemberRoleExecutiveAuthority    ProjectMemberRole = "executive-authority"
	ProjectMemberRoleDataProtectionOfficer ProjectMemberRole = "data-protection-officer"
)

const (
	ProjectCapabilityRead    ProjectCapability = "read"
	ProjectCapabilityEdit    ProjectCapability = "edit"
	ProjectCapabilityRequest ProjectCapability = "request"
	ProjectCapabilityGrant   ProjectCapability = "grant"
)

func ParseProjectConfig(ss []string) (p ProjectConfig, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

func ParseProjectMeta(ss []string) (p ProjectMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

func ParseProjectApprovals(ss []string) (p ProjectApprovals, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}
