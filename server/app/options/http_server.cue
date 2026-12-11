package options

import (
	"github.com/crusttech/human/server/codegen/schema"
)

HTTPServer: schema.#optionsGroup & {
	handle: "http-server"
	title:  "HTTP Server"

	imports: [
		"\"github.com/crusttech/human/server/pkg/rand\"",
	]

	options: {
		domain: {
			defaultValue: "localhost"
			description:  "Domain for the HTTP server."
			env:          "DOMAIN"
		}
		domainWebapp: {
			defaultValue: "localhost"
			description:  "Domain for the HTTP webapp."
			env:          "DOMAIN_WEBAPP"
		}
		addr: {
			defaultValue: ":80"
			description:  "IP and port for the HTTP server."
			env:          "HTTP_ADDR"
		}
		logRequest: {
			type:        "bool"
			description: "Log HTTP requests."
			env:         "HTTP_LOG_REQUEST"
		}
		logResponse: {
			type:        "bool"
			description: "Log HTTP responses."
			env:         "HTTP_LOG_RESPONSE"
		}
		tracing: {
			type: "bool"
			env:  "HTTP_ERROR_TRACING"
		}
		enableHealthcheckRoute: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			env:           "HTTP_ENABLE_HEALTHCHECK_ROUTE"
		}
		enableVersionRoute: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			description:   "Enable `/version` route."
			env:           "HTTP_ENABLE_VERSION_ROUTE"
		}
		enableDebugRoute: {
			type:        "bool"
			description: "Enable `/debug` route."
			env:         "HTTP_ENABLE_DEBUG_ROUTE"
		}
		enableMetrics: {
			type:        "bool"
			description: "Enable (prometheus) metrics."
			env:         "HTTP_METRICS"
		}
		metricsServiceLabel: {
			defaultValue: "human"
			description:  "Name for metrics endpoint."
			env:          "HTTP_METRICS_NAME"
		}
		metricsUsername: {
			defaultValue: "metrics"
			description:  "Username for the metrics endpoint."
			env:          "HTTP_METRICS_USERNAME"
		}
		metricsPassword: {
			defaultGoExpr: "string(rand.Bytes(5))"
			defaultNote:   "5 random alphanumeric characters, drawn again on every start"
			description:   "Password for the metrics endpoint."
			env:           "HTTP_METRICS_PASSWORD"
		}
		enablePanicReporting: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			description:   "Report HTTP panic to Sentry."
			env:           "HTTP_REPORT_PANIC"
		}
		baseUrl: {
			defaultValue: "/"
			description:  "Base URL (prefix) for all routes (<baseUrl>/auth, <baseUrl>/api, ...)"
			env:          "HTTP_BASE_URL"
		}
		apiEnabled: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			env:           "HTTP_API_ENABLED"
		}
		apiBaseUrl: {
			defaultValue: "/"
			description: """
				When webapps are enabled (HTTP_WEBAPP_ENABLED) this is moved to '/api' if not explicitly set otherwise.
				API base URL is internally prefixed with baseUrl
				"""
			env: "HTTP_API_BASE_URL"
		}
		webappEnabled: {
			type: "bool"
			env:  "HTTP_WEBAPP_ENABLED"
		}
		webappBaseUrl: {
			defaultValue: "/"
			description:  "Webapp base URL is internally prefixed with baseUrl"
			env:          "HTTP_WEBAPP_BASE_URL"
		}
		webappBaseDir: {
			defaultValue: "./webapp/public"
			env:          "HTTP_WEBAPP_BASE_DIR"
		}
		sslTerminated: {
			type:          "bool"
			defaultGoExpr: "isSecure()"
			defaultNote:   "true when LETSENCRYPT_HOST is set, false otherwise"
			description: """
				Is SSL termination enabled in ingres, proxy or load balancer that is in front of @Human?
				By default, @Human checks for presence of LETSENCRYPT_HOST environmental variable.
				This DOES NOT enable SSL termination in @Human!
				"""
			env: "HTTP_SSL_TERMINATED"
		}
		trustedProxies: {
			description: """
				Comma separated list of the reverse proxies in front of @Human, as IP addresses or CIDR ranges (10.0.0.0/8, 172.16.0.0/12, ::1).
				A request that comes through one of them has its client address read from the right-most X-Forwarded-For entry that is not itself a listed proxy, so the proxy must add the client's address to that header.
				When empty (default value), no forwarded header is believed and the client address is the connection's own: behind a proxy every visitor then shares the proxy's address, the per-address limits of public applications and chatbot widgets count them all as one, and the event log records the proxy.
				"""
			env: "HTTP_TRUSTED_PROXIES"
		}
		corsAllowedOrigins: {
			defaultValue: "http://*,https://*"
			description: """
				Comma separated list of origins allowed to make cross-origin requests (CORS).
				Each origin can contain one wildcard (https://*.example.com).
				@Human web applications served by this server do not need to be listed.
				When empty, requests from any origin are allowed.
				"""
			env: "HTTP_CORS_ALLOWED_ORIGINS"
		}
		webappFrameAncestors: {
			description: """
				Comma separated list of origins allowed to show the web application and the sign-in pages (/auth) inside a frame of theirs.
				Each origin can contain one wildcard (https://*.example.com).
				A page's own origin is always allowed and does not need to be listed.
				When empty (default value), only a page's own origin can frame it.
				Use * to allow any origin.
				"""
			env: "HTTP_WEBAPP_FRAME_ANCESTORS"
		}

		assets_path: {
			description: """
				@Human will directly serve these assets (static files).
				When empty path is set (default value), embedded files are used.
				"""
		}

		web_console_enabled: {
			type:          "bool"
			defaultGoExpr: "false"
			defaultValue:  "false"
			defaultNote:   "false, and true when ENVIRONMENT names a development environment"
			description:   "Enable web console. When running in dev environment, web console is enabled by default."
		}
		web_console_username: {
			defaultNote:   "admin, and empty in a development environment"
			defaultValue: "admin"
			description:  "Username for the web console endpoint."
		}
		web_console_password: {
			defaultGoExpr: "string(rand.Bytes(32))"
			defaultNote:   "32 random alphanumeric characters drawn on every start, and empty in a development environment"
			description: """
				Password for the web console endpoint. When running in dev environment, password is not required.

				@Human intentionally sets default password to random chars to prevent security incidents.
				"""
		}
	}
}
