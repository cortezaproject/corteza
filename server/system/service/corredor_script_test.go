package service

import (
	"context"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type scriptRunStore struct {
	store.AutomationScriptRuns
	created []*automationTypes.ScriptRun
}

func (s *scriptRunStore) CreateAutomationScriptRun(_ context.Context, rr ...*automationTypes.ScriptRun) error {
	s.created = append(s.created, rr...)
	return nil
}

func TestCorredorScriptRecordKeepsFailedRunsLonger(t *testing.T) {
	var (
		req     = require.New(t)
		s       = &scriptRunStore{}
		svc     = CorredorScript(s, nil, zap.NewNop(), *options.Corredor())
		started = time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	)

	for _, status := range []string{corredor.RunCompleted, corredor.RunFailed, corredor.RunAborted} {
		svc.Record(context.Background(), &corredor.RunReport{
			RunID:     1,
			Status:    status,
			StartedAt: started,
			EndedAt:   started.Add(time.Second),
		})
	}

	req.Len(s.created, 3)
	req.Equal(started.Add(14*24*time.Hour), *s.created[0].PurgeAt, "a completed run is kept 14 days")
	req.Equal(started.Add(90*24*time.Hour), *s.created[1].PurgeAt, "a failed run is kept 90 days")
	req.Equal(started.Add(14*24*time.Hour), *s.created[2].PurgeAt, "an aborted run is kept like a completed one")
}
