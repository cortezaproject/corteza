package dal

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TL;DR: what a connection logs, on success or failure, names the connection
// and never carries its credentials
func TestReplaceConnectionLogsNoSecrets(t *testing.T) {
	const (
		apiKey   = "sk-live-api-key-1234"
		password = "db-password-5678"
	)

	for name, params := range map[string]ConnectionParams{
		"rest api key": {Type: "corteza::dal:connection:rest", Params: map[string]any{
			"url":  "https://api.example.test/records",
			"auth": map[string]any{"method": "header", "params": map[string]any{"key": apiKey}},
		}},
		"dsn password": {Type: "corteza::dal:connection:dsn", Params: map[string]any{
			"dsn": "nosuchstore://admin:" + password + "@db.example.test/human",
		}},
	} {
		t.Run(name, func(t *testing.T) {
			core, logs := observer.New(zapcore.DebugLevel)
			svc, err := New(zap.New(core), false)
			require.NoError(t, err)

			_ = svc.ReplaceConnection(context.Background(), MakeConnection(42, nil, params, ConnectionConfig{Label: "Records API"}), false)
			require.NotZero(t, logs.Len(), "the connection logged something")

			for _, e := range logs.All() {
				line := e.Message
				for k, v := range e.ContextMap() {
					line += " " + k + "=" + toLogString(v)
				}
				require.NotContains(t, line, apiKey, "no API key in %q", e.Message)
				require.NotContains(t, line, password, "no password in %q", e.Message)
				require.True(t, strings.Contains(line, "42"), "the line names the connection: %q", line)
			}
		})
	}
}

func toLogString(v any) string {
	return fmt.Sprintf("%+v", v)
}
