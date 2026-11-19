package model

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/system/types"
)

var Agent = &dal.Model{
	Ident:        "agents",
	ResourceType: types.AgentResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Revision",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "revision"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Behavior",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "behavior"},
		},

		&dal.Attribute{
			Ident: "Execution",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "execution"},
		},

		&dal.Attribute{
			Ident: "Access",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "access"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "agents_uniqueHandlePerProject",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var AiConversation = &dal.Model{
	Ident:        "ai_conversations",
	ResourceType: types.AiConversationResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "AgentID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:agent",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_agent"},
		},

		&dal.Attribute{
			Ident: "Messages",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "messages"},
		},

		&dal.Attribute{
			Ident: "SystemPrompt",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "system_prompt"},
		},

		&dal.Attribute{
			Ident: "Title",
			Type:  &dal.TypeText{Length: 200},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "TokenCount",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "token_count"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "ai_conversations_idxAgent",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "AgentID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ApigwFilter = &dal.Model{
	Ident:        "apigw_filters",
	ResourceType: types.ApigwFilterResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Route", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:apigw-route",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_route"},
		},

		&dal.Attribute{
			Ident: "Weight", Sortable: true,
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "weight"},
		},

		&dal.Attribute{
			Ident: "Kind", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Ref",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "ref"},
		},

		&dal.Attribute{
			Ident: "Enabled", Sortable: true,
			Type:  &dal.TypeBoolean{},
			Store: &dal.CodecAlias{Ident: "enabled"},
		},

		&dal.Attribute{
			Ident: "Params",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "params"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ApigwRoute = &dal.Model{
	Ident:        "apigw_routes",
	ResourceType: types.ApigwRouteResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Endpoint", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "endpoint"},
		},

		&dal.Attribute{
			Ident: "Method", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "method"},
		},

		&dal.Attribute{
			Ident: "Enabled", Sortable: true,
			Type:  &dal.TypeBoolean{},
			Store: &dal.CodecAlias{Ident: "enabled"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Group", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:apigw-group",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_group"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var Application = &dal.Model{
	Ident:        "applications",
	ResourceType: types.ApplicationResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Enabled", Sortable: true,
			Type: &dal.TypeBoolean{HasDefault: true,
				DefaultValue: true,
			},
			Store: &dal.CodecAlias{Ident: "enabled"},
		},

		&dal.Attribute{
			Ident: "Weight", Sortable: true,
			Type: &dal.TypeNumber{HasDefault: true,
				DefaultValue: 0,
				Precision:    -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"},
			},
			Store: &dal.CodecAlias{Ident: "weight"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Unify",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "unify"},
		},

		&dal.Attribute{
			Ident: "Source",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "source"},
		},

		&dal.Attribute{
			Ident: "SourceMeta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "source_meta"},
		},

		&dal.Attribute{
			Ident: "Public",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "public"},
		},

		&dal.Attribute{
			Ident: "PublicKey",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "public_key"},
		},

		&dal.Attribute{
			Ident: "OwnerID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "applications_uniquePublicKey",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "public_key != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "PublicKey",
				},
			},
		},
	},
}

var Attachment = &dal.Model{
	Ident:        "attachments",
	ResourceType: types.AttachmentResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "OwnerID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Kind", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Url",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "url"},
		},

		&dal.Attribute{
			Ident: "PreviewUrl",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "preview_url"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var AuthClient = &dal.Model{
	Ident:        "auth_clients",
	ResourceType: types.AuthClientResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Secret",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "secret"},
		},

		&dal.Attribute{
			Ident: "Scope",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "scope"},
		},

		&dal.Attribute{
			Ident: "ValidGrant",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "valid_grant"},
		},

		&dal.Attribute{
			Ident: "RedirectURI",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "redirect_uri"},
		},

		&dal.Attribute{
			Ident: "Enabled", Sortable: true,
			Type: &dal.TypeBoolean{HasDefault: true,
				DefaultValue: false,
			},
			Store: &dal.CodecAlias{Ident: "enabled"},
		},

		&dal.Attribute{
			Ident: "Trusted", Sortable: true,
			Type: &dal.TypeBoolean{HasDefault: true,
				DefaultValue: false,
			},
			Store: &dal.CodecAlias{Ident: "trusted"},
		},

		&dal.Attribute{
			Ident: "ValidFrom", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "valid_from"},
		},

		&dal.Attribute{
			Ident: "ExpiresAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "expires_at"},
		},

		&dal.Attribute{
			Ident: "Security",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "security"},
		},

		&dal.Attribute{
			Ident: "OwnedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "owned_by"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var AuthConfirmedClient = &dal.Model{
	Ident:        "auth_confirmed_clients",
	ResourceType: types.AuthConfirmedClientResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "UserID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "ClientID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:auth-client",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_client"},
		},

		&dal.Attribute{
			Ident: "ConfirmedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "confirmed_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "UserID",
				},

				{
					AttributeIdent: "ClientID",
				},
			},
		},
	},
}

var AuthOa2token = &dal.Model{
	Ident:        "auth_oa2tokens",
	ResourceType: types.AuthOa2tokenResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Code",
			Type:  &dal.TypeText{Length: 48},
			Store: &dal.CodecAlias{Ident: "code"},
		},

		&dal.Attribute{
			Ident: "Access",
			Type:  &dal.TypeText{Length: 2048},
			Store: &dal.CodecAlias{Ident: "access"},
		},

		&dal.Attribute{
			Ident: "Refresh",
			Type:  &dal.TypeText{Length: 48},
			Store: &dal.CodecAlias{Ident: "refresh"},
		},

		&dal.Attribute{
			Ident: "Data",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "data"},
		},

		&dal.Attribute{
			Ident: "RemoteAddr",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "remote_addr"},
		},

		&dal.Attribute{
			Ident: "UserAgent",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "user_agent"},
		},

		&dal.Attribute{
			Ident: "ClientID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:auth-client",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_client"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "ExpiresAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "expires_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "auth_oa2tokens_clientId",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ClientID",
				},
			},
		},

		&dal.Index{
			Ident: "auth_oa2tokens_code",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Code",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "auth_oa2tokens_refresh",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Refresh",
				},
			},
		},
	},
}

var AuthSession = &dal.Model{
	Ident:        "auth_sessions",
	ResourceType: types.AuthSessionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Data",
			Type:  &dal.TypeBlob{},
			Store: &dal.CodecAlias{Ident: "data"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "RemoteAddr",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "remote_addr"},
		},

		&dal.Attribute{
			Ident: "UserAgent",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "user_agent"},
		},

		&dal.Attribute{
			Ident: "ExpiresAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "expires_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "auth_sessions_expiresAt",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ExpiresAt",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ChatMember = &dal.Model{
	Ident:        "chat_members",
	ResourceType: types.ChatMemberResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "RoomID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_room"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "Role",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "role"},
		},

		&dal.Attribute{
			Ident: "LastReadSeq",
			Type: &dal.TypeNumber{HasDefault: true,
				DefaultValue: 0,
				Precision:    -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"},
			},
			Store: &dal.CodecAlias{Ident: "last_read_seq"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RoomID",
				},

				{
					AttributeIdent: "UserID",
				},
			},
		},

		&dal.Index{
			Ident: "chat_members_user",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "UserID",
				},
			},
		},
	},
}

var ChatMessage = &dal.Model{
	Ident:        "chat_messages",
	ResourceType: types.ChatMessageResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "RoomID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_room"},
		},

		&dal.Attribute{
			Ident: "Seq", Sortable: true,
			Type: &dal.TypeNumber{HasDefault: true,
				DefaultValue: 0,
				Precision:    -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"},
			},
			Store: &dal.CodecAlias{Ident: "seq"},
		},

		&dal.Attribute{
			Ident: "Body",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "body"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "chat_messages_room",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RoomID",
				},

				{
					AttributeIdent: "Seq",
				},
			},
		},
	},
}

var ChatReaction = &dal.Model{
	Ident:        "chat_reactions",
	ResourceType: types.ChatReactionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "MessageID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_message"},
		},

		&dal.Attribute{
			Ident: "RoomID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_room"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "Emoji",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "emoji"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "chat_reactions_message",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "MessageID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "MessageID",
				},

				{
					AttributeIdent: "UserID",
				},

				{
					AttributeIdent: "Emoji",
				},
			},
		},
	},
}

var ChatRoom = &dal.Model{
	Ident:        "chat_rooms",
	ResourceType: types.ChatRoomResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 200},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "DirectKey",
			Type:  &dal.TypeText{Length: 200},
			Store: &dal.CodecAlias{Ident: "direct_key"},
		},

		&dal.Attribute{
			Ident: "LastSeq",
			Type: &dal.TypeNumber{HasDefault: true,
				DefaultValue: 0,
				Precision:    -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"},
			},
			Store: &dal.CodecAlias{Ident: "last_seq"},
		},

		&dal.Attribute{
			Ident: "LastMessageID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_last_message"},
		},

		&dal.Attribute{
			Ident: "LastMessageAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "last_message_at"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "chat_rooms_directKey",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "DirectKey",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var Chatbot = &dal.Model{
	Ident:        "chatbots",
	ResourceType: types.ChatbotResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Description",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "description"},
		},

		&dal.Attribute{
			Ident: "Icon",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "icon"},
		},

		&dal.Attribute{
			Ident: "Color",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "color"},
		},

		&dal.Attribute{
			Ident: "Enabled",
			Type:  &dal.TypeBoolean{},
			Store: &dal.CodecAlias{Ident: "enabled"},
		},

		&dal.Attribute{
			Ident: "WidgetKey",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "widget_key"},
		},

		&dal.Attribute{
			Ident: "AllowedOrigins",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "allowed_origins"},
		},

		&dal.Attribute{
			Ident: "SessionTTL",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "session_ttl"},
		},

		&dal.Attribute{
			Ident: "Handoff",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "handoff"},
		},

		&dal.Attribute{
			Ident: "Styling",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "styling"},
		},

		&dal.Attribute{
			Ident: "Scenarios",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "scenarios"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "chatbots_uniqueHandlePerProject",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},

		&dal.Index{
			Ident:     "chatbots_uniqueWidgetKey",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "widget_key != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "WidgetKey",
				},
			},
		},
	},
}

var ChatbotSession = &dal.Model{
	Ident:        "chatbot_sessions",
	ResourceType: types.ChatbotSessionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "ChatbotID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:chatbot",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_chatbot"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "CurrentStep",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "current_step"},
		},

		&dal.Attribute{
			Ident: "State",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "state"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "chatbot_sessions_idxChatbot",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ChatbotID",
				},
			},
		},

		&dal.Index{
			Ident: "chatbot_sessions_idxStatus",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Status",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ChatbotSessionHandoff = &dal.Model{
	Ident:        "chatbot_session_handoffs",
	ResourceType: types.ChatbotSessionHandoffResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "SessionID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:chatbot-session",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_session"},
		},

		&dal.Attribute{
			Ident: "StepID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:chatbot-session-step",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_step"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "InitiatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Precision: -1},
			Store: &dal.CodecAlias{Ident: "initiated_at"},
		},

		&dal.Attribute{
			Ident: "ClosedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "closed_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "chatbot_session_handoffs_idxSession",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "SessionID",
				},
			},
		},

		&dal.Index{
			Ident: "chatbot_session_handoffs_idxStatus",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Status",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ChatbotSessionStep = &dal.Model{
	Ident:        "chatbot_session_steps",
	ResourceType: types.ChatbotSessionStepResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "SessionID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:chatbot-session",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_session"},
		},

		&dal.Attribute{
			Ident: "ScenarioIndex",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "scenario_index"},
		},

		&dal.Attribute{
			Ident: "ConversationID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:ai-conversation",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_conversation"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "chatbot_session_steps_idxConversation",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ConversationID",
				},
			},
		},

		&dal.Index{
			Ident: "chatbot_session_steps_idxSession",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "SessionID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ConfiguredConnection = &dal.Model{
	Ident:        "configured_connections",
	ResourceType: types.ConfiguredConnectionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "ConnectionID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:connection",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_connection"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Connection",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "connection"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var Connection = &dal.Model{
	Ident:        "connections",
	ResourceType: types.ConnectionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Revision", Sortable: true,
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "revision"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Source", Sortable: true,
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "source"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Service",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "service"},
		},

		&dal.Attribute{
			Ident: "Resources",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "resources"},
		},

		&dal.Attribute{
			Ident: "Operations",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "operations"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var Credential = &dal.Model{
	Ident:        "credentials",
	ResourceType: types.CredentialResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "OwnerID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Label",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "label"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Credentials",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "credentials"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "LastUsedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "last_used_at"},
		},

		&dal.Attribute{
			Ident: "ExpiresAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "expires_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "credentials_ownerKind",
			Type:  "BTREE",

			Predicate: "deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "OwnerID",
				},

				{
					AttributeIdent: "Kind",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var DalConnection = &dal.Model{
	Ident:        "dal_connections",
	ResourceType: types.DalConnectionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Type", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "type"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var DalSchemaAlteration = &dal.Model{
	Ident:        "dal_schema_alterations",
	ResourceType: types.DalSchemaAlterationResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "BatchID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "batch_id"},
		},

		&dal.Attribute{
			Ident: "DependsOn",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:dal-schema-alteration",
				},
			},
			Store: &dal.CodecAlias{Ident: "depends_on"},
		},

		&dal.Attribute{
			Ident: "Resource",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "resource"},
		},

		&dal.Attribute{
			Ident: "ResourceType",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "resource_type"},
		},

		&dal.Attribute{
			Ident: "ConnectionID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:dal-connection",
				},
			},
			Store: &dal.CodecAlias{Ident: "connection_id"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Params",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "params"},
		},

		&dal.Attribute{
			Ident: "Error",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "error"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CompletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "completed_at"},
		},

		&dal.Attribute{
			Ident: "DismissedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "dismissed_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},

		&dal.Attribute{
			Ident: "CompletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "completed_by"},
		},

		&dal.Attribute{
			Ident: "DismissedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "dismissed_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:  "dal_schema_alterations_uniqueAlteration",
			Type:   "BTREE",
			Unique: true,

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},

				{
					AttributeIdent: "BatchID",
				},
			},
		},
	},
}

var DmlConnection = &dal.Model{
	Ident:        "dml_connections",
	ResourceType: types.DmlConnectionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Label",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "label"},
		},

		&dal.Attribute{
			Ident: "Params",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "params"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "dml_connections_uniqueHandle",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Handle",
				},
			},
		},
	},
}

var DmlImportRun = &dal.Model{
	Ident:        "dml_import_runs",
	ResourceType: types.DmlImportRunResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "ConnectionID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:dal-connection",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_connection"},
		},

		&dal.Attribute{
			Ident: "MappingID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:dml-mapping",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_mapping"},
		},

		&dal.Attribute{
			Ident: "Method",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "method"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Processed",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "bigint"}},
			Store: &dal.CodecAlias{Ident: "processed"},
		},

		&dal.Attribute{
			Ident: "Failed",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "bigint"}},
			Store: &dal.CodecAlias{Ident: "failed"},
		},

		&dal.Attribute{
			Ident: "Error",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "error"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "dml_import_runs_idxMapping",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "MappingID",
				},
			},
		},

		&dal.Index{
			Ident: "dml_import_runs_idxStatus",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Status",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var DmlMapping = &dal.Model{
	Ident:        "dml_mappings",
	ResourceType: types.DmlMappingResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "ConnectionID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:dml-connection",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_connection"},
		},

		&dal.Attribute{
			Ident: "NamespaceHandle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "namespace_handle"},
		},

		&dal.Attribute{
			Ident: "SourceIdent", Sortable: true,
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "source_ident"},
		},

		&dal.Attribute{
			Ident: "ModuleHandle", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "module_handle"},
		},

		&dal.Attribute{
			Ident: "ModuleName",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "module_name"},
		},

		&dal.Attribute{
			Ident: "Skip",
			Type: &dal.TypeBoolean{HasDefault: true,
				DefaultValue: false,
			},
			Store: &dal.CodecAlias{Ident: "skip"},
		},

		&dal.Attribute{
			Ident: "Identifier",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "identifier"},
		},

		&dal.Attribute{
			Ident: "Columns",
			Type:  &dal.TypeJSON{},
			Store: &dal.CodecAlias{Ident: "columns"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "dml_mappings_idxConnection",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ConnectionID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "dml_mappings_uniqueSourcePerConnection",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ConnectionID",
				},

				{
					AttributeIdent: "SourceIdent",
				},
			},
		},
	},
}

var KnowledgeBase = &dal.Model{
	Ident:        "knowledge_bases",
	ResourceType: types.KnowledgeBaseResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Title",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "Description",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "description"},
		},

		&dal.Attribute{
			Ident: "Context",
			Type:  &dal.TypeJSON{Nullable: true},
			Store: &dal.CodecAlias{Ident: "context"},
		},

		&dal.Attribute{
			Ident: "AutoRetrieve",
			Type:  &dal.TypeBoolean{},
			Store: &dal.CodecAlias{Ident: "auto_retrieve"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "knowledge_bases_uniqueHandlePerProject",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var KnowledgePassage = &dal.Model{
	Ident:        "knowledge_passages",
	ResourceType: types.KnowledgePassageResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "KnowledgeBaseID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:knowledge-base",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_knowledge_base"},
		},

		&dal.Attribute{
			Ident: "SourceID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:knowledge-source",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_source"},
		},

		&dal.Attribute{
			Ident: "Ordinal",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "ordinal"},
		},

		&dal.Attribute{
			Ident: "Ref",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "ref"},
		},

		&dal.Attribute{
			Ident: "Heading",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "heading"},
		},

		&dal.Attribute{
			Ident: "Text",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "text"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "knowledge_passages_knowledgeBase",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "KnowledgeBaseID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "knowledge_passages_source",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "SourceID",
				},

				{
					AttributeIdent: "Ordinal",
				},
			},
		},
	},
}

var KnowledgeSource = &dal.Model{
	Ident:        "knowledge_sources",
	ResourceType: types.KnowledgeSourceResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "KnowledgeBaseID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:knowledge-base",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_knowledge_base"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Title",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "AttachmentID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:attachment",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_attachment"},
		},

		&dal.Attribute{
			Ident: "URL",
			Type:  &dal.TypeText{Length: 2048},
			Store: &dal.CodecAlias{Ident: "url"},
		},

		&dal.Attribute{
			Ident: "Status",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Error",
			Type:  &dal.TypeText{Length: 1024},
			Store: &dal.CodecAlias{Ident: "error"},
		},

		&dal.Attribute{
			Ident: "Passages",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "passages"},
		},

		&dal.Attribute{
			Ident: "ContentHash",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "content_hash"},
		},

		&dal.Attribute{
			Ident: "IndexedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "indexed_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "knowledge_sources_knowledgeBase",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "KnowledgeBaseID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var LabelDefinition = &dal.Model{
	Ident:        "label_definitions",
	ResourceType: types.LabelDefinitionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Key", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "key"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Color",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "color"},
		},

		&dal.Attribute{
			Ident: "Icon",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "icon"},
		},

		&dal.Attribute{
			Ident: "Description",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "description"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "label_definitions_uniqueKeyPerProject",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Key",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var LlmProvider = &dal.Model{
	Ident:        "llm_providers",
	ResourceType: types.LlmProviderResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Provider", Sortable: true,
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "provider"},
		},

		&dal.Attribute{
			Ident: "CredentialID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:credential",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_credential"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var LlmUsage = &dal.Model{
	Ident:        "llm_usages",
	ResourceType: types.LlmUsageResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "AgentID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:agent",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_agent"},
		},

		&dal.Attribute{
			Ident: "ConversationID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:ai-conversation",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_conversation"},
		},

		&dal.Attribute{
			Ident: "ChatRoomID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:chat-room",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_chat_room"},
		},

		&dal.Attribute{
			Ident: "LlmProviderID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:llm-provider",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_llm_provider"},
		},

		&dal.Attribute{
			Ident: "Model",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "model"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "InputTokens",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "input_tokens"},
		},

		&dal.Attribute{
			Ident: "CacheReadTokens",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "cache_read_tokens"},
		},

		&dal.Attribute{
			Ident: "CacheWriteTokens",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "cache_write_tokens"},
		},

		&dal.Attribute{
			Ident: "OutputTokens",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "output_tokens"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "llm_usages_agentTime",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "AgentID",
				},

				{
					AttributeIdent: "CreatedAt",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "llm_usages_providerTime",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "LlmProviderID",
				},

				{
					AttributeIdent: "CreatedAt",
				},
			},
		},
	},
}

var McpSession = &dal.Model{
	Ident:        "mcp_sessions",
	ResourceType: types.McpSessionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TransportSession",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "transport_session"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "AuthClientID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:auth-client",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_auth_client"},
		},

		&dal.Attribute{
			Ident: "ClientName",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "client_name"},
		},

		&dal.Attribute{
			Ident: "ClientVersion",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "client_version"},
		},

		&dal.Attribute{
			Ident: "Scopes",
			Type:  &dal.TypeText{Length: 1024},
			Store: &dal.CodecAlias{Ident: "scopes"},
		},

		&dal.Attribute{
			Ident: "Transport",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "transport"},
		},

		&dal.Attribute{
			Ident: "ServerName",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "server_name"},
		},

		&dal.Attribute{
			Ident: "ServerVersion",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "server_version"},
		},

		&dal.Attribute{
			Ident: "TraceID",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "trace_id"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "LastCallAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "last_call_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "mcp_sessions_transportUser",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "TransportSession",
				},

				{
					AttributeIdent: "UserID",
				},
			},
		},
	},
}

var McpToolCall = &dal.Model{
	Ident:        "mcp_tool_calls",
	ResourceType: types.McpToolCallResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "SessionID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:mcp-session",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_session"},
		},

		&dal.Attribute{
			Ident: "Tool",
			Type:  &dal.TypeText{Length: 128},
			Store: &dal.CodecAlias{Ident: "tool"},
		},

		&dal.Attribute{
			Ident: "Risk",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "risk"},
		},

		&dal.Attribute{
			Ident: "Outcome",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "outcome"},
		},

		&dal.Attribute{
			Ident: "ErrorCode",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "error_code"},
		},

		&dal.Attribute{
			Ident: "Args",
			Type:  &dal.TypeText{Length: 8192},
			Store: &dal.CodecAlias{Ident: "args"},
		},

		&dal.Attribute{
			Ident: "Result",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "result"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "RootProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_root_project"},
		},

		&dal.Attribute{
			Ident: "Sections",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "sections"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "DurationMs",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "duration_ms"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "mcp_tool_calls_rootProjectSession",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RootProjectID",
				},

				{
					AttributeIdent: "SessionID",
				},
			},
		},

		&dal.Index{
			Ident: "mcp_tool_calls_session",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "SessionID",
				},
			},
		},
	},
}

var Notification = &dal.Model{
	Ident:        "notifications",
	ResourceType: types.NotificationResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Kind", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "Recipient",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "recipient"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "ReadAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "read_at"},
		},

		&dal.Attribute{
			Ident: "EmailDueAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "email_due_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "notifications_kind",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Kind",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "notifications_recipient",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Recipient",
				},
			},
		},
	},
}

var Project = &dal.Model{
	Ident:        "projects",
	ResourceType: types.ProjectResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "root_project_id"},
		},

		&dal.Attribute{
			Ident: "ParentRevisionID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "parent_revision_id"},
		},

		&dal.Attribute{
			Ident: "Revision",
			Type: &dal.TypeNumber{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "revision"},
		},

		&dal.Attribute{
			Ident: "ArchivedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "archived_at"},
		},

		&dal.Attribute{
			Ident: "Approvals",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "approvals"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "projects_parentRevision",
			Type:  "BTREE",

			Predicate: "deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ParentRevisionID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "projects_rootProject",
			Type:  "BTREE",

			Predicate: "deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},
			},
		},

		&dal.Index{
			Ident:     "projects_uniqueHandle",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var ProjectAiSystem = &dal.Model{
	Ident:        "project_ai_systems",
	ResourceType: types.ProjectAiSystemResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "RiskClass",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "risk_class"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "project_ai_systems_uniqueHandlePerProject",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var ProjectAiSystemEntry = &dal.Model{
	Ident:        "project_ai_system_entrys",
	ResourceType: types.ProjectAiSystemEntryResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ProjectAiSystemID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-ai-system",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_project_ai_system"},
		},

		&dal.Attribute{
			Ident: "ResourceRef",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "resource_ref"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectAiSystemID",
				},

				{
					AttributeIdent: "ResourceRef",
				},
			},
		},
	},
}

var ProjectCdn = &dal.Model{
	Ident:        "project_cdns",
	ResourceType: types.ProjectCdnResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "AiSystemID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_ai_system"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectDpia = &dal.Model{
	Ident:        "project_dpias",
	ResourceType: types.ProjectDpiaResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Basis", Sortable: true,
			Type:  &dal.TypeText{Length: 8},
			Store: &dal.CodecAlias{Ident: "basis"},
		},

		&dal.Attribute{
			Ident: "Result", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "result"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectEndUser = &dal.Model{
	Ident:        "project_end_users",
	ResourceType: types.ProjectEndUserResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "AddedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_added_by"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:  "project_end_users_uniqueProjectUser",
			Type:   "BTREE",
			Unique: true,

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "UserID",
				},
			},
		},
	},
}

var ProjectExternalForm = &dal.Model{
	Ident:        "project_external_forms",
	ResourceType: types.ProjectExternalFormResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "URL",
			Type:  &dal.TypeText{Length: 2048},
			Store: &dal.CodecAlias{Ident: "url"},
		},

		&dal.Attribute{
			Ident: "Access", Sortable: true,
			Type:  &dal.TypeText{Length: 8},
			Store: &dal.CodecAlias{Ident: "access"},
		},

		&dal.Attribute{
			Ident: "ClientID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_auth_client"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectFriaScenario = &dal.Model{
	Ident:        "project_fria_scenarios",
	ResourceType: types.ProjectFriaScenarioResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "AiSystemID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-ai-system",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_ai_system"},
		},

		&dal.Attribute{
			Ident: "Title", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "Severity", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "severity"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectKnowledgeRegister = &dal.Model{
	Ident:        "project_knowledge_registers",
	ResourceType: types.ProjectKnowledgeRegisterResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "IntendedUse", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "intended_use"},
		},

		&dal.Attribute{
			Ident: "KnowledgeBaseID", Sortable: true,
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_knowledge_base"},
		},

		&dal.Attribute{
			Ident: "OwnerID", Sortable: true,
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectMember = &dal.Model{
	Ident:        "project_members",
	ResourceType: types.ProjectMemberResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "Role",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "role"},
		},

		&dal.Attribute{
			Ident: "InvitedBy",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_invited_by"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "project_members_uniqueProjectUserRole",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "UserID",
				},

				{
					AttributeIdent: "Role",
				},
			},
		},
	},
}

var ProjectMonitoringRule = &dal.Model{
	Ident:        "project_monitoring_rules",
	ResourceType: types.ProjectMonitoringRuleResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Pattern",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "pattern"},
		},

		&dal.Attribute{
			Ident: "RiskScenarioID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-fria-scenario",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_risk_scenario"},
		},

		&dal.Attribute{
			Ident: "OwnerID", Sortable: true,
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectMonitoringRuleFiring = &dal.Model{
	Ident:        "project_monitoring_rule_firings",
	ResourceType: types.ProjectMonitoringRuleFiringResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "RuleID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-monitoring-rule",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_rule"},
		},

		&dal.Attribute{
			Ident: "FiredAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "fired_at"},
		},

		&dal.Attribute{
			Ident: "Events",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "events"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "project_monitoring_rule_firings_rule",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RuleID",
				},
			},
		},
	},
}

var ProjectMonitoringRuleMatch = &dal.Model{
	Ident:        "project_monitoring_rule_matchs",
	ResourceType: types.ProjectMonitoringRuleMatchResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "RuleID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-monitoring-rule",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_rule"},
		},

		&dal.Attribute{
			Ident: "Step",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "step"},
		},

		&dal.Attribute{
			Ident: "ActionID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "action_id"},
		},

		&dal.Attribute{
			Ident: "OccurredAt",
			Type:  &dal.TypeTimestamp{Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "occurred_at"},
		},

		&dal.Attribute{
			Ident: "Snapshot",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "snapshot"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "project_monitoring_rule_matchs_rule",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RuleID",
				},
			},
		},
	},
}

var ProjectPolicy = &dal.Model{
	Ident:        "project_policys",
	ResourceType: types.ProjectPolicyResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Title", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "Category", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "category"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "OwnerID", Sortable: true,
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Version",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "version"},
		},

		&dal.Attribute{
			Ident: "Body",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "body"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectPrivacyNotice = &dal.Model{
	Ident:        "project_privacy_notices",
	ResourceType: types.ProjectPrivacyNoticeResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "VersionID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_version"},
		},

		&dal.Attribute{
			Ident: "AcceptedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "accepted_at"},
		},

		&dal.Attribute{
			Ident: "RecordedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_recorded_by"},
		},

		&dal.Attribute{
			Ident: "Method",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "method"},
		},

		&dal.Attribute{
			Ident: "Note",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "note"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:  "project_privacy_notices_uniqueProjectUserVersion",
			Type:   "BTREE",
			Unique: true,

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "UserID",
				},

				{
					AttributeIdent: "VersionID",
				},
			},
		},
	},
}

var ProjectPrivacyNoticeVersion = &dal.Model{
	Ident:        "project_privacy_notice_versions",
	ResourceType: types.ProjectPrivacyNoticeVersionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Number", Sortable: true,
			Type: &dal.TypeNumber{HasDefault: true,
				DefaultValue: 0,
				Precision:    -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"},
			},
			Store: &dal.CodecAlias{Ident: "number"},
		},

		&dal.Attribute{
			Ident: "Title",
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "Body",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "body"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "PublishedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "published_at"},
		},

		&dal.Attribute{
			Ident: "PublishedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_published_by"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:  "project_privacy_notice_versions_uniqueProjectNumber",
			Type:   "BTREE",
			Unique: true,

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Number",
				},
			},
		},
	},
}

var ProjectPwa = &dal.Model{
	Ident:        "project_pwas",
	ResourceType: types.ProjectPwaResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "URL",
			Type:  &dal.TypeText{Length: 2048},
			Store: &dal.CodecAlias{Ident: "url"},
		},

		&dal.Attribute{
			Ident: "Access", Sortable: true,
			Type:  &dal.TypeText{Length: 8},
			Store: &dal.CodecAlias{Ident: "access"},
		},

		&dal.Attribute{
			Ident: "ClientID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_auth_client"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectRequest = &dal.Model{
	Ident:        "project_requests",
	ResourceType: types.ProjectRequestResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "RevisionID", Sortable: true,
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_revision"},
		},

		&dal.Attribute{
			Ident: "LastRevisionID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_last_revision"},
		},

		&dal.Attribute{
			Ident: "Test",
			Type: &dal.TypeBoolean{HasDefault: true,
				DefaultValue: false,
			},
			Store: &dal.CodecAlias{Ident: "test"},
		},

		&dal.Attribute{
			Ident: "Untriaged",
			Type: &dal.TypeBoolean{HasDefault: true,
				DefaultValue: false,
			},
			Store: &dal.CodecAlias{Ident: "untriaged"},
		},

		&dal.Attribute{
			Ident: "Type", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "type"},
		},

		&dal.Attribute{
			Ident: "RefNo", Sortable: true,
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "ref_no"},
		},

		&dal.Attribute{
			Ident: "Title", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "Description",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "description"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Priority", Sortable: true,
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "priority"},
		},

		&dal.Attribute{
			Ident: "Queue", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "queue"},
		},

		&dal.Attribute{
			Ident: "Source",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "source"},
		},

		&dal.Attribute{
			Ident: "AssigneeID", Sortable: true,
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_assignee"},
		},

		&dal.Attribute{
			Ident: "RiskScenarioID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-fria-scenario",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_risk_scenario"},
		},

		&dal.Attribute{
			Ident: "AiSystemID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-ai-system",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_ai_system"},
		},

		&dal.Attribute{
			Ident: "RuleID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-monitoring-rule",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_rule"},
		},

		&dal.Attribute{
			Ident: "FiringID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_firing"},
		},

		&dal.Attribute{
			Ident: "ParentID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_parent"},
		},

		&dal.Attribute{
			Ident: "DueAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "due_at"},
		},

		&dal.Attribute{
			Ident: "ResolvedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "resolved_at"},
		},

		&dal.Attribute{
			Ident: "RespondBy", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "respond_by"},
		},

		&dal.Attribute{
			Ident: "ResolveBy", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "resolve_by"},
		},

		&dal.Attribute{
			Ident: "RespondedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "responded_at"},
		},

		&dal.Attribute{
			Ident: "PausedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "paused_at"},
		},

		&dal.Attribute{
			Ident: "SlaWarnAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "sla_warn_at"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "project_requests_project",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},
			},
		},
	},
}

var ProjectRequestMessage = &dal.Model{
	Ident:        "project_request_messages",
	ResourceType: types.ProjectRequestMessageResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "RequestID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_request"},
		},

		&dal.Attribute{
			Ident: "Body",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "body"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "project_request_messages_request",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RequestID",
				},
			},
		},
	},
}

var ProjectRequestPerson = &dal.Model{
	Ident:        "project_request_persons",
	ResourceType: types.ProjectRequestPersonResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "RequestID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_request"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 16},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "RequestID",
				},

				{
					AttributeIdent: "UserID",
				},
			},
		},

		&dal.Index{
			Ident: "project_request_persons_user",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "UserID",
				},
			},
		},
	},
}

var ProjectRiskFramework = &dal.Model{
	Ident:        "project_risk_frameworks",
	ResourceType: types.ProjectRiskFrameworkResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "project_risk_frameworks_uniqueHandlePerProject",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},

				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var ProjectRuntimeEnforcement = &dal.Model{
	Ident:        "project_runtime_enforcements",
	ResourceType: types.ProjectRuntimeEnforcementResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Title", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "title"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Stage",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "stage"},
		},

		&dal.Attribute{
			Ident: "Kind",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Action",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "action"},
		},

		&dal.Attribute{
			Ident: "Matching",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "matching"},
		},

		&dal.Attribute{
			Ident: "AiSystemID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-ai-system",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_ai_system"},
		},

		&dal.Attribute{
			Ident: "RiskScenarioID", Sortable: true,
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:project-fria-scenario",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_risk_scenario"},
		},

		&dal.Attribute{
			Ident: "ResourceRef",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "resource_ref"},
		},

		&dal.Attribute{
			Ident: "OwnerID", Sortable: true,
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectSensitiveData = &dal.Model{
	Ident:        "project_sensitive_datas",
	ResourceType: types.ProjectSensitiveDataResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{Length: 255},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Category", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "category"},
		},

		&dal.Attribute{
			Ident: "Level", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "level"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "OwnerID", Sortable: true,
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ProjectSubmission = &dal.Model{
	Ident:        "project_submissions",
	ResourceType: types.ProjectSubmissionResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "RevisionID", Sortable: true,
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_revision"},
		},

		&dal.Attribute{
			Ident: "AiSystemID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_ai_system"},
		},

		&dal.Attribute{
			Ident: "Regime", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "regime"},
		},

		&dal.Attribute{
			Ident: "Obligation", Sortable: true,
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "obligation"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "RefNo", Sortable: true,
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "ref_no"},
		},

		&dal.Attribute{
			Ident: "RequestID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_request"},
		},

		&dal.Attribute{
			Ident: "DueAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "due_at"},
		},

		&dal.Attribute{
			Ident: "SubmittedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "submitted_at"},
		},

		&dal.Attribute{
			Ident: "AcknowledgedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "acknowledged_at"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "project_submissions_project",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ProjectID",
				},
			},
		},
	},
}

var Queue = &dal.Model{
	Ident:        "queue_settings",
	ResourceType: types.QueueResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Consumer", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "consumer"},
		},

		&dal.Attribute{
			Ident: "Queue", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "queue"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var QueueMessage = &dal.Model{
	Ident:        "queue_messages",
	ResourceType: types.QueueMessageResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Queue", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "queue"},
		},

		&dal.Attribute{
			Ident: "Payload",
			Type:  &dal.TypeBlob{},
			Store: &dal.CodecAlias{Ident: "payload"},
		},

		&dal.Attribute{
			Ident: "Created", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "created"},
		},

		&dal.Attribute{
			Ident: "Processed", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "processed"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var Reminder = &dal.Model{
	Ident:        "reminders",
	ResourceType: types.ReminderResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Resource", Sortable: true,
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "resource"},
		},

		&dal.Attribute{
			Ident: "Payload",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "payload"},
		},

		&dal.Attribute{
			Ident: "SnoozeCount",
			Type:  &dal.TypeNumber{Precision: -1, Scale: -1, Meta: map[string]interface{}{"rdbms:type": "integer"}},
			Store: &dal.CodecAlias{Ident: "snooze_count"},
		},

		&dal.Attribute{
			Ident: "AssignedTo",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "assigned_to"},
		},

		&dal.Attribute{
			Ident: "AssignedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "assigned_by"},
		},

		&dal.Attribute{
			Ident: "AssignedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "assigned_at"},
		},

		&dal.Attribute{
			Ident: "DismissedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "dismissed_by"},
		},

		&dal.Attribute{
			Ident: "DismissedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "dismissed_at"},
		},

		&dal.Attribute{
			Ident: "RemindAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "remind_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "reminders_assignedTo",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "AssignedTo",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident: "reminders_resource",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Resource",
				},
			},
		},
	},
}

var Report = &dal.Model{
	Ident:        "reports",
	ResourceType: types.ReportResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Scenarios",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "scenarios"},
		},

		&dal.Attribute{
			Ident: "Sources",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "sources"},
		},

		&dal.Attribute{
			Ident: "Blocks",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "blocks"},
		},

		&dal.Attribute{
			Ident: "OwnedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "owned_by"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var ResourceTranslation = &dal.Model{
	Ident:        "resource_translations",
	ResourceType: types.ResourceTranslationResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Lang",
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "lang"},
		},

		&dal.Attribute{
			Ident: "Resource",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "resource"},
		},

		&dal.Attribute{
			Ident: "K",
			Type:  &dal.TypeText{Length: 256},
			Store: &dal.CodecAlias{Ident: "k"},
		},

		&dal.Attribute{
			Ident: "Message",
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "message"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "OwnedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "owned_by"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:  "resource_translations_uniqueTranslation",
			Type:   "BTREE",
			Unique: true,

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Lang",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},

				{
					AttributeIdent: "Resource",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},

				{
					AttributeIdent: "K",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var Role = &dal.Model{
	Ident:        "roles",
	ResourceType: types.RoleResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "ArchivedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "archived_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

var RoleMember = &dal.Model{
	Ident:        "role_members",
	ResourceType: types.RoleMemberResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "Resource",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "rel_resource"},
		},

		&dal.Attribute{
			Ident: "RoleID",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:role",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_role"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Resource",
				},

				{
					AttributeIdent: "RoleID",
				},
			},
		},
	},
}

var SettingValue = &dal.Model{
	Ident:        "settings",
	ResourceType: types.SettingValueResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "OwnedBy",
			Type: &dal.TypeRef{
				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Name",
			Type:  &dal.TypeText{Length: 512},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Value",
			Type:  &dal.TypeJSON{},
			Store: &dal.CodecAlias{Ident: "value"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "OwnedBy",
				},

				{
					AttributeIdent: "Name",
				},
			},
		},
	},
}

var Template = &dal.Model{
	Ident:        "templates",
	ResourceType: types.TemplateResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "OwnerID",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_owner"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Language", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "language"},
		},

		&dal.Attribute{
			Ident: "Type", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "type"},
		},

		&dal.Attribute{
			Ident: "Partial",
			Type:  &dal.TypeBoolean{},
			Store: &dal.CodecAlias{Ident: "partial"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Template", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "template"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "LastUsedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "last_used_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "templates_uniqueLanguageHandle",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Language",
				},

				{
					AttributeIdent: "Handle",
				},
			},
		},
	},
}

var Tenant = &dal.Model{
	Ident:        "tenants",
	ResourceType: types.TenantResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "SuspendedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "suspended_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},

		&dal.Attribute{
			Ident: "CreatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "created_by"},
		},

		&dal.Attribute{
			Ident: "UpdatedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "updated_by"},
		},

		&dal.Attribute{
			Ident: "DeletedBy",
			Type: &dal.TypeRef{HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user",
				},
			},
			Store: &dal.CodecAlias{Ident: "deleted_by"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "tenants_uniqueHandle",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var TenantMembership = &dal.Model{
	Ident:        "tenant_memberships",
	ResourceType: types.TenantMembershipResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "UserID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "rel_user"},
		},

		&dal.Attribute{
			Ident: "Role",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "role"},
		},

		&dal.Attribute{
			Ident: "Status", Sortable: true,
			Type:  &dal.TypeText{Length: 32},
			Store: &dal.CodecAlias{Ident: "status"},
		},

		&dal.Attribute{
			Ident: "InvitedBy",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_invited_by"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "tenant_memberships_indexTenant",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "TenantID",
				},
			},
		},

		&dal.Index{
			Ident: "tenant_memberships_indexUser",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "UserID",
				},
			},
		},

		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:  "tenant_memberships_uniqueTenantUser",
			Type:   "BTREE",
			Unique: true,

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "TenantID",
				},

				{
					AttributeIdent: "UserID",
				},
			},
		},
	},
}

var User = &dal.Model{
	Ident:        "users",
	ResourceType: types.UserResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Email", Sortable: true,
			Type:  &dal.TypeText{Length: 254},
			Store: &dal.CodecAlias{Ident: "email"},
		},

		&dal.Attribute{
			Ident: "EmailConfirmed",
			Type:  &dal.TypeBoolean{},
			Store: &dal.CodecAlias{Ident: "email_confirmed"},
		},

		&dal.Attribute{
			Ident: "UserGroupID",
			Type: &dal.TypeRef{Nullable: true, HasDefault: true,
				DefaultValue: 0,

				RefAttribute: "id",
				RefModel: &dal.ModelRef{
					ResourceType: "corteza::system:user-group",
				},
			},
			Store: &dal.CodecAlias{Ident: "rel_user_group"},
		},

		&dal.Attribute{
			Ident: "Username", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "username"},
		},

		&dal.Attribute{
			Ident: "Name", Sortable: true,
			Type:  &dal.TypeText{},
			Store: &dal.CodecAlias{Ident: "name"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Kind", Sortable: true,
			Type:  &dal.TypeText{Length: 8},
			Store: &dal.CodecAlias{Ident: "kind"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "SuspendedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "suspended_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},

		&dal.Index{
			Ident:     "users_uniqueEmail",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "email != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Email",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},

		&dal.Index{
			Ident:     "users_uniqueHandle",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "handle != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Handle",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},

		&dal.Index{
			Ident:     "users_uniqueUsername",
			Type:      "BTREE",
			Unique:    true,
			Predicate: "username != '' AND deleted_at IS NULL",
			Fields: []*dal.IndexField{
				{
					AttributeIdent: "Username",
					Modifiers:      []dal.IndexFieldModifier{"LOWERCASE"},
				},
			},
		},
	},
}

var UserGroup = &dal.Model{
	Ident:        "user_groups",
	ResourceType: types.UserGroupResourceType,

	Attributes: dal.AttributeSet{
		&dal.Attribute{
			Ident: "ID",
			Type:  &dal.TypeID{},
			Store: &dal.CodecAlias{Ident: "id"},
		},

		&dal.Attribute{
			Ident: "TenantID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_tenant"},
		},

		&dal.Attribute{
			Ident: "ProjectID",
			Type: &dal.TypeID{HasDefault: true,
				DefaultValue: 0,
			},
			Store: &dal.CodecAlias{Ident: "rel_project"},
		},

		&dal.Attribute{
			Ident: "Handle",
			Type:  &dal.TypeText{Length: 64},
			Store: &dal.CodecAlias{Ident: "handle"},
		},

		&dal.Attribute{
			Ident: "Meta",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "meta"},
		},

		&dal.Attribute{
			Ident: "Config",
			Type: &dal.TypeJSON{
				DefaultValue: "{}",
			},
			Store: &dal.CodecAlias{Ident: "config"},
		},

		&dal.Attribute{
			Ident: "ArchivedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "archived_at"},
		},

		&dal.Attribute{
			Ident: "CreatedAt", Sortable: true,
			Type: &dal.TypeTimestamp{
				DefaultCurrentTimestamp: true, Timezone: true, Precision: -1,
			},
			Store: &dal.CodecAlias{Ident: "created_at"},
		},

		&dal.Attribute{
			Ident: "UpdatedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "updated_at"},
		},

		&dal.Attribute{
			Ident: "DeletedAt", Sortable: true,
			Type:  &dal.TypeTimestamp{Nullable: true, Timezone: true, Precision: -1},
			Store: &dal.CodecAlias{Ident: "deleted_at"},
		},
	},

	Indexes: dal.IndexSet{
		&dal.Index{
			Ident: "PRIMARY",
			Type:  "BTREE",

			Fields: []*dal.IndexField{
				{
					AttributeIdent: "ID",
				},
			},
		},
	},
}

func init() {
	models = append(
		models,
		Agent,
		AiConversation,
		ApigwFilter,
		ApigwRoute,
		Application,
		Attachment,
		AuthClient,
		AuthConfirmedClient,
		AuthOa2token,
		AuthSession,
		ChatMember,
		ChatMessage,
		ChatReaction,
		ChatRoom,
		Chatbot,
		ChatbotSession,
		ChatbotSessionHandoff,
		ChatbotSessionStep,
		ConfiguredConnection,
		Connection,
		Credential,
		DalConnection,
		DalSchemaAlteration,
		DmlConnection,
		DmlImportRun,
		DmlMapping,
		KnowledgeBase,
		KnowledgePassage,
		KnowledgeSource,
		LabelDefinition,
		LlmProvider,
		LlmUsage,
		McpSession,
		McpToolCall,
		Notification,
		Project,
		ProjectAiSystem,
		ProjectAiSystemEntry,
		ProjectCdn,
		ProjectDpia,
		ProjectEndUser,
		ProjectExternalForm,
		ProjectFriaScenario,
		ProjectKnowledgeRegister,
		ProjectMember,
		ProjectMonitoringRule,
		ProjectMonitoringRuleFiring,
		ProjectMonitoringRuleMatch,
		ProjectPolicy,
		ProjectPrivacyNotice,
		ProjectPrivacyNoticeVersion,
		ProjectPwa,
		ProjectRequest,
		ProjectRequestMessage,
		ProjectRequestPerson,
		ProjectRiskFramework,
		ProjectRuntimeEnforcement,
		ProjectSensitiveData,
		ProjectSubmission,
		Queue,
		QueueMessage,
		Reminder,
		Report,
		ResourceTranslation,
		Role,
		RoleMember,
		SettingValue,
		Template,
		Tenant,
		TenantMembership,
		User,
		UserGroup,
	)
}
