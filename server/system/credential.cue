package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

credential: {
	model: {
		omitGetterSetter: true

		attributes: {
			id:     schema.IdField
			owner_id: { schema.AttributeUserRef, storeIdent: "rel_owner", ident: "ownerID" }
			label: {
				dal: {}
			}
			kind: {
				dal: { type: "Text", length: 128 }
			}
			credentials: {
				goType: "types.CredentialSecret"
				dal: {}
			}
			meta: {
				goType: "rawJson"
				dal: { type: "JSON", defaultEmptyObject: true }
			}

			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			last_used_at: schema.SortableTimestampNilField
			expires_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": { attribute: "id" }
			"owner_kind": {
				attributes: [ "owner_id", "kind" ]
				predicate: "deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			owner_id: {goType: "uint64", ident: "ownerID", storeIdent: "rel_owner"}
			kind: {goType: "string"}
			credentials: {goType: "types.CredentialSecret"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["owner_id", "kind", "credentials"]
		byNilState: ["deleted"]
	}

	features: {
		labels: false
		paging: false
		sorting: false
		checkFn: false
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			functions: [
				{
					// every credential's ID and its value as stored, for the
					// boot re-seal
					expIdent: "SearchCredentialsRaw"
					args: []
					return: [ "types.CredentialRawSet"]
				},
			]
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for credentials by ID

						It returns credentials even if deleted
						"""
				},
			]
		}
	}
}
