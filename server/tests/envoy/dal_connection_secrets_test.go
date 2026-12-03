package envoy

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A data source travels without its credentials, and importing it over the
// stored one keeps the credentials stored.
func TestDalConnectionExportLeavesCredentials(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
		dsn = "postgres://app:hunter2@db:5432/crm?sslmode=require&sslpassword=keyphrase"
	)

	cleanup(t)

	conn := &systemTypes.DalConnection{
		ID:     id.Next(),
		Handle: "crm_source",
		Type:   systemTypes.DalConnectionResourceType,
		Meta:   systemTypes.DalConnectionMeta{Name: "CRM source"},
		Config: systemTypes.DalConnectionConfig{
			DAL: &systemTypes.DalConnectionConfigDAL{
				Type:       "corteza::dal:connection:rest",
				ModelIdent: "crm",
				Params: map[string]any{
					"dsn": dsn,
					"auth": map[string]any{
						"type": "basic",
						"params": map[string]any{
							"username": "bob",
							"password": "rest-pass",
							"apiKey":   "rest-key",
						},
					},
				},
			},
		},
		CreatedAt: time.Now(),
	}
	req.NoError(store.CreateDalConnection(ctx, defaultStore, conn))

	storeParams := envoyx.EncodeParams{
		Type:   envoyx.EncodeTypeStore,
		Params: map[string]any{"storer": defaultStore, "dal": defaultDal},
	}

	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeStore,
		Params: map[string]any{"storer": defaultStore, "dal": defaultDal},
		Filter: map[string]envoyx.ResourceFilter{
			systemTypes.DalConnectionResourceType: {Identifiers: envoyx.MakeIdentifiers(conn.ID)},
		},
	})
	req.NoError(err)

	gg, err := defaultEnvoy.Bake(ctx, storeParams, nil, nodes...)
	req.NoError(err)

	var out bytes.Buffer
	req.NoError(defaultEnvoy.Encode(ctx, envoyx.EncodeParams{
		Type:   envoyx.EncodeTypeIo,
		Params: map[string]any{"writer": &out},
	}, gg))

	exported := out.String()
	req.Contains(exported, "crm_source")
	req.Contains(exported, "bob")
	for _, secret := range []string{"hunter2", "keyphrase", "rest-pass", "rest-key"} {
		req.NotContains(exported, secret)
	}

	// the export, renamed, imported over the stored data source
	renamed := bytes.ReplaceAll(out.Bytes(), []byte("CRM source"), []byte("CRM source renamed"))
	nodes, _, err = defaultEnvoy.Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeIO,
		Params: map[string]any{"reader": bytes.NewReader(renamed), "mime": "text/yaml"},
	})
	req.NoError(err)

	gg, err = defaultEnvoy.Bake(ctx, storeParams, nil, nodes...)
	req.NoError(err)
	req.NoError(defaultEnvoy.Encode(ctx, storeParams, gg))

	stored, err := store.LookupDalConnectionByID(ctx, defaultStore, conn.ID)
	req.NoError(err)
	req.Equal("CRM source renamed", stored.Meta.Name)
	req.Equal(dsn, stored.Config.DAL.Params["dsn"])

	auth := stored.Config.DAL.Params["auth"].(map[string]any)["params"].(map[string]any)
	req.Equal("bob", auth["username"])
	req.Equal("rest-pass", auth["password"])
	req.Equal("rest-key", auth["apiKey"])
}
