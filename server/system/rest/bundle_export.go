package rest

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/system/promotion"
	"github.com/crusttech/human/server/system/rest/request"
)

// BundleExport writes an export another instance fetches by a link
type BundleExport struct{}

// ExportLinkPath is where a link is fetched, below the system API
const ExportLinkPath = promotion.LinkPath

func (BundleExport) New() *BundleExport {
	return &BundleExport{}
}

func (ctrl *BundleExport) Link(ctx context.Context, r *request.BundleExportLink) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	return promotion.CreateLink(ctx, r.Select, r.Depth, r.Without)
}

// ExportLinkDownload serves the export a link names, once, to whoever holds
// the link
func ExportLinkDownload(w http.ResponseWriter, r *http.Request) {
	promotion.ServeLink(w, r, chi.URLParam(r, "token"))
}
