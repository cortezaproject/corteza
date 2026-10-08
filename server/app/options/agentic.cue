package options

import (
	"github.com/crusttech/human/server/codegen/schema"
)

agentic: schema.#optionsGroup & {
	handle: "agentic"
	title:  "Agentic"

	options: {
		mcp_server_name: {
			description:  "MCP server name reported to clients."
			defaultValue: "Human MCP"
		}
		mcp_server_version: {
			description:  "MCP server version reported to clients."
			defaultValue: "v1"
		}
		widget_sessions_per_minute: {
			type:          "int"
			defaultGoExpr: "10"
			defaultValue:  "10"
			description:   "How many chatbot widget sessions one client address may open on one chatbot per minute; a session above it is refused with HTTP 429. 0 sets no limit."
		}
		anthropic_api_version: {
			description:  "Anthropic API version header sent with every request."
			defaultValue: "2023-06-01"
		}
	}
}
