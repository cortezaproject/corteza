package types

import (
	"encoding/json"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/jmoiron/sqlx/types"
)

type (
	Credential struct {
		ID          uint64           `json:"credentialsID,string"`
		OwnerID     uint64           `json:"ownerID,string"`
		Label       string           `json:"label"`
		Kind        string           `json:"kind"`
		Credentials CredentialSecret `json:"-"`
		Meta        types.JSONText   `json:"-"`
		LastUsedAt  *time.Time       `json:"lastUsedAt,omitempty"`
		ExpiresAt   *time.Time       `json:"expiresAt,omitempty"`
		CreatedAt   time.Time        `json:"createdAt,omitempty"`
		UpdatedAt   *time.Time       `json:"updatedAt,omitempty"`
		DeletedAt   *time.Time       `json:"deletedAt,omitempty"`
	}

	// CredentialRaw is a credential's value as the database holds it,
	// sealed or not
	CredentialRaw struct {
		ID          uint64 `db:"id"`
		Credentials string `db:"credentials"`
	}

	CredentialRawSet []*CredentialRaw

	CredentialFilter struct {
		OwnerID     uint64           `json:"ownerID,string"`
		Kind        string           `json:"kind"`
		Credentials CredentialSecret `json:"credentials"`
		Deleted     filter.State     `json:"deleted"`
		Limit       uint
	}
)

func (u *Credential) Valid() bool {
	return u.ID > 0 && (u.ExpiresAt == nil || u.ExpiresAt.After(time.Now())) && u.DeletedAt == nil
}

func (u *Credential) Clone() *Credential {
	dup := *u
	if b, err := json.Marshal(u); err == nil {
		_ = json.Unmarshal(b, &dup)
	}
	return &dup
}
