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

func BaseMiddleware(isProduction bool, log *zap.Logger) []func(http.Handler) http.Handler {
	return []func(http.Handler) http.Handler{
		locale.DetectLanguage(locale.Global()),
		middleware.RealIP,
		api.RemoteAddrToContext,
		middleware.RequestID,
		actionlog.TraceRequests,
		api.DebugToContext(isProduction),
		contextLogger(log),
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
