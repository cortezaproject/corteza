package types

import (
	"database/sql/driver"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"time"

	"github.com/crusttech/human/server/pkg/sql"
	"github.com/jmoiron/sqlx/types"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/locale"
)

type (
	Module struct {
		ID        uint64 `json:"moduleID,string"`
		TenantID  uint64 `json:"tenantID,string,omitempty"`
		ProjectID uint64 `json:"projectID,string,omitempty"`
		Handle    string `json:"handle"`

		// collection of configurations for various subsystems that
		// use this module and how it affects their behaviour
		Config ModuleConfig `json:"config"`

		// @todo should be removed and placed into a separate subsystem
		//       mostly because we want to allow client apps to store
		//       application configs away from the module config
		//       using separate access-control
		Meta types.JSONText `json:"meta"`

		Fields ModuleFieldSet `json:"fields"`

		Labels map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		Issues []dal.Issue `json:"issues,omitempty"`

		NamespaceID uint64 `json:"namespaceID,string"`

		CreatedAt time.Time  `json:"createdAt,omitempty"`
		UpdatedAt *time.Time `json:"updatedAt,omitempty"`
		DeletedAt *time.Time `json:"deletedAt,omitempty"`

		CreatedByAgent uint64 `json:"createdByAgent,string,omitempty"`

		// Warning: value of this field is now handled via resource-translation facility
		//          struct field is kept for the convenience for now since it allows us
		//          easy encoding/decoding of the outgoing/incoming values
		Name string `json:"name"`

		// FixUses asks an update to take the fields it drops out of the lists
		// naming them, where the person may update what holds the list. It is
		// part of a request, never stored.
		FixUses bool `json:"-"`
	}

	ModuleConfig struct {
		// How and where the records of this module are stored in the database
		DAL ModuleConfigDAL `json:"dal"`

		// Record data privacy settings
		Privacy ModuleConfigDataPrivacy `json:"privacy"`

		Discovery ModuleConfigDiscovery `json:"discovery"`

		RecordRevisions ModuleConfigRecordRevisions `json:"recordRevisions"`

		// RecordDeDup value duplicate detection settings
		RecordDeDup ModuleConfigRecordDeDup `json:"recordDeDup"`
	}

	ModuleConfigDAL struct {
		ConnectionID uint64 `json:"connectionID,string"`

		Constraints map[string][]any `json:"constraints"`

		// model identifier (table, collection on the database)
		// can contain {{placeholders}}
		Ident string `json:"ident"`

		SystemFieldEncoding SystemFieldEncoding `json:"systemFieldEncoding"`
	}

	ModuleConfigRecordRevisions struct {
		// enable or disable revisions
		Enabled bool `json:"enabled"`

		// where are record revisions stored
		Ident string `json:"ident"`
	}

	ModuleConfigDataPrivacy struct {
		// Define the highest sensitivity level which
		// can be configured on the module fields
		SensitivityLevelID uint64 `json:"sensitivityLevelID,string,omitempty"`

		UsageDisclosure string `json:"usageDisclosure"`
	}

	ModuleConfigRecordDeDup struct {
		// strictly restrict record saving
		// 		otherwise show a warning with list of duplicated records
		Strict bool `json:"-"`

		// list of duplicate detection rules applied to module's fields
		Rules DeDupRuleSet `json:"rules,omitempty"`
	}

	ModuleConfigDiscovery struct {
		Public    DiscoveryResult `json:"public"`
		Private   DiscoveryResult `json:"private"`
		Protected DiscoveryResult `json:"protected"`
	}

	DiscoveryResult struct {
		Result []struct {
			Lang   string   `json:"lang"`
			Fields []string `json:"fields"`
		} `json:"result"`
	}

	ModuleFilter struct {
		ModuleID    []string `json:"moduleID"`
		TenantID    uint64   `json:"tenantID,string,omitempty"`
		ProjectID   uint64   `json:"projectID,string,omitempty"`
		NamespaceID uint64   `json:"namespaceID,string"`
		Query       string   `json:"query"`
		Handle      string   `json:"handle"`
		Name        string   `json:"name"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Module) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}
)

func (m Module) Clone() *Module {
	c := &m
	c.Fields = m.Fields.Clone()
	return c
}

// DiffState is the module as the action log diffs it: its fields keyed by
// name, so a removed or renamed field does not shift the ones after it.
func (m Module) DiffState() any {
	type plain Module
	fields := make(map[string]*ModuleField, len(m.Fields))
	for _, f := range m.Fields {
		fields[f.Name] = f
	}
	return struct {
		*plain
		Fields map[string]*ModuleField `json:"fields"`
	}{(*plain)(&m), fields}
}

// Dict exposes module attributes for RBAC contextual role evaluation.
func (m Module) Dict() map[string]interface{} {
	return projectaccess.DictOfData(projectaccess.InNamespace(m.ProjectID, m.NamespaceID), map[string]interface{}{
		"ID":             m.ID,
		"moduleID":       m.ID,
		"namespaceID":    m.NamespaceID,
		"handle":         m.Handle,
		"name":           m.Name,
		"createdAt":      m.CreatedAt,
		"createdByAgent": m.CreatedByAgent,
		"updatedAt":      m.UpdatedAt,
		"deletedAt":      m.DeletedAt,
	})
}

func (m Module) HasIssues() bool {
	return len(m.Issues) > 0
}

// We won't worry about fields at this point
func (m *Module) decodeTranslations(tt locale.ResourceTranslationIndex) {
	return
}

// We won't worry about fields at this point
func (m *Module) encodeTranslations() (out locale.ResourceTranslationSet) {
	return
}

func (m *Module) ModelRef() dal.ModelRef {
	return dal.ModelRef{
		ConnectionID: m.Config.DAL.ConnectionID,

		ResourceID: m.ID,

		ResourceType: ModuleResourceType,
		// @todo will use this for now but should probably change
		Resource: m.RbacResource(),
	}
}

// FindByHandle finds module by it's handle
func (set ModuleSet) FindByHandle(handle string) *Module {
	for i := range set {
		if set[i].Handle == handle {
			return set[i]
		}
	}

	return nil
}

func (c *ModuleConfig) Scan(src any) error          { return sql.ParseJSON(src, c) }
func (c ModuleConfig) Value() (driver.Value, error) { return json.Marshal(c) }

func ParseModuleConfig(ss []string) (m ModuleConfig, err error) {
	if len(ss) == 0 {
		return
	}

	err = json.Unmarshal([]byte(ss[0]), &m)
	return
}
