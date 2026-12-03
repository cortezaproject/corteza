package system

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A user import takes users import, on top of creating users and roles
func TestUserImportTakesUsersImport(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "user.create", "role.create")

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("users.yaml")
	h.noError(err)
	_, err = f.Write([]byte("users:\n  - email: imported-user@example.test\n    name: Imported\n    handle: imported_user\n"))
	h.noError(err)
	h.noError(w.Close())

	bb := h.bundleImportCall("POST", "/users/import", nil, buf.String(), "users.zip")
	h.a.Contains(string(bb), "user.errors.notAllowedToImport")
	_, err = store.LookupUserByEmail(context.Background(), service.DefaultStore, "imported-user@example.test")
	h.a.Error(err, "a refused import writes nothing")

	helpers.AllowMe(h, types.ComponentRbacResource(), "users.import")
	bb = h.bundleImportCall("POST", "/users/import", nil, buf.String(), "users.zip")
	h.a.NotContains(string(bb), "error", string(bb))
	_, err = store.LookupUserByEmail(context.Background(), service.DefaultStore, "imported-user@example.test")
	h.a.NoError(err)
}
