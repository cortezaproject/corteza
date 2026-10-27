package corredor

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
)

type (
	listFailingServerScripts struct {
		ServerScriptsClient
		err error
	}

	listFailingClientScripts struct {
		ClientScriptsClient
		err error
	}
)

func (c *listFailingServerScripts) List(context.Context, *ServerScriptListRequest, ...grpc.CallOption) (*ServerScriptListResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &ServerScriptListResponse{}, nil
}

func (c *listFailingClientScripts) List(context.Context, *ClientScriptListRequest, ...grpc.CallOption) (*ClientScriptListResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &ClientScriptListResponse{}, nil
}

func TestService_listOutageLogsOnce(t *testing.T) {
	var (
		ctx      = context.Background()
		down     = errors.New("connection refused")
		core, ob = observer.New(zapcore.DebugLevel)
		ss       = &listFailingServerScripts{err: down}
		cs       = &listFailingClientScripts{err: down}
		svc      = &service{
			log:       zap.New(core),
			opt:       options.CorredorOpt{Enabled: true},
			sScriptsL: &sync.Mutex{},
			cScriptsL: &sync.Mutex{},
			ssClient:  ss,
			csClient:  cs,
		}

		count = func(lvl zapcore.Level, msg string) int {
			return ob.FilterLevelExact(lvl).FilterMessage(msg).Len()
		}
	)

	for i := 0; i < 5; i++ {
		svc.loadServerScripts(ctx)
		svc.loadClientScripts(ctx)
	}

	require.Equal(t, 1, count(zapcore.ErrorLevel, "could not load corredor server scripts"))
	require.Equal(t, 1, count(zapcore.ErrorLevel, "could not load corredor client scripts"))
	require.Equal(t, 4, count(zapcore.DebugLevel, "could not load corredor server scripts"))
	require.Equal(t, 4, count(zapcore.DebugLevel, "could not load corredor client scripts"))
	require.True(t, svc.sScriptsTS.IsZero())

	ss.err, cs.err = nil, nil
	for i := 0; i < 3; i++ {
		svc.loadServerScripts(ctx)
		svc.loadClientScripts(ctx)
	}

	require.Equal(t, 1, count(zapcore.InfoLevel, "corredor server scripts loaded again"))
	require.Equal(t, 1, count(zapcore.InfoLevel, "corredor client scripts loaded again"))
	require.False(t, svc.sScriptsTS.IsZero())

	ss.err, cs.err = down, down
	svc.loadServerScripts(ctx)
	svc.loadClientScripts(ctx)

	require.Equal(t, 2, count(zapcore.ErrorLevel, "could not load corredor server scripts"))
	require.Equal(t, 2, count(zapcore.ErrorLevel, "could not load corredor client scripts"))
}
