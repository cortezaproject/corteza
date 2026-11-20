package envoyx

import (
	"fmt"
	"strings"
)

// RemovedKindError refuses a top-level YAML key naming a resource kind
// @Human no longer has, or nil for any other key
func RemovedKindError(key string) error {
	switch strings.ToLower(key) {
	case "report", "reports":
		return fmt.Errorf("%q is not supported: the Corteza Reporter was removed from @Human, so reports cannot be imported; remove the %q key from the file", key, key)
	}
	return nil
}
