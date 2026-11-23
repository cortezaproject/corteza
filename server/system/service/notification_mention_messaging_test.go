package service

import (
	"testing"
	"time"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a conversation mention is emailed by Messaging's own delay and
// template, a comment mention by the email settings' ones.
func TestNotification_MessagingOwnsItsMentionEmails(t *testing.T) {
	was := CurrentSettings
	t.Cleanup(func() { CurrentSettings = was })
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Notification.MentionEmailDelay = 30
	CurrentSettings.Notification.MentionEmailTemplateID = "11"
	CurrentSettings.Messaging.MentionEmailDelay = 5
	CurrentSettings.Messaging.MentionEmailTemplateID = "22"

	at := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	require.Equal(t, at.Add(5*time.Minute), ChatMentionEmailDue(at))
	require.Equal(t, at.Add(30*time.Minute), MentionEmailDue(at))
	require.Equal(t, uint64(22), mentionEmailTemplateID(true))
	require.Equal(t, uint64(11), mentionEmailTemplateID(false))

	CurrentSettings.Messaging.MentionEmailDelay = 0
	CurrentSettings.Messaging.MentionEmailTemplateID = ""
	require.Equal(t, at.Add(10*time.Minute), ChatMentionEmailDue(at))
	require.Equal(t, uint64(0), mentionEmailTemplateID(true))
}
