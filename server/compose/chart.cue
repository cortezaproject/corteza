package compose

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_chartDefs: {
	ChartMeta: {name: "ChartMeta", fields: [
		{name: "Description", type: "string", json: "description,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}
	ChartConfig: {name: "ChartConfig", fields: [
				{name: "Reports", goType:   "[]*ChartConfigReport", json:   "reports,omitempty"},
				{name: "ColorScheme", type: "string", json:                 "colorScheme,omitempty"},
				{name: "NoAnimation", type: "bool", json:                   "noAnimation,omitempty"},
				{name: "Toolbox", goType:   "map[string]interface{}", json: "toolbox,omitempty"},
				{name: "Custom", goType:    "*ChartConfigCustom", json:     "custom,omitempty"},
	]}
	ChartConfigCustom: {name: "ChartConfigCustom", fields: [
		{name: "Option", goType: "map[string]interface{}", json: "option,omitempty"},
	]}
	ChartConfigReport: {name: "ChartConfigReport", fields: [
					{name: "ReportID", type:     "uint64", json:                   "reportID,string,omitempty"},
					{name: "Filter", type:       "string", json:                   "filter"},
					{name: "ModuleID", type:     "uint64", json:                   "moduleID,string,omitempty"},
					{name: "Metrics", goType:    "[]map[string]interface{}", json: "metrics,omitempty"},
					{name: "Dimensions", goType: "[]map[string]interface{}", json: "dimensions,omitempty"},
					{name: "YAxis", goType:      "map[string]interface{}", json:   "yAxis,omitempty"},
					{name: "Legend", goType:     "map[string]interface{}", json:   "legend,omitempty"},
					{name: "Tooltip", goType:    "map[string]interface{}", json:   "tooltip,omitempty"},
					{name: "Offset", goType:     "map[string]interface{}", json:   "offset,omitempty"},
	]}
}

chart: {
	features: {
		labelResourceType: "compose:chart"
	}

	types: {
		gen: true

		defs: _chartDefs

		structTypesSkip: ["ChartConfigReport"]

		// hand-written Scan/Value: the config is written as JSON text, as the
		// column is a text one and SQL Server (NVARCHAR) reads bytes as UTF-16
		jsonTypesSkip: ["ChartConfig"]
	}

	parents: [
		{handle: "namespace"},
	]

	model: {
		defaultSetter: true

		ident: "compose_chart"
		attributes: {
			id: schema.IdField & {
				envoy: {
					yaml: {
						identKeyEncode: "chartID"
						identKeyAlias: ["chartid"]
					}
				}
			}
			handle:     schema.HandleField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			namespace_id: {
				ident:      "namespaceID"
				goType:     "uint64"
				storeIdent: "rel_namespace"
				// parent ref carries no omitempty (hand-written json:"namespaceID,string")
				json: {field: "namespaceID", string: true}
				dal: {type: "Ref", refModelResType: "corteza::compose:namespace"}
				envoy: {
					yaml: {
						identKeyAlias: ["namespace", "namespace_id", "ns"]
					}
				}
			}
			name: {
				sortable: true
				dal: {}
			}
			meta: {
				type: _chartDefs.ChartMeta
				ptr:  true
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
				json: {field: "meta", omitEmpty: true}
			}
			config: {
				type: _chartDefs.ChartConfig
				dal: {}
				omitSetter: true
				omitGetter: true
				envoy: {
					yaml: {
						customDecoder: true
						customEncoder: true
					}
				}
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": {attribute: "id"}
			"namespace": {attribute: "namespace_id"}
			"unique_handle": {
				fields: [{attribute: "handle", modifiers: ["LOWERCASE"]}, {attribute: "namespace_id"}]
				predicate: "handle != '' AND deleted_at IS NULL"
			}
		}

		indexes: {
			"primary": {attribute: "id"}
		}
	}

	filter: {
		struct: {
			chart_id: {goType: "[]uint64", ident: "chartID", storeIdent: "id"}
			tenant_id:  schema.TenantFilterField
			project_id: schema.ProjectFilterField
			namespace_id: {goType: "uint64", ident: "namespaceID", storeIdent: "rel_namespace"}
			handle: {goType: "string"}
			name: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["handle", "name"]
		byValue: ["handle", "chart_id", "namespace_id", "project_id"]
		byNilState: ["deleted"]
	}

	envoy: {
		scoped: true
		yaml: {
			supportMappedInput: true
			mappedField:        "Handle"
			identKeyAlias: ["charts", "chrt"]
		}
		store: {
			extendedRefDecoder: true
			// Without this the generated makeChartFilter ignores the scope it is
			// handed and decodes every chart in the store — see
			// compose/envoy/store_decode.go's extendChartFilter.
			extendedFilterBuilder: true
			customMatchup: true
		}
	}

	refs: {
		extended: true
	}

	service: {
		// project-state lock: writes are blocked unless the owning project is a draft
		guard: true

		scoped: true

		undelete: true

		customBodyOps: ["lookup", "search", "create", "update", "delete", "undelete"]

		customFunctions: []

		customAccessOps: ["search", "create"]

		omitCreateProp: true
		updateProp:     "changed"
	}

	rbac: {
		operations: {
			"read": {}
			"update": {}
			"delete": {}
			"export": description: "Export chart"
		}
	}

	locale: {
		extended: true

		keys: {
			reportsYaxisLabel: {
				path: ["yAxis", "label"]
				customHandler: true
			}
			reportsMetricLabel: {
				path: ["metrics", {part: "metricID", var: true}, "label"]
				customHandler: true
			}
			reportsDimensionStepLabel: {
				path: ["dimensions", {part: "dimensionID", var: true}, "meta", "steps", {part: "stepID", var: true}, "label"]
				customHandler: true
			}
		}
	}

	store: {
		ident: "composeChart"

		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for compose chart by ID

						It returns compose chart even if deleted
						"""
				}, {
					fields: ["namespace_id", "handle"]
					nullConstraint: ["deleted_at"]
					description: """
						searches for compose chart by handle (case-insensitive)
						"""
				},
			]
		}
	}
}
