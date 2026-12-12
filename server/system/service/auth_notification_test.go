package service

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"

	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/system/types"
)

// plainTemplates renders every template as a fixed text.
type plainTemplates struct{ TemplateService }

func (plainTemplates) FindByHandle(_ context.Context, handle string) (*types.Template, error) {
	return &types.Template{ID: 1, Handle: handle}, nil
}

func (plainTemplates) Render(context.Context, uint64, string, map[string]interface{}, map[string]string, types.TemplateRenderAux) (io.ReadSeeker, error) {
	return strings.NewReader("text"), nil
}

// sentMail collects the messages sent instead of delivering them.
type sentMail struct{ sent []*gomail.Message }

func (d *sentMail) DialAndSend(mm ...*gomail.Message) error {
	d.sent = append(d.sent, mm...)
	return nil
}

// useMailSender makes from the Admin › Email sender and captures what is sent.
func useMailSender(t *testing.T, from string) *sentMail {
	restore := mail.UseDialer(nil)
	t.Cleanup(restore)
	mail.SetupDialer("smtp.acme.test", 25, "", "", from)
	d := &sentMail{}
	mail.UseDialer(d)
	return d
}

// TL;DR: sign-in emails are sent from the Authentication email sender: its
// address, else the Admin › Email one, with its name beside it when set.
func TestAuthNotification_FromIsTheAuthenticationSender(t *testing.T) {
	cases := []struct {
		name, server, address, senderName, want string
	}{
		{"address and name", "Desk <desk@acme.test>", "signin@acme.test", "Sign-in team", `"Sign-in team" <signin@acme.test>`},
		{"only the address keeps the server's name", "Desk <desk@acme.test>", "signin@acme.test", "", `"Desk" <signin@acme.test>`},
		{"only the address on a bare server sender", "desk@acme.test", "signin@acme.test", "", "signin@acme.test"},
		{"only the name sits beside the server's address", "desk@acme.test", "", "@Human", `"@Human" <desk@acme.test>`},
		{"only the name replaces the server's name", "Desk <desk@acme.test>", "", "Sign-in team", `"Sign-in team" <desk@acme.test>`},
		{"neither leaves the server's sender", "Desk <desk@acme.test>", "", "", "Desk <desk@acme.test>"},
		{"an invalid address falls back to the server's", "Desk <desk@acme.test>", "not an address", "", "Desk <desk@acme.test>"},
		{"an invalid address keeps the name", "desk@acme.test", "Signin <signin@acme.test>", "Sign-in team", `"Sign-in team" <desk@acme.test>`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := useMailSender(t, c.server)
			s := &types.AppSettings{}
			s.Auth.Mail.FromAddress = c.address
			s.Auth.Mail.FromName = c.senderName
			svc := authNotification{logger: zap.NewNop(), settings: s, ts: plainTemplates{}}

			require.NoError(t, svc.PasswordReset(context.Background(), "ana@acme.test", "tok"))
			require.Len(t, d.sent, 1)
			require.Equal(t, []string{c.want}, d.sent[0].GetHeader("From"))
		})
	}
}

// TL;DR: the sender is read when an email is sent, so a change in Admin ›
// Security applies to the next email.
func TestAuthNotification_FromFollowsTheSettings(t *testing.T) {
	d := useMailSender(t, "desk@acme.test")
	s := &types.AppSettings{}
	svc := authNotification{logger: zap.NewNop(), settings: s, ts: plainTemplates{}}
	ctx := context.Background()

	require.NoError(t, svc.EmailOTP(ctx, "ana@acme.test", "123456"))
	s.Auth.Mail.FromAddress = "signin@acme.test"
	require.NoError(t, svc.InviteEmail(ctx, "ana@acme.test", "tok"))

	require.Len(t, d.sent, 2)
	require.Equal(t, []string{"desk@acme.test"}, d.sent[0].GetHeader("From"))
	require.Equal(t, []string{"signin@acme.test"}, d.sent[1].GetHeader("From"))
}
