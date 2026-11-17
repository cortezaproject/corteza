package envoy

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/stretchr/testify/require"
)

func TestPromotionKeepsTargetOnlyFieldsInTheLiveModel(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	bundle := promoExport(ctx, t, promoComposeFilter)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoProductionCompose))
	req.NoError(promoImport(ctx, t, bundle))

	deal := promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal")
	var model *dal.Model
	mm, err := defaultDal.SearchModels(ctx)
	req.NoError(err)
	for _, m := range mm {
		if m.ResourceID == deal.ID && m.ResourceType == "corteza::compose:module" {
			model = m
		}
	}
	req.NotNil(model)
	for _, name := range []string{"title", "account", "prod_only"} {
		req.NotNil(model.Attributes.FindByIdent(name), name)
	}
	cleanup(t)
}
