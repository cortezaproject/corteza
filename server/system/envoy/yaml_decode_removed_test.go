package envoy

import (
	"context"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A file that still holds Corteza reports is refused by name; the rest of
// the system document decodes as before.
func TestYamlDecodeRefusesReports(t *testing.T) {
	decode := func(doc string) (envoyx.NodeSet, error) {
		return YamlDecoder{}.Decode(context.Background(), envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeIO,
			Params: map[string]any{paramsKeyStream: strings.NewReader(doc)},
		})
	}

	for _, key := range []string{"reports", "report", "Reports"} {
		_, err := decode("templates:\n  t1:\n    meta: {short: T1}\n" + key + ":\n  legacy:\n    meta: {name: Legacy}\n")
		require.Error(t, err, key)
		require.Contains(t, err.Error(), "the Corteza Reporter was removed from @Human", key)
		require.Contains(t, err.Error(), `"`+strings.ToLower(key)+`"`, key)
	}

	nn, err := decode("templates:\n  t1:\n    meta: {short: T1}\n")
	require.NoError(t, err)
	require.Len(t, nn, 1)
	require.Equal(t, types.TemplateResourceType, nn[0].ResourceType)
}
