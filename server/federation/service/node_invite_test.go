package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	ss "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"
)

type inviteAC struct{ manage bool }

func (inviteAC) CanPair(context.Context) bool                      { return true }
func (inviteAC) CanSearchNodes(context.Context) bool               { return true }
func (inviteAC) CanCreateNode(context.Context) bool                { return true }
func (a inviteAC) CanManageNode(context.Context, *types.Node) bool { return a.manage }

// inviteRendering renders a template as its handle followed by the payload it
// was given, so a test reads what each part received. It refuses a subject
// not asked for as plain text and a body not asked for as HTML.
type inviteRendering struct{}

func (inviteRendering) FindByHandle(_ context.Context, handle string) (*sysTypes.Template, error) {
	id := uint64(1)
	if strings.HasSuffix(handle, "_content") {
		id = 2
	}
	return &sysTypes.Template{Handle: handle, ID: id}, nil
}

func (inviteRendering) Render(_ context.Context, id uint64, dst string, vars map[string]interface{}, _ map[string]string, _ sysTypes.TemplateRenderAux) (io.ReadSeeker, error) {
	part, want := "subject", "text/plain"
	if id == 2 {
		part, want = "content", "text/html"
	}
	if dst != want {
		return nil, fmt.Errorf("the %s was asked for as %s, not %s", part, dst, want)
	}
	return bytes.NewReader([]byte(fmt.Sprintf("%s|%s|%s|%s|%s", part, vars["SenderName"], vars["ServerName"], vars["NodeName"], vars["URL"]))), nil
}

type inviteUsers struct {
	ss.UserService
	user *sysTypes.User
}

func (u inviteUsers) FindByID(context.Context, uint64) (*sysTypes.User, error) { return u.user, nil }

func TestNode_Invite(t *testing.T) {
	ctx := context.Background()
	mem, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), mem))

	var sent []*gomail.Message
	svc := func(manage bool, sendErr error) *node {
		sent = nil
		return &node{
			store: mem,
			ac:    inviteAC{manage: manage},
			services: &nodeServices{
				sysUser:  inviteUsers{user: &sysTypes.User{Name: "Ana <b>", Email: "ana@acme.test"}},
				name:     "Acme Hub",
				host:     "hub.test",
				baseURL:  "/api/federation",
				renderer: inviteRendering{},
				sendMail: func(m *gomail.Message) error { sent = append(sent, m); return sendErr },
			},
		}
	}

	// Each case owns a node: the in-memory store is shared between cases.
	mkNode := func(t *testing.T, id uint64, token string) {
		require.NoError(t, store.CreateFederationNode(ctx, mem, &types.Node{
			ID: id, Name: "Partner & Co", BaseURL: "https://partner.test", PairToken: token, CreatedAt: time.Now(),
		}))
	}

	as := auth.SetIdentityToContext(ctx, auth.Authenticated(7))
	body := func(m *gomail.Message) string {
		var b strings.Builder
		_, _ = m.WriteTo(&b)
		return b.String()
	}

	t.Run("sends the rendered invitation to the address, with the node's pairing link", func(t *testing.T) {
		mkNode(t, 100, "tok100")
		require.NoError(t, svc(true, nil).onInvite(as, &nodeActionProps{}, 100, " admin@partner.test "))

		require.Len(t, sent, 1)
		require.Equal(t, []string{"admin@partner.test"}, sent[0].GetHeader("To"))
		require.Equal(t, []string{"subject|Ana <b>|Acme Hub|Partner & Co|https://100:tok100@hub.test/api/federation?name=Acme+Hub"}, sent[0].GetHeader("Subject"))
		require.Contains(t, body(sent[0]), "content|Ana <b>|Acme Hub|Partner & Co|https://100:tok100@hub.test",
			"the body gets the values as they are; the renderer escapes them")
	})

	t.Run("previews what it would send", func(t *testing.T) {
		mkNode(t, 200, "tok200")
		subject, html, err := svc(true, nil).onInvitation(as, &nodeActionProps{}, 200)
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(subject, "subject|Ana <b>|"))
		require.Contains(t, html, "content|Ana <b>|")
		require.Empty(t, sent)
	})

	t.Run("refuses a node without a pairing link", func(t *testing.T) {
		mkNode(t, 300, "")
		err := svc(true, nil).onInvite(as, &nodeActionProps{}, 300, "admin@partner.test")
		require.ErrorIs(t, err, NodeErrPairingLinkMissing())
		require.Empty(t, sent)
	})

	t.Run("refuses someone who cannot manage the node", func(t *testing.T) {
		mkNode(t, 400, "tok400")
		err := svc(false, nil).onInvite(as, &nodeActionProps{}, 400, "admin@partner.test")
		require.ErrorIs(t, err, NodeErrNotAllowedToManage())
		_, _, err = svc(false, nil).onInvitation(as, &nodeActionProps{}, 400)
		require.ErrorIs(t, err, NodeErrNotAllowedToManage())
		require.Empty(t, sent)
	})

	t.Run("refuses an invalid address, and reports a failed send", func(t *testing.T) {
		mkNode(t, 500, "tok500")
		require.ErrorIs(t, svc(true, nil).onInvite(as, &nodeActionProps{}, 500, "not an address"), NodeErrInviteFailed())
		require.Empty(t, sent)

		require.ErrorIs(t, svc(true, fmt.Errorf("smtp down")).onInvite(as, &nodeActionProps{}, 500, "admin@partner.test"), NodeErrInviteFailed())
	})
}
