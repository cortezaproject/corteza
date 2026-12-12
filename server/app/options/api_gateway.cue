package options

import (
	"github.com/crusttech/human/server/codegen/schema"
)

apigw: schema.#optionsGroup & {
	handle: "apigw"

	imports: [
		"\"time\"",
	]

	options: {
		enabled: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			description:   "Enable API Gateway"
		}
		debug: {
			type:        "bool"
			description: "Enable API Gateway debugging info"
		}
		log_enabled: {
			type:        "bool"
			description: "Enable extra logging"
		}
		profiler_enabled: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			description:   "Enable profiler. Copied into the Integration gateway settings on first start and whenever its value changes."
		}
		profiler_global: {
			type:          "bool"
			defaultGoExpr: "false"
			defaultValue:  "false"
			description:   "Profiler enabled for all routes. Copied into the Integration gateway settings on first start and whenever its value changes."
		}
		log_request_body: {
			type:        "bool"
			description: "Enable incoming request body output in logs"
		}
		proxy_enable_debug_log: {
			type:        "bool"
			description: "Enable full debug log on requests / responses - warning, includes sensitive data"
		}
		proxy_follow_redirects: {
			type:          "bool"
			defaultGoExpr: "true"
			defaultValue:  "true"
			description:   "Follow redirects on proxy requests. Copied into the Integration gateway settings on first start and whenever its value changes."
		}
		proxy_outbound_timeout: {
			type:          "time.Duration"
			description:   "Outbound request timeout"
			defaultGoExpr: "time.Second * 30"
			defaultValue:  "30s"
		}
	}
	title: "API Gateway"
}
