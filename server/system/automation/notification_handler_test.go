package automation

import (
	"context"
	"testing"

	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type (
	sentNotifications struct{ sent []*systemTypes.Notification }
	oneUser           struct{ u *systemTypes.User }
)

func (s *sentNotifications) Create(_ context.Context, n *systemTypes.Notification) (*systemTypes.Notification, error) {
	s.sent = append(s.sent, n)
	return n, nil
}

func (o oneUser) FindByID(context.Context, uint64) (*systemTypes.User, error)     { return o.u, nil }
func (o oneUser) FindByHandle(context.Context, string) (*systemTypes.User, error) { return o.u, nil }
func (o oneUser) FindByEmail(context.Context, string) (*systemTypes.User, error)  { return o.u, nil }

func TestNotificationSendIsFromAutomation(t *testing.T) {
	ntf := &sentNotifications{}
	h := notificationHandler{svc: ntf, uSvc: oneUser{&systemTypes.User{ID: 7}}}

	require.NoError(t, h.send(context.Background(), &notificationSendArgs{recipientID: 7, Title: "Hi"}))
	require.Len(t, ntf.sent, 1)
	require.Equal(t, systemTypes.NotificationSourceAutomation, ntf.sent[0].Source)
}
