package service

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// ResealCredentials writes again every credential not in the form the
// current key writes: plain ones are sealed, ones sealed with the previous
// key are sealed with the current one, or written plain when no key is set
func ResealCredentials(ctx context.Context, log *zap.Logger, s store.Storer) error {
	raw, err := store.SearchCredentialsRaw(ctx, s)
	if err != nil {
		return fmt.Errorf("could not read stored credentials: %w", err)
	}

	var resealed, unreadable int
	for _, r := range raw {
		if !types.CredentialNeedsReseal(r.Credentials) {
			continue
		}

		c, err := store.LookupCredentialByID(ctx, s, r.ID)
		if err != nil {
			unreadable++
			continue
		}
		if err = store.UpdateCredential(ctx, s, c); err != nil {
			return fmt.Errorf("could not encrypt stored credential %d: %w", r.ID, err)
		}
		resealed++
	}

	if resealed > 0 {
		log.Info("stored credentials written in their current form", zap.Int("count", resealed))
	}
	if unreadable > 0 {
		log.Error("stored credentials are encrypted with a key that is not configured: set it as CREDENTIALS_ENCRYPTION_KEY or CREDENTIALS_ENCRYPTION_KEY_PREVIOUS",
			zap.Int("count", unreadable))
	}
	return nil
}
