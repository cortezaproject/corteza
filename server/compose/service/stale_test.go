package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// A resource that was never updated is matched against its createdAt, so a
// client echoing that stamp is current, not stale.
func TestIsStale(t *testing.T) {
	var (
		created = time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
		updated = created.Add(time.Minute)
		other   = created.Add(time.Hour)
	)

	cases := map[string]struct {
		new, updatedAt *time.Time
		want           bool
	}{
		"no stamp sent, check skipped":        {nil, &updated, false},
		"matches updatedAt":                   {&updated, &updated, false},
		"older than updatedAt":                {&created, &updated, true},
		"never updated, matches createdAt":    {&created, nil, false},
		"never updated, differs from created": {&other, nil, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, isStale(c.new, c.updatedAt, created))
		})
	}
}
