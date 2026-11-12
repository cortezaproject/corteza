package app

import (
	"context"

	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// initCredentialKeys installs the keys stored credentials are sealed with and
// brings every stored credential to the form the current key writes
func (app *HumanApp) initCredentialKeys(ctx context.Context) error {
	opt := app.Opt.Credentials
	if err := systemTypes.SetCredentialKeys(opt.EncryptionKey, opt.EncryptionKeyPrevious); err != nil {
		return err
	}

	if current, _ := systemTypes.CredentialKeysSet(); !current {
		app.Log.Warn("stored credentials are not encrypted: set CREDENTIALS_ENCRYPTION_KEY to encrypt them")
	}

	return service.ResealCredentials(ctx, app.Log, app.Store)
}
