package system

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// A prefix filter takes % and _ as themselves.
func TestPrefixFilterTakesWildcardCharactersLiterally(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()

	base := "pipit." + rs() + "."
	for _, name := range []string{"a_b.one", "axb.two", "a%b.three"} {
		h.a.NoError(store.CreateSettingValue(ctx, service.DefaultStore, &types.SettingValue{
			Name: base + name, Value: []byte(`true`), UpdatedAt: time.Now(),
		}))
	}

	names := func(prefix string) (out []string) {
		set, _, err := store.SearchSettingValues(ctx, service.DefaultStore, types.SettingsFilter{Prefix: base + prefix})
		h.a.NoError(err)
		for _, v := range set {
			out = append(out, v.Name[len(base):])
		}
		return
	}

	h.a.ElementsMatch([]string{"a_b.one", "axb.two", "a%b.three"}, names("a"))
	h.a.ElementsMatch([]string{"a_b.one"}, names("a_"))
	h.a.ElementsMatch([]string{"a%b.three"}, names("a%"))
	h.a.Empty(names("%"))
}
