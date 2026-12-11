package types

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/crusttech/human/server/pkg/sql"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
)

type (
	User struct {
		ID        uint64   `json:"userID,string"`
		TenantID  uint64   `json:"tenantID,string,omitempty"`
		ProjectID uint64   `json:"projectID,string,omitempty"`
		Username  string   `json:"username"`
		Email     string   `json:"email"`
		Name      string   `json:"name"`
		Handle    string   `json:"handle"`
		Kind      UserKind `json:"kind"`

		UserGroupID uint64 `json:"userGroupID,string"`

		Meta *UserMeta `json:"meta"`

		EmailConfirmed bool `json:"emailConfirmed"`

		Labels map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		CreatedAt   time.Time  `json:"createdAt,omitempty"`
		UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
		SuspendedAt *time.Time `json:"suspendedAt,omitempty"`
		DeletedAt   *time.Time `json:"deletedAt,omitempty"`

		// Hold list of roles this user is member of.
		// we're using this for auth/identifier purposes, to support Roles() func
		// that satisfies Identifiable interface
		roles []uint64

		// What became of the invitation email sent when the user was created.
		// Set by the creation only, never stored.
		invite UserInvite
	}

	UserMeta struct {
		// User's profile avatar photo attachment ID
		AvatarID   uint64 `json:"avatarID,string"`
		AvatarKind string `json:"avatarKind,omitempty"`

		// User's avatar initial text and background color
		AvatarColor   string `json:"avatarColor,omitempty"`
		AvatarBgColor string `json:"avatarBgColor,omitempty"`

		// Empty for each means the system's: the browser's language, the
		// operating system's colour scheme, the system locale's direction
		PreferredLanguage string `json:"preferredLanguage"`
		Theme             string `json:"theme"`
		TextDirection     string `json:"textDirection,omitempty"`

		// Opts the user out of emails about comments that mention them
		MentionEmailsOff bool `json:"mentionEmailsOff,omitempty"`

		// The application `/` opens on entry for this user, over the
		// instance-wide home application
		HomeApplicationID uint64 `json:"homeApplicationID,string,omitempty"`

		// Where the user stands with the home page's welcome and, for someone
		// who can set the instance up, its setup wizard and checklist
		Onboarding *UserOnboarding `json:"onboarding,omitempty"`

		// User's security policy settings
		SecurityPolicy struct {
			// settings for multi-factor authentication
			MFA struct {
				// Enforce OTP on login
				EnforcedEmailOTP bool `json:"enforcedEmailOTP"`

				// Require OTP to be entered every time client is authorized
				//StrictEmailOTP bool `json:"strictEmailOTP"`

				// Is TOTP configured & enforced?
				EnforcedTOTP bool `json:"enforcedTOTP"`

				// Require OTP to be entered every time client is authorized
				//StrictTOTP bool `json:"strictTOTP"`
			} `json:"mfa"`
		} `json:"securityPolicy"`

		// The top-level keys a request sent, when decoded from one
		sent map[string]bool
	}

	UserFilter struct {
		UserID      []string `json:"userID"`
		TenantID    uint64   `json:"tenantID,string,omitempty"`
		ProjectID   uint64   `json:"projectID,string,omitempty"`
		RoleID      []string `json:"roleID"`
		UserGroupID uint64   `json:"userGroupID,string"`
		Query       string   `json:"query"`
		Email       string   `json:"email"`
		Username    string   `json:"username"`
		Handle      string   `json:"handle"`
		Kind        UserKind `json:"kind"`

		// Set to true if you want to get all kinds/types of users
		AllKinds bool `json:"anyKind"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		Deleted   filter.State `json:"deleted"`
		Suspended filter.State `json:"suspended"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*User) (bool, error) `json:"-"`

		MaskedEmailsEnabled bool `json:"-"`
		MaskedNamesEnabled  bool `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}

	UserKind string

	// UserInvite is the outcome of a new user's invitation email; empty when
	// none was due.
	UserInvite string
)

const (
	NormalUser UserKind = ""
	SystemUser UserKind = "sys"
)

const (
	UserInviteSent   UserInvite = "sent"
	UserInviteFailed UserInvite = "failed"
)

func (u User) String() string {
	return fmt.Sprintf("%d", u.ID)
}

func (u *User) Valid() bool {
	return u.ID > 0 && u.SuspendedAt == nil && u.DeletedAt == nil
}

func (u User) Identity() uint64 {
	return u.ID
}

func (u User) Roles() []uint64 {
	return u.roles
}

func (u *User) SetRoles(rr ...uint64) {
	u.roles = rr
}

func (u User) Invite() UserInvite {
	return u.invite
}

func (u *User) SetInvite(i UserInvite) {
	u.invite = i
}

func (u *User) Clone() *User {
	if u == nil {
		return nil
	}

	return &User{
		ID:             u.ID,
		TenantID:       u.TenantID,
		ProjectID:      u.ProjectID,
		Username:       u.Username,
		Email:          u.Email,
		Name:           u.Name,
		Handle:         u.Handle,
		Kind:           u.Kind,
		Meta:           u.Meta,
		EmailConfirmed: u.EmailConfirmed,
		Labels:         u.Labels,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
		SuspendedAt:    u.SuspendedAt,
		DeletedAt:      u.DeletedAt,
		roles:          u.roles,
	}
}

// UserOnboarding records what the user has closed on the home page, each as
// the time they did; nil is never
type UserOnboarding struct {
	WelcomeDismissedAt *time.Time `json:"welcomeDismissedAt,omitempty"`
	WizardClosedAt     *time.Time `json:"wizardClosedAt,omitempty"`
	ChecklistHiddenAt  *time.Time `json:"checklistHiddenAt,omitempty"`

	// The checklist was brought back; it is hidden only when hidden after this
	ChecklistShownAt *time.Time `json:"checklistShownAt,omitempty"`
}

func (meta *UserMeta) Value() (driver.Value, error) { return json.Marshal(meta) }

func (meta *UserMeta) Scan(src any) error {
	err := sql.ParseJSON(src, meta)
	meta.sent = nil
	return err
}

func (meta *UserMeta) UnmarshalJSON(b []byte) error {
	type plain UserMeta
	var (
		aux  plain
		keys map[string]json.RawMessage
	)

	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	if err := json.Unmarshal(b, &keys); err != nil {
		return err
	}

	*meta = UserMeta(aux)
	meta.sent = make(map[string]bool, len(keys))
	for k := range keys {
		meta.sent[k] = true
	}
	return nil
}

// KeepUnsent takes every field a decoded request left out from the stored
// meta; meta not decoded from a request is left as it is
func (meta *UserMeta) KeepUnsent(stored *UserMeta) {
	if meta.sent == nil || stored == nil {
		return
	}

	keep := func(key string, copy func()) {
		if !meta.sent[key] {
			copy()
		}
	}

	keep("avatarID", func() { meta.AvatarID = stored.AvatarID })
	keep("avatarKind", func() { meta.AvatarKind = stored.AvatarKind })
	keep("avatarColor", func() { meta.AvatarColor = stored.AvatarColor })
	keep("avatarBgColor", func() { meta.AvatarBgColor = stored.AvatarBgColor })
	keep("preferredLanguage", func() { meta.PreferredLanguage = stored.PreferredLanguage })
	keep("theme", func() { meta.Theme = stored.Theme })
	keep("textDirection", func() { meta.TextDirection = stored.TextDirection })
	keep("mentionEmailsOff", func() { meta.MentionEmailsOff = stored.MentionEmailsOff })
	keep("homeApplicationID", func() { meta.HomeApplicationID = stored.HomeApplicationID })
	keep("onboarding", func() { meta.Onboarding = stored.Onboarding })
	keep("securityPolicy", func() { meta.SecurityPolicy = stored.SecurityPolicy })
}

func ParseUserMeta(ss []string) (p *UserMeta, err error) {
	p = &UserMeta{}

	if len(ss) > 0 {
		return
	}

	return p, json.Unmarshal([]byte(ss[0]), &p)
}
