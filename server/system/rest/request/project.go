package request

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

// dummy vars to prevent
// unused imports complain
var (
	_ = chi.URLParam
	_ = multipart.ErrMessageTooLarge
	_ = payload.ParseUint64s
	_ = strings.ToLower
	_ = io.EOF
	_ = fmt.Errorf
	_ = json.NewEncoder
)

type (
	// Internal API interface
	ProjectList struct {
		// Query GET parameter
		//
		// Search query
		Query string

		// Handle GET parameter
		//
		// Search by handle
		Handle string

		// Status GET parameter
		//
		// Filter by status
		Status string

		// HeadsOnly GET parameter
		//
		// Return one row per revision chain (the head revision only)
		HeadsOnly bool

		// LiveOrHead GET parameter
		//
		// Return one row per revision chain: its live revision, or its head when none is live
		LiveOrHead bool

		// IncMembers GET parameter
		//
		// Include each project's members (of its whole revision chain)
		IncMembers bool

		// IncLastAction GET parameter
		//
		// Include when an action was last logged on each project (needs action log read access)
		IncLastAction bool

		// IncViewer GET parameter
		//
		// Include what the caller may do from each project's menu: which delete applies and which sections they read
		IncViewer bool

		// Deleted GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) deleted projects
		Deleted uint

		// Archived GET parameter
		//
		// Exclude (0, default), include (1) or return only (2) archived projects
		Archived uint

		// Labels GET parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue

		// Limit GET parameter
		//
		// Limit
		Limit uint

		// IncTotal GET parameter
		//
		// Include total counter
		IncTotal bool

		// PageCursor GET parameter
		//
		// Page cursor
		PageCursor string

		// Sort GET parameter
		//
		// Sort items
		Sort string
	}

	ProjectCreate struct {
		// Handle POST parameter
		//
		// Project handle
		Handle string

		// Status POST parameter
		//
		// Project status
		Status string

		// Config POST parameter
		//
		// Project config
		Config types.ProjectConfig

		// Meta POST parameter
		//
		// Project meta
		Meta types.ProjectMeta

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue
	}

	ProjectRead struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectUpdate struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Handle POST parameter
		//
		// Project handle
		Handle string

		// Status POST parameter
		//
		// Project status
		Status string

		// Config POST parameter
		//
		// Project config
		Config types.ProjectConfig

		// Meta POST parameter
		//
		// Project meta
		Meta types.ProjectMeta

		// UpdatedAt POST parameter
		//
		// Last update (or creation) date
		UpdatedAt *time.Time

		// Labels POST parameter
		//
		// Labels
		Labels map[string]labelTypes.LabelValue
	}

	ProjectDelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectUndelete struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectArchive struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectUnarchive struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectListMembers struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectAddMember struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// UserID POST parameter
		//
		// User ID
		UserID uint64 `json:",string"`

		// Role POST parameter
		//
		// Project role
		Role string
	}

	ProjectRemoveMember struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`

		// Role GET parameter
		//
		// Project role to remove (every role of the user when empty)
		Role string
	}

	ProjectListRoles struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectUpdateRole struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Role PATH parameter
		//
		// Project role
		Role string

		// Capabilities POST parameter
		//
		// Capabilities per area
		Capabilities types.ProjectRoleMatrix

		// UpdatedAt POST parameter
		//
		// The role's capabilitiesChangedAt as the editor read it; refused as stale when the matrix has changed since. Not sent, no check
		UpdatedAt *time.Time
	}

	ProjectResetRole struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Role PATH parameter
		//
		// Project role
		Role string
	}

	ProjectListConnections struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectSetConnections struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ConnectionIDs POST parameter
		//
		// IDs of the installed connectors the project may use
		ConnectionIDs []string
	}

	ProjectListAiProviders struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectSetAiProviders struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Providers POST parameter
		//
		// IDs of the LLM providers the project permits
		Providers []string

		// DefaultProvider POST parameter
		//
		// ID of the permitted provider a new agent starts on; empty for none
		DefaultProvider string
	}

	ProjectGetInfrastructure struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectSetInfrastructure struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Entries POST parameter
		//
		// Declared entries, each {id, name, production, selfHosted, failover}; an entry without an id is new
		Entries types.ProjectInfrastructureEntrySet

		// Backup POST parameter
		//
		// Whether data and configuration can be backed up and restored
		Backup bool

		// BackupAt POST parameter
		//
		// IDs of the entries the backups are held on
		BackupAt []string
	}

	ProjectListPrivacyNotices struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectSetPrivacyNotice struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`

		// Accepted POST parameter
		//
		// Whether the user has accepted the current privacy notice version
		Accepted bool

		// Note POST parameter
		//
		// How the acceptance was given
		Note string

		// VersionID POST parameter
		//
		// The notice version the record is for; refused when a newer one has been published. Not sent, the current one
		VersionID uint64 `json:",string"`
	}

	ProjectPrivacyNotice struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectSavePrivacyNoticeDraft struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Title POST parameter
		//
		// Title of the notice
		Title string

		// Body POST parameter
		//
		// Text of the notice in Markdown
		Body string

		// Checklist POST parameter
		//
		// Keys of the notice contents ticked as covered by the text (types.PrivacyNoticeChecklist); kept when not sent
		Checklist []string

		// UpdatedAt POST parameter
		//
		// When the newest version was last changed as the editor read it; refused as stale when it has changed since. Not sent, no check
		UpdatedAt *time.Time
	}

	ProjectPublishPrivacyNotice struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectPrivacyNoticeSelf struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectAcceptPrivacyNotice struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// VersionID POST parameter
		//
		// The privacy notice version accepted; must be the current one
		VersionID uint64 `json:",string"`
	}

	ProjectListEndUsers struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectAddEndUser struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`
	}

	ProjectRemoveEndUser struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// UserID PATH parameter
		//
		// User ID
		UserID uint64 `json:",string"`
	}

	ProjectCreateEndUser struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Full name
		Name string

		// Email POST parameter
		//
		// Email address
		Email string

		// RoleIDs POST parameter
		//
		// IDs of this version's end-user roles to give the user besides
		RoleIDs []string

		// PrivacyNoticeAccepted POST parameter
		//
		// Record on the user's behalf that they accepted the current privacy notice version
		PrivacyNoticeAccepted bool
	}

	ProjectGraph struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectCreateRevision struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectDeleteVersion struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectExportPackage struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectExportPackageBundle struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectCheckPackage struct {
		// Pkg POST parameter
		//
		// The project package
		Pkg json.RawMessage

		// LlmProviders POST parameter
		//
		// LLM providers of this instance chosen for the package's, by the package's ref
		LlmProviders map[string]string
	}

	ProjectInstallPackage struct {
		// Pkg POST parameter
		//
		// The project package
		Pkg json.RawMessage

		// ProjectID POST parameter
		//
		// Project the package becomes the next version of; empty installs a project of its own
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of a project of its own; the package's when empty
		Name string

		// LlmProviders POST parameter
		//
		// LLM providers of this instance chosen for the package's, by the package's ref
		LlmProviders map[string]string
	}

	ProjectCheckPackageBundle struct {
		// Upload POST parameter
		//
		// The bundle, a .zip holding one project package and the files it reads
		Upload *multipart.FileHeader

		// LlmProviders POST parameter
		//
		// LLM providers of this instance chosen for the package's, by the package's ref
		LlmProviders map[string]string
	}

	ProjectInstallPackageBundle struct {
		// Upload POST parameter
		//
		// The bundle, a .zip holding one project package and the files it reads
		Upload *multipart.FileHeader

		// ProjectID POST parameter
		//
		// Project the package becomes the next version of; empty installs a project of its own
		ProjectID uint64 `json:",string"`

		// Name POST parameter
		//
		// Name of a project of its own; the package's when empty
		Name string

		// LlmProviders POST parameter
		//
		// LLM providers of this instance chosen for the package's, by the package's ref
		LlmProviders map[string]string
	}

	ProjectListRevisions struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectGates struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectChangelog struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// BeforeActionID GET parameter
		//
		// Only changes older than this action
		BeforeActionID uint64 `json:",string"`

		// Limit GET parameter
		//
		// How many changes to return (default 50, at most 200)
		Limit uint
	}

	ProjectEventLog struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// BeforeActionID GET parameter
		//
		// Only events older than this action
		BeforeActionID uint64 `json:",string"`

		// Limit GET parameter
		//
		// How many events to return (default 50, at most 200)
		Limit uint

		// From GET parameter
		//
		// Only events at or after this time
		From *time.Time

		// To GET parameter
		//
		// Only events before this time
		To *time.Time

		// Stage GET parameter
		//
		// Only events shown in this stage's sections
		Stage string

		// Outcome GET parameter
		//
		// Only events that failed (failed) or went through (succeeded)
		Outcome string

		// ActorID GET parameter
		//
		// Only events of this user
		ActorID uint64 `json:",string"`

		// TraceID GET parameter
		//
		// Only events of this action-log trace
		TraceID string

		// Query GET parameter
		//
		// Only events whose description, action, resource or error holds this, or made by a person whose name, email or handle holds it
		Query string
	}

	ProjectEventChain struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// ActionID PATH parameter
		//
		// Event ID
		ActionID uint64 `json:",string"`
	}

	ProjectEventLogCounts struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// From GET parameter
		//
		// Only events at or after this time
		From *time.Time

		// To GET parameter
		//
		// Only events before this time
		To *time.Time

		// Stage GET parameter
		//
		// Only events shown in this stage's sections
		Stage string

		// Outcome GET parameter
		//
		// Only events that failed (failed) or went through (succeeded)
		Outcome string

		// ActorID GET parameter
		//
		// Only events of this user
		ActorID uint64 `json:",string"`

		// TraceID GET parameter
		//
		// Only events of this action-log trace
		TraceID string

		// Query GET parameter
		//
		// Only events whose description, action, resource or error holds this, or made by a person whose name, email or handle holds it
		Query string
	}

	ProjectMcpSessions struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// BeforeSessionID GET parameter
		//
		// Only sessions older than this one
		BeforeSessionID uint64 `json:",string"`

		// Limit GET parameter
		//
		// How many sessions to return (default 30, at most 100)
		Limit uint

		// Status GET parameter
		//
		// Only sessions with one of these statuses: applied, readOnly, denied, failed
		Status []string

		// UserID GET parameter
		//
		// Only sessions these people authorised
		UserID []string

		// Client GET parameter
		//
		// Only sessions of these MCP clients
		Client []string

		// From GET parameter
		//
		// Only sessions started at or after this time
		From *time.Time

		// Query GET parameter
		//
		// Only sessions whose MCP client or a tool names this, or held by a person whose name, email or handle holds it
		Query string
	}

	ProjectMcpSessionFacets struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectMcpSession struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// SessionID PATH parameter
		//
		// Session ID
		SessionID uint64 `json:",string"`
	}

	ProjectApprovals struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// AllVersions GET parameter
		//
		// List every version of the project rather than the one named
		AllVersions bool
	}

	ProjectUpdateGates struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Keys POST parameter
		//
		// Gate keys: stages (setup, context, build, govern, manage, comply) or sections inside them as <stage>.<section>, such as build.dataLayer; comply is always included
		Keys []string

		// Signatory POST parameter
		//
		// Project role that signs every gate; empty for the roles appropriate to each category
		Signatory string

		// Quorum POST parameter
		//
		// How many named roles a request needs: all, two or one
		Quorum string

		// Requester POST parameter
		//
		// Project role that may raise requests; empty for any role with Request approval
		Requester string

		// Evidence POST parameter
		//
		// Approver note at sign-off: required, optional or none
		Evidence string

		// Lapse POST parameter
		//
		// When a sign-off lapses: change, 90d or never
		Lapse string
	}

	ProjectRaiseGateRequest struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Gate POST parameter
		//
		// Gate key: a stage, or a section as <stage>.<section>
		Gate string

		// Note POST parameter
		//
		// What changed and why it is ready for sign-off
		Note string

		// ChangeType POST parameter
		//
		// Change type: normal (the default) or emergency; both are signed by the gate's roles, an emergency is decided to the desk's shorter target
		ChangeType string
	}

	ProjectSignGateRequest struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID string

		// Note POST parameter
		//
		// Approver note recorded with the signature
		Note string
	}

	ProjectSendBackGateRequest struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// RequestID PATH parameter
		//
		// Request ID
		RequestID string

		// Note POST parameter
		//
		// What has to change before the gate can be signed
		Note string
	}

	ProjectGetDeploymentPlan struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`
	}

	ProjectPublish struct {
		// ProjectID PATH parameter
		//
		// Project ID
		ProjectID uint64 `json:",string"`

		// Confirm POST parameter
		//
		// Confirm publish (required for dangerous changes)
		Confirm bool

		// Mappings POST parameter
		//
		// Per-module record migration mappings; anything omitted is taken from the deployment plan
		Mappings []types.ModuleMapping

		// DiscardRecords POST parameter
		//
		// Publish without carrying any records over (must be asked for explicitly)
		DiscardRecords bool
	}
)

// NewProjectList request
func NewProjectList() *ProjectList {
	return &ProjectList{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"query":         r.Query,
		"handle":        r.Handle,
		"status":        r.Status,
		"headsOnly":     r.HeadsOnly,
		"liveOrHead":    r.LiveOrHead,
		"incMembers":    r.IncMembers,
		"incLastAction": r.IncLastAction,
		"incViewer":     r.IncViewer,
		"deleted":       r.Deleted,
		"archived":      r.Archived,
		"labels":        r.Labels,
		"limit":         r.Limit,
		"incTotal":      r.IncTotal,
		"pageCursor":    r.PageCursor,
		"sort":          r.Sort,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetQuery() string {
	return r.Query
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetHeadsOnly() bool {
	return r.HeadsOnly
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetLiveOrHead() bool {
	return r.LiveOrHead
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetIncMembers() bool {
	return r.IncMembers
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetIncLastAction() bool {
	return r.IncLastAction
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetIncViewer() bool {
	return r.IncViewer
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetDeleted() uint {
	return r.Deleted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetArchived() uint {
	return r.Archived
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetIncTotal() bool {
	return r.IncTotal
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetPageCursor() string {
	return r.PageCursor
}

// Auditable returns all auditable/loggable parameters
func (r ProjectList) GetSort() string {
	return r.Sort
}

// Fill processes request and fills internal variables
func (r *ProjectList) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["headsOnly"]; ok && len(val) > 0 {
			r.HeadsOnly, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["liveOrHead"]; ok && len(val) > 0 {
			r.LiveOrHead, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incMembers"]; ok && len(val) > 0 {
			r.IncMembers, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incLastAction"]; ok && len(val) > 0 {
			r.IncLastAction, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incViewer"]; ok && len(val) > 0 {
			r.IncViewer, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["deleted"]; ok && len(val) > 0 {
			r.Deleted, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["archived"]; ok && len(val) > 0 {
			r.Archived, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := tmp["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["incTotal"]; ok && len(val) > 0 {
			r.IncTotal, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["pageCursor"]; ok && len(val) > 0 {
			r.PageCursor, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["sort"]; ok && len(val) > 0 {
			r.Sort, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewProjectCreate request
func NewProjectCreate() *ProjectCreate {
	return &ProjectCreate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"handle": r.Handle,
		"status": r.Status,
		"config": r.Config,
		"meta":   r.Meta,
		"labels": r.Labels,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreate) GetConfig() types.ProjectConfig {
	return r.Config
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreate) GetMeta() types.ProjectMeta {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Fill processes request and fills internal variables
func (r *ProjectCreate) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["handle"]; ok && len(val) > 0 {
				r.Handle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["config[]"]; ok {
				r.Config, err = types.ParseProjectConfig(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["config"]; ok {
				r.Config, err = types.ParseProjectConfig(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta[]"]; ok {
				r.Meta, err = types.ParseProjectMeta(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["meta"]; ok {
				r.Meta, err = types.ParseProjectMeta(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["config[]"]; ok {
			r.Config, err = types.ParseProjectConfig(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["config"]; ok {
			r.Config, err = types.ParseProjectConfig(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta[]"]; ok {
			r.Meta, err = types.ParseProjectMeta(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["meta"]; ok {
			r.Meta, err = types.ParseProjectMeta(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewProjectRead request
func NewProjectRead() *ProjectRead {
	return &ProjectRead{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRead) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRead) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectRead) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectUpdate request
func NewProjectUpdate() *ProjectUpdate {
	return &ProjectUpdate{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"handle":    r.Handle,
		"status":    r.Status,
		"config":    r.Config,
		"meta":      r.Meta,
		"updatedAt": r.UpdatedAt,
		"labels":    r.Labels,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetHandle() string {
	return r.Handle
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetStatus() string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetConfig() types.ProjectConfig {
	return r.Config
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetMeta() types.ProjectMeta {
	return r.Meta
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdate) GetLabels() map[string]labelTypes.LabelValue {
	return r.Labels
}

// Fill processes request and fills internal variables
func (r *ProjectUpdate) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["handle"]; ok && len(val) > 0 {
				r.Handle, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["status"]; ok && len(val) > 0 {
				r.Status, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["config[]"]; ok {
				r.Config, err = types.ParseProjectConfig(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["config"]; ok {
				r.Config, err = types.ParseProjectConfig(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["meta[]"]; ok {
				r.Meta, err = types.ParseProjectMeta(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["meta"]; ok {
				r.Meta, err = types.ParseProjectMeta(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedAt"]; ok && len(val) > 0 {
				r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["labels[]"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["labels"]; ok {
				r.Labels, err = label.ParseStrings(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["handle"]; ok && len(val) > 0 {
			r.Handle, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["status"]; ok && len(val) > 0 {
			r.Status, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["config[]"]; ok {
			r.Config, err = types.ParseProjectConfig(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["config"]; ok {
			r.Config, err = types.ParseProjectConfig(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["meta[]"]; ok {
			r.Meta, err = types.ParseProjectMeta(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["meta"]; ok {
			r.Meta, err = types.ParseProjectMeta(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["updatedAt"]; ok && len(val) > 0 {
			r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["labels[]"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["labels"]; ok {
			r.Labels, err = label.ParseStrings(val)
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectDelete request
func NewProjectDelete() *ProjectDelete {
	return &ProjectDelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectDelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectUndelete request
func NewProjectUndelete() *ProjectUndelete {
	return &ProjectUndelete{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUndelete) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUndelete) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectUndelete) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectArchive request
func NewProjectArchive() *ProjectArchive {
	return &ProjectArchive{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectArchive) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectArchive) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectArchive) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectUnarchive request
func NewProjectUnarchive() *ProjectUnarchive {
	return &ProjectUnarchive{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUnarchive) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUnarchive) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectUnarchive) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectListMembers request
func NewProjectListMembers() *ProjectListMembers {
	return &ProjectListMembers{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListMembers) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListMembers) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListMembers) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectAddMember request
func NewProjectAddMember() *ProjectAddMember {
	return &ProjectAddMember{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddMember) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"userID":    r.UserID,
		"role":      r.Role,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddMember) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddMember) GetUserID() uint64 {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddMember) GetRole() string {
	return r.Role
}

// Fill processes request and fills internal variables
func (r *ProjectAddMember) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["userID"]; ok && len(val) > 0 {
				r.UserID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["role"]; ok && len(val) > 0 {
				r.Role, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["userID"]; ok && len(val) > 0 {
			r.UserID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["role"]; ok && len(val) > 0 {
			r.Role, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRemoveMember request
func NewProjectRemoveMember() *ProjectRemoveMember {
	return &ProjectRemoveMember{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveMember) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"userID":    r.UserID,
		"role":      r.Role,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveMember) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveMember) GetUserID() uint64 {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveMember) GetRole() string {
	return r.Role
}

// Fill processes request and fills internal variables
func (r *ProjectRemoveMember) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["role"]; ok && len(val) > 0 {
			r.Role, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectListRoles request
func NewProjectListRoles() *ProjectListRoles {
	return &ProjectListRoles{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListRoles) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListRoles) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListRoles) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectUpdateRole request
func NewProjectUpdateRole() *ProjectUpdateRole {
	return &ProjectUpdateRole{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateRole) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":    r.ProjectID,
		"role":         r.Role,
		"capabilities": r.Capabilities,
		"updatedAt":    r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateRole) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateRole) GetRole() string {
	return r.Role
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateRole) GetCapabilities() types.ProjectRoleMatrix {
	return r.Capabilities
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateRole) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectUpdateRole) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["capabilities[]"]; ok {
				r.Capabilities, err = types.ParseProjectRoleMatrix(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["capabilities"]; ok {
				r.Capabilities, err = types.ParseProjectRoleMatrix(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedAt"]; ok && len(val) > 0 {
				r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["capabilities[]"]; ok {
			r.Capabilities, err = types.ParseProjectRoleMatrix(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["capabilities"]; ok {
			r.Capabilities, err = types.ParseProjectRoleMatrix(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["updatedAt"]; ok && len(val) > 0 {
			r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "role")
		r.Role, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectResetRole request
func NewProjectResetRole() *ProjectResetRole {
	return &ProjectResetRole{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectResetRole) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"role":      r.Role,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectResetRole) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectResetRole) GetRole() string {
	return r.Role
}

// Fill processes request and fills internal variables
func (r *ProjectResetRole) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "role")
		r.Role, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectListConnections request
func NewProjectListConnections() *ProjectListConnections {
	return &ProjectListConnections{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListConnections) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListConnections) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListConnections) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSetConnections request
func NewProjectSetConnections() *ProjectSetConnections {
	return &ProjectSetConnections{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetConnections) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":     r.ProjectID,
		"connectionIDs": r.ConnectionIDs,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetConnections) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetConnections) GetConnectionIDs() []string {
	return r.ConnectionIDs
}

// Fill processes request and fills internal variables
func (r *ProjectSetConnections) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		//if val, ok := req.Form["connectionIDs[]"]; ok && len(val) > 0  {
		//    r.ConnectionIDs, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectListAiProviders request
func NewProjectListAiProviders() *ProjectListAiProviders {
	return &ProjectListAiProviders{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListAiProviders) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListAiProviders) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListAiProviders) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSetAiProviders request
func NewProjectSetAiProviders() *ProjectSetAiProviders {
	return &ProjectSetAiProviders{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetAiProviders) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"providers":       r.Providers,
		"defaultProvider": r.DefaultProvider,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetAiProviders) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetAiProviders) GetProviders() []string {
	return r.Providers
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetAiProviders) GetDefaultProvider() string {
	return r.DefaultProvider
}

// Fill processes request and fills internal variables
func (r *ProjectSetAiProviders) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["defaultProvider"]; ok && len(val) > 0 {
				r.DefaultProvider, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		//if val, ok := req.Form["providers[]"]; ok && len(val) > 0  {
		//    r.Providers, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["defaultProvider"]; ok && len(val) > 0 {
			r.DefaultProvider, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectGetInfrastructure request
func NewProjectGetInfrastructure() *ProjectGetInfrastructure {
	return &ProjectGetInfrastructure{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGetInfrastructure) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGetInfrastructure) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectGetInfrastructure) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSetInfrastructure request
func NewProjectSetInfrastructure() *ProjectSetInfrastructure {
	return &ProjectSetInfrastructure{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetInfrastructure) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"entries":   r.Entries,
		"backup":    r.Backup,
		"backupAt":  r.BackupAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetInfrastructure) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetInfrastructure) GetEntries() types.ProjectInfrastructureEntrySet {
	return r.Entries
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetInfrastructure) GetBackup() bool {
	return r.Backup
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetInfrastructure) GetBackupAt() []string {
	return r.BackupAt
}

// Fill processes request and fills internal variables
func (r *ProjectSetInfrastructure) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["entries[]"]; ok {
				r.Entries, err = types.ParseProjectInfrastructureEntrySet(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["entries"]; ok {
				r.Entries, err = types.ParseProjectInfrastructureEntrySet(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["backup"]; ok && len(val) > 0 {
				r.Backup, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["entries[]"]; ok {
			r.Entries, err = types.ParseProjectInfrastructureEntrySet(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["entries"]; ok {
			r.Entries, err = types.ParseProjectInfrastructureEntrySet(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["backup"]; ok && len(val) > 0 {
			r.Backup, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["backupAt[]"]; ok && len(val) > 0  {
		//    r.BackupAt, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectListPrivacyNotices request
func NewProjectListPrivacyNotices() *ProjectListPrivacyNotices {
	return &ProjectListPrivacyNotices{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListPrivacyNotices) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListPrivacyNotices) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListPrivacyNotices) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSetPrivacyNotice request
func NewProjectSetPrivacyNotice() *ProjectSetPrivacyNotice {
	return &ProjectSetPrivacyNotice{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetPrivacyNotice) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"userID":    r.UserID,
		"accepted":  r.Accepted,
		"note":      r.Note,
		"versionID": r.VersionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetPrivacyNotice) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetPrivacyNotice) GetUserID() uint64 {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetPrivacyNotice) GetAccepted() bool {
	return r.Accepted
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetPrivacyNotice) GetNote() string {
	return r.Note
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSetPrivacyNotice) GetVersionID() uint64 {
	return r.VersionID
}

// Fill processes request and fills internal variables
func (r *ProjectSetPrivacyNotice) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["accepted"]; ok && len(val) > 0 {
				r.Accepted, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["note"]; ok && len(val) > 0 {
				r.Note, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["versionID"]; ok && len(val) > 0 {
				r.VersionID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["accepted"]; ok && len(val) > 0 {
			r.Accepted, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["note"]; ok && len(val) > 0 {
			r.Note, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["versionID"]; ok && len(val) > 0 {
			r.VersionID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPrivacyNotice request
func NewProjectPrivacyNotice() *ProjectPrivacyNotice {
	return &ProjectPrivacyNotice{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPrivacyNotice) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPrivacyNotice) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectPrivacyNotice) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSavePrivacyNoticeDraft request
func NewProjectSavePrivacyNoticeDraft() *ProjectSavePrivacyNoticeDraft {
	return &ProjectSavePrivacyNoticeDraft{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSavePrivacyNoticeDraft) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"title":     r.Title,
		"body":      r.Body,
		"checklist": r.Checklist,
		"updatedAt": r.UpdatedAt,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSavePrivacyNoticeDraft) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSavePrivacyNoticeDraft) GetTitle() string {
	return r.Title
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSavePrivacyNoticeDraft) GetBody() string {
	return r.Body
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSavePrivacyNoticeDraft) GetChecklist() []string {
	return r.Checklist
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSavePrivacyNoticeDraft) GetUpdatedAt() *time.Time {
	return r.UpdatedAt
}

// Fill processes request and fills internal variables
func (r *ProjectSavePrivacyNoticeDraft) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["title"]; ok && len(val) > 0 {
				r.Title, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["body"]; ok && len(val) > 0 {
				r.Body, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["updatedAt"]; ok && len(val) > 0 {
				r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["title"]; ok && len(val) > 0 {
			r.Title, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["body"]; ok && len(val) > 0 {
			r.Body, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["checklist[]"]; ok && len(val) > 0  {
		//    r.Checklist, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["updatedAt"]; ok && len(val) > 0 {
			r.UpdatedAt, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPublishPrivacyNotice request
func NewProjectPublishPrivacyNotice() *ProjectPublishPrivacyNotice {
	return &ProjectPublishPrivacyNotice{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublishPrivacyNotice) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublishPrivacyNotice) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectPublishPrivacyNotice) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPrivacyNoticeSelf request
func NewProjectPrivacyNoticeSelf() *ProjectPrivacyNoticeSelf {
	return &ProjectPrivacyNoticeSelf{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPrivacyNoticeSelf) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPrivacyNoticeSelf) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectPrivacyNoticeSelf) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectAcceptPrivacyNotice request
func NewProjectAcceptPrivacyNotice() *ProjectAcceptPrivacyNotice {
	return &ProjectAcceptPrivacyNotice{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAcceptPrivacyNotice) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"versionID": r.VersionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAcceptPrivacyNotice) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAcceptPrivacyNotice) GetVersionID() uint64 {
	return r.VersionID
}

// Fill processes request and fills internal variables
func (r *ProjectAcceptPrivacyNotice) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["versionID"]; ok && len(val) > 0 {
				r.VersionID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["versionID"]; ok && len(val) > 0 {
			r.VersionID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectListEndUsers request
func NewProjectListEndUsers() *ProjectListEndUsers {
	return &ProjectListEndUsers{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListEndUsers) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListEndUsers) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListEndUsers) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectAddEndUser request
func NewProjectAddEndUser() *ProjectAddEndUser {
	return &ProjectAddEndUser{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddEndUser) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"userID":    r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddEndUser) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectAddEndUser) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ProjectAddEndUser) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRemoveEndUser request
func NewProjectRemoveEndUser() *ProjectRemoveEndUser {
	return &ProjectRemoveEndUser{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveEndUser) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"userID":    r.UserID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveEndUser) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRemoveEndUser) GetUserID() uint64 {
	return r.UserID
}

// Fill processes request and fills internal variables
func (r *ProjectRemoveEndUser) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "userID")
		r.UserID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectCreateEndUser request
func NewProjectCreateEndUser() *ProjectCreateEndUser {
	return &ProjectCreateEndUser{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateEndUser) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":             r.ProjectID,
		"name":                  r.Name,
		"email":                 r.Email,
		"roleIDs":               r.RoleIDs,
		"privacyNoticeAccepted": r.PrivacyNoticeAccepted,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateEndUser) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateEndUser) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateEndUser) GetEmail() string {
	return r.Email
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateEndUser) GetRoleIDs() []string {
	return r.RoleIDs
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateEndUser) GetPrivacyNoticeAccepted() bool {
	return r.PrivacyNoticeAccepted
}

// Fill processes request and fills internal variables
func (r *ProjectCreateEndUser) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["email"]; ok && len(val) > 0 {
				r.Email, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["privacyNoticeAccepted"]; ok && len(val) > 0 {
				r.PrivacyNoticeAccepted, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["email"]; ok && len(val) > 0 {
			r.Email, err = val[0], nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["roleIDs[]"]; ok && len(val) > 0  {
		//    r.RoleIDs, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["privacyNoticeAccepted"]; ok && len(val) > 0 {
			r.PrivacyNoticeAccepted, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectGraph request
func NewProjectGraph() *ProjectGraph {
	return &ProjectGraph{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGraph) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGraph) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectGraph) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectCreateRevision request
func NewProjectCreateRevision() *ProjectCreateRevision {
	return &ProjectCreateRevision{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateRevision) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCreateRevision) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectCreateRevision) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectDeleteVersion request
func NewProjectDeleteVersion() *ProjectDeleteVersion {
	return &ProjectDeleteVersion{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDeleteVersion) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectDeleteVersion) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectDeleteVersion) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectExportPackage request
func NewProjectExportPackage() *ProjectExportPackage {
	return &ProjectExportPackage{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExportPackage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExportPackage) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectExportPackage) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectExportPackageBundle request
func NewProjectExportPackageBundle() *ProjectExportPackageBundle {
	return &ProjectExportPackageBundle{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExportPackageBundle) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectExportPackageBundle) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectExportPackageBundle) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectCheckPackage request
func NewProjectCheckPackage() *ProjectCheckPackage {
	return &ProjectCheckPackage{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCheckPackage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"pkg":          r.Pkg,
		"llmProviders": r.LlmProviders,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCheckPackage) GetPkg() json.RawMessage {
	return r.Pkg
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCheckPackage) GetLlmProviders() map[string]string {
	return r.LlmProviders
}

// Fill processes request and fills internal variables
func (r *ProjectCheckPackage) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["pkg[]"]; ok {
				r.Pkg, err = parseRawJSON(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["pkg"]; ok {
				r.Pkg, err = parseRawJSON(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["llmProviders[]"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["llmProviders"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["pkg[]"]; ok {
			r.Pkg, err = parseRawJSON(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["pkg"]; ok {
			r.Pkg, err = parseRawJSON(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["llmProviders[]"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["llmProviders"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewProjectInstallPackage request
func NewProjectInstallPackage() *ProjectInstallPackage {
	return &ProjectInstallPackage{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackage) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"pkg":          r.Pkg,
		"projectID":    r.ProjectID,
		"name":         r.Name,
		"llmProviders": r.LlmProviders,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackage) GetPkg() json.RawMessage {
	return r.Pkg
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackage) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackage) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackage) GetLlmProviders() map[string]string {
	return r.LlmProviders
}

// Fill processes request and fills internal variables
func (r *ProjectInstallPackage) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["pkg[]"]; ok {
				r.Pkg, err = parseRawJSON(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["pkg"]; ok {
				r.Pkg, err = parseRawJSON(val)
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["llmProviders[]"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["llmProviders"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["pkg[]"]; ok {
			r.Pkg, err = parseRawJSON(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["pkg"]; ok {
			r.Pkg, err = parseRawJSON(val)
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["llmProviders[]"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["llmProviders"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewProjectCheckPackageBundle request
func NewProjectCheckPackageBundle() *ProjectCheckPackageBundle {
	return &ProjectCheckPackageBundle{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCheckPackageBundle) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"upload":       r.Upload,
		"llmProviders": r.LlmProviders,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCheckPackageBundle) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Auditable returns all auditable/loggable parameters
func (r ProjectCheckPackageBundle) GetLlmProviders() map[string]string {
	return r.LlmProviders
}

// Fill processes request and fills internal variables
func (r *ProjectCheckPackageBundle) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			// Ignoring upload as its handled in the POST params section

			if val, ok := req.MultipartForm.Value["llmProviders[]"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["llmProviders"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if _, r.Upload, err = req.FormFile("upload"); err != nil {
			return fmt.Errorf("error processing uploaded file: %w", err)
		}

		if val, ok := req.Form["llmProviders[]"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["llmProviders"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewProjectInstallPackageBundle request
func NewProjectInstallPackageBundle() *ProjectInstallPackageBundle {
	return &ProjectInstallPackageBundle{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackageBundle) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"upload":       r.Upload,
		"projectID":    r.ProjectID,
		"name":         r.Name,
		"llmProviders": r.LlmProviders,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackageBundle) GetUpload() *multipart.FileHeader {
	return r.Upload
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackageBundle) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackageBundle) GetName() string {
	return r.Name
}

// Auditable returns all auditable/loggable parameters
func (r ProjectInstallPackageBundle) GetLlmProviders() map[string]string {
	return r.LlmProviders
}

// Fill processes request and fills internal variables
func (r *ProjectInstallPackageBundle) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			// Ignoring upload as its handled in the POST params section

			if val, ok := req.MultipartForm.Value["projectID"]; ok && len(val) > 0 {
				r.ProjectID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["name"]; ok && len(val) > 0 {
				r.Name, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["llmProviders[]"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			} else if val, ok := req.MultipartForm.Value["llmProviders"]; ok {
				r.LlmProviders, err = parseMapStringString(val)
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if _, r.Upload, err = req.FormFile("upload"); err != nil {
			return fmt.Errorf("error processing uploaded file: %w", err)
		}

		if val, ok := req.Form["projectID"]; ok && len(val) > 0 {
			r.ProjectID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["name"]; ok && len(val) > 0 {
			r.Name, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["llmProviders[]"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		} else if val, ok := req.Form["llmProviders"]; ok {
			r.LlmProviders, err = parseMapStringString(val)
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewProjectListRevisions request
func NewProjectListRevisions() *ProjectListRevisions {
	return &ProjectListRevisions{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListRevisions) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectListRevisions) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectListRevisions) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectGates request
func NewProjectGates() *ProjectGates {
	return &ProjectGates{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGates) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGates) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectGates) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectChangelog request
func NewProjectChangelog() *ProjectChangelog {
	return &ProjectChangelog{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectChangelog) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":      r.ProjectID,
		"beforeActionID": r.BeforeActionID,
		"limit":          r.Limit,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectChangelog) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectChangelog) GetBeforeActionID() uint64 {
	return r.BeforeActionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectChangelog) GetLimit() uint {
	return r.Limit
}

// Fill processes request and fills internal variables
func (r *ProjectChangelog) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["beforeActionID"]; ok && len(val) > 0 {
			r.BeforeActionID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectEventLog request
func NewProjectEventLog() *ProjectEventLog {
	return &ProjectEventLog{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":      r.ProjectID,
		"beforeActionID": r.BeforeActionID,
		"limit":          r.Limit,
		"from":           r.From,
		"to":             r.To,
		"stage":          r.Stage,
		"outcome":        r.Outcome,
		"actorID":        r.ActorID,
		"traceID":        r.TraceID,
		"query":          r.Query,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetBeforeActionID() uint64 {
	return r.BeforeActionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetTo() *time.Time {
	return r.To
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetStage() string {
	return r.Stage
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetOutcome() string {
	return r.Outcome
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetActorID() uint64 {
	return r.ActorID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetTraceID() string {
	return r.TraceID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLog) GetQuery() string {
	return r.Query
}

// Fill processes request and fills internal variables
func (r *ProjectEventLog) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["beforeActionID"]; ok && len(val) > 0 {
			r.BeforeActionID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["to"]; ok && len(val) > 0 {
			r.To, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["stage"]; ok && len(val) > 0 {
			r.Stage, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["outcome"]; ok && len(val) > 0 {
			r.Outcome, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["actorID"]; ok && len(val) > 0 {
			r.ActorID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["traceID"]; ok && len(val) > 0 {
			r.TraceID, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectEventChain request
func NewProjectEventChain() *ProjectEventChain {
	return &ProjectEventChain{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventChain) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"actionID":  r.ActionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventChain) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventChain) GetActionID() uint64 {
	return r.ActionID
}

// Fill processes request and fills internal variables
func (r *ProjectEventChain) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "actionID")
		r.ActionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectEventLogCounts request
func NewProjectEventLogCounts() *ProjectEventLogCounts {
	return &ProjectEventLogCounts{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"from":      r.From,
		"to":        r.To,
		"stage":     r.Stage,
		"outcome":   r.Outcome,
		"actorID":   r.ActorID,
		"traceID":   r.TraceID,
		"query":     r.Query,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetTo() *time.Time {
	return r.To
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetStage() string {
	return r.Stage
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetOutcome() string {
	return r.Outcome
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetActorID() uint64 {
	return r.ActorID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetTraceID() string {
	return r.TraceID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectEventLogCounts) GetQuery() string {
	return r.Query
}

// Fill processes request and fills internal variables
func (r *ProjectEventLogCounts) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["to"]; ok && len(val) > 0 {
			r.To, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["stage"]; ok && len(val) > 0 {
			r.Stage, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["outcome"]; ok && len(val) > 0 {
			r.Outcome, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["actorID"]; ok && len(val) > 0 {
			r.ActorID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["traceID"]; ok && len(val) > 0 {
			r.TraceID, err = val[0], nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMcpSessions request
func NewProjectMcpSessions() *ProjectMcpSessions {
	return &ProjectMcpSessions{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":       r.ProjectID,
		"beforeSessionID": r.BeforeSessionID,
		"limit":           r.Limit,
		"status":          r.Status,
		"userID":          r.UserID,
		"client":          r.Client,
		"from":            r.From,
		"query":           r.Query,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetBeforeSessionID() uint64 {
	return r.BeforeSessionID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetLimit() uint {
	return r.Limit
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetStatus() []string {
	return r.Status
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetUserID() []string {
	return r.UserID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetClient() []string {
	return r.Client
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetFrom() *time.Time {
	return r.From
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessions) GetQuery() string {
	return r.Query
}

// Fill processes request and fills internal variables
func (r *ProjectMcpSessions) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["beforeSessionID"]; ok && len(val) > 0 {
			r.BeforeSessionID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["limit"]; ok && len(val) > 0 {
			r.Limit, err = payload.ParseUint(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["status[]"]; ok {
			r.Status, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["status"]; ok {
			r.Status, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["userID[]"]; ok {
			r.UserID, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["userID"]; ok {
			r.UserID, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["client[]"]; ok {
			r.Client, err = val, nil
			if err != nil {
				return err
			}
		} else if val, ok := tmp["client"]; ok {
			r.Client, err = val, nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["from"]; ok && len(val) > 0 {
			r.From, err = payload.ParseISODatePtrWithErr(val[0])
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMcpSessionFacets request
func NewProjectMcpSessionFacets() *ProjectMcpSessionFacets {
	return &ProjectMcpSessionFacets{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessionFacets) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSessionFacets) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectMcpSessionFacets) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectMcpSession request
func NewProjectMcpSession() *ProjectMcpSession {
	return &ProjectMcpSession{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSession) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"sessionID": r.SessionID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSession) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectMcpSession) GetSessionID() uint64 {
	return r.SessionID
}

// Fill processes request and fills internal variables
func (r *ProjectMcpSession) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "sessionID")
		r.SessionID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectApprovals request
func NewProjectApprovals() *ProjectApprovals {
	return &ProjectApprovals{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectApprovals) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":   r.ProjectID,
		"allVersions": r.AllVersions,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectApprovals) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectApprovals) GetAllVersions() bool {
	return r.AllVersions
}

// Fill processes request and fills internal variables
func (r *ProjectApprovals) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["allVersions"]; ok && len(val) > 0 {
			r.AllVersions, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectUpdateGates request
func NewProjectUpdateGates() *ProjectUpdateGates {
	return &ProjectUpdateGates{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"keys":      r.Keys,
		"signatory": r.Signatory,
		"quorum":    r.Quorum,
		"requester": r.Requester,
		"evidence":  r.Evidence,
		"lapse":     r.Lapse,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetKeys() []string {
	return r.Keys
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetSignatory() string {
	return r.Signatory
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetQuorum() string {
	return r.Quorum
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetRequester() string {
	return r.Requester
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetEvidence() string {
	return r.Evidence
}

// Auditable returns all auditable/loggable parameters
func (r ProjectUpdateGates) GetLapse() string {
	return r.Lapse
}

// Fill processes request and fills internal variables
func (r *ProjectUpdateGates) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["signatory"]; ok && len(val) > 0 {
				r.Signatory, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["quorum"]; ok && len(val) > 0 {
				r.Quorum, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["requester"]; ok && len(val) > 0 {
				r.Requester, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["evidence"]; ok && len(val) > 0 {
				r.Evidence, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["lapse"]; ok && len(val) > 0 {
				r.Lapse, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		//if val, ok := req.Form["keys[]"]; ok && len(val) > 0  {
		//    r.Keys, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["signatory"]; ok && len(val) > 0 {
			r.Signatory, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["quorum"]; ok && len(val) > 0 {
			r.Quorum, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["requester"]; ok && len(val) > 0 {
			r.Requester, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["evidence"]; ok && len(val) > 0 {
			r.Evidence, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["lapse"]; ok && len(val) > 0 {
			r.Lapse, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectRaiseGateRequest request
func NewProjectRaiseGateRequest() *ProjectRaiseGateRequest {
	return &ProjectRaiseGateRequest{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRaiseGateRequest) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":  r.ProjectID,
		"gate":       r.Gate,
		"note":       r.Note,
		"changeType": r.ChangeType,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRaiseGateRequest) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRaiseGateRequest) GetGate() string {
	return r.Gate
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRaiseGateRequest) GetNote() string {
	return r.Note
}

// Auditable returns all auditable/loggable parameters
func (r ProjectRaiseGateRequest) GetChangeType() string {
	return r.ChangeType
}

// Fill processes request and fills internal variables
func (r *ProjectRaiseGateRequest) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["gate"]; ok && len(val) > 0 {
				r.Gate, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["note"]; ok && len(val) > 0 {
				r.Note, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["changeType"]; ok && len(val) > 0 {
				r.ChangeType, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["gate"]; ok && len(val) > 0 {
			r.Gate, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["note"]; ok && len(val) > 0 {
			r.Note, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["changeType"]; ok && len(val) > 0 {
			r.ChangeType, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSignGateRequest request
func NewProjectSignGateRequest() *ProjectSignGateRequest {
	return &ProjectSignGateRequest{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSignGateRequest) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"note":      r.Note,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSignGateRequest) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSignGateRequest) GetRequestID() string {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSignGateRequest) GetNote() string {
	return r.Note
}

// Fill processes request and fills internal variables
func (r *ProjectSignGateRequest) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["note"]; ok && len(val) > 0 {
				r.Note, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["note"]; ok && len(val) > 0 {
			r.Note, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectSendBackGateRequest request
func NewProjectSendBackGateRequest() *ProjectSendBackGateRequest {
	return &ProjectSendBackGateRequest{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSendBackGateRequest) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
		"requestID": r.RequestID,
		"note":      r.Note,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSendBackGateRequest) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSendBackGateRequest) GetRequestID() string {
	return r.RequestID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectSendBackGateRequest) GetNote() string {
	return r.Note
}

// Fill processes request and fills internal variables
func (r *ProjectSendBackGateRequest) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["note"]; ok && len(val) > 0 {
				r.Note, err = val[0], nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["note"]; ok && len(val) > 0 {
			r.Note, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

		val = chi.URLParam(req, "requestID")
		r.RequestID, err = val, nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectGetDeploymentPlan request
func NewProjectGetDeploymentPlan() *ProjectGetDeploymentPlan {
	return &ProjectGetDeploymentPlan{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGetDeploymentPlan) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID": r.ProjectID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectGetDeploymentPlan) GetProjectID() uint64 {
	return r.ProjectID
}

// Fill processes request and fills internal variables
func (r *ProjectGetDeploymentPlan) Fill(req *http.Request) (err error) {

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}

// NewProjectPublish request
func NewProjectPublish() *ProjectPublish {
	return &ProjectPublish{}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublish) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"projectID":      r.ProjectID,
		"confirm":        r.Confirm,
		"mappings":       r.Mappings,
		"discardRecords": r.DiscardRecords,
	}
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublish) GetProjectID() uint64 {
	return r.ProjectID
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublish) GetConfirm() bool {
	return r.Confirm
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublish) GetMappings() []types.ModuleMapping {
	return r.Mappings
}

// Auditable returns all auditable/loggable parameters
func (r ProjectPublish) GetDiscardRecords() bool {
	return r.DiscardRecords
}

// Fill processes request and fills internal variables
func (r *ProjectPublish) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["confirm"]; ok && len(val) > 0 {
				r.Confirm, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["discardRecords"]; ok && len(val) > 0 {
				r.DiscardRecords, err = payload.ParseBool(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["confirm"]; ok && len(val) > 0 {
			r.Confirm, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["mappings[]"]; ok && len(val) > 0  {
		//    r.Mappings, err = []types.ModuleMapping(val), nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["discardRecords"]; ok && len(val) > 0 {
			r.DiscardRecords, err = payload.ParseBool(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	{
		var val string
		// path params

		val = chi.URLParam(req, "projectID")
		r.ProjectID, err = payload.ParseUint64(val), nil
		if err != nil {
			return err
		}

	}

	return err
}
