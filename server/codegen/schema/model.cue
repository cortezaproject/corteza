package schema

import (
	"list"
	"strings"
)

#Model: {
	ident: string
	attributes: {
		[name=_]: { "name": name }
	} & {
		[string]: #ModelAttribute
	}

	omitGetterSetter: bool | *false
	defaultGetter: bool | *false
	defaultSetter: bool | *false

	indexes: ({
		[name=_]: { "name": name, "modelIdent": ident } & #ModelIndex
	} & {
		[string]: #ModelIndex
	}) | *({})
}


// logic in struct fields is a bit different
#ModelAttribute: {
	name:   #ident
	_words: strings.Replace(strings.Replace(name, "_", " ", -1), ".", " ", -1)

	_ident: strings.ToCamel(strings.Replace(strings.ToTitle(_words), " ", "", -1))

	// type references a registry entry (#StructType/#EnumType) authored under
	// <resource>.types.defs. When set, goType is derived as `types.<Name>` (with
	// ptr/slice prefixes) so store/dal/rbac/getter gen — all of which walk goType —
	// stay unchanged, while enabling type-decl gen + reference existence enforcement.
	type?:  {name: #expIdent, ...}
	ptr:    bool | *false
	slice:  bool | *false

	// goType default derives from `type` when set. MUST stay a single default
	// expression (not a conditional `if type != _|_ { goType: ... }` field add) —
	// a conditional re-add trips CUE's "field goType was already used" error the
	// moment any consumer (store/dal/rbac/getter gen, snapshots) reads goType.
	_defaultGoType: [
		if type != _|_ {[ if ptr {"*"}, "" ][0] + [ if slice {"[]"}, "" ][0] + "types." + type.name},
		"string",
	][0]

	// Golang type (built-in or other)
	goType: string | *_defaultGoType

	goCastFnc: string | *strings.ToTitle(goType)

	if goType == "*time.Time" {
		goCastFnc: "TimePtr"
	}
	if goType == "time.Time" {
		goCastFnc: "Time"
	}
	if goType == "map[string]any" {
		goCastFnc: "Meta"
	}

	// lowercase (unexported, golang) identifier
	ident: #ident | *_ident

	// uppercase (exported, golang) identifier
	expIdent: #expIdent | *strings.ToTitle(ident)

	// store identifier
	// @todo this should be moved to dal.ident
	storeIdent: #ident | *name

	// enable or disable store for this attribute
	// @todo we should use dal prop for this, and extend it to support bool "false"
	//       so that it can be disabled
	store: bool | *true

	unique:     bool | *false
	sortable:   bool | *false
	// sortableJSON declares a virtual sortable extracted from a JSON column.
	// When set, the codegen emits the attribute into sortableXxxFields() with
	// a "json:<path>" sentinel value that filter.go decodes at runtime via
	// the dialect's JSON path helper.
	sortableJSON?: #JSONSortable
	// sortableExpr declares a sortable computed in SQL instead of stored. The
	// codegen emits an "expr:<key>" sentinel that filter.go resolves through
	// the rdbms sortableExprs registry; paging fills the struct field with the
	// hand-written fill<Resource>SortValues before it collects cursor values.
	sortableExpr?: #ExprSortable
	descending: bool | *false
	ignoreCase: bool | *false

	// currently disabled since not used by anything
	// it adds more than 4x overhead to the time it takes to generate the store code!
	// #ModelAttributeJsonTag

	dal?: #ModelAttributeDal

	envoy: {
		$attrIdent: ident
	} & #attributeEnvoy

	// specifies all of the identifiers this attribute may define when using getters/setters
	identAlias: [...string] | *[ident, expIdent]

	// enable or disable GetValue and SetValue for this attribute
	omitSetter: bool | *false
	omitGetter: bool | *false

	// json overrides the generated struct field's JSON tag (consumed only by the
	// types template; kept as a plain optional value so it adds no cost to the
	// store/dal/rbac codegen that also walks #ModelAttribute).
	//   "foo"                       -> json:"foo"
	//   true                        -> json:"<name>"
	//   {field, omitEmpty, string}  -> json:"<field>[,omitempty][,string]"
	// When absent, the types loader derives the tag by convention.
	json?: string | bool | {field?: string, omitEmpty?: bool, "string"?: bool}
}

_instanceAttributes: ["tenantID", "projectID", "createdAt", "createdByAgent", "updatedAt", "deletedAt"]
_auditUserAttributes: ["createdBy", "updatedBy", "deletedBy", "ownedBy"]

#attributeEnvoy: {
	$attrIdent: string

	// controls if this attribute can be used as an identifier
	identifier: bool | *false

	// YAML decode/encode configs
	yaml: {
		identKeyLabel: string | *strings.ToLower($attrIdent)
		identKeyAlias: [...string] | *[]
		// identKeys defines what identifiers this attribute supports when
		// decoding yaml documents
		identKeys: ([identKeyLabel]+identKeyAlias)

		customDecoder: bool | *false
		customEncoder: bool | *false

		identKeyEncode: string | *$attrIdent

		// what the instance owns (its tenant, project and audit trail) is not
		// exported
		omitEncoder: bool | *list.Contains(_instanceAttributes, $attrIdent)
		// bundleOnly writes a reference only when the export carries what it
		// points to: who created, changed or owns a resource is kept with the
		// users it names, and left behind without them
		bundleOnly: bool | *list.Contains(_auditUserAttributes, $attrIdent)
	}

	// store decode/encode configs
	store: {
		// defines a custom field identifier when constructing
		// resource filters and assigning reference constraints
		filterRefField: string | *""

		omitRefFilter: bool | *false
	}
}

#JSONSortable: {
	// dotted path inside the JSON column, e.g. "meta.name" or "meta.short"
	json: string
	// Go field accessor on the resource struct, e.g. "Meta.Name"
	accessor: string
	// top-level Go field name to nil-check before dereferencing the accessor
	// (e.g. "Meta"). Defaults to the first segment of accessor.
	rootField: string | *strings.Split(accessor, ".")[0]
	// nullable indicates the rootField is a pointer that may be nil and needs
	// a nil-check before dereferencing. Set to false for value types where
	// `if x == nil` would be a Go compile error. Defaults to true.
	nullable: bool | *true
}

#ExprSortable: {
	// key of the SQL expression in the rdbms sortableExprs registry
	expr: string
}

#ModelAttributeDal: {
	type: #ModelAttributeDalType | *"Text"

	fqType: "dal.Type\(type)"

	nullable: bool | *false


	if type == "ID" {
		generatedByStore: bool | *false
		default?: 0
	}

	if type == "Ref" {
		refModelResType: #FQRT
		attribute: #handle | *"id"
		default?: 0
	}

	if type == "Timestamp" {
		timezone: bool | *false
		precision: number | *(-1)
		defaultCurrentTimestamp?: true
	}

	if type == "Time" {
		timezone: bool | *false
		precision: number | *(-1)
		defaultCurrentTimestamp?: true
	}

	if type == "Date" {
		defaultCurrentTimestamp?: true
	}

	if type == "Number" {
		precision: number | *(-1)
		scale: number | *(-1)
		default?: number
		meta?: { [string]: _ }
	}

	if type == "Text" {
		length: number | *0
		default?: string
	}

	if type == "Boolean" {
		default?: bool
	}

	if type == "Enum" {
		values: []
		default?: string
	}

	if type == "Geometry" {}

	if type == "JSON" {
		default?: string | bytes
		defaultEmptyObject?: true
	}

	if type == "Blob" {
		default?: bytes
	}

	if type == "UUID" {}
}

#ModelAttributeDalType:
	"ID" | "Ref" |
	"Timestamp" | "Time" | "Date" |
	"Number" |
	"Text" |
	"Boolean" |
	"Enum" |
	"Geometry" |
	"JSON" |
	"Blob" |
	"UUID"


IdField: {
	// Expecting ID field to always have name ID
	name:       "id"
	expIdent:   "ID"
	unique:     true

	// @todo someday we'll replace this with the "ID" type
	goType: "uint64"
	dal: { type: "ID" }

	envoy: #attributeEnvoy & {
		identifier: true
	}
}
HandleField: {
	// Expecting ID field to always have name handle
	name:   "handle"
	unique: true
	ignoreCase: true

	goType: "string"
	dal: { type: "Text", length: 64 }

	envoy: #attributeEnvoy & {
		identifier: true
	}
}

AttributeUserRef: {
	goType: "uint64"
	dal: { type: "Ref", refModelResType: "corteza::system:user", default: 0 }
	envoy: {
		store: {
			omitRefFilter: true
		}
	}
}

AttributeAgentRef: {
	goType: "uint64"
	dal: { type: "Ref", refModelResType: "corteza::system:agent", default: 0 }
	envoy: {
		store: {
			omitRefFilter: true
		}
	}
}

// TenantRefField denormalises the owning tenant onto a resource.
// Paired with features.tenantScoped, the store guard appends
// `rel_tenant = <ctx tenant>` to every query/lookup.
TenantRefField: {
	ident: "tenantID"
	expIdent: "TenantID"
	goType: "uint64"
	storeIdent: "rel_tenant"
	dal: { type: "ID", default: 0 }
}

// ProjectRefField denormalises the owning project onto a resource.
ProjectRefField: {
	ident: "projectID"
	expIdent: "ProjectID"
	goType: "uint64"
	storeIdent: "rel_project"
	dal: { type: "ID", default: 0 }
}

// TenantFilterField / ProjectFilterField are the filter.struct counterparts of
// the *RefField model attributes, so scoped resources reference the tenancy
// filter fields the same way they reference the columns.
TenantFilterField: { goType: "uint64", ident: "tenantID", storeIdent: "rel_tenant" }
ProjectFilterField: { goType: "uint64", ident: "projectID", storeIdent: "rel_project" }

SortableTimestampField: {
	sortable: true
	goType: "time.Time"
	dal: { type: "Timestamp", timezone: true, nullable: false }
}

SortableTimestampNowField: {
	sortable: true
	goType: "time.Time"
	dal: { type: "Timestamp", timezone: true, nullable: false, defaultCurrentTimestamp: true }
}

SortableTimestampNilField: {
	sortable: true
	goType: "*time.Time"
	dal: { type: "Timestamp", timezone: true, nullable: true }
}

#ModelAttributeJsonTag: {
	name: string

	_specs: {field: string | *name, omitEmpty: bool | *false, "string": bool | *false}

	json:     string | _specs | bool | *false
	jsonTag?: string

	// just wrap whatever we got in json
	if (json & string) != _|_ {
		jsonTag: "json:\"\(json)\""
	}

	// json enable,d wrap with ident as a JSON prop name
	if (json & bool) != _|_ && json {
		// generic json tag
		jsonTag: "json:\"\(name)\""
	}

	// full-specs
	if (json & bool) == _|_ && (json & _specs) != _|_ {
		_omitEmpty: string | *""
		if json.omitEmpty {
			_omitEmpty: ",omitempty"
		}
		_string: string | *""
		if json.string {
			_string: ",string"
		}

		jsonTag: "json:\"\(json.field)\(_omitEmpty)\(_string)\""
	}
}

#ModelIndex: close({
	name:   #ident
	modelIdent: #ident
	_attributes: { [_]: #ModelAttribute }
	_words: strings.Replace(strings.Replace(name, "_", " ", -1), ".", " ", -1)

	_ident: strings.ToCamel(strings.Replace(strings.ToTitle(_words), " ", "", -1))

	// lowercase (unexported, golang) identifier
	ident: #ident | *"\(modelIdent)_\(_ident)"

	primary: bool | *(strings.ToLower(name) == "primary")
	unique: bool  | *(strings.Contains(name, "unique") || primary)

	type: "BTREE" | *"BTREE"

 	// index predicate,
 	// condition that must be met for the index to be used
	predicate?: string

	attribute?: string
	attributes?: [string, ...]
	fields: [#ModelIndexField, ...]

	if attribute != _|_ {
		attributes: [string, ...] & [attribute]
	}

	if fields != _|_ && attributes != _|_ {
		fields: [
			for a in attributes {
				{"attribute": a} & #ModelIndexField
			}
		]
	}
})

#IndexFieldModifier: "LOWERCASE"

#ModelIndexField: close({
  attribute: string
	modifiers?: [#IndexFieldModifier, ...]
	length?: number
	sort?: "DESC" | "ASC"
	nulls?: "FIRST" | "LAST"
})
