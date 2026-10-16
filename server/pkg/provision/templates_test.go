package provision

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a stored system template nobody edited is brought to the shipped
// version; an edited, deleted, scoped or unknown one is left as it is.
func Test_staleSystemTemplates(t *testing.T) {
	var (
		at      = time.Now()
		shipped = map[string]shippedTemplate{
			"a": {Type: "text/html", Template: "new a"},
			"b": {Type: "text/html", Template: "same"},
			"c": {Type: "text/html", Template: "new c"},
			"d": {Type: "text/html", Template: "new d"},
			"e": {Type: "text/html", Template: "new e"},
		}
		stored = types.TemplateSet{
			{Handle: "a", Type: "text/html", Template: "old a"},
			{Handle: "b", Type: "text/html", Template: "same"},
			{Handle: "c", Type: "text/html", Template: "admin's c", UpdatedAt: &at},
			{Handle: "d", Type: "text/html", Template: "old d", DeletedAt: &at},
			{Handle: "e", Type: "text/html", Template: "old e", TenantID: 7},
			{Handle: "mine", Type: "text/html", Template: "custom"},
		}
	)

	stale := staleSystemTemplates(shipped, stored)
	require.Len(t, stale, 1)
	require.Equal(t, "a", stale[0].Handle)
	require.Equal(t, "new a", stale[0].Template)
	require.Nil(t, stale[0].UpdatedAt, "a refreshed template still counts as unedited")
}

// TL;DR: the shipped templates are read from the provision config, the shared
// layout partials included.
func Test_shippedTemplates(t *testing.T) {
	tt, err := shippedTemplates("../../provision/*")
	require.NoError(t, err)

	for _, h := range []string{"email_general_header", "email_general_footer", "auth_email_mfa_content", "notification_mention_content"} {
		require.Contains(t, tt, h)
		require.NotEmpty(t, tt[h].Template, h)
	}
	require.True(t, tt["email_general_header"].Partial)
}
