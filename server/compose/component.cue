package compose

import (
	"github.com/crusttech/human/server/codegen/schema"
)

component: schema.#component & {
	handle: "compose"

	resources: {
		"attachment":          attachment
		"chart":               chart
		"module":              module
		"module-field":        moduleField
		"namespace":           namespace
		"page":                page
		"page-layout":         pageLayout
		"record":              record
		"record-revision":     record_revision
	}

	types: {
		"icon":           { noIdField: true }
		"record-value":   { noIdField: true }
		"de-dup-rule":    { noIdField: true }
	}

	rbac: operations: {
		"settings.read": description:                "Read settings"
		"settings.manage": description:              "Manage settings"
		"namespace.create": description:             "Create namespace"
		"namespaces.search": description:            "List, search or filter namespaces"
		"namespaces.import": description: "Import namespaces"
		"resource-translations.manage": description: "List, search, create, or update resource translations"
		"email-notifications.send": description:     "Send email notifications"
	}
}

