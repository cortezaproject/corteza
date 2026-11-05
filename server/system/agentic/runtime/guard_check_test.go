package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/system/agentic/guard"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type stubGuard struct {
	result *guard.GuardResult
	err    error
}

func (g stubGuard) CheckInput(context.Context, string, []types.AiConversationMessage) (*guard.GuardResult, error) {
	return g.result, g.err
}

func TestRunGuardCheck_ProviderGuardFailure(t *testing.T) {
	core, logs := observer.New(zapcore.WarnLevel)
	prev := logger.Default()
	logger.SetDefault(zap.New(core))
	t.Cleanup(func() { logger.SetDefault(prev) })

	r := &runtime{providerGuard: stubGuard{err: errors.New("llama guard: HTTP 400: invalid model")}}

	require.Nil(t, r.runGuardCheck(context.Background(), nil, "secret input", nil), "a failed guard check lets the input through")
	require.Equal(t, 1, logs.Len())
	entry := logs.All()[0]
	require.Contains(t, entry.ContextMap()["error"], "invalid model")
	require.NotContains(t, entry.Message, "secret input")
}

func TestRunGuardCheck_ProviderGuardBlocks(t *testing.T) {
	r := &runtime{providerGuard: stubGuard{result: &guard.GuardResult{Blocked: true, Reason: "S2"}}}

	got := r.runGuardCheck(context.Background(), nil, "input", nil)
	require.NotNil(t, got)
	require.Equal(t, "S2", got.Reason)
}
