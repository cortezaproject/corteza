package types

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDmlConnectionMaskedHidesCredentials(t *testing.T) {
	conn := DmlConnection{Params: DmlConnectionParams{
		Type: "corteza::dal:connection:rest",
		Params: map[string]any{
			"dsn": "postgres://importer:Hunter2@db.example:5432/legacy",
			"url": "https://svc:Hunter2@api.example/v1",
			"auth": map[string]any{
				"method": "oauth2",
				"params": map[string]any{
					"username":     "svc",
					"Password":     "Hunter2",
					"token":        "Hunter2",
					"apiKey":       "Hunter2",
					"clientSecret": "Hunter2",
					"private_key":  "Hunter2",
					"tokenUrl":     "https://auth.example/token",
				},
			},
		},
	}}

	bb, err := json.Marshal(conn.Masked())
	if err != nil {
		t.Fatal(err)
	}
	out := string(bb)

	if strings.Contains(out, "Hunter2") {
		t.Errorf("masked connection still carries a credential: %s", out)
	}
	for _, kept := range []string{"importer:xxxxx@db.example", "svc:xxxxx@api.example", `"username":"svc"`, "auth.example/token"} {
		if !strings.Contains(out, kept) {
			t.Errorf("masked connection lost %q: %s", kept, out)
		}
	}

	if conn.Params.Params["dsn"] != "postgres://importer:Hunter2@db.example:5432/legacy" {
		t.Errorf("masking changed the original DSN: %v", conn.Params.Params["dsn"])
	}
	if conn.Params.Params["auth"].(map[string]any)["params"].(map[string]any)["Password"] != "Hunter2" {
		t.Error("masking changed the original auth params")
	}
}
