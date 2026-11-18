package auth

import (
	"context"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	tokenService struct {
		store store.AuthOa2tokens
	}
)

func (svc tokenService) SearchByUserID(ctx context.Context, userID uint64) (types.AuthOa2tokenSet, error) {
	set, _, err := store.SearchAuthOa2tokens(ctx, svc.store, types.AuthOa2tokenFilter{UserID: userID})
	return set, err
}

// DeleteByUserIDClientID removes every token, access and refresh, that the
// user granted to one client.
func (svc tokenService) DeleteByUserIDClientID(ctx context.Context, userID, clientID uint64) error {
	set, _, err := store.SearchAuthOa2tokens(ctx, svc.store, types.AuthOa2tokenFilter{UserID: userID})
	if err != nil {
		return err
	}

	set, _ = set.Filter(func(t *types.AuthOa2token) (bool, error) { return t.ClientID == clientID, nil })
	if len(set) == 0 {
		return nil
	}

	return store.DeleteAuthOa2token(ctx, svc.store, set...)
}

func (svc tokenService) DeleteByUserID(ctx context.Context, userID uint64) error {
	return store.DeleteAuthOA2TokenByUserID(ctx, svc.store, userID)
}
