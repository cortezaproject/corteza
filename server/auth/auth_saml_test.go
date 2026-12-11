package auth

import (
	"testing"

	"github.com/crusttech/human/server/auth/handlers"
	"github.com/crusttech/human/server/auth/saml"
	"github.com/crusttech/human/server/auth/settings"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func samlSettings(enabled bool, cert, key, idpURL string) *settings.Settings {
	s := &settings.Settings{}
	s.Saml.Enabled = enabled
	s.Saml.Cert = cert
	s.Saml.Key = key
	s.Saml.IDP.URL = idpURL
	return s
}

func Test_UpdateSettings_SamlOff(t *testing.T) {
	const (
		cert = "not-a-certificate"
		key  = "not-a-key"
		idp  = "https://idp.example.tld/metadata"
	)

	tcc := []struct {
		name     string
		next     *settings.Settings
		accepted bool
	}{
		{"switched off", samlSettings(false, cert, key, idp), false},
		{"switched off, certificate cleared", samlSettings(false, "", key, idp), false},
		{"on, certificate cleared", samlSettings(true, "", key, idp), false},
		{"on, key cleared", samlSettings(true, cert, "", idp), false},
		{"on, IdP URL cleared", samlSettings(true, cert, key, ""), false},
		// complete and on, but the service cannot be rebuilt: the running one stays
		{"on, reload fails", samlSettings(true, cert+"!", key, idp), true},
	}

	for _, tc := range tcc {
		t.Run(tc.name, func(t *testing.T) {
			var (
				req  = require.New(t)
				prev = &saml.SamlSPService{Enabled: true}
				svc  = &service{
					log:      zap.NewNop(),
					settings: samlSettings(true, cert, key, idp),
					handlers: &handlers.AuthHandlers{SamlSPService: prev},
				}
			)

			svc.UpdateSettings(tc.next)

			if tc.accepted {
				req.Same(prev, svc.handlers.SamlSPService)
				return
			}

			req.Nil(svc.handlers.SamlSPService, "SAML service still in place")
		})
	}
}
