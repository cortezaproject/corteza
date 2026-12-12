package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	automationService "github.com/crusttech/human/server/automation/service"
	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/apigw"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	restDriver "github.com/crusttech/human/server/store/adapters/api/drivers/rest"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// configuredConnectionIDLabel is the label enabling stamps on a connection.
const configuredConnectionIDLabel = "human/configured-connection-id"

// The Create CRUD skeleton is generated in configured_connection.gen.go from
// system/configured_connection.cue (style "old", value receiver, labels).
//
// This file owns the struct, access-controller interface, constructor, the
// beforeCreate hook the generated Create calls into, the non-fitting CRUD ops
// (FindByID / Search inject the live connection definition into read results,
// Update edits a draft configuration only) and all custom methods (Enable,
// Check, RefreshDiscovery, operation/webhook registration, Google discovery,
// ...). A project's configured connections are written only while the project
// is a draft (guard).

type (
	configuredConnectionAccessController interface {
		CanSearchConfiguredConnections(ctx context.Context) bool

		CanCreateConfiguredConnection(context.Context) bool
		CanBuildInProject(context.Context, uint64) bool
		CanReadConfiguredConnection(context.Context, *types.ConfiguredConnection) bool
		CanUpdateConfiguredConnection(context.Context, *types.ConfiguredConnection) bool
		CanDeleteConfiguredConnection(context.Context, *types.ConfiguredConnection) bool
	}

	dalConMngmntSvc interface {
		Create(ctx context.Context, new *types.DalConnection) (*types.DalConnection, error)
	}

	// connectionRunner is the minimal interface needed by health-check helpers.
	// Both *restAPIWrapper (via Run) and any future runner satisfy it.
	connectionRunner interface {
		Run(ctx context.Context, method, path string, payload []byte, headers map[string][]string) (statusCode int, outHeaders map[string][]string, rsp []byte, err error)
	}

	configuredConnectionServices struct {
		dalConnection dalConMngmntSvc
		connectionSvc *connection
		logger        *zap.Logger
	}
)

func ConfiguredConnectionSvc() *configuredConnection {
	return &configuredConnection{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		services: &configuredConnectionServices{
			connectionSvc: DefaultConnection,
			logger:        DefaultLogger.Named("configured-connection"),
		},
	}
}

func (svc *configuredConnection) guard(ctx context.Context, res *types.ConfiguredConnection) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

func (svc *configuredConnection) WithDalConnection(s dalConMngmntSvc) *configuredConnection {
	svc.services.dalConnection = s
	return svc
}

func (svc *configuredConnection) FindByID(ctx context.Context, ID uint64) (res *types.ConfiguredConnection, err error) {
	var (
		aProps = &configuredConnectionActionProps{connection: &types.ConfiguredConnection{ID: ID}}
	)

	err = func() error {
		if res, err = loadConfiguredConnection(ctx, svc.store, ID); err != nil {
			return err
		}

		// temp: always use the live connection definition instead of the snapshot
		if err = svc.liveConnection(ctx, res); err != nil {
			return err
		}

		aProps.setConnection(res)

		if !svc.ac.CanReadConfiguredConnection(ctx, res) {
			return ConfiguredConnectionErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ConfiguredConnectionActionLookup, err)
}

// beforeCreate runs after the generated Create's access-control check, before
// the generated id + CreatedAt assignment, store create and label.Create.
//
// It fetches and snapshots the source connection definition, resolves the
// creator identity, defaults the status to "draft" and seeds the
// connection-id / revision labels -- the resource-specific work the generated
// CRUD shape cannot express. It intentionally does NOT set new.ID / CreatedAt
// (the generator owns those) and nothing in this body depends on new.ID.
func (svc *configuredConnection) beforeCreate(ctx context.Context, new *types.ConfiguredConnection) (err error) {
	// Fetch and snapshot the connection definition. A project's connection
	// takes a connector the project permits, which stands in for reading it.
	var conn *types.Connection
	if new.ProjectID != 0 {
		if conn, err = svc.projectConnector(ctx, new.ProjectID, new.ConnectionID); err != nil {
			return err
		}
	} else if conn, err = svc.services.connectionSvc.FindByID(ctx, new.ConnectionID); err != nil {
		return err
	}

	new.Connection = *conn
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	keepServerOwnedConfig(&new.Config, types.ConfiguredConnectionConfig{})

	if new.Status == "" {
		new.Status = "draft"
	}

	if new.Labels == nil {
		new.Labels = make(map[string]labelTypes.LabelValue)
	}
	new.Labels["human/connection-id"] = labelTypes.LabelValue{Val: strconv.FormatUint(conn.ID, 10)}
	new.Labels["human/connection-revision"] = labelTypes.LabelValue{Val: strconv.Itoa(conn.Revision)}

	return nil
}

func (svc *configuredConnection) Update(ctx context.Context, upd *types.ConfiguredConnection) (res *types.ConfiguredConnection, err error) {
	var (
		uaProps = &configuredConnectionActionProps{update: upd}
		old     *types.ConfiguredConnection
	)

	err = func() (err error) {
		if res, err = loadConfiguredConnection(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()

		if !svc.ac.CanUpdateConfiguredConnection(ctx, res) {
			return ConfiguredConnectionErrNotAllowedToUpdate()
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if res.Status != "draft" {
			return ConfiguredConnectionErrCannotUpdateInstalled()
		}

		uaProps.setUpdate(upd)

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return UserErrStaleData()
		}

		// Assign changed values
		res.Name = upd.Name
		res.UpdatedAt = now()
		stored := res.Config
		res.Config = upd.Config
		keepServerOwnedConfig(&res.Config, stored)
		res.KeepUnsentCredentials(stored.Params)

		if err = store.UpdateConfiguredConnection(ctx, svc.store, res); err != nil {
			return
		}

		if label.Changed(res.Labels, upd.Labels) {
			if err = label.Update(ctx, svc.store, upd); err != nil {
				return
			}

			res.Labels = upd.Labels
		}

		return
	}()

	return res, svc.recordAction(ctx, uaProps, ConfiguredConnectionActionUpdate, err, old, res)
}

func (svc *configuredConnection) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &configuredConnectionActionProps{connection: &types.ConfiguredConnection{ID: ID}}
		cc     *types.ConfiguredConnection
	)

	err = func() error {
		if cc, err = loadConfiguredConnection(ctx, svc.store, ID); err != nil {
			return err
		}

		aProps.setConnection(cc)

		if !svc.ac.CanDeleteConfiguredConnection(ctx, cc) {
			return ConfiguredConnectionErrNotAllowedToDelete()
		}

		if err = svc.guard(ctx, cc); err != nil {
			return err
		}

		if err = store.DeleteConfiguredConnectionByID(ctx, svc.store, cc.ID); err != nil {
			return err
		}

		if err = store.DeleteExtraLabels(ctx, svc.store, cc.LabelResourceKind(), cc.ID); err != nil {
			return err
		}

		// Drop the delegated credential from the live registry. The shared
		// OAuth credential record is keyed per (provider, user) and left intact
		// for any sibling configured connections that still use it.
		_ = cred_registry.Default().Delete(cc.ID)

		// Rebuild the connector's steps and triggers from the connections left.
		if cc.Status == "active" {
			svc.ReRegisterConnection(ctx, cc.ConnectionID)
		}

		return nil
	}()

	return svc.recordAction(ctx, aProps, ConfiguredConnectionActionDelete, err)
}

func (svc *configuredConnection) onEnable(ctx context.Context, aProps *configuredConnectionActionProps, ID uint64) (res *types.ConfiguredConnection, err error) {
	if res, err = loadConfiguredConnection(ctx, svc.store, ID); err != nil {
		return res, err
	}

	// temp: always use the live connection definition instead of the snapshot
	if err = svc.liveConnection(ctx, res); err != nil {
		return res, err
	}

	aProps.setConnection(res)

	if !svc.ac.CanUpdateConfiguredConnection(ctx, res) {
		return res, ConfiguredConnectionErrNotAllowedToUpdate()
	}

	if err = svc.guard(ctx, res); err != nil {
		return res, err
	}

	if res.Status != "draft" {
		return res, errors.InvalidData("only draft connections can be enabled")
	}

	// Resolve templates and provision sub-systems. Enabling is the caller's
	// write, checked above; the DAL connection and webhook routes it makes are
	// the system's.
	resolved := svc.resolveTemplates(&res.Connection, res.Config.Params)
	rsp, err := svc.dispatch(a.SetIdentityToContext(ctx, a.ServiceUser()), resolved, res)
	if err != nil {
		return res, err
	}

	if rsp.dalConnection != nil {
		res.Config.DalConnectionID = rsp.dalConnection.ID
	}
	res.Status = "active"

	if res.Labels == nil {
		res.Labels = make(map[string]labelTypes.LabelValue)
	}

	res.Labels[configuredConnectionIDLabel] = labelTypes.LabelValue{Val: strconv.FormatUint(res.ID, 10)}

	n := now()
	res.UpdatedAt = n
	res.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

	if err = store.UpdateConfiguredConnection(ctx, svc.store, res); err != nil {
		return res, err
	}

	// Fetch and cache Google resource discovery (spreadsheets + tabs).
	// Non-fatal: failures are logged and silently skipped.
	_ = svc.syncGoogleDiscovery(ctx, res)

	// Load all active configured connections for the same source connection
	// so that registerOperations can merge them into a single function entry
	// with all configurationID options. Without this, each Enable call would
	// produce a duplicate entry containing only the newly-enabled CC.
	siblings, _, _ := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		ConnectionID: res.ConnectionID,
		Status:       []string{"active"},
	})
	allCCs := make([]types.ConfiguredConnection, 0, len(siblings))
	for _, s := range siblings {
		allCCs = append(allCCs, *s)
	}

	live := *res
	conn, connErr := loadConnection(ctx, svc.store, res.ConnectionID)
	if connErr == nil {
		svc.registerOperations(conn, allCCs)
		live.Connection = *conn // use the live definition, not the CC snapshot
	}
	svc.registerWebhookTriggers(live, allCCs)
	return res, nil
}

func (svc *configuredConnection) Search(ctx context.Context, filter types.ConfiguredConnectionFilter) (set types.ConfiguredConnectionSet, f types.ConfiguredConnectionFilter, err error) {
	var (
		aProps = &configuredConnectionActionProps{filter: &filter}
	)

	err = func() error {
		if !svc.ac.CanSearchConfiguredConnections(ctx) {
			return ConfiguredConnectionErrNotAllowedToSearch()
		}

		narrow := filter.Check
		filter.Check = func(cc *types.ConfiguredConnection) (bool, error) {
			if !svc.ac.CanReadConfiguredConnection(ctx, cc) {
				return false, nil
			}
			if narrow != nil {
				return narrow(cc)
			}
			return true, nil
		}

		set, f, err = store.SearchConfiguredConnections(ctx, svc.store, filter)
		if err != nil {
			return err
		}

		// temp: always use the live connection definition instead of the snapshot
		for _, cc := range set {
			_ = svc.liveConnection(ctx, cc)
		}
		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ConfiguredConnectionActionSearch, err)
}

// ensureGoogleCredential returns why the credential could not be loaded, or nil
// when it is in the registry.
func ensureGoogleCredential(ctx context.Context, s store.Storer, cc *types.ConfiguredConnection, conn *types.Connection) error {
	if _, err := cred_registry.Default().Get(cc.ID); err != nil {
		var saJSON string

		// Prefer inline param
		for _, p := range cc.Config.Params {
			if p.Name == "serviceAccountJSON" {
				saJSON = p.Value
				break
			}
		}

		// Fallback: load from Credential store via CredentialID
		if saJSON == "" && cc.Config.CredentialID > 0 {
			if storedCred, loadErr := store.LookupCredentialByID(ctx, s, cc.Config.CredentialID); loadErr == nil {
				saJSON = string(storedCred.Credentials)
			}
		}

		if saJSON == "" {
			return fmt.Errorf("no service account key: set serviceAccountJSON or link a stored credential")
		}

		var sa struct {
			ClientEmail string `json:"client_email"`
			PrivateKey  string `json:"private_key"`
		}

		if err := json.Unmarshal([]byte(saJSON), &sa); err != nil {
			// Private key PEM blocks may contain literal newlines when stored;
			// replacing them with JSON escape strings helps Unmarshal succeed
			// for invalid single-line strings.
			fallbackJSON := strings.ReplaceAll(saJSON, "\n", `\n`)
			if err2 := json.Unmarshal([]byte(fallbackJSON), &sa); err2 != nil {
				return fmt.Errorf("service account key is not valid JSON: %w", err2)
			}
		}

		if sa.ClientEmail == "" {
			return fmt.Errorf("service account key has no client_email")
		}

		var scopes []string
		baseURL := conn.Service.BaseURL.Value
		switch {
		case strings.Contains(baseURL, "googleapis.com/calendar"):
			scopes = []string{"https://www.googleapis.com/auth/calendar"}
		case strings.Contains(baseURL, "sheets.googleapis.com"):
			scopes = []string{"https://www.googleapis.com/auth/spreadsheets", "https://www.googleapis.com/auth/drive.readonly"}
		case strings.Contains(baseURL, "googleapis.com/drive"):
			scopes = []string{"https://www.googleapis.com/auth/drive"}
		case strings.Contains(baseURL, "tasks.googleapis.com"):
			scopes = []string{"https://www.googleapis.com/auth/tasks"}
		case strings.Contains(baseURL, "gmail.googleapis.com"):
			scopes = []string{"https://mail.google.com/"}
		}

		// The user the service account acts as through domain-wide
		// delegation, a param of its sign-in.
		var subject string
		for _, p := range cc.Config.Params {
			if p.Name == "subject" {
				subject = p.Value
			}
		}

		cred, err := cred_registry.NewCredential(cred_registry.CredentialConfig{
			ConnectionID:        cc.ID,
			AuthType:            "google_service_account",
			ServiceAccountEmail: sa.ClientEmail,
			PrivateKey:          sa.PrivateKey,
			Scopes:              scopes,
			Subject:             subject,
		})
		if err != nil {
			return fmt.Errorf("could not build service account credential: %w", err)
		}
		if cred == nil {
			return fmt.Errorf("could not build service account credential")
		}
		return cred_registry.Default().Store(cred, nil)
	}
	return nil
}

// ensureOAuth2Credential loads a delegated oauth2_authorization_code credential
// into the registry from durable storage: the refresh token from the Credential
// store (via cc.Config.CredentialID), the client id/secret from the instance OAuth
// app registry (keyed by the blueprint's oauthApp), scopes from the connector
// blueprint, and the token URL from the credential itself — the settings and the
// appstore only for a credential that does not hold one yet, which then keeps
// it. It is the persisted-state analogue of ensureGoogleCredential
// (which rebuilds from a source secret). It is a no-op when the credential is
// already loaded or the connection does not use oauth2_authorization_code, and
// otherwise returns why the credential could not be loaded.
func ensureOAuth2Credential(ctx context.Context, s store.Storer, cc *types.ConfiguredConnection, conn *types.Connection) error {
	if _, err := cred_registry.Default().Get(cc.ID); err == nil {
		return nil
	}

	auth := activeAuth(conn, cc)
	if auth.Method != "oauth2_authorization_code" {
		return nil
	}
	if cc.Config.CredentialID == 0 {
		return fmt.Errorf("not authorized: no stored OAuth credential, connect the account again")
	}

	app, _, ok := CurrentSettings.ConnectionOAuthApp(auth.OAuthApp)
	if !ok {
		return fmt.Errorf("OAuth app %q is not configured in settings", auth.OAuthApp)
	}

	stored, err := store.LookupCredentialByID(ctx, s, cc.Config.CredentialID)
	if err != nil {
		return fmt.Errorf("stored OAuth credential %d could not be loaded: %w", cc.Config.CredentialID, err)
	}
	if stored.Credentials == "" {
		return fmt.Errorf("stored OAuth credential %d has no refresh token, connect the account again", cc.Config.CredentialID)
	}

	tokenURL := credentialTokenURL(stored)
	if tokenURL == "" {
		var catalogErr error
		tokenURL = app.TokenURL
		if tokenURL == "" && DefaultConnection != nil && DefaultConnection.services.catalog != nil {
			bp, e := DefaultConnection.services.catalog.GetOAuthApp(ctx, auth.OAuthApp)
			switch {
			case e != nil:
				catalogErr = e
			case bp != nil:
				tokenURL = bp.TokenURL
			}
		}

		if tokenURL == "" {
			if catalogErr != nil {
				return fmt.Errorf("token URL for OAuth app %q unresolved, appstore lookup failed: %w", auth.OAuthApp, catalogErr)
			}
			return fmt.Errorf("token URL for OAuth app %q unresolved: not in the appstore catalog or settings", auth.OAuthApp)
		}

		setCredentialTokenURL(stored, tokenURL)
		if err = store.UpdateCredential(ctx, s, stored); err != nil {
			return fmt.Errorf("could not save the token URL on OAuth credential %d: %w", stored.ID, err)
		}
	}

	cred := cred_registry.NewOAuth2AuthCodeCredential(
		cc.ID, app.ClientID, app.ClientSecret, tokenURL, auth.Scopes,
		"", string(stored.Credentials), time.Time{},
	)

	// Persist rotated refresh tokens back to the Credential store, never to
	// plaintext DAL params.
	credID := cc.Config.CredentialID
	cred.SetOnRotate(func(ctx context.Context, refreshToken string) error {
		c, err := store.LookupCredentialByID(ctx, s, credID)
		if err != nil {
			return err
		}
		c.Credentials = types.CredentialSecret(refreshToken)
		return store.UpdateCredential(ctx, s, c)
	})

	return cred_registry.Default().Store(cred, nil)
}

// LoadOAuth2Credentials pre-loads delegated oauth2_authorization_code credentials
// for all active configured connections into the registry at boot, so the
// refresher keeps them alive rather than minting them only on first use.
func (svc *configuredConnection) LoadOAuth2Credentials(ctx context.Context) {
	set, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		Status: []string{"active"},
	})
	if err != nil {
		return
	}

	for _, cc := range set {
		conn, err := loadConnection(ctx, svc.store, cc.ConnectionID)
		if err != nil {
			continue
		}
		ensureOAuth2Credential(ctx, svc.store, cc, conn)
	}
}

// ensureCredential loads the credential for a configured connection into the
// registry, dispatching on the selected auth method: delegated OAuth2 reads its
// tokens from durable storage; Google service accounts rebuild from a source secret.
// It returns why the credential could not be loaded.
func ensureCredential(ctx context.Context, s store.Storer, cc *types.ConfiguredConnection, conn *types.Connection) error {
	if activeAuth(conn, cc).Method == "oauth2_authorization_code" {
		return ensureOAuth2Credential(ctx, s, cc, conn)
	}
	return ensureGoogleCredential(ctx, s, cc, conn)
}

// resolveExecutor returns the appropriate HTTP executor for the given configured
// connection. Connections using bearer-token auth (delegated OAuth2, or Google
// service accounts on googleapis.com) use the token-injecting wrapper; all other
// connectors are routed through the DAL service.
func resolveExecutor(
	ctx context.Context,
	cc *types.ConfiguredConnection,
	conn *types.Connection,
	baseURL string,
	dalConnectionID uint64,
) (func(ctx context.Context, method, path string, headers map[string][]string, payload []byte) (int, map[string][]string, []byte, error), error) {
	if activeAuth(conn, cc).Method == "oauth2_authorization_code" || strings.Contains(baseURL, "googleapis.com") {
		// Bearer-token connections inject the access token via the wrapper (a
		// generic cred_registry bearer injector keyed by cc.ID). ensureCredential
		// loads the right credential source; selection is by auth method, not URL.
		if err := ensureCredential(ctx, DefaultStore, cc, conn); err != nil {
			return nil, err
		}
		gw := google.NewWrapper(baseURL, cc.ID)
		return func(ctx context.Context, method, path string, headers map[string][]string, payload []byte) (int, map[string][]string, []byte, error) {
			return gw.Run(ctx, method, path, payload, headers)
		}, nil
	}

	cw := dal.Service().GetConnectionByID(dalConnectionID)
	if cw == nil {
		return nil, fmt.Errorf("DAL connection not found: %d", dalConnectionID)
	}
	return cw.Execute, nil
}

func (svc *configuredConnection) onCheck(ctx context.Context, _ *configuredConnectionActionProps, ID uint64) (res *types.ConfiguredConnectionCheckResult, err error) {
	cc, err := loadConfiguredConnection(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanReadConfiguredConnection(ctx, cc) {
		return nil, ConfiguredConnectionErrNotAllowedToRead()
	}

	// temp: always use the live connection definition instead of the snapshot
	if err = svc.liveConnection(ctx, cc); err != nil {
		return nil, err
	}

	// Resolve templates from stored params — works for both draft and active CCs
	resolved := svc.resolveTemplates(&cc.Connection, cc.Config.Params)

	var runner connectionRunner
	if activeAuth(&cc.Connection, cc).Method == "oauth2_authorization_code" || strings.Contains(resolved.Service.BaseURL.Value, "googleapis.com") {
		// Without a credential no call can be made, so its reason is the answer.
		if err := ensureCredential(ctx, svc.store, cc, &cc.Connection); err != nil {
			failed := types.ConfiguredConnectionCheckStatus{OK: false, Message: err.Error()}
			return &types.ConfiguredConnectionCheckResult{Connectivity: failed, Auth: failed}, nil
		}
		runner = google.NewWrapper(resolved.Service.BaseURL.Value, cc.ID)
	} else {
		runner, err = restDriver.RunnerFromConnection(resolved, cc.ID)
		if err != nil {
			return nil, fmt.Errorf("could not build connection runner: %w", err)
		}
	}

	res = &types.ConfiguredConnectionCheckResult{}
	res.Connectivity = svc.checkConnectivity(ctx, runner)
	res.Auth = svc.checkAuth(ctx, runner)

	if probe := resolved.Service.Probe; probe != nil {
		ps := svc.checkProbe(ctx, runner, probe)
		res.Probe = &ps
	}

	return res, nil
}

func (svc *configuredConnection) checkConnectivity(ctx context.Context, r connectionRunner) types.ConfiguredConnectionCheckStatus {
	statusCode, _, _, err := r.Run(ctx, "HEAD", "/", nil, nil)
	// If err != nil but statusCode > 0, we reached the server but got an HTTP error. Connectivity is OK!
	if err != nil && statusCode == 0 {
		return types.ConfiguredConnectionCheckStatus{OK: false, Message: err.Error()}
	}
	return types.ConfiguredConnectionCheckStatus{OK: true}
}

func (svc *configuredConnection) checkAuth(ctx context.Context, r connectionRunner) types.ConfiguredConnectionCheckStatus {
	statusCode, _, _, err := r.Run(ctx, "GET", "/", nil, nil)

	if statusCode == 401 || statusCode == 403 {
		return types.ConfiguredConnectionCheckStatus{OK: false, Message: fmt.Sprintf("authentication failed (HTTP %d)", statusCode)}
	}

	if err != nil && statusCode == 0 {
		return types.ConfiguredConnectionCheckStatus{OK: false, Message: "network error: " + err.Error()}
	}

	// Any status code means the request passed the auth layer; only 401/403 (handled above) indicate an auth problem.
	return types.ConfiguredConnectionCheckStatus{OK: true}
}

func (svc *configuredConnection) checkProbe(ctx context.Context, r connectionRunner, probe *types.ConnectionProbe) types.ConfiguredConnectionCheckStatus {
	expected := probe.ExpectedStatus
	if expected == 0 {
		expected = 200
	}

	statusCode, _, body, err := r.Run(ctx, "GET", probe.Path.Value, nil, nil)
	if err != nil && statusCode == 0 {
		return types.ConfiguredConnectionCheckStatus{OK: false, Message: err.Error()}
	}
	if statusCode != expected {
		msg := fmt.Sprintf("probe returned HTTP %d, expected %d", statusCode, expected)
		said := providerMessage(body)
		if said == "" && err != nil {
			// The Google wrapper answers an error status with its body inside err.
			if i := strings.Index(err.Error(), "{"); i >= 0 {
				said = providerMessage([]byte(err.Error()[i:]))
			}
		}
		if said != "" {
			msg += ": " + said
		}
		return types.ConfiguredConnectionCheckStatus{OK: false, Message: msg}
	}
	return types.ConfiguredConnectionCheckStatus{OK: true}
}

// providerMessage is the reason an error response gives, read from the shapes
// providers answer with: {"error": {"message": …}}, {"error_description": …},
// {"error": …} or {"message": …}. Empty when the body carries none.
func providerMessage(body []byte) string {
	var r struct {
		Error            json.RawMessage `json:"error"`
		ErrorDescription string          `json:"error_description"`
		Message          string          `json:"message"`
	}
	if json.Unmarshal(body, &r) != nil {
		return ""
	}
	var nested struct {
		Message string `json:"message"`
	}
	var flat string
	switch {
	case json.Unmarshal(r.Error, &nested) == nil && nested.Message != "":
		return nested.Message
	case r.ErrorDescription != "":
		return r.ErrorDescription
	case json.Unmarshal(r.Error, &flat) == nil && flat != "":
		return flat
	}
	return r.Message
}

func loadConfiguredConnection(ctx context.Context, s store.ConfiguredConnections, ID uint64) (res *types.ConfiguredConnection, err error) {
	if ID == 0 {
		return nil, errors.NotFound("connection not found")
	}

	if res, err = store.LookupConfiguredConnectionByID(ctx, s, ID); errors.IsNotFound(err) {
		err = errors.NotFound("connection not found")
	}

	return
}

// usableConnection refuses configured connection cc unless the store still
// holds it, active.
func usableConnection(ctx context.Context, s store.ConfiguredConnections, cc *types.ConfiguredConnection) error {
	stored, err := store.LookupConfiguredConnectionByID(ctx, s, cc.ID)
	if errors.IsNotFound(err) || (err == nil && (stored.DeletedAt != nil || stored.Status != "active")) {
		return ConfiguredConnectionErrUnavailable(&configuredConnectionActionProps{connection: cc})
	}
	return err
}

// liveConnection replaces cc.Connection with the current live connection definition
// fetched from the store. This is a temporary measure to avoid stale snapshots
// until a proper sync/versioning flow is implemented.
func (svc *configuredConnection) liveConnection(ctx context.Context, cc *types.ConfiguredConnection) error {
	conn, err := loadConnection(ctx, svc.store, cc.ConnectionID)
	if err != nil {
		return err
	}
	cc.Connection = *conn
	return nil
}

// resolveTemplates substitutes all {{placeholder}} variables in a connection's
// Template fields with values from the connection's scoped params.
// Returns a deep copy of the connection with all templates resolved.
func (svc *configuredConnection) resolveTemplates(conn *types.Connection, params []types.ConfiguredConnectionParam) *types.Connection {
	// Build a quick lookup: "scope|name" → value
	lookup := make(map[string]string, len(params))
	for _, p := range params {
		key := joinScope(p.Scope) + "|" + p.Name
		lookup[key] = p.Value
	}

	// ConfigParams are declared in the spec under service.params and stored
	// with scope ["service"]. Ensure they are also reachable by unscoped templates.
	svcScope := joinScope([]string{"service"})
	for _, cp := range conn.Service.Params {
		if v, ok := lookup[svcScope+"|"+cp.Name]; ok {
			lookup["|"+cp.Name] = v
		}
	}

	resolve := func(tpl *types.ConnectionTemplate, scope []string) {
		scopeKey := joinScope(scope)
		tpl.Value = placeholderRe.ReplaceAllStringFunc(tpl.Value, func(match string) string {
			sub := placeholderRe.FindStringSubmatch(match)
			if len(sub) < 2 {
				return match
			}
			if v, ok := lookup[scopeKey+"|"+sub[1]]; ok {
				return v
			}
			return match
		})
	}

	resolveHTTPAction := func(op *types.ConnectionHTTPAction, scope []string) {
		if op == nil {
			return
		}
		resolve(&op.Path, scope)
		resolve(&op.BodyTemplate, scope)
		for k, h := range op.Headers {
			resolve(&h, scope)
			op.Headers[k] = h
		}
		for k, q := range op.QueryParams {
			resolve(&q, scope)
			op.QueryParams[k] = q
		}
	}

	// Deep-copy connection so we don't mutate the original
	out := *conn

	// Service-level
	resolve(&out.Service.BaseURL, []string{"service", "baseURL"})

	headers := make(map[string]types.ConnectionTemplate, len(out.Service.Headers))
	for k, h := range out.Service.Headers {
		resolve(&h, []string{"service", "headers"})
		headers[k] = h
	}
	out.Service.Headers = headers

	authParams := make(map[string]types.ConnectionTemplate, len(out.Service.Auth.Params))
	for k, p := range out.Service.Auth.Params {
		resolve(&p, []string{"service", "auth"})
		authParams[k] = p
	}
	out.Service.Auth.Params = authParams

	// Resources
	resources := make(types.ConnectionResources, len(out.Resources))
	copy(resources, out.Resources)
	for i := range resources {
		resolve(&resources[i].Endpoint, []string{"resources", resources[i].Handle, "endpoint"})

		resolveHTTPAction(resources[i].Operations.List, []string{"resources", resources[i].Handle, "standardOperations", "list"})
		resolveHTTPAction(resources[i].Operations.Read, []string{"resources", resources[i].Handle, "standardOperations", "read"})
		resolveHTTPAction(resources[i].Operations.Create, []string{"resources", resources[i].Handle, "standardOperations", "create"})
		resolveHTTPAction(resources[i].Operations.Update, []string{"resources", resources[i].Handle, "standardOperations", "update"})
		resolveHTTPAction(resources[i].Operations.Delete, []string{"resources", resources[i].Handle, "standardOperations", "delete"})
	}
	out.Resources = resources

	// Standard operations

	// Custom operations
	ops := make(types.ConnectionOperations, len(out.Operations))
	copy(ops, out.Operations)
	for i := range ops {
		for j := range ops[i].Steps {
			if ops[i].Steps[j].HTTP != nil {
				resolveHTTPAction(ops[i].Steps[j].HTTP, []string{"operations", ops[i].Handle})
			}
		}
	}
	out.Operations = ops

	return &out
}

// dispatch orchestrates sub-system provisioning from a resolved connection definition.
// TODO: implement Compose, Automation, and IG provisioning.
func (svc *configuredConnection) dispatch(ctx context.Context, resolved *types.Connection, conn *types.ConfiguredConnection) (rsp dispatchRsp, err error) {
	if !strings.HasPrefix(resolved.Handle, "google-") {
		rsp.dalConnection, err = svc.provisionDAL(ctx, resolved, conn)
		if err != nil {
			return rsp, err
		}
	} else {
		rsp.dalConnection = &types.DalConnection{ID: 0}
	}

	if err = svc.provisionWebhooks(ctx, resolved, conn); err != nil {
		return rsp, err
	}

	// modules, err := svc.provisionModules(ctx, resolved.Resources, conn.Config.NamespaceID, dalConn.ID)
	// err = svc.provisionAutomation(ctx, resolved.Operations, modules, dalConn.ID)

	return
}

func (svc *configuredConnection) provisionDAL(ctx context.Context, resolved *types.Connection, conn *types.ConfiguredConnection) (*types.DalConnection, error) {
	// Build DAL connection params
	params := map[string]any{
		"url": resolved.Service.BaseURL.Value,
	}

	for k, h := range resolved.Service.Headers {
		if params["headers"] == nil {
			params["headers"] = map[string]string{}
		}
		params["headers"].(map[string]string)[k] = h.Value
	}

	// For Google service accounts or OAuth2, we use the credential ID.
	// We'll pass it in params so the driver can retrieve it via cred_registry.
	if conn.Config.CredentialID > 0 {
		params["credentialID"] = conn.Config.CredentialID
	}

	if resolved.Service.Auth.Method != "" {
		authParams := make(map[string]any)
		for k, p := range resolved.Service.Auth.Params {
			authParams[k] = p.Value
		}

		params["auth"] = map[string]any{
			"method": resolved.Service.Auth.Method,
			"params": authParams,
		}
	}

	dalConn := &types.DalConnection{
		Handle: fmt.Sprintf("%s_%d", resolved.Handle, conn.ID),
		Type:   "corteza::system:dal-connection",
		Meta: types.DalConnectionMeta{
			Name: conn.Name,
		},
		Config: types.DalConnectionConfig{
			DAL: &types.DalConnectionConfigDAL{
				Type:   "corteza::dal:connection:rest",
				Params: params,
			},
		},
		Labels: map[string]string{
			"human/connection-id":         strconv.FormatUint(resolved.ID, 10),
			"human/connection-revision":   strconv.Itoa(resolved.Revision),
			"human/configured-connection": strconv.FormatUint(conn.ID, 10),
		},
	}

	// Create via dal connection service
	if svc.services.dalConnection == nil {
		return nil, fmt.Errorf("dalConnection service not injected")
	}

	return svc.services.dalConnection.Create(ctx, dalConn)
}

// RegisterAllOperations loads all active configured connections and registers
// their operations into the automation construct library.
// Called on boot from service.go.
func (svc *configuredConnection) RegisterAllOperations(ctx context.Context) {
	set, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		Status: []string{"active"},
	})
	if err != nil {
		return
	}

	// Group configured connections by their source connection (connector)
	byConn := make(map[uint64][]types.ConfiguredConnection)
	for _, cc := range set {
		byConn[cc.ConnectionID] = append(byConn[cc.ConnectionID], *cc)
	}

	for connID, ccs := range byConn {
		conn, err := loadConnection(ctx, svc.store, connID)
		if err != nil {
			continue
		}
		svc.registerOperations(conn, ccs)
		for _, cc := range ccs {
			cc.Connection = *conn // use the live definition, not the CC snapshot
			svc.registerWebhookTriggers(cc, ccs)
		}
	}
}

// ReRegisterConnection refreshes one connector's functions in the construct
// library without a restart: it drops the connection's existing functions (so
// renamed or removed operations disappear) and re-registers from the current
// definition and its active configured connections.
func (svc *configuredConnection) ReRegisterConnection(ctx context.Context, connID uint64) {
	automationService.ConstructLibrary().RemoveFunctions(fmt.Sprintf("conn_%d_", connID))
	automationService.ConstructLibrary().RemoveTriggers(connectionWebhookResourceType(connID))

	conn, err := loadConnection(ctx, svc.store, connID)
	if err != nil {
		return
	}

	set, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		ConnectionID: connID,
		Status:       []string{"active"},
	})
	if err != nil {
		return
	}
	ccs := make([]types.ConfiguredConnection, 0, len(set))
	for _, cc := range set {
		ccs = append(ccs, *cc)
	}

	svc.registerOperations(conn, ccs)
	for _, cc := range ccs {
		cc.Connection = *conn // use the live definition, not the CC snapshot
		svc.registerWebhookTriggers(cc, ccs)
	}
}

// registerOperations converts each ConnectionOperation into a ConstructFunction
// and adds it to the automation construct library.
func (svc *configuredConnection) registerOperations(conn *types.Connection, ccs []types.ConfiguredConnection) {
	if len(ccs) == 0 || len(conn.Operations) == 0 {
		return
	}

	fns := make([]atypes.ConstructFunction, 0, len(conn.Operations))
	for _, op := range conn.Operations {
		fn := operationToFunction(*conn, ccs, op)
		fns = append(fns, fn)
	}

	automationService.ConstructLibrary().AddFunctions(fns...)
}

// constructIcon prefers the per-operation/per-trigger icon declared by the
// connector and falls back to the connector's brand slug.
func constructIcon(item *types.ConnectionIcon, brandSlug string) *atypes.NgAutomationIcon {
	if item != nil && item.Value != "" {
		t := item.Type
		if t == "" {
			t = "name"
		}
		return &atypes.NgAutomationIcon{Type: t, Value: item.Value}
	}
	if brandSlug != "" {
		return &atypes.NgAutomationIcon{Type: "brand", Value: brandSlug}
	}
	return nil
}

// connectorGroupIcon is the group icon of a connector's steps and triggers:
// its brand logo, or the connection glyph when it has none. Only a
// connector's constructs carry a group icon.
func connectorGroupIcon(brandSlug string) *atypes.NgAutomationIcon {
	if icon := constructIcon(nil, brandSlug); icon != nil {
		return icon
	}
	return &atypes.NgAutomationIcon{Type: "name", Value: "link"}
}

func operationToFunction(conn types.Connection, ccs []types.ConfiguredConnection, op types.ConnectionOperation) atypes.ConstructFunction {
	ref := fmt.Sprintf("conn_%d_%s", conn.ID, op.Handle)

	// Build a lookup map: configurationID → dalConnectionID
	dalByConfig := make(map[uint64]uint64, len(ccs))
	for _, cc := range ccs {
		dalByConfig[cc.ID] = cc.Config.DalConnectionID
	}

	configParam := &atypes.Param{
		ArgumentName: "configurationID",
		Types:        []string{"ID"},
		Required:     true,
		Meta: &atypes.ParamMeta{
			Label:       "Configuration",
			Description: "Which configured connection to use",
		},
	}

	params := generateFunctionArguments(conn, op)
	segments := generateFunctionSegments(conn, op, params)
	results := generateFunctionResults(conn, op)

	// Turn inputs that declare options into a Select and preselect the default.
	applyInputOptions(segments, op)
	applyInputPlaceholders(segments, op)
	applyFileInputs(segments, op)

	// Add the parameter and segment for config ID
	params = append(atypes.ParamSet{configParam}, params...)

	input := generateSegmentInput(atypes.ParamSet{configParam})
	configOptions := make([]atypes.SelectItem, len(ccs))
	for i, cc := range ccs {
		configOptions[i] = atypes.SelectItem{
			Label:     cc.Name,
			Value:     strconv.FormatUint(cc.ID, 10),
			Scoped:    true,
			ProjectID: cc.ProjectID,
		}
	}
	input[0].Input.Options = configOptions
	input[0].Input.Type = "Select"

	segments[0].Sections[0].Elements = append(input, segments[0].Sections[0].Elements...)

	// Inject discovered options (spreadsheetId → Select, sheetName → tab list).
	// Use the first connection that has discovery data, not just ccs[0].
	for i := range ccs {
		if len(ccs[i].Config.Discovery) > 0 {
			injectDiscoveredOptions(segments, ccs[i].Config.Discovery)
			break
		}
	}

	// Render the "values" input as a table sourced from the sheet's header row.
	var argsMerger atypes.FunctionMerger
	if strings.Contains(conn.Service.BaseURL.Value, "sheets.googleapis.com") {
		relabelSheetOptions(segments)
		// Worksheet-id inputs become a picker (name → numeric sheet id).
		setInputTypeByArgument(segments, "sheetId", "Worksheet")
		setInputTypeByArgument(segments, "sourceSheetId", "Worksheet")
		setInputTypeByArgument(segments, "destSheetId", "Worksheet")
		// The tab input is a name (used in A1 ranges); give it a picker scoped
		// to the chosen spreadsheet instead of the flat cross-sheet option list.
		// The dynamic picker fetches its own options, ignoring any baked ones.
		setInputTypeByArgument(segments, "sheetName", "WorksheetName")
		if in := operationInput(op, "values"); in != nil && in.Aggregate {
			setInputTypeByArgument(segments, "values", "SheetGrid")
			setParamAggregateByName(params, "values")
			// Grid cells are per-cell targets (r{i}c{j}); rebuild the 2D array.
			argsMerger = sheetsGridArgsMerger
		}
	}

	// Google Calendar: the eventId input becomes a picker scoped to the chosen
	// calendar (calendarId is already a Select of discovered calendars), and the
	// RFC3339 time inputs become date-time pickers.
	if strings.Contains(conn.Service.BaseURL.Value, "googleapis.com/calendar") {
		setInputTypeByArgument(segments, "eventId", "CalendarEvent")
		setInputTypeByArgument(segments, "startTime", "CalendarDateTime")
		setInputTypeByArgument(segments, "endTime", "CalendarDateTime")
		setInputTypeByArgument(segments, "timeMin", "CalendarDateTime")
		setInputTypeByArgument(segments, "timeMax", "CalendarDateTime")
		setInputTypeByArgument(segments, "timeZone", "Timezone")
		setInputTypeByArgument(segments, "location", "CalendarLocation")
	}

	icon := constructIcon(op.Meta.Icon, conn.Meta.Icon)

	return atypes.ConstructFunction{
		Ref:       ref,
		Kind:      "function",
		Groups:    []string{conn.Meta.Short},
		GroupIcon: connectorGroupIcon(conn.Meta.Icon),
		Meta: &atypes.ConstructFunctionMeta{
			Short:       op.Meta.Short,
			Description: op.Meta.Description,
			Icon:        icon,
		},
		Parameters: params,
		Results:    results,
		Segments:   segments,
		ArgsMerger: argsMerger,
		Labels: map[string]string{
			"connection": "step,workflow",
			op.Handle:    "step",
		},
		Handler: func(ctx context.Context, in *expr.Vars) (out *expr.Vars, err error) {
			out = &expr.Vars{}
			defer func() {
				if err == nil {
					typeOutputs(conn.Handle, op, out)
				}
			}()

			// Resolve which configured connection to use
			var configID uint64
			if v, ok := in.Dict()["configurationID"]; ok {
				switch id := v.(type) {
				case uint64:
					configID = id
				case int64:
					configID = uint64(id)
				case float64:
					configID = uint64(id)
				case string:
					configID, _ = strconv.ParseUint(id, 10, 64)
				}
			}

			dalConnectionID, ok := dalByConfig[configID]
			if !ok && configID != 0 {
				// Named by its ID: a connection deleted before the step was built
				// has left no name behind.
				id := strconv.FormatUint(configID, 10)
				return nil, ConfiguredConnectionErrUnavailable(&configuredConnectionActionProps{connection: &types.ConfiguredConnection{ID: configID, Name: id}})
			} else if !ok {
				return nil, fmt.Errorf("unknown configurationID: %d", configID)
			}

			var cc *types.ConfiguredConnection
			for _, c := range ccs {
				if c.ID == configID {
					cc = &c
					break
				}
			}
			if cc == nil {
				return nil, fmt.Errorf("configured connection not found: %d", configID)
			}

			if err = runnableInProject(ctx, cc); err != nil {
				return nil, err
			}

			if err = usableConnection(ctx, DefaultStore, cc); err != nil {
				return nil, err
			}

			// Re-resolve to get correct BaseURL for this cc
			resolved := ConfiguredConnectionSvc().resolveTemplates(&cc.Connection, cc.Config.Params)
			baseURL := resolved.Service.BaseURL.Value

			// @todo driver selection does not belong in the service layer.
			// Once Google connectors are provisioned as proper DAL connections
			// (with the google wrapper as the underlying transport), this
			// branching can be removed and all connectors can go through
			// dal.Service().GetConnectionByID uniformly.
			execute, err := resolveExecutor(ctx, cc, &conn, baseURL, dalConnectionID)
			if err != nil {
				return nil, err
			}

			// Build shared vars map once; mime_build steps may add to it.
			vars := make(map[string]any, len(cc.Config.Params))
			for _, p := range cc.Config.Params {
				if isConnectionSetting(p.Scope) {
					vars[p.Name] = p.Value
				}
			}
			for k, v := range in.Dict() {
				vars[k] = v
			}

			// Apply operation input defaults for arguments the caller left empty, so template placeholders resolve.
			for _, ip := range op.Input {
				if ip.Meta == nil {
					continue
				}
				if v, ok := vars[ip.Name]; ok {
					if s, isStr := v.(string); !isStr || s != "" {
						continue
					}
				}
				if d, ok := ip.Meta["default"].(string); ok && d != "" {
					vars[ip.Name] = d
				}
			}

			// The placeholder engine can only substitute names, so resolve the
			// Sheets companions here: the numeric sheetId, the 0-based row index
			// and the insert window.
			if strings.Contains(baseURL, "sheets.googleapis.com") {
				if err = injectSheetRowVars(ctx, baseURL, cc.ID, op, vars); err != nil {
					return nil, err
				}
			}

			// Google Calendar: attendees arrive as a list of emails, but the API
			// wants attendee objects; wrap each so flat {{attendees}} renders
			// [{"email":"a@b.com"}, …]. The flat template engine cannot iterate.
			if strings.Contains(baseURL, "googleapis.com/calendar") {
				wrapCalendarAttendees(vars)
				if err = offsetCalendarTimes(vars); err != nil {
					return nil, err
				}
			}

			if strings.Contains(baseURL, "gmail.googleapis.com") {
				resolveGmailLabel(vars, cc.Config.Discovery)
			}

			if strings.Contains(baseURL, "googleapis.com/drive") {
				prepareDriveVars(vars)
			}

			files, err := openFileInputs(ctx, op, vars)
			if err != nil {
				return nil, err
			}

			var (
				respBody    []byte
				respHeaders map[string][]string
			)
			for _, step := range op.Steps {
				if !stepRuns(step, vars) {
					continue
				}
				// "fetch" is an alias for an http step whose action is under "fetch".
				if step.HTTP == nil && step.Fetch != nil {
					step.HTTP = step.Fetch
					step.Type = "http"
				}
				switch step.Type {
				case "mime_build":
					if step.MimeBuild == nil {
						continue
					}
					mb := step.MimeBuild
					to := strings.TrimSpace(resolveMimeField(mb.To, vars))
					subject := strings.TrimSpace(resolveMimeField(mb.Subject, vars))
					body := resolveMimeField(mb.Body, vars)
					html := resolveMimeField(mb.HTML, vars)
					from := strings.TrimSpace(resolveMimeField(mb.From, vars))
					headers := make(map[string]string, len(mb.Headers))
					for name, tpl := range mb.Headers {
						headers[name] = strings.TrimSpace(resolveMimeField(tpl, vars))
					}
					if mb.Reply != nil {
						applyMimeReply(mb.Reply, vars, &to, &subject, headers)
					}
					outKey := mb.Output
					if outKey == "" {
						outKey = "raw"
					}
					raw, err := buildMIMEEmail(from, to, subject, body, html, headers, files[mb.Attachments]...)
					if err != nil {
						return nil, fmt.Errorf("mime_build: %w", err)
					}
					vars[outKey] = raw

				case "http":
					if step.HTTP == nil {
						continue
					}
					path, headers, payload, err := buildHTTPRequest(*step.HTTP, in, vars)
					if err != nil {
						return nil, err
					}

					if strings.Contains(baseURL, "googleapis.com/drive") {
						if err = refuseDriveDocDownload(path, vars); err != nil {
							return nil, err
						}
					}

					// Google Calendar update: send only the fields the user filled
					// so a PATCH leaves the rest of the event untouched. The flat
					// template cannot omit empty fields, so build the body here.
					if op.Handle == "update-event" {
						payload = buildCalendarUpdateBody(vars)
					}

					var (
						statusCode int
						outHeaders map[string][]string
						body       []byte
					)
					if step.Paging != nil {
						statusCode, outHeaders, body, err = runPagedStep(ctx, execute, step.HTTP.Method, path, headers, payload, step.Paging, vars)
					} else {
						statusCode, outHeaders, body, err = execute(ctx, step.HTTP.Method, path, headers, payload)
					}
					if err != nil {
						return nil, fmt.Errorf("operation execution failed: %w", err)
					}

					if err = checkHTTPResponse(statusCode, outHeaders, body); err != nil {
						return nil, err
					}

					respBody, respHeaders = body, outHeaders

					// Feed mapped response values into vars so later steps can
					// reference them (e.g. a fetched threadId in the send body).
					if len(step.HTTP.ResponseMap) > 0 {
						var parsed any
						if json.Unmarshal(body, &parsed) == nil {
							for name, path := range step.HTTP.ResponseMap {
								if v := extractByPath(parsed, resolveSelector(splitPath(path), vars)); v != nil {
									vars[name] = v
								}
							}
						}
					}

					// Google Calendar add-attendees: merge the event's fetched
					// attendees with the new ones so the PATCH appends rather
					// than replaces the guest list.
					if op.Handle == "add-attendees-to-event" {
						vars["mergedAttendees"] = mergeCalendarAttendees(vars["existingAttendees"], vars["attendees"])
					}
				}
			}

			for _, outField := range op.Output {
				if v, ok := stepValueOutput(outField, vars); ok {
					_ = out.Set(outField.Name, v)
				}
			}

			if len(respBody) == 0 || len(op.Output) == 0 {
				return out, nil
			}

			var respData any
			if text, ok, err := textResponse(respHeaders, respBody); err != nil {
				if !outputsBodyFile(op) {
					return out, err
				}
				contentType, _, _ := mime.ParseMediaType(headerValue(respHeaders, "Content-Type"))
				respData = map[string]any{"contentType": contentType}
			} else if ok {
				respData = text
			} else if err := json.Unmarshal(respBody, &respData); err != nil && !outputsBodyFile(op) {
				return out, fmt.Errorf("failed to parse response JSON: %w", err)
			}

			// The top-insert path ends on values.update, whose fields sit at the
			// top level; append nests them under "updates". Wrap the flat shape so
			// one set of updates.* output selectors covers both.
			if op.Handle == "create-spreadsheet-rows" {
				if m, ok := respData.(map[string]any); ok {
					if _, hasUpdates := m["updates"]; !hasUpdates {
						if _, flat := m["updatedRange"]; flat {
							respData = map[string]any{"updates": m}
						}
					}
				}
			}

			attachmentFiles := map[string][]expr.TypedValue{}
			for _, outField := range op.Output {
				if isFileSelector(outField.Selector) {
					f, err := fileOutput(ctx, outField, respBody, respHeaders, vars)
					if err != nil {
						return out, err
					}
					if f != nil {
						_ = out.Set(outField.Name, f)
					}
					continue
				}
				if isMailAttachmentsSelector(outField.Selector) {
					_ = out.Set(outField.Name, mailAttachmentsValue(respData))
					continue
				}
				if isMailAttachmentFilesSelector(outField.Selector) {
					name := strings.Join(resolveSelector(outField.Selector[1:], vars), "")
					ff, done := attachmentFiles[name]
					if !done {
						if ff, err = gmailAttachmentFiles(ctx, execute, respData, name); err != nil {
							return out, err
						}
						attachmentFiles[name] = ff
					}
					v, err := mailAttachmentFilesOutput(outField, ff)
					if err != nil {
						return out, err
					}
					if v != nil {
						_ = out.Set(outField.Name, v)
					}
					continue
				}
				if isSheetRowsSelector(outField.Selector) {
					_ = out.Set(outField.Name, sheetRowsOutput(outField, respData, vars))
					continue
				}
				if isMailBodySelector(outField.Selector) {
					_ = out.Set(outField.Name, mailBodyValue(respData, outField.Selector))
					continue
				}
				if isStepValueSelector(outField.Selector) {
					continue
				}
				if len(outField.Selector) == 0 {
					_ = out.Set(outField.Name, extractByPath(respData, []string{outField.Name}))
					continue
				}
				_ = out.Set(outField.Name, extractByPath(respData, resolveSelector(outField.Selector, vars)))
			}

			return
		},
	}
}

// buildHTTPRequest resolves templates in path, query params, headers, and body
// for a single HTTP operation, returning the final path, headers, and payload.
func buildHTTPRequest(http types.ConnectionHTTPAction, in *expr.Vars, vars map[string]any) (path string, headers map[string][]string, payload []byte, err error) {
	if path, err = resolveTemplatePath(http.Path, vars); err != nil {
		return "", nil, nil, fmt.Errorf("path: %w", err)
	}

	// Google AIP-style custom verbs (e.g. ":batchUpdate") start with ":" and
	// cannot be parsed by url.Parse (it treats ":" as a scheme separator).
	// For these we skip the parse-and-merge step; query params are appended
	// manually and the executor's buildURL handles the base-URL concatenation.
	if strings.HasPrefix(path, ":") {
		if len(http.QueryParams) > 0 {
			q := url.Values{}
			if err = setQueryParams(q, http.QueryParams, vars); err != nil {
				return "", nil, nil, err
			}
			if len(q) > 0 {
				path = path + "?" + q.Encode()
			}
		}
	} else {
		u, err := url.Parse(path)
		if err != nil {
			return "", nil, nil, fmt.Errorf("invalid path %q: %w", path, err)
		}
		q := u.Query()
		if err = setQueryParams(q, http.QueryParams, vars); err != nil {
			return "", nil, nil, err
		}
		u.RawQuery = q.Encode()
		path = u.String()
	}

	headers = make(map[string][]string, len(http.Headers))
	for k, tpl := range http.Headers {
		v, e := resolveTemplate(tpl, vars)
		if e != nil {
			return "", nil, nil, fmt.Errorf("header %q: %w", k, e)
		}
		headers[k] = []string{v}
	}

	if http.BodyTemplate.Value != "" {
		body, e := resolveBody(http.BodyTemplate, vars, headerValue(headers, "Content-Type"))
		if e != nil {
			return "", nil, nil, fmt.Errorf("bodyTemplate: %w", e)
		}
		payload = []byte(body)
	} else if in.Len() > 0 && (http.Method == "POST" || http.Method == "PUT" || http.Method == "PATCH") {
		payload, _ = json.Marshal(in.Dict())
	}

	return
}

// setQueryParams resolves each query parameter into q. A parameter that is a
// single placeholder whose value is missing or blank is left out, so an
// optional input left empty sends no parameter rather than "name=".
func setQueryParams(q url.Values, params map[string]types.ConnectionTemplate, vars map[string]any) error {
	for k, tpl := range params {
		if m := lonePlaceholderRe.FindStringSubmatch(tpl.Value); m != nil && blankVar(vars[m[1]]) {
			continue
		}
		v, err := resolveTemplate(tpl, vars)
		if err != nil {
			return fmt.Errorf("queryParam %q: %w", k, err)
		}
		q.Set(k, v)
	}
	return nil
}

var lonePlaceholderRe = regexp.MustCompile(`^\s*\{\{\s*(\w+)\s*\}\}\s*$`)

// blankVar reports whether a run variable is missing, nil or a blank string.
func blankVar(v any) bool {
	if tv, ok := v.(expr.TypedValue); ok {
		v = tv.Get()
	}
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	}
	return false
}

// checkHTTPResponse returns an error if the response indicates a failure,
// combining the HTTP status code, any standard error headers, and the body.
func checkHTTPResponse(statusCode int, headers map[string][]string, body []byte) error {
	if statusCode < 400 {
		return nil
	}

	var headerErr string
	for _, h := range []string{"X-Error", "X-Error-Message", "X-Api-Error"} {
		if vals := headers[h]; len(vals) > 0 && vals[0] != "" {
			headerErr = vals[0]
			break
		}
	}

	switch {
	case headerErr != "" && len(body) > 0:
		return fmt.Errorf("request failed (status %d, %s): %s", statusCode, headerErr, body)
	case headerErr != "":
		return fmt.Errorf("request failed (status %d): %s", statusCode, headerErr)
	case len(body) > 0:
		return fmt.Errorf("request failed (status %d): %s", statusCode, body)
	default:
		return fmt.Errorf("request failed (status %d)", statusCode)
	}
}

// resolveTemplate interpolates values and omits missing optional placeholders.
func resolveTemplate(tpl types.ConnectionTemplate, vars map[string]any) (string, error) {
	return resolveTemplateEscaped(tpl, vars, nil)
}

// resolveTemplatePath resolves a URL-path template, percent-encoding each
// substituted value so an id containing reserved characters (e.g. a calendarId
// like "en.bd#holiday@…") cannot break the request URL. Template literals — the
// path separators and any "?query" tail — are left untouched. A value the
// template wraps in single quotes ('{{sheetName}}', a tab in an A1 range) has
// its own single quotes doubled, so it cannot close the quotes early.
func resolveTemplatePath(tpl types.ConnectionTemplate, vars map[string]any) (string, error) {
	var out strings.Builder
	piece := func(text string, escape func(string) string) error {
		s, err := resolveTemplateEscaped(types.ConnectionTemplate{Value: text, Placeholders: tpl.Placeholders}, vars, escape)
		out.WriteString(s)
		return err
	}

	last := 0
	for _, at := range quotedPlaceholderRe.FindAllStringIndex(tpl.Value, -1) {
		if err := piece(tpl.Value[last:at[0]], url.PathEscape); err != nil {
			return "", err
		}
		if err := piece(tpl.Value[at[0]:at[1]], func(s string) string { return url.PathEscape(doubleSingleQuotes(s)) }); err != nil {
			return "", err
		}
		last = at[1]
	}
	if err := piece(tpl.Value[last:], url.PathEscape); err != nil {
		return "", err
	}
	return out.String(), nil
}

// quotedPlaceholderRe is a placeholder a template wraps in single quotes.
var quotedPlaceholderRe = regexp.MustCompile(`'\{\{\s*\w+\s*\}\}'`)

// doubleSingleQuotes writes each single quote of s twice, the way a
// single-quoted name carries one of its own.
func doubleSingleQuotes(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// resolveTemplateEscaped interpolates values and omits missing optional
// placeholders. When escape is non-nil it is applied to each substituted value.
func resolveTemplateEscaped(tpl types.ConnectionTemplate, vars map[string]any, escape func(string) string) (string, error) {
	return resolveTemplateMarked(tpl, vars, escape, "")
}

// resolveTemplateMarked interpolates values and writes unset in place of an
// optional placeholder with no default that is missing or empty.
func resolveTemplateMarked(tpl types.ConnectionTemplate, vars map[string]any, escape func(string) string, unset string) (string, error) {
	if tpl.Value == "" {
		return "", nil
	}

	esc := func(s string) string {
		if escape != nil {
			return escape(s)
		}
		return s
	}

	// Build metadata lookup
	meta := make(map[string]types.ConnectionPlaceholder, len(tpl.Placeholders))
	for _, p := range tpl.Placeholders {
		meta[p.Name] = p
	}

	var resolveErr error
	result := placeholderRe.ReplaceAllStringFunc(tpl.Value, func(match string) string {
		if resolveErr != nil {
			return match
		}
		sub := placeholderRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		name := sub[1]

		if v, ok := vars[name]; ok {
			raw := v
			if tv, is := v.(expr.TypedValue); is {
				type dictI interface{ Dict() map[string]any }
				type sliceI interface{ Slice() []any }

				if d, ok := tv.(dictI); ok {
					raw = d.Dict()
				} else if s, ok := tv.(sliceI); ok {
					raw = s.Slice()
				} else {
					raw = tv.Get()
				}
			}

			switch s := raw.(type) {
			case string:
				if p, ok := meta[name]; ok && s == "" && !p.Required {
					if p.Default != "" {
						return esc(p.Default)
					}
					return unset
				}
				return esc(s)
			default:
				b, _ := json.Marshal(s)
				return esc(string(b))
			}
		}

		// Not provided — consult placeholder metadata
		if p, ok := meta[name]; ok {
			if !p.Required {
				if p.Default == "" {
					return unset
				}
				return esc(p.Default)
			}
		}

		resolveErr = fmt.Errorf("missing required placeholder %q", name)
		return match
	})
	return result, resolveErr
}

// extractByPath walks a parsed JSON tree (`any`) using a slice of string keys.
func extractByPath(data any, path []string) any {
	current := data
	for _, p := range path {
		// key[field=value] selects the array element under key whose field
		// equals value (case-insensitive) — e.g. headers[name=Message-ID].
		if key, field, value, ok := parsePathFilter(p); ok {
			m, isMap := current.(map[string]any)
			if !isMap {
				return nil
			}
			arr, isArr := m[key].([]any)
			if !isArr {
				return nil
			}
			current = nil
			for _, el := range arr {
				em, ok := el.(map[string]any)
				if !ok {
					continue
				}
				if s, ok := em[field].(string); ok && strings.EqualFold(s, value) {
					current = em
					break
				}
			}
			if current == nil {
				return nil
			}
			continue
		}

		switch v := current.(type) {
		case map[string]any:
			current = v[p]
		case []any:
			// A numeric segment indexes into an array (e.g. messages.0.id).
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(v) {
				return nil
			}
			current = v[idx]
		default:
			return nil // Cannot traverse further
		}
	}
	return current
}

// splitPath splits a response path on "." at bracket depth zero, so a filter
// segment like headers[?(@.name=='Message-ID')] stays intact.
func splitPath(path string) []string {
	var segs []string
	depth, start := 0, 0
	for i, c := range path {
		switch c {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case '.':
			if depth == 0 {
				segs = append(segs, path[start:i])
				start = i + 1
			}
		}
	}
	return append(segs, path[start:])
}

// parsePathFilter parses an array-filter path segment, accepting both the plain
// "key[field=value]" form and the JSONPath "key[?(@.field=='value')]" form.
func parsePathFilter(seg string) (key, field, value string, ok bool) {
	open := strings.IndexByte(seg, '[')
	if open < 0 || !strings.HasSuffix(seg, "]") {
		return "", "", "", false
	}
	key = seg[:open]
	inner := seg[open+1 : len(seg)-1]
	if strings.HasPrefix(inner, "?(@.") && strings.HasSuffix(inner, ")") {
		inner = inner[len("?(@.") : len(inner)-1]
	}
	sep := "=="
	if !strings.Contains(inner, sep) {
		sep = "="
	}
	i := strings.Index(inner, sep)
	if i < 0 {
		return "", "", "", false
	}
	field = strings.TrimSpace(inner[:i])
	value = strings.Trim(strings.TrimSpace(inner[i+len(sep):]), `'"`)
	return key, field, value, true
}

// normalizeParamType maps common type aliases from connection operation specs
// to the canonical type names registered in the automation expr registry.
func normalizeParamType(t string) string {
	switch strings.ToLower(t) {
	case "number":
		return "Integer"
	}
	return t
}

// isConnectionSetting reports whether a param of that scope is one of the
// connector's service.params, which operations read; sign-in values (scope
// service.auth) and the base URL and header placeholders are not.
func isConnectionSetting(scope []string) bool {
	return len(scope) == 1 && scope[0] == "service"
}

func generateFunctionArguments(conn types.Connection, op types.ConnectionOperation) (params atypes.ParamSet) {
	// Build a set of service-level param names so we can silently skip
	// operation-level inputs that duplicate them — those are resolved from
	// the configured connection's stored values, not from runtime user input.
	serviceParams := make(map[string]bool)
	for _, dp := range conn.DerivedParams {
		if isConnectionSetting(dp.Scope) {
			serviceParams[dp.Name] = true
		}
	}

	inLookup := make(map[string]bool)

	// Build a set of variables produced by intermediate steps
	// so we don't expose them to the user as derived params.
	for _, step := range op.Steps {
		if step.MimeBuild != nil {
			outKey := step.MimeBuild.Output
			if outKey == "" {
				outKey = "raw"
			}
			inLookup[outKey] = true
		}
	}

	// Explicit arguments — skip any that are already covered by service-level params
	for _, in := range op.Input {
		if serviceParams[in.Name] {
			continue
		}
		inLookup[in.Name] = true
		label := labelFromName(in.Name)
		if lv, ok := in.Meta["label"].(string); ok && lv != "" {
			label = lv
		}
		description, _ := in.Meta["description"].(string)
		params = append(params, &atypes.Param{
			ArgumentName: in.Name,
			Types:        inputParamTypes(in.Type),
			Required:     in.Required,
			Aggregate:    in.Aggregate,
			Meta: &atypes.ParamMeta{
				Label:       label,
				Description: description,
			},
		})
	}

	// Implicit from derived parameters
	for _, dp := range conn.DerivedParams {
		if len(dp.Scope) == 2 && dp.Scope[0] == "operations" && dp.Scope[1] == op.Handle {
			if !inLookup[dp.Name] {
				inLookup[dp.Name] = true
				params = append(params, &atypes.Param{
					ArgumentName: dp.Name,
					Types:        []string{dp.Type},
					Required:     dp.Required,
					Meta: &atypes.ParamMeta{
						Label:       dp.Label,
						Description: dp.Description,
					},
				})
			}
		}
	}

	return
}

func generateFunctionResults(conn types.Connection, op types.ConnectionOperation) (results atypes.ParamSet) {
	for _, out := range op.Output {
		results = append(results, &atypes.Param{
			ArgumentName: out.Name,
			// @todo improve type mapping/determination; we might need to enforce this when defining the connection
			Types: []string{out.Type},
			Meta: &atypes.ParamMeta{
				Label: out.Name,
			},
		})
	}

	return
}

func generateFunctionSegments(conn types.Connection, op types.ConnectionOperation, parameters atypes.ParamSet) (out []atypes.ConstructSegment) {
	var elements []atypes.SectionElement

	elements = generateSegmentInput(parameters)

	return []atypes.ConstructSegment{
		{
			Sections: []atypes.ConstructSection{
				{
					Elements: elements,
				},
			},
		},
	}
}

func generateSegmentInput(parameters atypes.ParamSet) (elements []atypes.SectionElement) {
	for _, p := range parameters {
		inputType := "string"
		if len(p.Types) > 0 {
			inputType = p.Types[0]
		}

		label := p.ArgumentName
		if p.Meta != nil && p.Meta.Label != "" {
			label = p.Meta.Label
		} else {
			label = labelFromName(p.ArgumentName)
		}
		description := ""
		if p.Meta != nil {
			description = p.Meta.Description
		}
		elements = append(elements, atypes.SectionElement{
			Input: atypes.SectionElementInput{
				Type:        inputType,
				Label:       label,
				Description: description,
				Argument:    p.ArgumentName,
			},
		})
	}

	return
}

func connectionWebhookResourceType(connectionID uint64) string {
	return fmt.Sprintf("corteza::system:connection-webhook/%d", connectionID)
}

// WebhookURLs maps each event of cc to the address its provider delivers it
// to: the gateway route enabling made for it. cc is a connection the caller
// has read; a draft has none.
func (svc *configuredConnection) WebhookURLs(ctx context.Context, cc *types.ConfiguredConnection) (map[string]string, error) {
	ccID := strconv.FormatUint(cc.ID, 10)
	rr, _, err := store.SearchApigwRoutes(ctx, svc.store, types.ApigwRouteFilter{
		Check: func(r *types.ApigwRoute) (bool, error) {
			return r.Meta.Labels["human.connectionID"].Val == ccID, nil
		},
	})
	if err != nil {
		return nil, err
	}

	out := make(map[string]string, len(rr))
	for _, r := range rr {
		if event := r.Meta.Labels["human.webhookEvent"].Val; event != "" {
			out[event] = options.FullURL(options.HttpServer().ApiBaseUrl, "gateway", r.Endpoint)
		}
	}
	return out, nil
}

// provisionWebhooks creates the routes and processors for webhook defs
func (svc *configuredConnection) provisionWebhooks(ctx context.Context, resolved *types.Connection, cc *types.ConfiguredConnection) error {
	routes, filters, err := webhookRoutes(resolved, cc, a.GetIdentityFromContext(ctx).Identity())
	if err != nil {
		return err
	}

	if len(routes) == 0 {
		return nil
	}

	if err := store.CreateApigwRoute(ctx, svc.store, routes...); err != nil {
		return fmt.Errorf("provisionWebhooks: could not create apigw routes: %w", err)
	}

	if err := store.CreateApigwFilter(ctx, svc.store, filters...); err != nil {
		return fmt.Errorf("provisionWebhooks: could not create apigw filters: %w", err)
	}

	for _, route := range routes {
		if err := apigw.Service().ReloadEndpoint(ctx, route.Method, route.Endpoint); err != nil {
			return fmt.Errorf("provisionWebhooks: could not reload apigw endpoint %s: %w", route.Endpoint, err)
		}
	}

	return nil
}

// webhookRoutes builds a gateway route and its dispatch processer for each
// event the provider pushes. A polled event is dispatched by the poll loop
// and has no route.
func webhookRoutes(resolved *types.Connection, cc *types.ConfiguredConnection, invoker uint64) (routes []*types.ApigwRoute, filters []*types.ApigwFilter, err error) {
	for _, res := range resolved.Resources {
		for _, wh := range res.Webhooks {
			if wh.Poll != nil && wh.Poll.List != nil {
				continue
			}

			route := &types.ApigwRoute{
				ID:       nextID(),
				Endpoint: fmt.Sprintf("/%s/%d/%d/%s", resolved.Handle, resolved.Revision, cc.ID, wh.Event),
				Method:   "POST",
				Enabled:  true,
				Meta: types.ApigwRouteMeta{
					Desc: fmt.Sprintf("Webhook: %s / %s", res.Handle, wh.Event),
					Labels: map[string]labelTypes.LabelValue{
						"human.connectionID": {Val: strconv.FormatUint(cc.ID, 10)},
						"human.webhookEvent": {Val: wh.Event},
						"human.resource":     {Val: res.Handle},
						"human.connection":   {Val: resolved.Handle},
					},
				},
				CreatedAt: *now(),
				CreatedBy: invoker,
			}
			routes = append(routes, route)

			mapping := make(map[string][]string, len(wh.Payload))
			for _, f := range wh.Payload {
				mapping[f.Name] = f.Selector
			}

			paramsMap := map[string]any{
				"connectionID":           strconv.FormatUint(cc.ConnectionID, 10),
				"configuredConnectionID": strconv.FormatUint(cc.ID, 10),
				"eventType":              wh.Event,
				"mapping":                mapping,
			}
			paramsJSON, _ := json.Marshal(paramsMap)

			f := &types.ApigwFilter{
				ID:        nextID(),
				Route:     route.ID,
				Ref:       "eventDispatch",
				Kind:      "processer",
				Enabled:   true,
				Weight:    100, // processer weight
				Params:    types.ApigwFilterParams{},
				CreatedAt: *now(),
				CreatedBy: invoker,
			}
			if err := json.Unmarshal(paramsJSON, &f.Params); err != nil {
				return nil, nil, fmt.Errorf("provisionWebhooks: could not build filter params: %w", err)
			}
			filters = append(filters, f)
		}
	}

	return routes, filters, nil
}

// registerWebhookTriggers registers Webhook-based triggers to the registry
func (svc *configuredConnection) registerWebhookTriggers(cc types.ConfiguredConnection, ccs []types.ConfiguredConnection) {
	// Dedupe within this call only. AddTriggers replaces by resource+event, so
	// re-registering an existing trigger refreshes its properties (e.g. a webhook
	// payload that was added after the trigger was first registered).
	seen := make(map[string]bool)

	// Which configured connection the trigger scopes to; also drives the
	// spreadsheet/tab discovery pickers.
	configOptions := make([]atypes.SelectItem, 0, len(ccs))
	for _, c := range ccs {
		configOptions = append(configOptions, atypes.SelectItem{
			Label:     c.Name,
			Value:     strconv.FormatUint(c.ID, 10),
			Scoped:    true,
			ProjectID: c.ProjectID,
		})
	}

	var tt []atypes.ConstructTrigger

	for _, res := range cc.Connection.Resources {
		for _, wh := range res.Webhooks {
			rt := connectionWebhookResourceType(cc.ConnectionID)
			key := rt + "|" + wh.Event
			if seen[key] {
				continue
			}
			seen[key] = true

			props := make([]atypes.ConstructTriggerProperty, 0, len(wh.Payload))
			// Each payload field is also offered as a constraint so a trigger can
			// be scoped (e.g. only fire for a given spreadsheet/sheet or sender).
			cons := make([]atypes.ConstructTriggerConstraint, 0, len(wh.Payload)+1)
			cParams := make(atypes.ParamSet, 0, len(wh.Payload)+1)
			// Configuration first, so the form reads Configuration → Spreadsheet → Tab.
			cons = append(cons, atypes.ConstructTriggerConstraint{
				Name:  "configurationID",
				Types: []string{"ID"},
				Meta:  atypes.ConstructTriggerConstraintMeta{Short: "Configuration"},
			})
			cParams = append(cParams, &atypes.Param{
				ArgumentName: "configurationID",
				Types:        []string{"ID"},
				Meta:         &atypes.ParamMeta{Label: "Configuration"},
			})
			for _, f := range wh.Payload {
				props = append(props, atypes.ConstructTriggerProperty{
					Name: f.Name,
					Type: f.Type,
				})
				// Output-only fields (meta.filterable == false, e.g. a per-event
				// A1 range or row count) stay as trigger outputs but are not
				// offered as scope inputs.
				if f.Meta != nil {
					if v, ok := f.Meta["filterable"].(bool); ok && !v {
						continue
					}
				}
				// A trigger constraint is an ID, Handle or String; a Boolean field
				// is matched as the text "true" or "false".
				t := f.Type
				if t == "" || t == "Boolean" {
					t = "String"
				}
				label := labelFromName(f.Name)
				if f.Meta != nil {
					if s, ok := f.Meta["short"].(string); ok && s != "" {
						label = s
					}
				}
				cons = append(cons, atypes.ConstructTriggerConstraint{
					Name:  f.Name,
					Types: []string{t},
					Meta:  atypes.ConstructTriggerConstraintMeta{Short: label},
				})
				fdesc := ""
				if f.Meta != nil {
					if s, ok := f.Meta["description"].(string); ok {
						fdesc = s
					}
				}
				cParams = append(cParams, &atypes.Param{
					ArgumentName: f.Name,
					Types:        []string{t},
					Meta:         &atypes.ParamMeta{Label: label, Description: fdesc},
				})
			}

			// Segments drive the trigger config form; one input per constraint so
			// the builder renders the scope fields.
			var segments []atypes.ConstructSegment
			if elems := generateSegmentInput(cParams); len(elems) > 0 {
				segments = []atypes.ConstructSegment{{
					Sections: []atypes.ConstructSection{{Elements: elems}},
				}}
				setInputSelect(segments, "configurationID", configOptions, "")
				// Spreadsheet picker only — injectDiscoveredOptions would also
				// relabel "range" as a tab, so inject it inline here instead.
				var spreadsheets []atypes.SelectItem
				if raw, ok := cc.Config.Discovery["spreadsheets"]; ok {
					_ = json.Unmarshal(raw, &spreadsheets)
				}
				if len(spreadsheets) > 0 {
					setInputSelect(segments, "spreadsheetId", spreadsheets, "")
				}
				var calendars []atypes.SelectItem
				if raw, ok := cc.Config.Discovery["calendars"]; ok {
					_ = json.Unmarshal(raw, &calendars)
				}
				if len(calendars) > 0 {
					setInputSelect(segments, "calendarId", calendars, "")
				}
				var folders []atypes.SelectItem
				if raw, ok := cc.Config.Discovery["folders"]; ok {
					_ = json.Unmarshal(raw, &folders)
				}
				if len(folders) > 0 {
					setInputSelect(segments, "parentId", folders, "")
				}
				var tasklists []atypes.SelectItem
				if raw, ok := cc.Config.Discovery["tasklists"]; ok {
					_ = json.Unmarshal(raw, &tasklists)
				}
				if len(tasklists) > 0 {
					setInputSelect(segments, "tasklistId", tasklists, "")
				}
				// A Boolean scope field picks Yes or No; left empty it takes either.
				for _, f := range wh.Payload {
					if f.Type == "Boolean" {
						setInputSelect(segments, f.Name, []atypes.SelectItem{
							{Value: "true", Label: "Yes"},
							{Value: "false", Label: "No"},
						}, "")
					}
				}
				// Scope the tab to the chosen spreadsheet via the dynamic picker,
				// matching create-spreadsheet-rows. Range stays a plain A1 input.
				setInputTypeByArgument(segments, "sheetName", "WorksheetName")
			}

			// Prefer the connector-declared label; fall back to one derived from
			// the resource/event handles.
			short := fmt.Sprintf("%s: %s", labelFromName(res.Handle), labelFromName(wh.Event))
			var desc string
			var whIcon *types.ConnectionIcon
			if wh.Meta != nil {
				if wh.Meta.Short != "" {
					short = wh.Meta.Short
				}
				desc = wh.Meta.Description
				whIcon = wh.Meta.Icon
			}

			icon := constructIcon(whIcon, cc.Connection.Meta.Icon)

			tt = append(tt, atypes.ConstructTrigger{
				ResourceType: rt,
				EventType:    wh.Event,
				Groups:       []string{cc.Connection.Meta.Short},
				GroupIcon:    connectorGroupIcon(cc.Connection.Meta.Icon),
				Properties:   props,
				Constraints:  cons,
				Segments:     segments,
				Meta: &atypes.ConstructTriggerMeta{
					Short:       short,
					Description: desc,
					Icon:        icon,
				},
			})
		}
	}

	if len(tt) > 0 {
		automationService.ConstructLibrary().AddTriggers(tt...)
	}
}

// buildMIMEEmail constructs an RFC 2822 email message and returns it
// base64url-encoded, suitable for the Gmail API "raw" field. Header values
// lose their line breaks, a subject outside ASCII is RFC 2047 encoded, and
// the extra headers (Cc, Bcc, In-Reply-To, References) follow in name order.
// With HTML the body is multipart/alternative, its text part the body or,
// when that is empty, the HTML as text; without it the body is plain text.
// Attachments make the message multipart/mixed: the body, then each file.
func buildMIMEEmail(from, to, subject, body, html string, headers map[string]string, attachments ...ConnectorFile) (string, error) {
	line := func(v string) string {
		return strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(v))
	}
	var buf bytes.Buffer
	if from = line(from); from != "" {
		buf.WriteString("From: " + from + "\r\n")
	}
	buf.WriteString("To: " + line(to) + "\r\n")
	buf.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", line(subject)) + "\r\n")

	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if n, v := line(name), line(headers[name]); n != "" && v != "" {
			buf.WriteString(n + ": " + v + "\r\n")
		}
	}

	contentType, content, err := mimeBody(body, html)
	if err != nil {
		return "", err
	}
	if len(attachments) == 0 {
		if strings.HasPrefix(contentType, "multipart/") {
			buf.WriteString("MIME-Version: 1.0\r\n")
		}
		buf.WriteString("Content-Type: " + contentType + "\r\n\r\n")
		buf.Write(content)
		return base64.URLEncoding.EncodeToString(buf.Bytes()), nil
	}

	var parts bytes.Buffer
	mw := multipart.NewWriter(&parts)
	w, err := mw.CreatePart(textproto.MIMEHeader{"Content-Type": {contentType}})
	if err != nil {
		return "", err
	}
	if _, err = w.Write(content); err != nil {
		return "", err
	}
	for _, f := range attachments {
		if err = writeMIMEAttachment(mw, f); err != nil {
			return "", err
		}
	}
	if err = mw.Close(); err != nil {
		return "", err
	}
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: multipart/mixed; boundary=\"" + mw.Boundary() + "\"\r\n\r\n")
	buf.Write(parts.Bytes())
	return base64.URLEncoding.EncodeToString(buf.Bytes()), nil
}

// mimeBody is a message's body entity: plain text, or with HTML a
// multipart/alternative of a quoted-printable text and HTML part.
func mimeBody(body, html string) (contentType string, content []byte, err error) {
	if strings.TrimSpace(html) == "" {
		return "text/plain; charset=UTF-8", []byte(body), nil
	}

	if strings.TrimSpace(body) == "" {
		body = htmlToText(html)
	}
	var parts bytes.Buffer
	mw := multipart.NewWriter(&parts)
	for _, p := range []struct{ contentType, content string }{
		{"text/plain; charset=UTF-8", body},
		{"text/html; charset=UTF-8", html},
	} {
		w, err := mw.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {p.contentType},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return "", nil, err
		}
		qp := quotedprintable.NewWriter(w)
		if _, err = qp.Write([]byte(p.content)); err != nil {
			return "", nil, err
		}
		if err = qp.Close(); err != nil {
			return "", nil, err
		}
	}
	if err = mw.Close(); err != nil {
		return "", nil, err
	}
	return "multipart/alternative; boundary=\"" + mw.Boundary() + "\"", parts.Bytes(), nil
}

// syncGoogleDiscovery fetches accessible Google resources for the given
// configured connection and stores them in cc.Config.Discovery.
// Only runs for Google connectors (baseURL contains "googleapis.com").
// On any error, logs a warning and returns nil (non-fatal).
func (svc *configuredConnection) syncGoogleDiscovery(ctx context.Context, cc *types.ConfiguredConnection) error {
	resolved := svc.resolveTemplates(&cc.Connection, cc.Config.Params)
	baseURL := resolved.Service.BaseURL.Value

	if !strings.Contains(baseURL, "googleapis.com") {
		return nil // not a Google connector
	}

	ensureCredential(ctx, svc.store, cc, &cc.Connection)

	// Google Calendar: fetch the impersonated user's calendar list.
	if strings.Contains(baseURL, "googleapis.com/calendar") {
		calWrapper := google.NewWrapper("https://www.googleapis.com/calendar/v3", cc.ID)
		_, _, calBody, err := calWrapper.Run(ctx, "GET",
			"/users/me/calendarList?fields=items(id,summary,accessRole)&maxResults=250",
			nil, nil)
		if err != nil {
			svc.services.logger.Warn("google discovery: calendarList unavailable",
				zap.Uint64("ccID", cc.ID), zap.Error(err))
			return fmt.Errorf("could not list calendars (is the Google Calendar API enabled for this service account?): %w", err)
		}

		var calResp struct {
			Items []struct {
				ID         string `json:"id"`
				Summary    string `json:"summary"`
				AccessRole string `json:"accessRole"`
			} `json:"items"`
		}
		if err := json.Unmarshal(calBody, &calResp); err != nil {
			return nil
		}

		calendars := make([]atypes.SelectItem, 0, len(calResp.Items))
		for _, c := range calResp.Items {
			// Only writable calendars — read-only ones (holidays, subscribed
			// feeds) 403 on any create/update/delete, so they must not be
			// offered as a target for calendar operations.
			if c.AccessRole != "owner" && c.AccessRole != "writer" {
				continue
			}
			calendars = append(calendars, atypes.SelectItem{Value: c.ID, Label: c.Summary})
		}
		calsJSON, _ := json.Marshal(calendars)
		return svc.saveDiscovery(ctx, cc, map[string]json.RawMessage{"calendars": calsJSON})
	}

	if strings.Contains(baseURL, "googleapis.com/drive") {
		return svc.syncDriveFolders(ctx, cc)
	}

	if strings.Contains(baseURL, "tasks.googleapis.com") {
		return svc.syncTaskLists(ctx, cc)
	}

	if strings.Contains(baseURL, "gmail.googleapis.com") {
		return svc.syncGmailLabels(ctx, cc)
	}

	// Google Sheets: list spreadsheets via Drive, then fetch tabs per spreadsheet.
	driveWrapper := google.NewWrapper("https://www.googleapis.com/drive/v3", cc.ID)

	q := url.QueryEscape("mimeType='application/vnd.google-apps.spreadsheet'")
	// 1. List all spreadsheets the service account can access
	_, _, body, err := driveWrapper.Run(ctx, "GET",
		"/files?q="+q+"&fields=files(id,name)&pageSize=200",
		nil, nil)
	if err != nil {
		svc.services.logger.Warn("google discovery: drive API unavailable",
			zap.Uint64("ccID", cc.ID), zap.Error(err))
		return fmt.Errorf("could not list spreadsheets (is the Google Drive API enabled for this service account's project?): %w", err)
	}

	var driveResp struct {
		Files []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"files"`
	}
	if err := json.Unmarshal(body, &driveResp); err != nil {
		return nil
	}

	spreadsheets := make([]atypes.SelectItem, 0, len(driveResp.Files))
	for _, f := range driveResp.Files {
		spreadsheets = append(spreadsheets, atypes.SelectItem{Value: f.ID, Label: f.Name})
	}

	// 2. Fetch tabs for each spreadsheet
	sheetsWrapper := google.NewWrapper("https://sheets.googleapis.com/v4/spreadsheets", cc.ID)
	tabs := make(map[string][]atypes.SelectItem, len(driveResp.Files))

	for _, f := range driveResp.Files {
		_, _, shBody, err := sheetsWrapper.Run(ctx, "GET",
			"/"+f.ID+"?fields=sheets.properties%28title%29",
			nil, nil)
		if err != nil {
			continue // partial data is fine
		}

		var shResp struct {
			Sheets []struct {
				Properties struct {
					Title string `json:"title"`
				} `json:"properties"`
			} `json:"sheets"`
		}
		if err := json.Unmarshal(shBody, &shResp); err != nil {
			continue
		}

		items := make([]atypes.SelectItem, 0, len(shResp.Sheets))
		for _, sh := range shResp.Sheets {
			items = append(items, atypes.SelectItem{Value: sh.Properties.Title, Label: sh.Properties.Title})
		}
		tabs[f.ID] = items
	}

	// 3. Persist into cc.Config.Discovery
	ssJSON, _ := json.Marshal(spreadsheets)
	tabsJSON, _ := json.Marshal(tabs)
	return svc.saveDiscovery(ctx, cc, map[string]json.RawMessage{
		"spreadsheets": ssJSON,
		"tabs":         tabsJSON,
	})
}

// syncDriveFolders stores the Drive's folders as discovery "folders" for the
// Drive triggers' folder picker.
func (svc *configuredConnection) syncDriveFolders(ctx context.Context, cc *types.ConfiguredConnection) error {
	folders, err := listDriveFolders(ctx, google.NewWrapper("https://www.googleapis.com/drive/v3", cc.ID))
	if err != nil {
		svc.services.logger.Warn("google discovery: drive folders unavailable",
			zap.Uint64("ccID", cc.ID), zap.Error(err))
		return fmt.Errorf("could not list Drive folders (is the Google Drive API enabled?): %w", err)
	}
	raw, _ := json.Marshal(folders)
	return svc.saveDiscovery(ctx, cc, map[string]json.RawMessage{"folders": raw})
}

// listDriveFolders lists My Drive, then every folder the account sees, by name.
func listDriveFolders(ctx context.Context, drive connectionRunner) ([]atypes.SelectItem, error) {
	_, _, rootBody, err := drive.Run(ctx, "GET", "/files/root?fields=id", nil, nil)
	if err != nil {
		return nil, err
	}
	folders := []atypes.SelectItem{}
	var root struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(rootBody, &root) == nil && root.ID != "" {
		folders = append(folders, atypes.SelectItem{Value: root.ID, Label: "My Drive"})
	}

	q := url.QueryEscape("mimeType='application/vnd.google-apps.folder' and trashed=false")
	token := ""
	for page := 0; page < 20; page++ {
		path := "/files?q=" + q + "&fields=nextPageToken,files(id,name)&orderBy=name&pageSize=1000"
		if token != "" {
			path += "&pageToken=" + url.QueryEscape(token)
		}
		_, _, body, err := drive.Run(ctx, "GET", path, nil, nil)
		if err != nil {
			return nil, err
		}
		var resp struct {
			NextPageToken string `json:"nextPageToken"`
			Files         []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"files"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		for _, f := range resp.Files {
			folders = append(folders, atypes.SelectItem{Value: f.ID, Label: f.Name})
		}
		if token = resp.NextPageToken; token == "" {
			break
		}
	}
	return folders, nil
}

func (svc *configuredConnection) syncTaskLists(ctx context.Context, cc *types.ConfiguredConnection) error {
	lists, err := listTaskLists(ctx, google.NewWrapper("https://tasks.googleapis.com/tasks/v1", cc.ID))
	if err != nil {
		svc.services.logger.Warn("google discovery: task lists unavailable",
			zap.Uint64("ccID", cc.ID), zap.Error(err))
		return fmt.Errorf("could not list task lists (is the Google Tasks API enabled?): %w", err)
	}
	raw, _ := json.Marshal(lists)
	return svc.saveDiscovery(ctx, cc, map[string]json.RawMessage{"tasklists": raw})
}

// listTaskLists lists the account's task lists in Google's order, the default
// list first.
func listTaskLists(ctx context.Context, tasks connectionRunner) ([]atypes.SelectItem, error) {
	lists := []atypes.SelectItem{}
	token := ""
	for page := 0; page < 5; page++ {
		path := "/users/@me/lists?fields=nextPageToken,items(id,title)&maxResults=1000"
		if token != "" {
			path += "&pageToken=" + url.QueryEscape(token)
		}
		_, _, body, err := tasks.Run(ctx, "GET", path, nil, nil)
		if err != nil {
			return nil, err
		}
		var resp struct {
			NextPageToken string `json:"nextPageToken"`
			Items         []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"items"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		for _, l := range resp.Items {
			lists = append(lists, atypes.SelectItem{Value: l.ID, Label: l.Title})
		}
		if token = resp.NextPageToken; token == "" {
			break
		}
	}
	return lists, nil
}

// saveDiscovery writes the given discovery keys onto cc and onto the stored
// configured connection. The stored row is reloaded first, so the poll cursors
// and snapshots the poll loop saved since cc was loaded are kept.
func (svc *configuredConnection) saveDiscovery(ctx context.Context, cc *types.ConfiguredConnection, kv map[string]json.RawMessage) error {
	if cc.Config.Discovery == nil {
		cc.Config.Discovery = make(map[string]json.RawMessage)
	}
	maps.Copy(cc.Config.Discovery, kv)

	fresh, err := loadConfiguredConnection(ctx, svc.store, cc.ID)
	if err != nil {
		return err
	}
	if fresh.Config.Discovery == nil {
		fresh.Config.Discovery = make(map[string]json.RawMessage)
	}
	maps.Copy(fresh.Config.Discovery, kv)
	return store.UpdateConfiguredConnection(ctx, svc.store, fresh)
}

// sheetsGridArgsMerger rebuilds the 2D "values" array from per-cell arguments
// (targets shaped r{row}c{col}), so each cell can be a literal or a reference.
// Other arguments keep their first value.
func sheetsGridArgsMerger(_ context.Context, args atypes.ExprSet, raw []expr.TypedValue) (*expr.Vars, error) {
	aux := make(map[string]any, len(args))
	cells := make(map[int]map[int]any)
	maxCol := -1

	for i, e := range args {
		if e.ArgumentName != "values" {
			if _, ok := aux[e.ArgumentName]; !ok {
				aux[e.ArgumentName] = raw[i]
			}
			continue
		}

		var row, col int
		if n, _ := fmt.Sscanf(e.Target, "r%dc%d", &row, &col); n != 2 {
			continue
		}
		if cells[row] == nil {
			cells[row] = make(map[int]any)
		}
		cells[row][col] = raw[i].Get()
		if col > maxCol {
			maxCol = col
		}
	}

	// Present rows in order; deleted rows leave gaps and are skipped.
	rowIdx := make([]int, 0, len(cells))
	for r := range cells {
		rowIdx = append(rowIdx, r)
	}
	sort.Ints(rowIdx)

	rows := make([]any, 0, len(rowIdx))
	for _, r := range rowIdx {
		cols := make([]any, maxCol+1)
		for c := 0; c <= maxCol; c++ {
			if v, ok := cells[r][c]; ok {
				cols[c] = v
			} else {
				cols[c] = ""
			}
		}
		rows = append(rows, cols)
	}

	values, err := expr.NewArray(rows)
	if err != nil {
		return nil, err
	}
	aux["values"] = values

	return expr.NewVars(aux)
}

// injectSheetRowVars fills the Sheets placeholders the template engine
// cannot compute: the numeric sheetId of the picked sheetName when a step
// sends it, the 0-based rowIndex of rowNumber, the insert window of the
// top-insert path, and null for the blank cells of a values input marked
// blankCells: keep, which Google leaves as they are.
func injectSheetRowVars(ctx context.Context, baseURL string, ccID uint64, op types.ConnectionOperation, vars map[string]any) error {
	if raw, ok := vars["rowNumber"]; ok && varString(raw) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(varString(raw)))
		if err != nil || n < 1 {
			return fmt.Errorf("rowNumber must be a row number, 1 or more: got %q", varString(raw))
		}
		vars["rowNumber"] = n
		vars["rowIndex"] = n - 1
	}

	if _, ok := vars["sheetId"]; !ok && stepsSend(op, vars, "sheetId") {
		name := varString(vars["sheetName"])
		spreadsheetID := varString(vars["spreadsheetId"])
		if name != "" && spreadsheetID != "" {
			tabs, err := sheetTabs(ctx, baseURL, ccID, spreadsheetID)
			if err != nil {
				return err
			}
			for _, t := range tabs {
				if t.Label == name {
					vars["sheetId"] = t.Value
					break
				}
			}
			if _, ok := vars["sheetId"]; !ok {
				return fmt.Errorf("the spreadsheet has no tab named %q", name)
			}
		}
	}

	if _, ok := vars["columnIndex"]; !ok && stepsSend(op, vars, "columnIndex") {
		headings, err := sheetHeadings(ctx, baseURL, ccID, varString(vars["spreadsheetId"]), varString(vars["sheetName"]))
		if err != nil {
			return err
		}
		i := len(headings)
		if before := strings.TrimSpace(varString(vars["beforeColumn"])); before != "" {
			if i = sheetColumnIndex(before, headings, 0); i < 0 {
				return fmt.Errorf("the tab has no column headed or lettered %q", before)
			}
		}
		vars["columnIndex"] = i
		vars["columnEnd"] = i + 1
		vars["columnLetter"] = columnLetter(i)
	}

	for _, in := range op.Input {
		if keep, _ := in.Meta["blankCells"].(string); keep == "keep" {
			if v, ok := vars[in.Name]; ok {
				vars[in.Name] = blankCellsToNull(v)
			}
		}
	}

	if varString(vars["position"]) != "top" {
		return nil
	}

	// A header row occupies row 1, so new rows insert from row index 1 (0-based).
	n := sheetRowCount(vars["values"])
	vars["insertStartIndex"] = 1
	vars["insertEndIndex"] = 1 + n
	return nil
}

// sheetRowCount returns the row count of the aggregated "values" argument.
func sheetRowCount(v any) int {
	switch s := v.(type) {
	case interface{ Slice() []any }:
		return len(s.Slice())
	case []any:
		return len(s)
	}
	return 0
}

// varString returns the string form of a template var, unwrapping expr values.
func varString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case expr.TypedValue:
		if s, ok := x.Get().(string); ok {
			return s
		}
		return fmt.Sprint(x.Get())
	default:
		return fmt.Sprint(v)
	}
}

// setParamAggregateByName marks a parameter aggregate so the runtime builds its
// value from the individual inputs. The Sheets row/grid inputs need this; the
// catalog does not declare it.
func setParamAggregateByName(params atypes.ParamSet, name string) {
	for _, p := range params {
		if p.ArgumentName == name {
			p.Aggregate = true
		}
	}
}

// wrapCalendarAttendees converts the attendees argument (a list, or a comma-
// separated string, of email addresses) into Google Calendar attendee objects,
// so a flat {{attendees}} placeholder renders [{"email":"a@b.com"}, …]. It
// always sets the key — an empty list when none — so the body stays valid JSON.
// offsetCalendarTimes gives a timeMin or timeMax written without a UTC offset,
// as the date-time picker stores it, the offset of the timeZone input (UTC when
// empty): events.list takes only RFC3339 times with an offset.
func offsetCalendarTimes(vars map[string]any) error {
	for _, name := range []string{"timeMin", "timeMax"} {
		if blankVar(vars[name]) {
			continue
		}
		v := strings.TrimSpace(varString(vars[name]))
		if _, err := time.Parse(time.RFC3339, v); err == nil {
			vars[name] = v
			continue
		}

		loc := time.UTC
		if zone := strings.TrimSpace(varString(vars["timeZone"])); !blankVar(vars["timeZone"]) {
			var err error
			if loc, err = time.LoadLocation(zone); err != nil {
				return fmt.Errorf("timeZone %q is not a time zone such as Europe/Ljubljana", zone)
			}
		}

		parsed := false
		for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"} {
			if t, err := time.ParseInLocation(layout, v, loc); err == nil {
				vars[name], parsed = t.Format(time.RFC3339), true
				break
			}
		}
		if !parsed {
			return fmt.Errorf("%s %q is not a date and time such as 2026-12-07T09:00:00", name, v)
		}
	}
	return nil
}

func wrapCalendarAttendees(vars map[string]any) {
	vars["attendees"] = attendeeObjects(extractAttendeeEmails(vars["attendees"]))
}

// mergeCalendarAttendees combines the event's current attendees with the
// incoming ones into a deduplicated list of attendee objects, so a PATCH
// appends guests rather than replacing them. Either side may be attendee
// objects (with an "email" field) or plain emails.
func mergeCalendarAttendees(existing, incoming any) []map[string]string {
	emails := append(extractAttendeeEmails(existing), extractAttendeeEmails(incoming)...)
	return attendeeObjects(emails)
}

// buildCalendarUpdateBody assembles the update-event PATCH body from only the
// fields the user filled in, so a partial update leaves everything else on the
// event untouched (events.patch merges; omitted fields are unchanged). Sending
// empty strings would instead clear those fields, which the flat body template
// cannot avoid.
func buildCalendarUpdateBody(vars map[string]any) []byte {
	body := map[string]any{}
	if v := strings.TrimSpace(varString(vars["summary"])); v != "" {
		body["summary"] = v
	}
	if v := strings.TrimSpace(varString(vars["description"])); v != "" {
		body["description"] = v
	}
	if v := strings.TrimSpace(varString(vars["location"])); v != "" {
		body["location"] = v
	}

	tz := strings.TrimSpace(varString(vars["timeZone"]))
	if v := strings.TrimSpace(varString(vars["startTime"])); v != "" {
		start := map[string]any{"dateTime": v}
		if tz != "" {
			start["timeZone"] = tz
		}
		body["start"] = start
	}
	if v := strings.TrimSpace(varString(vars["endTime"])); v != "" {
		end := map[string]any{"dateTime": v}
		if tz != "" {
			end["timeZone"] = tz
		}
		body["end"] = end
	}

	if atts := attendeeObjects(extractAttendeeEmails(vars["attendees"])); len(atts) > 0 {
		body["attendees"] = atts
	}

	out, _ := json.Marshal(body)
	return out
}

// attendeeObjects turns a list of emails into deduplicated Google Calendar
// attendee objects, dropping blanks.
func attendeeObjects(emails []string) []map[string]string {
	seen := make(map[string]bool)
	out := make([]map[string]string, 0, len(emails))
	for _, e := range emails {
		if e = strings.TrimSpace(e); e != "" && !seen[e] {
			seen[e] = true
			out = append(out, map[string]string{"email": e})
		}
	}
	return out
}

// extractAttendeeEmails pulls email strings from an attendees value that may be
// a list of {email:…} objects, a list of strings, a comma-separated string, or
// an expr slice/typed value.
func extractAttendeeEmails(v any) []string {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		return strings.Split(t, ",")
	case []string:
		return t
	}

	var items []any
	switch t := v.(type) {
	case []any:
		items = t
	case []map[string]string:
		for _, m := range t {
			items = append(items, m)
		}
	default:
		if s, ok := v.(interface{ Slice() []any }); ok {
			items = s.Slice()
		} else if g, ok := v.(interface{ Get() any }); ok {
			return extractAttendeeEmails(g.Get())
		}
	}

	out := make([]string, 0, len(items))
	for _, it := range items {
		switch e := it.(type) {
		case string:
			out = append(out, e)
		case map[string]any:
			if em, ok := e["email"].(string); ok {
				out = append(out, em)
			}
		case map[string]string:
			out = append(out, e["email"])
		}
	}
	return out
}

// setInputTypeByArgument overrides the input Type for the segment element that
// binds the given argument. Used to swap a generic input for a specialized one.
func setInputTypeByArgument(segments []atypes.ConstructSegment, argument, typ string) {
	for si := range segments {
		for seci := range segments[si].Sections {
			for ei := range segments[si].Sections[seci].Elements {
				if segments[si].Sections[seci].Elements[ei].Input.Argument == argument {
					segments[si].Sections[seci].Elements[ei].Input.Type = typ
				}
			}
		}
	}
}

// applyInputOptions renders inputs that declare a fixed set of options as a
// Select with the declared default preselected. An option is a value, shown
// humanized, or {value, label}.
func applyInputOptions(segments []atypes.ConstructSegment, op types.ConnectionOperation) {
	for _, in := range op.Input {
		if in.Meta == nil {
			continue
		}
		raw, ok := in.Meta["options"].([]any)
		if !ok || len(raw) == 0 {
			continue
		}
		opts := make([]atypes.SelectItem, 0, len(raw))
		for _, r := range raw {
			switch o := r.(type) {
			case string:
				opts = append(opts, atypes.SelectItem{Label: humanizeEnum(o), Value: o})
			case map[string]any:
				value, _ := o["value"].(string)
				if value == "" {
					continue
				}
				label, _ := o["label"].(string)
				if label == "" {
					label = humanizeEnum(value)
				}
				opts = append(opts, atypes.SelectItem{Label: label, Value: value})
			}
		}
		if len(opts) == 0 {
			continue
		}
		def, _ := in.Meta["default"].(string)
		setInputSelect(segments, in.Name, opts, def)
	}
}

// applyInputPlaceholders gives an input the placeholder its meta declares,
// the text an empty field shows.
func applyInputPlaceholders(segments []atypes.ConstructSegment, op types.ConnectionOperation) {
	for _, in := range op.Input {
		placeholder, _ := in.Meta["placeholder"].(string)
		if placeholder == "" {
			continue
		}
		for si := range segments {
			for seci := range segments[si].Sections {
				for ei := range segments[si].Sections[seci].Elements {
					if el := &segments[si].Sections[seci].Elements[ei]; el.Input.Argument == in.Name {
						el.Input.Placeholder = placeholder
					}
				}
			}
		}
	}
}

// humanizeEnum turns an enum token like USER_ENTERED into "User Entered".
func humanizeEnum(s string) string {
	words := strings.FieldsFunc(s, func(r rune) bool { return r == '_' || r == ' ' })
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

// setInputSelect makes the element for the given argument a Select with the
// given options, preselecting the default when set.
func setInputSelect(segments []atypes.ConstructSegment, argument string, opts []atypes.SelectItem, def string) {
	for si := range segments {
		for seci := range segments[si].Sections {
			for ei := range segments[si].Sections[seci].Elements {
				el := &segments[si].Sections[seci].Elements[ei]
				if el.Input.Argument == argument {
					el.Input.Type = "Select"
					el.Input.Options = opts
					if def != "" {
						el.Input.Default = def
					}
				}
			}
		}
	}
}

// relabelSheetOptions gives the Google Sheets append option fields plain-language
// field and option labels instead of the raw API enums.
func relabelSheetOptions(segments []atypes.ConstructSegment) {
	type fieldLabels struct {
		field   string
		options map[string]string
	}
	labels := map[string]fieldLabels{
		"valueInputOption": {
			field: "Value format",
			options: map[string]string{
				"USER_ENTERED": "As typed in Sheets (formulas & dates)",
				"RAW":          "Exactly as text",
			},
		},
		"insertDataOption": {
			field: "How to add rows",
			options: map[string]string{
				"INSERT_ROWS": "Insert new rows",
				"OVERWRITE":   "Overwrite existing cells",
			},
		},
	}

	for si := range segments {
		for seci := range segments[si].Sections {
			for ei := range segments[si].Sections[seci].Elements {
				el := &segments[si].Sections[seci].Elements[ei]
				cfg, ok := labels[el.Input.Argument]
				if !ok {
					continue
				}
				if cfg.field != "" {
					el.Input.Label = cfg.field
				}
				// Optional with sane defaults — keep them out of the way.
				el.Input.Advanced = true
				for oi := range el.Input.Options {
					if friendly, ok := cfg.options[el.Input.Options[oi].Value]; ok {
						el.Input.Options[oi].Label = friendly
					}
				}
			}
		}
	}
}

// injectDiscoveredOptions walks segment elements and sets Options + Type="Select"
// for known discoverable param names.
// - spreadsheetId → list of spreadsheets
// - sheetName     → deduplicated flat list of all tab names across all spreadsheets
// - a Drive folder field (folderId, parentFolderId, newParentId) → the folders
// - a Tasks list field (taskListId, tasklist, tasklistId) → the task lists
func injectDiscoveredOptions(segments []atypes.ConstructSegment, discovery map[string]json.RawMessage) {
	var spreadsheets []atypes.SelectItem
	if raw, ok := discovery["spreadsheets"]; ok {
		_ = json.Unmarshal(raw, &spreadsheets)
	}

	// Build flat, deduplicated tab list
	var tabs []atypes.SelectItem
	if raw, ok := discovery["tabs"]; ok {
		var tabMap map[string][]atypes.SelectItem
		if err := json.Unmarshal(raw, &tabMap); err == nil {
			seen := make(map[string]bool)
			for _, items := range tabMap {
				for _, item := range items {
					if !seen[item.Value] {
						seen[item.Value] = true
						tabs = append(tabs, item)
					}
				}
			}
		}
	}

	for si := range segments {
		for seci := range segments[si].Sections {
			for ei := range segments[si].Sections[seci].Elements {
				el := &segments[si].Sections[seci].Elements[ei]
				switch el.Input.Argument {
				case "spreadsheetId":
					if len(spreadsheets) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = spreadsheets
					}
				case "sheetName":
					if len(tabs) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = tabs
					}
				case "range":
					// For the append operations, "range" is just the target tab.
					// Offer the discovered tabs and relabel away from raw A1 notation.
					if len(tabs) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = tabs
						el.Input.Label = "Sheet / Tab"
						el.Input.Description = "The sheet tab to add the row to."
					}
				case "labelId":
					var labels []atypes.SelectItem
					if raw, ok := discovery["labels"]; ok {
						_ = json.Unmarshal(raw, &labels)
					}
					if len(labels) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = labels
					}
				case "folderId", "parentFolderId", "newParentId":
					var folders []atypes.SelectItem
					if raw, ok := discovery["folders"]; ok {
						_ = json.Unmarshal(raw, &folders)
					}
					if len(folders) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = folders
					}
				case "taskListId", "tasklist", "tasklistId":
					var tasklists []atypes.SelectItem
					if raw, ok := discovery["tasklists"]; ok {
						_ = json.Unmarshal(raw, &tasklists)
					}
					if len(tasklists) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = tasklists
					}
				case "calendarId", "destinationCalendarId":
					var calendars []atypes.SelectItem
					if raw, ok := discovery["calendars"]; ok {
						_ = json.Unmarshal(raw, &calendars)
					}
					if len(calendars) > 0 {
						el.Input.Type = "Select"
						el.Input.Options = calendars
					}
				}
			}
		}
	}
}

// RefreshDiscovery re-fetches Google resource discovery for the given CC,
// re-registers operations and triggers so the construct library reflects the
// new options, and returns a summary.
func (svc *configuredConnection) onRefreshDiscovery(ctx context.Context, _ *configuredConnectionActionProps, ID uint64) (res map[string]any, err error) {
	cc, err := loadConfiguredConnection(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanUpdateConfiguredConnection(ctx, cc) {
		return nil, ConfiguredConnectionErrNotAllowedToUpdate()
	}

	// Evict the cached credential so ensureGoogleCredential re-reads all params
	// (including the subject) from the stored configuration rather than reusing
	// a stale token that may have been minted without impersonation.
	_ = cred_registry.Default().Delete(cc.ID)

	if err = svc.syncGoogleDiscovery(ctx, cc); err != nil {
		return nil, err
	}

	// Re-register operations so the construct library picks up new options
	siblings, _, _ := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		ConnectionID: cc.ConnectionID,
		Status:       []string{"active"},
	})
	allCCs := make([]types.ConfiguredConnection, 0, len(siblings))
	for _, s := range siblings {
		allCCs = append(allCCs, *s)
	}
	if conn, connErr := loadConnection(ctx, svc.store, cc.ConnectionID); connErr == nil {
		svc.registerOperations(conn, allCCs)
		// Trigger forms offer the discovered options too.
		live := *cc
		live.Connection = *conn // use the live definition, not the CC snapshot
		svc.registerWebhookTriggers(live, allCCs)
	}

	var spreadsheetCount int
	if raw, ok := cc.Config.Discovery["spreadsheets"]; ok {
		var ss []atypes.SelectItem
		if json.Unmarshal(raw, &ss) == nil {
			spreadsheetCount = len(ss)
		}
	}

	var calendarCount int
	if raw, ok := cc.Config.Discovery["calendars"]; ok {
		var cals []atypes.SelectItem
		if json.Unmarshal(raw, &cals) == nil {
			calendarCount = len(cals)
		}
	}

	return map[string]any{
		"ok":               true,
		"spreadsheetCount": spreadsheetCount,
		"calendarCount":    calendarCount,
	}, nil
}

// SheetColumns returns the header row of the given spreadsheet tab. The builder
// uses it to render one input per column.
func (svc *configuredConnection) SheetColumns(ctx context.Context, ID uint64, spreadsheetID, tab string) ([]string, error) {
	if spreadsheetID == "" {
		return nil, errors.InvalidData("spreadsheetId is required")
	}

	cc, err := loadConfiguredConnection(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}

	ensureCredential(ctx, svc.store, cc, &cc.Connection)

	rangeA1 := "1:1"
	if tab != "" {
		rangeA1 = tab + "!1:1"
	}

	w := google.NewWrapper("https://sheets.googleapis.com/v4/spreadsheets", cc.ID)
	_, _, body, err := w.Run(ctx, "GET",
		"/"+spreadsheetID+"/values/"+url.QueryEscape(rangeA1), nil, nil)
	if err != nil {
		return nil, fmt.Errorf("could not read sheet columns: %w", err)
	}

	var resp struct {
		Values [][]string `json:"values"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Values) == 0 {
		return []string{}, nil
	}
	return resp.Values[0], nil
}

// SheetTabs returns the worksheets of the given spreadsheet as {label,value}
// items where the value is the numeric sheet id. The builder uses it to let the
// user pick a worksheet by name.
func (svc *configuredConnection) SheetTabs(ctx context.Context, ID uint64, spreadsheetID string) ([]atypes.SelectItem, error) {
	if spreadsheetID == "" {
		return nil, errors.InvalidData("spreadsheetId is required")
	}

	cc, err := loadConfiguredConnection(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}

	ensureCredential(ctx, svc.store, cc, &cc.Connection)

	return sheetTabs(ctx, "https://sheets.googleapis.com/v4/spreadsheets", cc.ID, spreadsheetID)
}

// sheetTabs lists a spreadsheet's tabs, title and numeric sheetId, as the
// signed-in configured connection ccID.
func sheetTabs(ctx context.Context, baseURL string, ccID uint64, spreadsheetID string) ([]atypes.SelectItem, error) {
	w := google.NewWrapper(baseURL, ccID)
	_, _, body, err := w.Run(ctx, "GET",
		"/"+spreadsheetID+"?fields=sheets.properties%28sheetId%2Ctitle%29", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("could not read worksheets: %w", err)
	}

	var resp struct {
		Sheets []struct {
			Properties struct {
				SheetID int    `json:"sheetId"`
				Title   string `json:"title"`
			} `json:"properties"`
		} `json:"sheets"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	tabs := make([]atypes.SelectItem, 0, len(resp.Sheets))
	for _, s := range resp.Sheets {
		tabs = append(tabs, atypes.SelectItem{
			Label: s.Properties.Title,
			Value: strconv.Itoa(s.Properties.SheetID),
		})
	}
	return tabs, nil
}

// sheetHeadings is row 1 of a tab, up to its last non-blank cell.
func sheetHeadings(ctx context.Context, baseURL string, ccID uint64, spreadsheetID, tab string) ([]any, error) {
	w := google.NewWrapper(baseURL, ccID)
	_, _, body, err := w.Run(ctx, "GET",
		"/"+spreadsheetID+"/values/"+url.PathEscape("'"+doubleSingleQuotes(tab)+"'!1:1"), nil, nil)
	if err != nil {
		return nil, fmt.Errorf("could not read the tab's headings: %w", err)
	}

	var resp struct {
		Values [][]any `json:"values"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Values) == 0 {
		return nil, nil
	}
	return resp.Values[0], nil
}

// CalendarEvents returns the upcoming events of the given calendar as
// { label, value } items (value = event id). The builder uses it to render the
// eventId input as a picker scoped to the chosen calendar.
func (svc *configuredConnection) CalendarEvents(ctx context.Context, ID uint64, calendarID string) ([]atypes.SelectItem, error) {
	if calendarID == "" {
		return nil, errors.InvalidData("calendarId is required")
	}

	cc, err := loadConfiguredConnection(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}

	ensureCredential(ctx, svc.store, cc, &cc.Connection)

	w := google.NewWrapper("https://www.googleapis.com/calendar/v3", cc.ID)
	path := "/calendars/" + url.PathEscape(calendarID) +
		"/events?singleEvents=true&orderBy=startTime&maxResults=250" +
		"&timeMin=" + url.QueryEscape(now().UTC().Format(time.RFC3339)) +
		"&fields=items%28id%2Csummary%2Cstart%28date%2CdateTime%29%29"
	_, _, body, err := w.Run(ctx, "GET", path, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("could not read calendar events: %w", err)
	}

	var resp struct {
		Items []struct {
			ID      string `json:"id"`
			Summary string `json:"summary"`
			Start   struct {
				Date     string `json:"date"`
				DateTime string `json:"dateTime"`
			} `json:"start"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}

	events := make([]atypes.SelectItem, 0, len(resp.Items))
	for _, e := range resp.Items {
		label := e.Summary
		if label == "" {
			label = "(no title)"
		}
		if when := e.Start.DateTime; when != "" {
			label += " — " + when
		} else if e.Start.Date != "" {
			label += " — " + e.Start.Date
		}
		events = append(events, atypes.SelectItem{Label: label, Value: e.ID})
	}
	return events, nil
}

// StartDiscoveryRefreshLoop starts a background goroutine that periodically
// re-fetches Google resource discovery for all active Google configured
// connections and re-registers their operations.
func (svc *configuredConnection) StartDiscoveryRefreshLoop(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				svc.refreshAllGoogleConnections(ctx)
			}
		}
	}()
}

func (svc *configuredConnection) refreshAllGoogleConnections(ctx context.Context) {
	set, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		Status: []string{"active"},
	})
	if err != nil {
		svc.services.logger.Warn("google discovery refresh: failed to load connections", zap.Error(err))
		return
	}

	// Group by connection so registerOperations sees all siblings
	byConn := make(map[uint64][]types.ConfiguredConnection)
	for _, cc := range set {
		resolved := svc.resolveTemplates(&cc.Connection, cc.Config.Params)
		if !strings.Contains(resolved.Service.BaseURL.Value, "googleapis.com") {
			continue
		}
		if err := svc.syncGoogleDiscovery(ctx, cc); err != nil {
			svc.services.logger.Warn("google discovery refresh: sync failed",
				zap.Uint64("ccID", cc.ID), zap.Error(err))
		}
		byConn[cc.ConnectionID] = append(byConn[cc.ConnectionID], *cc)
	}
	for connID, ccs := range byConn {
		conn, err := loadConnection(ctx, svc.store, connID)
		if err != nil {
			continue
		}
		svc.registerOperations(conn, ccs)
	}
}
