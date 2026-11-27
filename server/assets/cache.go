package assets

import "net/http"

const (
	cacheVersioned = "public, max-age=31536000, immutable"
	cacheDay       = "public, max-age=86400"
	cacheNone      = "no-cache"
)

// Cached lets browsers keep what h serves: for a year when the address
// carries a version (a query string), for a day otherwise. Files read live
// from a directory are checked with the server on every use.
func Cached(h http.Handler, live bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case live:
			w.Header().Set("Cache-Control", cacheNone)
		case r.URL.RawQuery != "":
			w.Header().Set("Cache-Control", cacheVersioned)
		default:
			w.Header().Set("Cache-Control", cacheDay)
		}

		h.ServeHTTP(&uncachedErrors{ResponseWriter: w}, r)
	})
}

// A missing file must not be remembered as missing.
type uncachedErrors struct {
	http.ResponseWriter
}

func (w *uncachedErrors) WriteHeader(status int) {
	if status >= http.StatusBadRequest {
		w.Header().Set("Cache-Control", cacheNone)
	}

	w.ResponseWriter.WriteHeader(status)
}
