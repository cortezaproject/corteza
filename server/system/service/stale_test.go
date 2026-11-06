package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// A resource that was never updated is matched against its createdAt, so a
// client echoing that stamp is current, not stale — to the millisecond a
// browser keeps, though the stored time carries microseconds.
func TestIsStale(t *testing.T) {
	var (
		created = time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
		updated = created.Add(time.Minute)
		other   = created.Add(time.Hour)
		micro   = time.Date(2026, 6, 22, 11, 14, 50, 581533000, time.UTC)
		echoed  = micro.Truncate(time.Millisecond)
		offByMs = echoed.Add(time.Millisecond)
	)

	cases := map[string]struct {
		new, updatedAt *time.Time
		createdAt      time.Time
		want           bool
	}{
		"no stamp sent, check skipped":           {nil, &updated, created, false},
		"matches updatedAt":                      {&updated, &updated, created, false},
		"older than updatedAt":                   {&created, &updated, created, true},
		"never updated, matches createdAt":       {&created, nil, created, false},
		"never updated, differs from created":    {&other, nil, created, true},
		"never updated, microseconds echoed":     {&echoed, nil, micro, false},
		"never updated, a millisecond off":       {&offByMs, nil, micro, true},
		"updated with microseconds, echoed":      {&echoed, &micro, created, false},
		"updated with microseconds, a ms behind": {&offByMs, &micro, created, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, isStale(c.new, c.updatedAt, c.createdAt))
		})
	}
}
