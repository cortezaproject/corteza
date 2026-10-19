package provision

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// codeSnippetIDs gives every stored code snippet that has none an id, which
// the admin editor addresses it by.
func codeSnippetIDs(ctx context.Context, log *zap.Logger, s store.Storer) error {
	v, err := store.LookupSettingValueByNameOwnedBy(ctx, s, types.CodeSnippetsSettingName, 0)
	if errors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	added, err := v.FillCodeSnippetIDs(func() string { return strconv.FormatUint(id.Next(), 10) })
	if err != nil || !added {
		return err
	}

	log.Info("code snippets given ids")
	v.UpdatedAt = *now()
	return store.UpdateSettingValue(ctx, s, v)
}
