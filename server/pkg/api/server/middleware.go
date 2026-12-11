package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/getsentry/sentry-go/http"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

// BaseMiddleware runs first on every API request. The client address it puts
// on the request is read from X-Forwarded-For only when the connection comes
// from one of the trusted proxies.
func BaseMiddleware(isProduction bool, log *zap.Logger, trusted api.TrustedProxies) []func(http.Handler) http.Handler {
	return []func(http.Handler) http.Handler{
		locale.DetectLanguage(locale.Global()),
		api.ClientAddress(trusted, log),
		api.RemoteAddrToContext,
		middleware.RequestID,
		actionlog.TraceRequests,
		api.DebugToContext(isProduction),
		contextLogger(log),
	}
}

// Text the server sends compressed. Event streams and file downloads have
// other types and go out as they are.
var compressedContentTypes = []string{
	"text/html",
	"text/css",
	"text/plain",
	"text/javascript",
	"application/javascript",
	"application/json",
	"image/svg+xml",
}

// compressResponses gzips text responses for a client that accepts it. A
// request for part of a file is answered as it is: the byte range it names is
// of the file, not of its compressed form.
func compressResponses() func(http.Handler) http.Handler {
	compress := middleware.Compress(5, compressedContentTypes...)

	return func(next http.Handler) http.Handler {
		compressed := compress(next)

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Range") != "" {
				next.ServeHTTP(w, r)
				return
			}

			compressed.ServeHTTP(w, r)
		})
	}
}

func sentryMiddleware() func(http.Handler) http.Handler {
	return sentryhttp.New(sentryhttp.Options{
		Repanic: true,
	}).Handle
}

func panicRecovery(ctx context.Context, w http.ResponseWriter) {
	if err := recover(); err != nil {

		if _, has := os.LookupEnv("LOG_DEBUG"); has {
			println("================================================================================")
			fmt.Printf("%v\n", err)
			println("--------------------------------------------------------------------------------")
			debug.PrintStack()
			println("================================================================================")
		} else {
			log := logger.ContextValue(ctx)
			if err, ok := err.(error); ok {
				log = log.With(zap.Error(err))
			} else {
				log = log.With(zap.Any("recover-value", err))
			}
			log.Debug("crashed on http request", zap.ByteString("stack", debug.Stack()))
		}

		w.WriteHeader(500)

		if _, has := os.LookupEnv("DEBUG_DUMP_STACK_IN_RESPONSE"); has {
			// Provide nice call stack on endpoint when
			// we crash
			_, _ = w.Write(debug.Stack())
		}

		return
	}
}
