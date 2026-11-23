package service

import (
	"context"

	"github.com/crusttech/human/server/store"
)

// runtimeCallers names the user a run is for.
type runtimeCallers struct {
	store store.Users
}

func (c runtimeCallers) CallerName(ctx context.Context, userID uint64) (name, email string) {
	u, err := store.LookupUserByID(ctx, c.store, userID)
	if err != nil {
		return "", ""
	}
	return u.Name, u.Email
}
