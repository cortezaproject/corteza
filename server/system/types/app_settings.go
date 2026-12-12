package types

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const (
	oidcProviderPrefix = "openid-connect." // must match const in "github.com/crusttech/human/server/auth/external" external.go

	ExternalProviderUsageIdentity = "identity"
	ExternalProviderUsageAPI      = "api"
)

type (
	// DeskQueueSettings is who owns a Service Desk queue and the month its
	// handling is next reviewed ("2026-12").
	DeskQueueSettings struct {
		OwnerID  string `json:"ownerID"`
		ReviewOn string `json:"reviewOn"`
	}

	// MessagingAssistantSettings say what a mention of @Human in a conversation
	// does: whether anything answers, which agent (the shipped assistant when
	// unset), whose access the answer is read with (the asker's when unset),
	// and how many earlier messages the agent is given (20 when unset).
	MessagingAssistantSettings struct {
		Disabled        bool   `json:"disabled,omitempty"`
		AgentID         string `json:"agentID,omitempty"`
		RunAs           string `json:"runAs,omitempty"`
		ContextMessages *int   `json:"contextMessages,omitempty"`
	}

	// AssistantPlaceSettings say what one place that asks @Human starts with:
	// the agent (the shipped assistant when unset, or when it is not offered
	// to the person) and whether someone offered others may pick one.
	AssistantPlaceSettings struct {
		AgentID      string `json:"agentID,omitempty"`
		PickDisabled bool   `json:"pickDisabled,omitempty"`
	}

	// DeskSLASettings are the Service Desk's service levels: the standard
	// policy's targets by priority, the percent of a target that warns, and
	// whether each wait stops the clocks. Each unset part takes its default.
	DeskSLASettings struct {
		// First response and resolution targets in minutes, by priority ("high").
		Targets map[string][2]int `json:"targets,omitempty"`
		WarnPct int               `json:"warnPct,omitempty"`

		PauseCustomer   *bool `json:"pauseCustomer,omitempty"`
		PauseThirdParty *bool `json:"pauseThirdParty,omitempty"`

		// The user told when a clock passes its deadline.
		EscalateTo string `json:"escalateTo"`

		// The priority each impact and urgency give; unset is the default.
		Matrix *PriorityMatrix `json:"matrix,omitempty"`
	}

	// DeskApprovalSettings are the decision targets of gate requests: a
	// normal change in days, an emergency in hours. Unset is the default.
	DeskApprovalSettings struct {
		NormalDays     int `json:"normalDays,omitempty"`
		EmergencyHours int `json:"emergencyHours,omitempty"`
	}

	// DeskIntakeSettings are the channels a request logged at the desk can
	// be received by; none saved yet means DefaultDeskChannels.
	DeskIntakeSettings struct {
		Channels []DeskChannel `json:"channels"`
	}

	// DeskChannel is one way a request reaches the desk. A live-contact
	// channel is one where the agent spoke to the requester, so logging the
	// request is its first response.
	DeskChannel struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Enabled     bool   `json:"enabled"`
		LiveContact bool   `json:"liveContact"`
	}

	// PriorityMatrix is an impact × urgency table: the row is the impact,
	// the column the urgency (high, medium, low), each cell a priority from
	// 1 (critical) to 4 (low).
	PriorityMatrix [3][3]int

	// DeskChange is one save of the Service Desk settings: who made it, when,
	// what it changed and why.
	DeskChange struct {
		At      time.Time           `json:"at"`
		By      uint64              `json:"by,string"`
		Changes []DeskSettingChange `json:"changes"`
		Reason  string              `json:"reason"`
	}

	// DeskSettingChange is one value a save changed: "sla.targets.high.resolve",
	// "sla.warnPct", "sla.pauseCustomer" or "queues.first_line.ownerID", from
	// old to new as text.
	DeskSettingChange struct {
		Field string `json:"field"`
		Old   string `json:"old"`
		New   string `json:"new"`
	}

	// AppSettings type is structured representation of all application settings
	//
	// Raw settings keys are hyphen (kebab) case, separated with a dot (.) that indicates sub-level
	// JSON properties for settings are NOT converted (lower-cased, etc...)
	// Use `json:"-"` tag to hide settings on REST endpoint
	AppSettings struct {
		Privacy struct {
			Mask struct {
				// Enable masking of user's email (value replaced with ######)
				Email bool

				// Enable masking of user's name (value replaced with ######)
				Name bool
			}
		} `json:"-"`

		// Service Desk settings
		Desk struct {
			// Each queue's owner and next review, by the queue ("first_line").
			Queues map[string]DeskQueueSettings `kv:"queues,final" json:"queues"`
			// The service levels requests are raised with.
			SLA DeskSLASettings `kv:"sla,final" json:"sla"`
			// The triage advisor: off unless switched on.
			Advisor DeskAdvisorSettings `kv:"advisor,final" json:"advisor"`
			// The decision target of each change type of a gate request.
			Approvals DeskApprovalSettings `kv:"approvals,final" json:"approvals"`
			// The intake channels New request offers.
			Intake DeskIntakeSettings `kv:"intake,final" json:"intake"`
			// Every save of these settings, newest first.
			ChangeLog []DeskChange `kv:"change-log,final" json:"changeLog"`
		} `kv:"desk" json:"desk"`

		Notification struct {
			// Minutes a mention notification stays unread before it is emailed
			MentionEmailDelay int `kv:"mention-email-delay" json:"mentionEmailDelay"`

			// Turns comment mention emails off for the whole instance
			MentionEmailsDisabled bool `kv:"mention-emails-disabled" json:"mentionEmailsDisabled"`

			// Template a mention email's body is rendered with; the built-in
			// notification_mention_content when unset
			MentionEmailTemplateID string `kv:"mention-email-template-id" json:"mentionEmailTemplateID"`
		} `json:"notification"`

		Messaging struct {
			// Turns messaging between people off for the whole instance
			Disabled bool `kv:"disabled" json:"disabled"`

			// Mentions and replies ring no bell: they show as the room's unread count only
			MentionBellsDisabled bool `kv:"mention-bells-disabled" json:"mentionBellsDisabled"`

			// A mention's unread bell is never emailed
			MentionEmailsDisabled bool `kv:"mention-emails-disabled" json:"mentionEmailsDisabled"`

			// Turns @room off: a mention of a whole room tells nobody
			RoomMentionsDisabled bool `kv:"room-mentions-disabled" json:"roomMentionsDisabled"`

			// Minutes a conversation's unread mention waits before it is emailed; 10 when unset
			MentionEmailDelay int `kv:"mention-email-delay" json:"mentionEmailDelay"`

			// Template a conversation mention email's body is rendered with;
			// the built-in notification_mention_content when unset
			MentionEmailTemplateID string `kv:"mention-email-template-id" json:"mentionEmailTemplateID"`

			// What answers a mention of @Human in a conversation.
			Assistant MessagingAssistantSettings `kv:"assistant,final" json:"assistant"`

			// Rooms keep the name and icon they were started with
			RoomNameFixed bool `kv:"room-name-fixed" json:"roomNameFixed"`

			// Rooms keep the people they were started with
			RoomPeopleFixed bool `kv:"room-people-fixed" json:"roomPeopleFixed"`

			// Rooms may choose their own assistant and how much it reads
			RoomAssistant bool `kv:"room-assistant" json:"roomAssistant"`

			// Keeps how far each person has read from the others in a room
			ReadReceiptsHidden bool `kv:"read-receipts-hidden" json:"readReceiptsHidden"`
		} `kv:"messaging" json:"messaging"`

		// Asking @Human from Home, the top bar and the Assistant app.
		Assistant struct {
			// Turns the assistant off for the whole instance: no Ask on Home,
			// no top bar button or drawer, no Assistant page
			Disabled bool `kv:"disabled" json:"disabled"`

			// What Home's Ask starts with and whether people pick another
			Home AssistantPlaceSettings `kv:"home,final" json:"home"`

			// What the Assistant and its drawer start a new chat with and
			// whether New chat offers another
			Chat AssistantPlaceSettings `kv:"chat,final" json:"chat"`
		} `kv:"assistant" json:"assistant"`

		Promotion struct {
			// Hosts an import may fetch an export link from, as host or
			// host:port; nothing is fetched while it is empty
			FetchHosts []string `kv:"fetch-hosts" json:"fetchHosts"`
		} `kv:"promotion" json:"promotion"`

		SMTP struct {
			Servers []SmtpServers `json:"-" kv:"servers,final"`
		} `json:"-" kv:"smtp"`

		Auth struct {
			Internal struct {
				// Is internal authentication (username + password) enabled
				Enabled bool `json:"enabled"`

				Signup struct {
					// Can users register
					Enabled bool `json:"enabled"`

					// Users must confirm their emails when signing-up
					EmailConfirmationRequired bool `kv:"email-confirmation-required" json:"emailConfirmationRequired"`
				} `json:"signup"`

				// Can users reset their passwords
				PasswordReset struct {
					Enabled bool `json:"enabled"`
				} `json:"passwordReset" kv:"password-reset"`

				// Enabled emails every account added for a person a link to set a
				// password and sign in; Expires is how many hours any such link lasts.
				SendUserInviteEmail struct {
					Enabled bool
					Expires uint
				} `kv:"send-user-invite-email" json:"sendUserInviteEmail"`

				// PasswordCreate setting for create password for user via generated link with token
				// If user has no password then link redirects to create password page
				// Otherwise it redirects to profile page of that user
				// link can be generated through useradd cli command with `make-password-link` flag
				PasswordCreate struct {
					Enabled bool
					Expires uint
				} `json:"-" kv:"password-create"`

				// Splits credentials check into 2 parts
				// If user has password credentials it offers him to enter the password
				// Otherwise we offer the user to choose among the enabled external providers
				// If only one ext. provider is enabled, user is automatically redirected there
				SplitCredentialsCheck bool `json:"splitCredentialsCheck" kv:"split-credentials-check"`

				PasswordConstraints PasswordConstraints `kv:"password-constraints" json:"passwordConstraints"`

				ProfileAvatar struct{ Enabled bool } `kv:"profile-avatar" json:"profile-avatar"`
			} `json:"internal"`

			External struct {
				// Is external authentication
				Enabled bool `json:"enabled"`

				// Saml
				Saml struct {
					Enabled bool `json:"enabled"`

					// IdP name used on the login form
					Name string `kv:"name" json:"name"`

					// SAML certificate
					Cert string `kv:"cert" json:"-"`

					// SAML certificate private key
					Key string `kv:"key" json:"-"`

					// Sign the AuthnRequest sent to the identity provider
					SignRequests bool `kv:"sign-requests" json:"-"`

					// Signature method for signing
					SignMethod string `kv:"sign-method" json:"-"`

					// Post or redirect binding
					Binding string `kv:"binding" json:"-"`

					// Identity provider settings
					IDP struct {
						URL string `kv:"url"`

						// identifier payload from idp
						IdentName       string `kv:"ident-name"`
						IdentHandle     string `kv:"ident-handle"`
						IdentIdentifier string `kv:"ident-identifier"`
					} `kv:"idp" json:"-"`

					Security ExternalAuthProviderSecurity `json:"-" kv:"security,final"`
				} `json:"saml"`

				// all external providers we know
				Providers ExternalAuthProviderSet `json:"providers"`
			} `json:"external"`

			AutoLogOut struct {
				Enabled bool `kv:"enabled" json:"enabled"`
				Timeout int  `kv:"timeout" json:"timeout"`
			} `json:"autoLogout" kv:"auto-logout"`

			MultiFactor struct {
				EmailOTP struct {
					// Can users use email for MFA
					Enabled bool `json:"enabled"`

					// Is MFA with email enforced?
					Enforced bool `json:"enforced"`

					// Require fresh Email OTP on every client authorization
					// Strict bool

					Expires uint `json:"expires"`
				} `kv:"email-otp" json:"emailOTP"`

				TOTP struct {
					// Can users use TOTP for MFA
					Enabled bool `json:"enabled"`

					// Is MFA with TOTP enforced?
					Enforced bool `json:"enforced"`

					// Require fresh TOTP on every client authorization
					// Strict bool

					// TOTP issuer, defaults to "@Human"
					Issuer string `json:"-"`
				} `kv:"totp" json:"totp"`
			} `json:"multiFactor" kv:"multi-factor"`

			Mail struct {
				FromAddress string `kv:"from-address"`
				FromName    string `kv:"from-name"`
			} `json:"-"`

			// Auth Background Image settings
			UI struct {
				BackgroundImageSrc string `kv:"background-image-src" json:"backgroundImageSrc"`
				Styles             string `kv:"styles" json:"styles"`
			} `kv:"ui" json:"ui"`
		} `json:"auth"`

		// What the organisation declares of how its data is protected, where
		// the server cannot see it for itself
		Encryption struct {
			CipherSuites    string `kv:"cipher-suites" json:"cipherSuites"`
			HSTS            string `kv:"hsts" json:"hsts"`
			InternalTraffic string `kv:"internal-traffic" json:"internalTraffic"`
			Backups         string `kv:"backups" json:"backups"`
			KeyRotation     string `kv:"key-rotation" json:"keyRotation"`
			Secrets         string `kv:"secrets" json:"secrets"`
			Deletion        string `kv:"deletion" json:"deletion"`
		} `json:"encryption"`

		Connection struct {
			// OAuth apps used by catalog connections' oauth2_authorization_code flow.
			// A separate registry from auth.external.providers (SSO login): keyed by the
			// connector blueprint's oauthApp name, holding only client id/secret plus one
			// shared redirect URL. Scopes/authURL/tokenURL come from the blueprint.
			OAuth struct {
				RedirectURL string                `kv:"redirect-url" json:"redirectURL"`
				Apps        ConnectionOAuthAppSet `json:"apps"`
			} `kv:"oauth" json:"oauth"`
		} `json:"connection"`

		Compose struct {
			// Compose UI settings
			UI struct {
				// Sidebar specific settings
				Sidebar struct {
					// Hide namespace list
					HideNamespaceList bool `json:"hideNamespaceList"`

					// Hide namespace link at the end of the list
					HideNamespaceListLink bool `json:"hideNamespaceListLink"`
				} `kv:"sidebar,final" json:"sidebar"`

				// Record toolbar specific settings
				RecordToolbar struct {
					HideNew    bool `json:"hideNew"`
					HideEdit   bool `json:"hideEdit"`
					HideSubmit bool `json:"hideSubmit"`
					HideDelete bool `json:"hideDelete"`
					HideClone  bool `json:"hideClone"`
					HideBack   bool `json:"hideBack"`
				} `kv:"record-toolbar,final" json:"record-toolbar"`
			} `kv:"ui" json:"ui"`

			// Namespace related settings
			Namespace struct {
				// Only governed projects: a namespace exists only as a
				// project's, and none is created, cloned or imported on its own.
				GovernedOnly bool `kv:"governed-only" json:"governedOnly"`

				// Namespace logos
				Attachments struct {
					// What is max size (in MB, so: MaxSize x 2^20)
					MaxSize uint `kv:"max-size"`

					// List of mime-types we support; empty allows the image
					// types a logo can be
					Mimetypes []string
				}
			} `kv:"namespace" json:"namespace"`

			// Record related settings
			Record struct {
				// @todo implementation
				Attachments struct {
					// What is max size (in MB, so: MaxSize x 2^20)
					MaxSize uint `kv:"max-size"`

					// List of mime-types we support,
					Mimetypes []string
				}
			}

			// Page related settings
			Page struct {
				// @todo implementation
				Attachments struct {
					// What is max size (in MB, so: MaxSize x 2^20)
					MaxSize uint `kv:"max-size"`

					// List of mime-types we support,
					Mimetypes []string
				}
			}

			// Icon related settings
			Icon struct {
				// @todo implementation
				Attachments struct {
					// What is max size (in MB, so: MaxSize x 2^20)
					MaxSize uint `kv:"max-size"`

					// List of mime-types we support,
					Mimetypes []string
				}
			}
		} `kv:"compose" json:"compose"`

		// Federation settings
		Federation struct {
			// This only holds the value of FEDERATION_ENABLED for now
			//
			Enabled bool `kv:"-" json:"enabled"`
		} `kv:"federation" json:"federation"`

		// Integration gateway settings
		Apigw ApigwSettings `kv:"apigw" json:"apigw"`

		CodeSnippets []struct{ CodeSnippet } `kv:"code-snippets" json:"codeSnippets"`

		// UserInterface settings
		UI struct {
			MainLogo string `kv:"main-logo" json:"mainLogo"`
			IconLogo string `kv:"icon-logo" json:"iconLogo"`

			// Dark-theme counterparts; empty means the light asset serves both themes
			MainLogoDark string `kv:"main-logo-dark" json:"mainLogoDark"`
			IconLogoDark string `kv:"icon-logo-dark" json:"iconLogoDark"`

			Sidebar struct {
				// General sidebar settings
				Disabled bool `json:"disabled"`
			} `kv:"sidebar,final" json:"sidebar"`

			Studio struct {
				Themes    []struct{ Theme } `kv:"themes" json:"themes"`
				CustomCSS []struct{ Theme } `kv:"custom-css" json:"customCSS"`
			} `kv:"studio" json:"studio"`

			Topbar struct {
				HideAppSelector        bool `json:"hideAppSelector"`
				HideProfile            bool `json:"hideProfile"`
				HideChangePasswordLink bool `json:"hideChangePasswordLink"`
				HideProfileLink        bool `json:"hideProfileLink"`
				HideThemeSelector      bool `json:"hideThemeSelector"`
				HideNotifications      bool `json:"hideNotifications"`
				// Leaves the Messaging button and its drawer out of the bar;
				// shown in Appearance as Show Messaging, switched off.
				HideMessagingSidebar bool `json:"hideMessagingSidebar"`
				ShowDrafts           bool `json:"showDrafts"`
				ShowSearch           bool `json:"showSearch"`

				ProfileLinks []struct {
					Handle string `json:"handle"`
					URL    string `json:"url"`
					NewTab bool   `json:"newTab"`
				} `json:"profileLinks"`

				PageButtons []struct {
					Label       string `json:"label"`
					URL         string `json:"url"`
					URLMatch    string `json:"urlMatch"`
					NewTab      bool   `json:"newTab"`
					Description string `json:"description"`
				} `json:"pageButtons"`
			} `kv:"topbar,final" json:"topbar"`

			Charts struct {
				ColorSchemes []ChartColorScheme `kv:"colorSchemes" json:"colorSchemes"`
			} `kv:"charts" json:"charts"`

			Location struct {
				GeoSearchProvider string `json:"geoSearchProvider"`
				GeoSearchApiKey   string `json:"geoSearchApiKey"`
			} `kv:"location,final" json:"location"`
		} `kv:"ui" json:"ui"`

		ResourceTranslations struct {
			// List of all languages (resource translations) enabled and
			// available for resource translations (these are module names,
			// field labels, descriptions, ...)

			// This is always a subset of all languages available
			// in @Human instance (LOCALE_LANGUAGES)
			//
			// Note: later, we will enable this to contain languages
			//       that are not part of LOCALE_LANGUAGES
			//
			// 1st language in the set is also a default one
			//
			// IsEmpty slice defaults to LOCALE_LANGUAGES
			Languages []string `kv:"languages" json:"languages"`
		} `kv:"resource-translations" json:"resourceTranslations"`

		Discovery struct {
			// Enable indexing
			Enabled bool `kv:"enabled" json:"enabled"`

			SystemUsers struct {
				// Enable indexing of users
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"system-users" json:"system-users"`

			SystemApplications struct {
				// Enable indexing of applications
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"system-applications" json:"system-applications"`

			SystemRoles struct {
				// Enable indexing of roles
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"system-roles" json:"system-roles"`

			SystemTemplates struct {
				// Enable indexing of templates
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"system-templates" json:"system-templates"`

			AutomationWorkflows struct {
				// Enable indexing of workflows
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"automation-workflows" json:"automation-workflows"`

			ComposeNamespaces struct {
				// Enable indexing of compose namespaces
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"compose-namespaces" json:"compose-namespaces"`

			ComposeCharts struct {
				// Enable indexing of compose charts
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"compose-charts" json:"compose-charts"`

			ComposePages struct {
				// Enable indexing of compose pages
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"compose-pages" json:"compose-pages"`

			ComposeModules struct {
				// Enable indexing of compose modules
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"compose-modules" json:"compose-modules"`

			ComposeRecords struct {
				// Enable indexing of compose records
				Enabled bool `kv:"enabled" json:"enabled"`
			} `kv:"compose-records" json:"compose-records"`
		} `kv:"discovery" json:"discovery"`
	}

	ExternalAuthProviderSet []*ExternalAuthProvider

	ExternalAuthProvider struct {
		Enabled     bool   `json:"enabled"`
		Handle      string `json:"handle"`
		Label       string `json:"label"`
		Key         string `json:"-"`
		Secret      string `json:"-"`
		Scope       string `json:"scope"`
		RedirectUrl string `json:"-" kv:"redirect"`
		IssuerUrl   string `json:"-" kv:"issuer"`
		Weight      int    `json:"-"`

		// potentially just use home-brew scopes?
		Usage []string `json:"usage" kv:"usage"`

		Security ExternalAuthProviderSecurity `json:"-" kv:"security,final"`
	}

	ExternalAuthProviderSecurity struct {
		// Subset of roles, permitted to be used with this client
		// when authorizing via this auth provider.
		//
		// IDs are intentionally stored as strings to support JS (int64 only)
		//
		PermittedRoles []string `json:"permittedRoles,omitempty"`

		// Subset of roles, prohibited to be used with this client
		// when authorizing via this auth provider.
		//
		// IDs are intentionally stored as strings to support JS (int64 only)
		//
		ProhibitedRoles []string `json:"prohibitedRoles,omitempty"`

		// Set of additional roles that are forced on this user
		// when authorizing via this auth provider.
		//
		// IDs are intentionally stored as strings to support JS (int64 only)
		ForcedRoles []string `json:"forcedRoles,omitempty"`

		// Map external roles or groups to internal
		//
		// If IdP provides a list of roles (groups) along side authenticated user
		// these roles can be mapped to the valid local roles
		//
		// @todo implement mapped roles
		// MappedRoles map[string]string `json:"mappedRoles,omitempty"`
	}

	Theme struct {
		ID     string `json:"id"`
		Values string `json:"values"`
	}

	CodeSnippet struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Script  string `json:"script"`
		Enabled bool   `json:"enabled"`
	}

	SmtpServers struct {
		Host          string `json:"host"`
		Port          int    `json:"port,string"`
		User          string `json:"user"`
		Pass          string `json:"pass"`
		From          string `json:"from"`
		TlsInsecure   bool   `json:"tlsInsecure"`
		TlsServerName string `json:"tlsServerName"`
	}

	ApigwSettings struct {
		Enabled bool `kv:"enabled" json:"enabled"`

		Profiler struct {
			Enabled bool `kv:"enabled" json:"enabled"`
			Global  bool `kv:"global" json:"global"`
		} `kv:"profiler" json:"profiler"`

		Proxy struct {
			FollowRedirects bool          `kv:"follow-redirects" json:"follow-redirects"`
			OutboundTimeout time.Duration `kv:"outbound-timeout" json:"outbound-timeout"`
		} `kv:"proxy" json:"proxy"`
	}

	PasswordConstraints struct {
		// Should the environment not enforce the constraints
		PasswordSecurity bool `kv:"-" json:"passwordSecurity"`

		// The min password length
		MinLength uint `kv:"min-length" json:"minLength"`

		// Minimum number of uppercase letters in password
		MinUpperCase uint `kv:"min-upper-case" json:"minUpperCase"`

		// Minimum number of lowercase letters in password
		MinLowerCase uint `kv:"min-lower-case" json:"minLowerCase"`

		// The min number of numeric characters
		MinNumCount uint `kv:"min-num-count" json:"minNumCount"`

		// The min number of special characters
		MinSpecialCount uint `kv:"min-special-count" json:"minSpecialCount"`
	}
)

// WithDefaults sets defaults on copy (!!) of settings
// to avoid any unintended corruption or leaks
func (cs AppSettings) WithDefaults() *AppSettings {
	if len(strings.TrimSpace(cs.UI.IconLogo)) == 0 {
		cs.UI.IconLogo = "/assets/icon.svg"
	}
	if len(strings.TrimSpace(cs.UI.MainLogo)) == 0 {
		cs.UI.MainLogo = "/assets/logo.svg"

		// The built-in dark wordmark only stands in for the built-in light one;
		// a custom light logo serves the dark theme until a dark one is uploaded.
		if len(strings.TrimSpace(cs.UI.MainLogoDark)) == 0 {
			cs.UI.MainLogoDark = "/assets/logo-dark.svg"
		}
	}

	return &cs
}

func (set *ExternalAuthProvider) ValidConfiguration() bool {
	if !set.Enabled || set.Handle == "" || set.Key == "" || set.Secret == "" {
		return false
	}

	if strings.HasPrefix(set.Handle, oidcProviderPrefix) && set.IssuerUrl == "" {
		// OIDC IdPs need to have issuer URL
		return false
	}

	return true
}

// DecodeKV translates settings' KV into internal system external auth settings
func (set *ExternalAuthProviderSet) DecodeKV(kv SettingsKV, prefix string) (err error) {
	if *set == nil {
		*set = ExternalAuthProviderSet{}
	}

	// create standard provider set
	permanent := map[string]bool{"github": true, "facebook": true, "google": true, "linkedin": true, "nylas": true}
	// and make a working copy
	providers := make(map[string]bool)
	for k, v := range permanent {
		providers[k] = v
	}

	// remove prefix
	kv = kv.CutPrefix(prefix + ".")

	// add all additional providers (prefixed with "openid-connect.")
	for p := range kv {
		if !strings.HasPrefix(p, oidcProviderPrefix) {
			continue
		}

		l := len(oidcProviderPrefix)
		dotPos := strings.Index(p[l:], ".") + l
		if dotPos > 0 {
			providers[p[:dotPos]] = true
		}
	}

	// go over all added providers again add decode KV into each one
	for handle := range providers {
		p := (*set).FindByHandle(handle)
		if p == nil {
			p = &ExternalAuthProvider{Handle: handle}
			*set = append(*set, p)
		}

		err = DecodeKV(kv.CutPrefix(handle+"."), p)
		if err != nil {
			return
		}
	}

	// Cleanup
	var clean = ExternalAuthProviderSet{}
	for _, p := range *set {
		if p.empty() && !permanent[p.Handle] {
			continue
		}

		if p.Label == "" {
			switch p.Handle {
			case "github":
				p.Label = "GitHub"
			case "nylas":
				p.Label = "Nylas"
			case "linkedin":
				p.Label = "LinkedIn"
			case "corteza-iam", "corteza", "corteza-one":
				// Some legacy provider naming
				p.Label = "Single sign-on"
			case "crust-iam", "crust", "crust-unify":
				// Some legacy provider naming
				p.Label = "Crust IAM"
			default:
				if strings.HasPrefix(p.Handle, oidcProviderPrefix) {
					p.Label = strings.Title(p.Handle[len(oidcProviderPrefix):])
				} else {
					p.Label = strings.Title(p.Handle)
				}
			}
		}

		clean = append(clean, p)
	}

	*set = clean

	return
}

func (set ExternalAuthProviderSet) FindByHandle(handle string) *ExternalAuthProvider {
	for p := range set {
		if set[p].Handle == handle {
			return set[p]
		}
	}

	return nil
}

type (
	// ConnectionOAuthApp is one instance-configured OAuth app used by catalog
	// connections' oauth2_authorization_code flow, keyed by the connector
	// blueprint's oauthApp name. It holds the provider-level config (client
	// id/secret, endpoints, consent params, PKCE, identity endpoint) — everything
	// that is identical across that provider's connectors. Only the per-connector
	// scopes come from the blueprint.
	ConnectionOAuthApp struct {
		Handle             string `json:"handle"`
		ClientID           string `json:"-" kv:"client-id"`
		ClientSecret       string `json:"-" kv:"client-secret"`
		AuthURL            string `json:"authURL" kv:"auth-url"`
		TokenURL           string `json:"tokenURL" kv:"token-url"`
		AuthParams         string `json:"authParams" kv:"auth-params"` // JSON object of extra consent-URL params
		PKCE               bool   `json:"pkce" kv:"pkce"`
		IdentityURL        string `json:"identityURL" kv:"identity-url"`
		IdentityEmailField string `json:"identityEmailField" kv:"identity-email-field"`
	}

	ConnectionOAuthAppSet []*ConnectionOAuthApp
)

var _ KVDecoder = &ConnectionOAuthAppSet{}

func (set ConnectionOAuthAppSet) FindByHandle(handle string) *ConnectionOAuthApp {
	for _, app := range set {
		if app != nil && app.Handle == handle {
			return app
		}
	}

	return nil
}

// DecodeKV reads apps from settings keyed as connection.oauth.apps.<handle>.<field>.
func (set *ConnectionOAuthAppSet) DecodeKV(kv SettingsKV, prefix string) (err error) {
	if *set == nil {
		*set = ConnectionOAuthAppSet{}
	}

	kv = kv.CutPrefix(prefix + ".")

	handles := make(map[string]bool)
	for k := range kv {
		if dot := strings.Index(k, "."); dot > 0 {
			handles[k[:dot]] = true
		}
	}

	for handle := range handles {
		app := (*set).FindByHandle(handle)
		if app == nil {
			app = &ConnectionOAuthApp{Handle: handle}
			*set = append(*set, app)
		}
		if err = DecodeKV(kv.CutPrefix(handle+"."), app); err != nil {
			return err
		}
	}

	// Drop apps left with no configuration. Deleting a provider nulls its
	// keys; without this the handle would linger in the in-memory settings.
	kept := (*set)[:0]
	for _, app := range *set {
		if app != nil && !app.isEmpty() {
			kept = append(kept, app)
		}
	}
	*set = kept

	return nil
}

// isEmpty reports an app with no meaningful configuration — the state left
// after all its keys are deleted.
func (app ConnectionOAuthApp) isEmpty() bool {
	return app.ClientID == "" && app.ClientSecret == "" &&
		app.AuthURL == "" && app.TokenURL == "" &&
		app.AuthParams == "" && app.IdentityURL == "" &&
		app.IdentityEmailField == "" && !app.PKCE
}

func (app ConnectionOAuthApp) EncodeKV() (vv SettingValueSet, err error) {
	if app.Handle == "" {
		return nil, fmt.Errorf("cannot encode connection oauth app without handle")
	}

	prefix := "connection.oauth.apps." + app.Handle + "."
	pairs := map[string]interface{}{
		"client-id":            app.ClientID,
		"client-secret":        app.ClientSecret,
		"auth-url":             app.AuthURL,
		"token-url":            app.TokenURL,
		"auth-params":          app.AuthParams,
		"pkce":                 app.PKCE,
		"identity-url":         app.IdentityURL,
		"identity-email-field": app.IdentityEmailField,
	}

	for key, value := range pairs {
		v := &SettingValue{Name: prefix + key}
		if err = v.SetSetting(value); err != nil {
			return
		}
		vv = append(vv, v)
	}

	return
}

// ConnectionOAuthApp returns the configured OAuth app for the given oauthApp name
// plus the shared redirect URL. ok is false when no app is configured for name.
func (s *AppSettings) ConnectionOAuthApp(name string) (app *ConnectionOAuthApp, redirectURL string, ok bool) {
	app = s.Connection.OAuth.Apps.FindByHandle(name)
	return app, s.Connection.OAuth.RedirectURL, app != nil
}

func (set ExternalAuthProviderSet) Len() int      { return len(set) }
func (set ExternalAuthProviderSet) Swap(i, j int) { set[i], set[j] = set[j], set[i] }
func (set ExternalAuthProviderSet) Less(i, j int) bool {
	if set[i].Weight != set[j].Weight {
		// Sort by weight
		return set[i].Weight < set[j].Weight
	}

	if set[i].Label+set[j].Label != "" {
		// If at least one of the
		return set[i].Label < set[j].Label
	}

	return set[i].Handle < set[j].Handle
}

// Returns enabled providers, sorted with their redirect-URLs set...
func (set ExternalAuthProviderSet) Valid() (out ExternalAuthProviderSet) {
	for _, eap := range set {
		if eap.empty() || !eap.Enabled {
			continue
		}

		out = append(out, eap)
	}

	return
}

var _ KVDecoder = &ExternalAuthProviderSet{}

func (eap ExternalAuthProvider) EncodeKV() (vv SettingValueSet, err error) {
	if eap.Handle == "" {
		return nil, fmt.Errorf("cannot encode external auth provider without handle")
	}
	var (
		prefix = "auth.external.providers." + eap.Handle + "."
		pairs  = map[string]interface{}{
			"enabled":  eap.Enabled,
			"label":    eap.Label,
			"key":      eap.Key,
			"secret":   eap.Secret,
			"scope":    eap.Scope,
			"issuer":   eap.IssuerUrl,
			"redirect": eap.RedirectUrl,
			"weight":   eap.Weight,
		}
	)

	for key, value := range pairs {
		v := &SettingValue{Name: prefix + key}

		if err = v.SetSetting(value); err != nil {
			return
		}

		vv = append(vv, v)
	}

	return
}

// returns true if all relevant props are empty
func (eap ExternalAuthProvider) empty() bool {
	return len(
		eap.RedirectUrl+
			eap.Secret+
			eap.Key,
	) == 0
}

// ParseDeskSLASettings reads the desk's service levels from a form value.
func ParseDeskSLASettings(ss []string) (s DeskSLASettings, err error) {
	if len(ss) == 0 {
		return
	}
	return s, json.Unmarshal([]byte(ss[0]), &s)
}

// ParseDeskAdvisor reads the triage advisor's settings from a form value; nil
// when none was sent.
func ParseDeskAdvisor(ss []string) (*DeskAdvisorSettings, error) {
	if len(ss) == 0 || ss[0] == "" {
		return nil, nil
	}
	s := &DeskAdvisorSettings{}
	return s, json.Unmarshal([]byte(ss[0]), s)
}

// ParseDeskApprovals reads the approval decision targets from a form value;
// nil when none was sent.
func ParseDeskApprovals(ss []string) (*DeskApprovalSettings, error) {
	if len(ss) == 0 || ss[0] == "" {
		return nil, nil
	}
	s := &DeskApprovalSettings{}
	return s, json.Unmarshal([]byte(ss[0]), s)
}

// ParseDeskIntake reads the intake channels from a form value; none sent
// keeps the saved ones.
func ParseDeskIntake(ss []string) (*DeskIntakeSettings, error) {
	if len(ss) == 0 || ss[0] == "" {
		return nil, nil
	}
	s := &DeskIntakeSettings{}
	return s, json.Unmarshal([]byte(ss[0]), s)
}

// DefaultDeskChannels are the intake channels a desk starts with.
func DefaultDeskChannels() []DeskChannel {
	return []DeskChannel{
		{ID: "phone", Name: "Phone call", Enabled: true, LiveContact: true},
		{ID: "walk_in", Name: "Walk-in", Enabled: true, LiveContact: true},
		{ID: "email", Name: "Email", Enabled: true},
		{ID: "chat", Name: "Chat", Enabled: true},
	}
}

// ChannelsOrDefault are the saved channels, or the defaults when none are.
func (s DeskIntakeSettings) ChannelsOrDefault() []DeskChannel {
	if len(s.Channels) == 0 {
		return DefaultDeskChannels()
	}
	return s.Channels
}

// Channel is the channel with id, if there is one.
func (s DeskIntakeSettings) Channel(id string) (DeskChannel, bool) {
	for _, c := range s.ChannelsOrDefault() {
		if c.ID == id {
			return c, true
		}
	}
	return DeskChannel{}, false
}

// ParseDeskQueues reads each queue's settings from a form value.
func ParseDeskQueues(ss []string) (qq map[string]DeskQueueSettings, err error) {
	if len(ss) == 0 {
		return
	}
	return qq, json.Unmarshal([]byte(ss[0]), &qq)
}
