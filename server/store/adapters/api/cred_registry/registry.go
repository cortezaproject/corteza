package cred_registry

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	// dalConnectionStore defines the interface for persisting credential updates
	dalConnectionStore interface {
		LookupDalConnectionByID(ctx context.Context, id uint64) (*types.DalConnection, error)
		UpdateDalConnection(ctx context.Context, conn ...*types.DalConnection) error
	}

	// PersistFunc saves a credential's refreshed state; nil means it lives in memory only
	PersistFunc func(ctx context.Context, cred Credential) error

	registry struct {
		mux         sync.RWMutex
		credentials map[uint64]Credential
		persisters  map[uint64]PersistFunc
		httpClient  *http.Client
		refresher   *refresher
		store       dalConnectionStore
		logger      *zap.Logger
	}
)

var (
	defaultRegistry *registry

	// Transport carries the token requests of every new registry when set;
	// nil gives the default transport.
	Transport http.RoundTripper
)

func New(store dalConnectionStore, logger *zap.Logger) (*registry, error) {
	reg := &registry{
		credentials: make(map[uint64]Credential),
		persisters:  make(map[uint64]PersistFunc),
		httpClient: &http.Client{
			Transport: Transport,
			Timeout:   30 * time.Second,
		},
		store:  store,
		logger: logger.Named("cred_registry"),
	}

	reg.refresher = newRefresher(reg, logger.Named("cred_refresher"))
	reg.refresher.start()

	return reg, nil
}

// Default returns the default registry instance
func Default() *registry {
	if defaultRegistry == nil {
		panic("credential registry not initialized")
	}
	return defaultRegistry
}

// SetDefault sets the default registry instance
func SetDefault(reg *registry) {
	defaultRegistry = reg
}

func (r *registry) Close() error {
	if r.refresher != nil {
		r.refresher.stop()
	}
	return nil
}

// Store registers cred; persist saves its state after a refresh and may be nil
func (r *registry) Store(cred Credential, persist PersistFunc) error {
	if cred.ConnectionID() == 0 {
		return fmt.Errorf("connection ID is required")
	}

	r.mux.Lock()
	defer r.mux.Unlock()
	r.credentials[cred.ConnectionID()] = cred
	if persist == nil {
		delete(r.persisters, cred.ConnectionID())
	} else {
		r.persisters[cred.ConnectionID()] = persist
	}
	return nil
}

func (r *registry) Get(connectionID uint64) (Credential, error) {
	r.mux.RLock()
	defer r.mux.RUnlock()

	cred, ok := r.credentials[connectionID]
	if !ok {
		return nil, fmt.Errorf("credential not found for connection %d", connectionID)
	}

	return cred, nil
}

func (r *registry) Delete(connectionID uint64) error {
	r.mux.Lock()
	defer r.mux.Unlock()
	delete(r.credentials, connectionID)
	delete(r.persisters, connectionID)
	return nil
}

func (r *registry) GetAccessToken(ctx context.Context, connectionID uint64) (string, error) {
	cred, err := r.Get(connectionID)
	if err != nil {
		return "", err
	}

	if cred.NeedsRefresh() {
		if err := cred.Refresh(ctx, r.httpClient); err != nil {
			return "", fmt.Errorf("failed to refresh token: %w", err)
		}

		// Persist updated state
		if err := r.persistState(ctx, cred); err != nil {
			r.logger.Warn("failed to persist token update",
				zap.Uint64("connectionID", cred.ConnectionID()),
				zap.Error(err),
			)
		}
	}

	return cred.GetAccessToken(), nil
}

func (r *registry) GetAllCredentials() []Credential {
	r.mux.RLock()
	defer r.mux.RUnlock()

	creds := make([]Credential, 0, len(r.credentials))
	for _, cred := range r.credentials {
		creds = append(creds, cred)
	}
	return creds
}

// persistState runs the save step the credential was stored with
func (r *registry) persistState(ctx context.Context, cred Credential) error {
	r.mux.RLock()
	persist := r.persisters[cred.ConnectionID()]
	r.mux.RUnlock()

	if persist == nil {
		return nil
	}

	return persist(ctx, cred)
}

// PersistToDal writes the credential's state into the auth params of the
// DalConnection with the same ID
func (r *registry) PersistToDal(ctx context.Context, cred Credential) error {
	state := cred.MarshalState()
	if state == nil {
		return nil
	}

	if r.store == nil {
		r.logger.Warn("store not configured, skipping token persistence")
		return nil
	}

	conn, err := r.store.LookupDalConnectionByID(ctx, cred.ConnectionID())
	if err != nil {
		return fmt.Errorf("failed to load connection: %w", err)
	}

	if conn.Config.DAL == nil || conn.Config.DAL.Params == nil {
		return fmt.Errorf("connection has no DAL config")
	}

	if auth, ok := conn.Config.DAL.Params["auth"].(map[string]any); ok {
		if params, ok := auth["params"].(map[string]any); ok {
			for k, v := range state {
				params[k] = v
			}
		}
	}

	return r.store.UpdateDalConnection(ctx, conn)
}
