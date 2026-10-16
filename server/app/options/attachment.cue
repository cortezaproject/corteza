package options

import (
	"github.com/crusttech/human/server/codegen/schema"
)

attachment: schema.#optionsGroup & {
	handle: "attachment"

	options: {
		avatar_max_file_size: {
			type: "int64"
			defaultGoExpr: "1000000"
			defaultValue:  "1000000"
			description:  "Avatar image maximum upload size, default value is 1MB"
		}
	}
}
