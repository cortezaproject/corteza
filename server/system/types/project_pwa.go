package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectPwaFilter is the hand-written counterpart of the filter.struct
	// block in system/project_pwa.cue.
	ProjectPwaFilter struct {
		ProjectPwaID []uint64 `json:"projectPwaID"`
		TenantID     uint64   `json:"tenantID,string,omitempty"`
		ProjectID    uint64   `json:"projectID,string,omitempty"`
		Access       string   `json:"access,omitempty"`
		Query        string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectPwa) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

const (
	PwaStoreIndexedDB = "indexeddb"
	PwaStoreCache     = "cache"
	PwaStoreLocal     = "local"
	PwaStoreOPFS      = "opfs"

	// A store's encryption: with a key from the @Human session, with a
	// non-extractable device key, or none.
	PwaEncryptionSession = "session"
	PwaEncryptionDevice  = "device"
	PwaEncryptionNone    = "none"
)

// PwaStoreKinds are where a PWA can keep data on the device.
var PwaStoreKinds = []string{PwaStoreIndexedDB, PwaStoreCache, PwaStoreLocal, PwaStoreOPFS}

// PwaEncryptions are how a store can be encrypted at rest.
var PwaEncryptions = []string{PwaEncryptionSession, PwaEncryptionDevice, PwaEncryptionNone}

// PwaControls are the security controls a PWA can have, in the order they
// are listed.
var PwaControls = []ExternalControl{
	{"https", "all"},
	{"csp", "all"},
	{"tokens", "all"},
	{"swscope", "all"},
	{"cachepd", "all"},
	{"wipe", ExternalAccessSignIn},
	{"session", ExternalAccessSignIn},
	{"rate", ExternalAccessPublic},
	{"scope", ExternalAccessPublic},
}

// IsPwaControl reports whether key names a PWA control.
func IsPwaControl(key string) bool { return isControl(PwaControls, key) }

// RequiredControls are the controls the PWA's access requires.
func (p ProjectPwa) RequiredControls() []string {
	return requiredControls(PwaControls, p.Access)
}

// Requirements are the PWA's four go-live requirements, given the auth client
// it links (nil when none, or when the link names no live client). A PWA
// signs its users in, so only a client people sign in through meets the
// first. Secure by design is every store declared and encrypted, and every
// control its access requires in place.
func (p ProjectPwa) Requirements(client *AuthClient) []ProjectExternalRequirement {
	sec := ProjectExternalRequirement{
		Key:      "sec",
		Missing:  missingControls(p.RequiredControls(), p.Meta.Controls),
		NoStores: len(p.Meta.Stores) == 0,
	}
	for _, st := range p.Meta.Stores {
		if st.Encryption != PwaEncryptionSession && st.Encryption != PwaEncryptionDevice {
			sec.Plain = append(sec.Plain, st.Name)
		}
	}
	sec.Met = len(sec.Missing) == 0 && len(sec.Plain) == 0 && !sec.NoStores

	return []ProjectExternalRequirement{
		authRequirement(client, true),
		sec,
		codeRequirement(p.Meta.Source),
		maintRequirement(p.Meta.Maintainer),
	}
}
