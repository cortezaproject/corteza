package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/text/language"
)

type noTranslationRights struct{}

func (noTranslationRights) CanManageResourceTranslations(context.Context) bool { return false }

// A resource's own write carries its labels in the writer's language, whatever
// they may do with translations at large; an explicit translation edit in
// another language still takes the translations permission.
func TestOwnTranslationsGoWithTheWrite(t *testing.T) {
	t.Setenv("LOCALE_RESOURCE_TRANSLATIONS_ENABLED", "true")

	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	ls := locale.Static(&locale.Language{Tag: language.English}, &locale.Language{Tag: language.Slovenian})
	ls.BindStore(s)
	prev := locale.Global()
	locale.SetGlobal(ls)
	t.Cleanup(func() { locale.SetGlobal(prev) })

	mgr := resourceTranslationsManager{store: s, ac: noTranslationRights{}, locale: ls}

	label := func() *locale.ResourceTranslation {
		return &locale.ResourceTranslation{Resource: "compose:module/1/2", Key: "name", Msg: "Zahtevki"}
	}

	sl := locale.SetContentLanguageToContext(ctx, language.Slovenian)
	require.NoError(t, updateTranslations(sl, noTranslationRights{}, mgr, label()))

	stored, _, err := store.SearchResourceTranslations(ctx, s, systemTypes.ResourceTranslationFilter{Resource: "compose:module/1/2"})
	require.NoError(t, err)
	require.Len(t, stored, 1)
	require.Equal(t, "Zahtevki", stored[0].Message)

	foreign := label()
	foreign.Lang = language.Slovenian.String()
	require.ErrorIs(t, mgr.Upsert(ctx, locale.ResourceTranslationSet{foreign}), ErrNotAllowedToManageResourceTranslations)
}
