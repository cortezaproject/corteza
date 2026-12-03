package system

import (
	"fmt"
	"testing"

	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// Checking or installing a project package, as JSON or as a bundle, takes
// projects import before the package is read
func TestProjectPackageTakesProjectsImport(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "project.create")

	pkg := fmt.Sprintf(`{"format":%q,"version":1,"source":{"handle":"pkg_import","name":"Package"},"name":"Package","resources":{}}`, service.ProjectPackageFormat)
	calls := map[string]func() string{
		"check": func() string {
			return string(h.bundleImportCall("POST", "/projects/package/check", map[string]string{"pkg": pkg}, "", ""))
		},
		"install": func() string {
			return string(h.bundleImportCall("POST", "/projects/package/install", map[string]string{"pkg": pkg}, "", ""))
		},
		"bundle check": func() string {
			return string(h.bundleImportCall("POST", "/projects/package/bundle/check", nil, "not a zip", "p.zip"))
		},
		"bundle install": func() string {
			return string(h.bundleImportCall("POST", "/projects/package/bundle/install", nil, "not a zip", "p.zip"))
		},
	}

	for name, call := range calls {
		h.a.Contains(call(), "project.errors.notAllowedToImport", name)
	}

	helpers.AllowMe(h, types.ComponentRbacResource(), "projects.import")
	for name, call := range calls {
		h.a.NotContains(call(), "notAllowedToImport", name)
	}
}
