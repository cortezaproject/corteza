package knowledge

import (
	"context"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	sysTypes "github.com/crusttech/human/server/system/types"
)

type (
	KnowledgeBaseStore interface {
		FindByID(ctx context.Context, ID uint64) (*sysTypes.KnowledgeBase, error)
	}

	NamespaceLookup interface {
		FindByID(ctx context.Context, namespaceID uint64) (*cmpTypes.Namespace, error)
	}

	ModuleLookup interface {
		FindByID(ctx context.Context, namespaceID, moduleID uint64) (*cmpTypes.Module, error)
	}
)
