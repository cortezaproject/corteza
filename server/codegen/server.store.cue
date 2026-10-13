package codegen

import (
	"strings"
	"list"
	"github.com/crusttech/human/server/app"
	"github.com/crusttech/human/server/codegen/schema"
)


_StoreResource: {
	res     = "res":     schema.#Resource
	typePkg = "typePkg": string


	pkAttrNames: [string, ...]
	hasPrimaryKey: res.model.indexes.primary != _|_

	if hasPrimaryKey {
		// primary key flag is no longer explicitly set on
		// the attribute but via model.indexes.primary
		pkAttrNames: [
			for f in res.model.indexes.primary.fields { f.attribute }
		]
	}

	result: {
		ident:          res.store.ident
		identPlural:    res.store.identPlural
		expIdent:       res.store.expIdent
		expIdentPlural: res.store.expIdentPlural
		modelIdent:     res.model.ident
		goType:         "\(typePkg).\(res.expIdent)"
		goSetType:      "\(typePkg).\(res.expIdent)Set"
		goFilterType:   "\(typePkg).\(res.filter.expIdent)"


		struct: [ for attr in res.model.attributes if attr.store {
			"ident":      attr.ident
			"expIdent":   attr.expIdent
			"storeIdent": attr.storeIdent
			"name":       attr.name
			"primaryKey": list.Contains(pkAttrNames, attr.name)
			"ignoreCase": attr.ignoreCase
			"goType":     strings.Replace(attr.goType, "types.", "\(typePkg).", 1)

			// A pointer field on a NOT NULL JSON column: database/sql turns a nil
			// pointer into SQL NULL without ever calling Value(), which the column
			// rejects. The store encoder substitutes an empty object instead, which
			// is what defaultEmptyObject already promises for these columns.
			"nilSafeJSON": attr.dal.type == "JSON" && !attr.dal.nullable && strings.HasPrefix(attr.goType, "*")
		}]

		filter: {
			// query fields as defined in struct; a JSON-backed virtual
			// attribute carries its path so the filter searches the value
			// rather than a column that does not exist
			"query": [ for name in res.filter.query {
				res.model.attributes[name]
				if res.model.attributes[name].sortableJSON != _|_ {
					"queryJSON": res.model.attributes[name].sortableJSON.json
				}
			}],

			// filter by nil state as defined in filter
			"byNilState":   [ for name in res.filter.byNilState   {res.filter.struct[name]}]

			// filter by false as defined in filter
			"byFalseState": [ for name in res.filter.byFalseState {res.filter.struct[name]}]

			// filter by value as defined in filter
			// @todo this should be pulled from the struct
			"byValue":      [ for name in res.filter.byValue      {res.filter.struct[name]}]
			"byLabel":      res.features.labels
			"byFlag":       res.features.flags
		}

		auxIdent:  "aux\(expIdent)"
		auxStruct: struct

		features: {
			paging:  res.features.paging
			sorting: res.features.sorting
			checkFn: res.features.checkFn
		}

		api: {
			if res.store.api != _|_ {
				_base: {
					"ident":         res.store.ident
					"expStoreIdent": res.store.expIdentPlural
					"goType":        goType
					"goFilterType":  goFilterType
					"auxIdent":      auxIdent
					"expIdent":      expIdent
				}

				if hasPrimaryKey {
					deleteByPK: {
						"pkAttrNames": pkAttrNames,
						attributes:    [ for attr in pkAttrNames { res.model.attributes[attr] } ]
						_expIdents:    strings.Join([ for attr in pkAttrNames { res.model.attributes[attr].expIdent } ], "")
						"expFnIdent":  "Delete\(res.store.expIdent)By\(_expIdents)"
					}
				}

				lookups: [
					for l in res.store.api.lookups {
						_base

						"expFnIdent": l.expIdent

						if (l.description != _|_) {
							description: "// \(l.expIdent) " + strings.Join(strings.Split(l.description, "\n"), "\n// ")
						}

						// Copy all relevant fields from the struct
						"args": [
							for name in l.fields {
								let attr = res.model.attributes[name]

								"ident":  attr.ident
								"storeIdent":  attr.storeIdent
								"goType": strings.Replace(attr.goType, "types.", "\(typePkg).", 1)
								"ignoreCase": attr.ignoreCase
							},
						]

						"nullConstraint": l.nullConstraint
						"returnType":     "\(goType)"
						"collectionFnIdent": "\(res.store.ident)Collection"
					},
				]

				// all additional store functions we need for this resource
				functions: [
					for f in res.store.api.functions {
						_base

						"expFnIdent": f.expIdent

						if (f.description != _|_) {
							description: "// \(f.expIdent) " + strings.Join(strings.Split(f.description, "\n"), "\n// ")
						}

						"args": [ for a in f.args {
							"ident":  a.ident
							"goType": strings.Replace(a.goType, "types.", "\(typePkg).", 1)
							"spread": a.spread
						}]
						"return": [ for r in f.return {strings.Replace(r, "types.", "\(typePkg).", 1)}]
					},
				]

				sortableFields: {
					_base

					"fnIdent": "sortable\(expIdent)Fields"

					fields: {
						// columns sortable directly (bool sortable, unique, or
						// primary-key)
						for attr in res.model.attributes if attr.sortable || attr.unique || list.Contains(pkAttrNames, attr.name) {
							{
								"\(strings.ToLower(attr.name))":  attr.storeIdent
								"\(strings.ToLower(attr.ident))": attr.storeIdent
							}
						}
						// JSON-sortable virtual attributes — emit a
						// "json:<path>" sentinel value that filter.go decodes
						// at runtime via the dialect's JSON path helper.
						for attr in res.model.attributes if attr.sortableJSON != _|_ {
							{
								"\(strings.ToLower(attr.name))":  "json:\(attr.sortableJSON.json)"
								"\(strings.ToLower(attr.ident))": "json:\(attr.sortableJSON.json)"
							}
						}
						// SQL-computed sortables — an "expr:<key>" sentinel
						// filter.go resolves through the sortableExprs registry.
						for attr in res.model.attributes if attr.sortableExpr != _|_ {
							{
								"\(strings.ToLower(attr.name))":  "expr:\(attr.sortableExpr.expr)"
								"\(strings.ToLower(attr.ident))": "expr:\(attr.sortableExpr.expr)"
							}
						}
					}
				}

				collectCursorValues: {
					_base

					"fnIdent": "collect\(expIdent)CursorValues"

					// set when an attribute sorts by a SQL expression; paging
					// then fills those fields through this hand-written method
					_exprAttrs: [ for attr in res.model.attributes if attr.sortableExpr != _|_ {attr} ]
					if len(_exprAttrs) > 0 {
						"fillFnIdent": "fill\(expIdent)SortValues"
					}

					fields: [ for attr in res.model.attributes if attr.sortable || attr.unique || list.Contains(pkAttrNames, attr.name) || attr.sortableJSON != _|_ || attr.sortableExpr != _|_ {
						attr
						"primaryKey": list.Contains(pkAttrNames, attr.name)
						if attr.sortableJSON != _|_ {
							"jsonAccessor": attr.sortableJSON.accessor
							"jsonRoot":     attr.sortableJSON.rootField
							"jsonNullable": attr.sortableJSON.nullable
						}
					} ]

					primaryKeys: [ for attr in res.model.attributes if list.Contains(pkAttrNames, attr.name) {attr} ]
				}

				checkConstraints: {
					_base

					"fnIdent": "check\(expIdent)Constraints"

					checks: [
						for lookup in res.store.api.lookups if lookup.constraintCheck {
							lookupFnIdent: lookup.expIdent
							fields: [ for name in lookup.fields {res.model.attributes[name]}]
							nullConstraint: [
								for f in res.model.attributes if list.Contains(lookup.nullConstraint, f.name) {
									"expIdent": f.expIdent
								},
							]
						},
					]
				}
			}
		}
	}
}

// Codegen template payload, reused for multiple outputs
_payload: {
	package: string | *"store"

	imports: {
		// per-component type imports
		for cmp in app.human.components for res in cmp.resources if res.store != _|_ {
			"github.com/crusttech/human/server/\(cmp.ident)/types": "\(cmp.ident)Type"
		}

		for res in app.human.resources if res.store != _|_ {
			"\(res.package.import)": "\(res.package.ident)Type"
		}

		for cmp in app.human.components for res in cmp.resources for i in res.imports {
			"\(i.import)": ""
		}
	}

	types: {
		// for each resource in every store with store and actions defined
		for cmp in app.human.components for res in cmp.resources if res.store != _|_ {
			// use _Store resource as a function (https://cuetorials.com/patterns/functions/)
			// and pass res(ource) and type-package string in as "arguments"
			"\(res.store.ident)": { _StoreResource & { "res": res, "typePkg": "\(cmp.ident)Type" } }.result
		},

		for res in app.human.resources if res.store != _|_ {
			"\(res.store.ident)": { _StoreResource & { "res": res, "typePkg": "\(res.package.ident)Type" } }.result
		}
	}
}

[...schema.#codegen] &
[
	{
		"bulk": [
			{
				"template": "gocode/store/interfaces.go.tpl"
				"output":   "store/interfaces.gen.go"
			}, {
				"template": "gocode/store/rdbms/rdbms.go.tpl"
				"output":   "store/adapters/rdbms/rdbms.gen.go"
			}, {
				"template": "gocode/store/rdbms/aux_types.go.tpl"
				"output":   "store/adapters/rdbms/aux_types.gen.go"
			}, {
				"template": "gocode/store/rdbms/queries.go.tpl"
				"output":   "store/adapters/rdbms/queries.gen.go"
			}, {
				"template": "gocode/store/rdbms/filters.go.tpl"
				"output":   "store/adapters/rdbms/filters.gen.go"
			}, {
				"template": "gocode/store/tests/all.go.tpl"
				"output":   "store/tests/all_test.go"
			},
		]

		"payload":  { _payload }
	},
]
