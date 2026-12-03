package envoy

import (
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/stretchr/testify/require"
)

// Exporting is its own operation on every kind an export can take. The roles
// that administer a kind hold its export; a project's roles hold none, and
// nobody holds one for being signed in.
func TestProvisionedExportOperations(t *testing.T) {
	type ruleKey = provisionRuleKey

	got := map[ruleKey]rbac.Access{}
	for _, path := range []string{
		"../../provision/000_base/system_access_control.yaml",
		"../../provision/000_base/compose_access_control.yaml",
		"../../provision/300_automation/2000_access_control.yaml",
	} {
		for k, v := range decodeProvisionedRules(t, path) {
			got[k] = v
		}
	}

	compose := []ruleKey{
		{"", "corteza::compose:namespace/*", "export"},
		{"", "corteza::compose:namespace/*", "modules.export"},
		{"", "corteza::compose:namespace/*", "pages.export"},
		{"", "corteza::compose:namespace/*", "charts.export"},
		{"", "corteza::compose:module/*/*", "export"},
		{"", "corteza::compose:module/*/*", "records.export"},
		{"", "corteza::compose:page/*/*", "export"},
		{"", "corteza::compose:chart/*/*", "export"},
	}
	automation := []ruleKey{
		{"", "corteza::automation:workflow/*", "export"},
		{"", "corteza::automation:ng-automation/*", "export"},
	}
	security := []ruleKey{
		{"", "corteza::system/", "users.export"},
		{"", "corteza::system:role/*", "export"},
		{"", "corteza::system:application/*", "export"},
	}
	system := append(append([]ruleKey{}, security...),
		ruleKey{"", "corteza::system:template/*", "export"},
		ruleKey{"", "corteza::system:project/*", "export"},
	)

	held := map[string][]ruleKey{
		"admin":          append(append(append([]ruleKey{}, compose...), automation...), system...),
		"low-code-admin": compose,
		"agent-creator":  compose,
		"security-admin": security,
		"developer":      automation,
	}
	for role, kk := range held {
		for _, k := range kk {
			k.role = role
			require.Equal(t, rbac.Allow, got[k], "expected %s to hold %s on %s", role, k.operation, k.resource)
		}
	}

	// An earlier baseline gave every logged-in user these exports, under the
	// same names; an install that carries them has them taken back.
	for _, k := range []ruleKey{
		{"authenticated", "corteza::compose:namespace/*", "pages.export"},
		{"authenticated", "corteza::compose:module/*/*", "export"},
		{"authenticated", "corteza::compose:page/*/*", "export"},
		{"authenticated", "corteza::compose:chart/*/*", "export"},
	} {
		v, ok := got[k]
		require.True(t, ok && v == rbac.Deny, "expected a deny for %v", k)
	}

	for k, v := range got {
		if v != rbac.Allow || !strings.HasPrefix(k.role, "project-") {
			continue
		}
		require.False(t, k.operation == "export" || strings.HasSuffix(k.operation, ".export"),
			"project role %s holds %s on %s", k.role, k.operation, k.resource)
	}
}
