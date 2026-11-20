package weblink

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/stretchr/testify/require"
)

// TL;DR: each link into @Human in a text is followed by its kind and IDs,
// and by its name when the caller may read it; a link to another site, or one
// that points at nothing, stays as written.
// Example: "/agentic/12/edit?" reads `/agentic/12/edit (agent 12, "Triage")?`.
func TestName(t *testing.T) {
	Register("system:agent", func(_ context.Context, ref weburl.Ref) (string, string, error) {
		if ref.ID == 12 {
			return `Triage "bot"`, "", nil
		}
		return "", "", errors.New("not allowed")
	})
	Register("compose:record", func(context.Context, weburl.Ref) (string, string, error) {
		return "Ana", "Contacts", nil
	})
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(1))
	r := require.New(t)

	r.Equal(`can you see /agentic/12/edit (agent 12, "Triage 'bot'")?`, Name(ctx, "can you see /agentic/12/edit?"))
	r.Equal(`see /agentic/13/edit (agent 13).`, Name(ctx, "see /agentic/13/edit."))
	r.Equal(weburl.ComposeRecordOnPage("crm", 5, 7)+` (record 7, page 5, in namespace crm, "Ana", in "Contacts") and /taq/builder/9 (TAQ 9)`,
		Name(ctx, weburl.ComposeRecordOnPage("crm", 5, 7)+" and /taq/builder/9"))
	r.Equal(`/projects/3/context/policies?panel=8 (project 3, stage context, section policies, item 8 of that section)`,
		Name(ctx, "/projects/3/context/policies?panel=8"))

	for _, s := range []string{
		"https://elsewhere.example/agentic/12/edit",
		"a/agentic/12/edit",
		"/agentic/12/",
		"no links here",
	} {
		r.Equal(s, Name(ctx, s), s)
	}

	// signed out, nothing is looked up
	r.Equal(`/agentic/12/edit (agent 12)`, Name(context.Background(), "/agentic/12/edit"))
}
