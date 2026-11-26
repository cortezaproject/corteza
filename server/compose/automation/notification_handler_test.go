package automation

import (
	"context"
	"testing"

	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type sentRecordNotifications struct{ sent []*systemTypes.Notification }

func (s *sentRecordNotifications) Create(_ context.Context, n *systemTypes.Notification) (*systemTypes.Notification, error) {
	s.sent = append(s.sent, n)
	return n, nil
}

func TestNotificationSendRecordIsFromAutomation(t *testing.T) {
	ntf := &sentRecordNotifications{}
	h := notificationHandler{svc: ntf}

	require.NoError(t, h.sendRecord(context.Background(), &notificationSendRecordArgs{recipientID: 7, Title: "Hi", Record: 3}))
	require.Len(t, ntf.sent, 1)
	require.Equal(t, systemTypes.NotificationSourceAutomation, ntf.sent[0].Source)
}
