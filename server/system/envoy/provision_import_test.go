package envoy

import (
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/stretchr/testify/require"
)

// Importing is its own operation on every kind an import can carry. The
// roles that create a kind hold its import; of a project's roles only the
// builder holds one, records import for a draft's sample data, and nobody
// holds one for being signed in.
func TestProvisionedImportOperations(t *testing.T) {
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

	inNamespace := []ruleKey{
		{"", "corteza::compose:namespace/*", "modules.import"},
		{"", "corteza::compose:namespace/*", "pages.import"},
		{"", "corteza::compose:namespace/*", "charts.import"},
		{"", "corteza::compose:module/*/*", "records.import"},
	}
	compose := append([]ruleKey{{"", "corteza::compose/", "namespaces.import"}}, inNamespace...)
	automation := []ruleKey{
		{"", "corteza::automation/", "workflows.import"},
		{"", "corteza::automation/", "ng-automations.import"},
	}
	security := []ruleKey{
		{"", "corteza::system/", "users.import"},
		{"", "corteza::system/", "roles.import"},
		{"", "corteza::system/", "applications.import"},
	}
	system := append(append([]ruleKey{}, security...),
		ruleKey{"", "corteza::system/", "templates.import"},
		ruleKey{"", "corteza::system/", "projects.import"},
	)

	held := map[string][]ruleKey{
		"admin":           append(append(append([]ruleKey{}, compose...), automation...), system...),
		"low-code-admin":  compose,
		"agent-creator":   inNamespace,
		"security-admin":  security,
		"developer":       automation,
		"project-builder": {{"", "corteza::compose:module/*/*", "records.import"}},
	}
	for role, kk := range held {
		for _, k := range kk {
			k.role = role
			require.Equal(t, rbac.Allow, got[k], "expected %s to hold %s on %s", role, k.operation, k.resource)
		}
	}

	for k, v := range got {
		if v != rbac.Allow || !strings.HasSuffix(k.operation, ".import") {
			continue
		}
		_, named := held[k.role]
		require.True(t, named, "%s holds %s on %s", k.role, k.operation, k.resource)
		if k.role == "project-builder" {
			require.Equal(t, "records.import", k.operation, "project-builder holds %s on %s", k.operation, k.resource)
		}
	}
}
