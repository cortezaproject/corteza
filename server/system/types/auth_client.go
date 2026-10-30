package types

import (
	"fmt"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/projectaccess"
)

type (
	AuthClientFilter struct {
		AuthClientID []string `json:"authClientID"`
		// ProjectID narrows to the clients of one project chain, by its root.
		ProjectID uint64 `json:"projectID,string"`

		Handle string `json:"handle"`
		Query  string `json:"query"`

		Deleted filter.State `json:"deleted"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*AuthClient) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}

	AuthConfirmedClient struct {
		UserID      uint64
		ClientID    uint64
		ConfirmedAt time.Time
	}

	AuthConfirmedClientFilter struct {
		UserID uint64
		Limit  uint
	}
)

func (r *AuthClient) String() string {
	switch {
	case r.Meta != nil && r.Meta.Name != "":
		return r.Meta.Name
	case r.Handle != "":
		return r.Handle
	default:
		return fmt.Sprintf("%d", r.ID)
	}
}

func (r AuthClient) Dict() map[string]interface{} {
	dict := map[string]interface{}{
		"ID":          r.ID,
		"labels":      r.Labels,
		"scope":       r.Scope,
		"validGrant":  r.ValidGrant,
		"redirectURI": r.RedirectURI,
		"trusted":     r.Trusted,
		"enabled":     r.Enabled,
		"validFrom":   r.ValidFrom,
		"expiresAt":   r.ExpiresAt,
		"ownedBy":     r.OwnedBy,
		"createdAt":   r.CreatedAt,
		"createdBy":   r.CreatedBy,
		"updatedAt":   r.UpdatedAt,
		"updatedBy":   r.UpdatedBy,
		"deletedAt":   r.DeletedAt,
		"deletedBy":   r.DeletedBy,
	}

	return projectaccess.DictOfChainSections(r.ProjectID, dict, AuthClientSections...)
}

// FindByHandle finds authClient by it's handle
func (set AuthClientSet) FindByHandle(handle string) *AuthClient {
	for i := range set {
		if set[i].Handle == handle {
			return set[i]
		}
	}

	return nil
}

// Verify reports whether the client may be used to obtain a token right now.
//
// A window is a window: the client is usable from ValidFrom until ExpiresAt,
// and outside that it is not.
func (r *AuthClient) Verify() error {
	switch {
	case r == nil || !r.Enabled:
		return fmt.Errorf("disabled")
	case r.ExpiresAt != nil && r.ExpiresAt.Before(time.Now()):
		return fmt.Errorf("expired")
	case r.ValidFrom != nil && r.ValidFrom.After(time.Now()):
		return fmt.Errorf("not yet valid")
	}

	return nil
}
