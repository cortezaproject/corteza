package options

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiscoveryDomainFromCorteza(t *testing.T) {
	t.Run("the Corteza name is read when the @Human one is not set", func(t *testing.T) {
		t.Setenv("DISCOVERY_CORTEZA_DOMAIN", "https://search.example.com")
		require.Equal(t, "https://search.example.com", Discovery().HumanDomain)
	})

	t.Run("the @Human name wins when both are set", func(t *testing.T) {
		t.Setenv("DISCOVERY_CORTEZA_DOMAIN", "https://old.example.com")
		t.Setenv("DISCOVERY_HUMAN_DOMAIN", "https://new.example.com")
		require.Equal(t, "https://new.example.com", Discovery().HumanDomain)
	})
}
