package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A namespace without a slug is linked by its ID.
func TestNamespaceIDPart(t *testing.T) {
	id, ok := namespaceIDPart("509895166871863297")
	assert.True(t, ok)
	assert.Equal(t, uint64(509895166871863297), id)

	for _, slug := range []string{"crm", "crm-2024", "2024", "12345abc"} {
		_, ok := namespaceIDPart(slug)
		assert.False(t, ok, slug)
	}
}
