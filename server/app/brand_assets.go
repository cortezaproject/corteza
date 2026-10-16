package app

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	authHandlers "github.com/crusttech/human/server/auth/handlers"
	"github.com/crusttech/human/server/system/types"
)

// mountBrandAssets serves the light theme's logo, icon and primary colour at
// fixed addresses under the assets path, for pages that are static files and
// cannot read the settings: brand/logo and brand/icon redirect to the images,
// brand/theme.css sets the auth stylesheet's primary colour variables.
func mountBrandAssets(r chi.Router, base string, settings func() *types.AppSettings) {
	noStore := func(w http.ResponseWriter) {
		w.Header().Set("Cache-Control", "no-cache")
	}

	r.Get(base+"/brand/logo", func(w http.ResponseWriter, req *http.Request) {
		logo, _ := authHandlers.BrandLogos(settings(), "light")
		noStore(w)
		http.Redirect(w, req, logo, http.StatusFound)
	})

	r.Get(base+"/brand/icon", func(w http.ResponseWriter, req *http.Request) {
		_, icon := authHandlers.BrandLogos(settings(), "light")
		noStore(w)
		http.Redirect(w, req, icon, http.StatusFound)
	})

	r.Get(base+"/brand/theme.css", func(w http.ResponseWriter, req *http.Request) {
		noStore(w)
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		if style := authHandlers.BrandStyle(settings(), "light"); style != "" {
			_, _ = fmt.Fprintf(w, ":root { %s }\n", style)
		}
	})
}
