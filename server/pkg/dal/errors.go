package dal

import (
	"fmt"

	"github.com/crusttech/human/server/pkg/errors"
)

// Generic errors

func errModelNotFound(modelID uint64) error {
	return errors.NotFound("model %d does not exist", modelID)
}

func errConnectionNotFound(connectionID uint64) error {
	return errors.NotFound("connection %d does not exist", connectionID)
}

func errConnectionUnavailable(connectionID uint64) error {
	return fmt.Errorf("connection %d is not available: underlying connection was not established (check connection issues)", connectionID)
}

// - remove
func errConnectionDeleteNotFound(connectionID uint64) error {
	return fmt.Errorf("cannot delete connection %d: connection does not exist", connectionID)
}
func errConnectionDeleteCloserFailed(connectionID uint64, err error) error {
	return fmt.Errorf("cannot delete connection %d: connection's driver failed to close: %v", connectionID, err)
}

// - update
func errModelCreateProblematicConnection(connectionID, modelID uint64) error {
	return fmt.Errorf("cannot create model %d on connection %d: connection has issues", modelID, connectionID)
}
func errModelCreateMissingConnection(connectionID, modelID uint64) error {
	return fmt.Errorf("cannot create model %d on connection %d: connection does not exist", modelID, connectionID)
}
func errModelCreateInvalidIdent(connectionID, modelID uint64, ident string) error {
	return fmt.Errorf("cannot create model %d on connection %d: malformed model ident %s", modelID, connectionID, ident)
}

// - update
func errModelUpdateDuplicate(connectionID, modelID uint64) error {
	return fmt.Errorf("cannot update model %d on connection %d: model already exists", modelID, connectionID)
}
func errModelRequiresAlteration(connectionID, modelID, batchID uint64) error {
	return fmt.Errorf("model %d on connection %d requires schema alterations: alteration batchID %d", modelID, connectionID, batchID)
}

// Attribute errors
// - Update
func errRecordOpProblematicConnection(connectionID uint64) error {
	return fmt.Errorf("cannot perform record operation: connection %d has issues", connectionID)
}
func errRecordOpProblematicModel(modelID uint64) error {
	return fmt.Errorf("cannot perform record operation: model %d has issues", modelID)
}
