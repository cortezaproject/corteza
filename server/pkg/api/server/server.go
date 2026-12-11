package server

import (
	"context"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type (
	server struct {
		log       *zap.Logger
		opts      *options.Options
		trusted   api.TrustedProxies
		endpoints []func(r chi.Router)

		// last error
		err error

		demux *demux
	}
)

const (
	waiting uint32 = iota
	active
	shutdown
)

// New initializes new HTTP server with special powers
// Server is started as early as possible and with a special request handler
// that demultiplexes request to one of the configured routers according to the server state.
//
// Waiting state
// This is initial state with the ofllowing route handlers:
//  - /version
//  - /healthcheck

func New(log *zap.Logger, opts *options.Options) *server {
	s := &server{
		endpoints: make([]func(r chi.Router), 0),
		log:       log.Named("http"),

		opts: opts,
	}

	logCorsAllowedOrigins(s.log, opts.HTTPServer.GetCorsAllowedOrigins())
	s.trusted = trustedProxies(s.log, opts.HTTPServer.TrustedProxies)

	s.demux = Demux(waiting, waitingRoutes(s.log.Named("waiting"), s.opts.HTTPServer))
	s.demux.Router(shutdown, shutdownRoutes())

	return s
}

// logs restricted CORS origins and warns about the ones that can never match
func logCorsAllowedOrigins(log *zap.Logger, origins []string) {
	if slices.Equal(origins, options.CorsAnyOrigin()) {
		return
	}

	log.Info("CORS allowed origins restricted (HTTP_CORS_ALLOWED_ORIGINS)", zap.Strings("origins", origins))

	for _, origin := range origins {
		if !strings.Contains(origin, "://") {
			log.Warn("CORS allowed origin is missing scheme and will never match (HTTP_CORS_ALLOWED_ORIGINS)", zap.String("origin", origin))
		}
	}
}

// trustedProxies reads HTTP_TRUSTED_PROXIES and logs whose forwarded client
// address is believed
func trustedProxies(log *zap.Logger, list string) api.TrustedProxies {
	tp, invalid := api.ParseTrustedProxies(list)
	for _, entry := range invalid {
		log.Warn("trusted proxy is not an IP address or a CIDR range and is left out (HTTP_TRUSTED_PROXIES)", zap.String("entry", entry))
	}

	if len(tp) == 0 {
		log.Info("forwarded client addresses are not believed: every client address is the connection's own. " +
			"Behind a reverse proxy, set HTTP_TRUSTED_PROXIES to the proxy's address, or every visitor shares the proxy's " +
			"address: the per-address limits then count all visitors as one and the event log records the proxy")
		return nil
	}

	proxies := make([]string, len(tp))
	for i, p := range tp {
		proxies[i] = p.String()
	}

	log.Info("client addresses are read from X-Forwarded-For on requests from trusted proxies (HTTP_TRUSTED_PROXIES)", zap.Strings("proxies", proxies))
	return tp
}

func (s *server) LastError() error {
	return s.err
}

func Test(o *options.Options) error {
	listener, err := net.Listen("tcp", o.HTTPServer.Addr)
	if err != nil {
		return err
	}

	if err = listener.Close(); err != nil {
		return err
	}

	return nil
}

// Activate reconfigures server to use active routes
func (s *server) Activate(mm ...func(chi.Router)) {
	s.demux.Router(active, activeRoutes(s.log, mm, s.opts, s.trusted))

	s.log.Debug("entering active state")
	s.demux.State(active)
}

// Shutdown reconfigures server to use shutdown routes
func (s *server) Shutdown() {
	s.log.Debug("entering shutdown state")
	s.demux.State(shutdown)
}

func (s server) Serve(ctx context.Context) {
	var (
		listener net.Listener
	)

	s.log.Info(
		"starting HTTP server",

		zap.String("path-prefix", s.opts.HTTPServer.BaseUrl),
		zap.String("address", s.opts.HTTPServer.Addr),
	)

	listener, s.err = net.Listen("tcp", s.opts.HTTPServer.Addr)
	if s.err != nil {
		s.log.Error("cannot start server", zap.Error(s.err))
		return
	}

	go func() {
		srv := http.Server{
			Handler: s.demux,

			// use root context as server's base context and as a basis for
			// context for all requests
			// this enables us to send cancellation down to every request
			BaseContext: func(listener net.Listener) context.Context { return ctx },
		}
		s.err = srv.Serve(listener)
	}()
	<-ctx.Done()

	if s.err == nil {
		s.err = ctx.Err()
		if s.err == context.Canceled {
			s.err = nil
		}
	}

	s.log.Info("HTTP server stopped", zap.Error(s.err))
}
