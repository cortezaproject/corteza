package service

import (
	"context"
	"crypto/tls"
	"fmt"
	htpl "html/template"
	"io/ioutil"
	"strings"

	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/types"
	gomail "gopkg.in/mail.v2"
)

type (
	smtpConfigurationChecker struct {
		settings      *types.AppSettings
		ts            TemplateService
		opt           options.AuthOpt
		accessControl smtpCheckAccessController
	}

	smtpCheckAccessController interface {
		CanManageSettings(context.Context) bool
	}
)

func SmtpConfigurationChecker(s *types.AppSettings, ts TemplateService, ac accessController, opt options.AuthOpt) *smtpConfigurationChecker {
	return &smtpConfigurationChecker{
		settings:      s,
		ts:            ts,
		opt:           opt,
		accessControl: ac,
	}
}

// Check SMTP server configurations and send a test email
// to recipients if they're provided
func (svc smtpConfigurationChecker) Check(ctx context.Context, smtpConfigs *types.SmtpConfiguration) (checkResults *types.SmtpCheckResult, err error) {
	if !svc.accessControl.CanManageSettings(ctx) {
		return nil, fmt.Errorf("not allowed to check SMTP configurations")
	}

	var (
		tlsConfig = &tls.Config{}
	)

	checkResults = &types.SmtpCheckResult{}

	// Normalize the same way the dialer does so the check reflects sending
	smtpConfigs.Host = strings.TrimSpace(smtpConfigs.Host)
	smtpConfigs.Username = strings.TrimSpace(smtpConfigs.Username)
	smtpConfigs.TLSServerName = strings.TrimSpace(smtpConfigs.TLSServerName)

	if smtpConfigs.Port == 0 {
		smtpConfigs.Port = 25
	}

	//check for validity of the host
	if !mail.IsValidHost(smtpConfigs.Host) {
		checkResults.Host = fmt.Sprintf("%s name is Invalid", smtpConfigs.Host)
	}

	// Applying TLS
	tlsConfig = &tls.Config{ServerName: smtpConfigs.Host}

	if smtpConfigs.TLSInsecure {
		tlsConfig.InsecureSkipVerify = true
	}

	if smtpConfigs.TLSServerName != "" {
		tlsConfig.ServerName = smtpConfigs.TLSServerName
	}

	checkResults.Server = mail.ConfigCheck(smtpConfigs.Host, smtpConfigs.Port, smtpConfigs.Username, smtpConfigs.Password, tlsConfig)

	//send the email there are recipients
	if checkResults.Server == "" {
		if len(smtpConfigs.Recipients) != 0 {
			checkResults.Send, err = svc.smtpSend(ctx, smtpConfigs.Recipients)
		}
	}

	return checkResults, err
}

func (svc smtpConfigurationChecker) smtpSend(ctx context.Context, recipients []string) (expected string, err error) {
	var (
		ntf      = mail.New()
		toHeader string
		// context with service user
		// we need this for retrieving & rendering email templates
		suCtx = intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser())
	)

	if err = svc.procEmailRecipients(ntf, "To", recipients); err != nil {
		return "", err
	}

	toHeader = strings.Join(recipients, ",")
	ntf.SetAddressHeader("To", toHeader, "")

	st, ct, err := svc.findEmailTemplates(suCtx)
	// if we cannot find an email template
	if err != nil {
		body, err := smtpCheckFallbackBody(svc.settings)
		if err != nil {
			return "", err
		}

		ntf.SetHeader("Subject", "SMTP connection check")
		ntf.SetBody("text/html", body)

		err = mail.Send(ntf)

		if err != nil {
			return err.Error(), nil
		}

		return "", nil
	}

	subjectTmp, contentTmp, err := svc.procEmailTemplate(suCtx, st.ID, ct.ID)
	if err != nil {
		return "", err
	}

	ntf.SetHeader("Subject", string(subjectTmp))
	ntf.SetBody("text/html", string(contentTmp))

	err = mail.Send(ntf)

	if err != nil {
		return err.Error(), nil
	}

	return "", nil
}

func (svc smtpConfigurationChecker) procEmailRecipients(m *gomail.Message, field string, recipients []string) (err error) {
	var (
		email string
		rcpt  string
	)

	if len(recipients) == 0 {
		return
	}

	for _, rcpt = range recipients {

		email = strings.TrimSpace(rcpt)

		// Validate email here
		if !mail.IsValidAddress(email) {
			return fmt.Errorf("invalid recipient email address %s", email)
		}

	}

	m.SetHeader(field, recipients...)
	return nil
}

// procEmailTemplate processes Email address template based on the template's subject ID and content ID
func (svc smtpConfigurationChecker) procEmailTemplate(ctx context.Context, stId uint64, ctId uint64) (subjectTmp []byte, contentTmp []byte, err error) {
	// Prepare payload
	payload := map[string]interface{}{}

	// Render document
	subject, err := svc.ts.Render(ctx, stId, "text/plain", payload, nil, types.TemplateRenderAux{})
	if err != nil {
		return nil, nil, err
	}

	// The body is sent as HTML, so it is asked for as HTML: the renderer
	// escapes its values whatever the stored template's own type
	content, err := svc.ts.Render(ctx, ctId, "text/html", payload, nil, types.TemplateRenderAux{})
	if err != nil {
		return nil, nil, err
	}

	subjectTmp, err = ioutil.ReadAll(subject)
	if err != nil {
		return nil, nil, err
	}

	contentTmp, err = ioutil.ReadAll(content)
	if err != nil {
		return nil, nil, err
	}

	return subjectTmp, contentTmp, nil
}

func (svc smtpConfigurationChecker) findEmailTemplates(ctx context.Context) (st *types.Template, ct *types.Template, err error) {
	var (
		hdl string
	)

	hdl = "smtp_configuration_check_subject"
	st, err = svc.ts.FindByHandle(ctx, hdl)
	if err != nil {
		return nil, nil, err
	}

	hdl = "smtp_configuration_check_content"
	ct, err = svc.ts.FindByHandle(ctx, hdl)
	if err != nil {
		return nil, nil, err
	}

	return st, ct, nil
}

// smtpCheckFallback is the test email's body where its templates are missing.
var smtpCheckFallback = htpl.Must(htpl.New("smtp-check").Parse(
	`<div style="max-width:560px;margin:0 auto;padding:32px 12px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;font-size:15px;line-height:24px;color:#3f3f46;">` +
		`<img src="{{ .System.Logo }}" alt="{{ .System.Name }}" height="32" style="display:block;height:32px;width:auto;border:0;margin:0 0 24px;">` +
		`<h1 style="margin:0 0 12px;font-size:20px;line-height:28px;font-weight:600;color:#18181b;">Email is working</h1>` +
		`<p style="margin:0;">This test message was sent with the SMTP settings of {{ .System.Name }}.</p>` +
		`</div>`))

func smtpCheckFallbackBody(s *types.AppSettings) (string, error) {
	var b strings.Builder
	err := smtpCheckFallback.Execute(&b, withSystemVariables(nil, s))
	return b.String(), err
}
