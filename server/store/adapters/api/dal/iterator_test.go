package dal

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: Scan with no current row — before Next, after a failed fetch, or past
// the last row — is an error, not a panic that takes the request down.
func TestIteratorScanWithoutARow(t *testing.T) {
	for name, it := range map[string]*iterator{
		"before any fetch":   {},
		"after a failed one": {i: -1},
		"past the last row":  {i: 2},
	} {
		t.Run(name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.ErrorContains(t, it.Scan(nil), "no row to scan")
			})
		})
	}
}
