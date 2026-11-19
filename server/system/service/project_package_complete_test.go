package service

import (
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every stored kind that belongs to a project, by its row type in the store,
// and where it stands with a project package.
var (
	// packageCarries names what of the package holds the kind
	packageCarries = map[string]string{
		"auxProject":                     "project",
		"auxComposeNamespace":            "namespace",
		"auxComposeModule":               "modules",
		"auxComposeModuleField":          "modules",
		"auxComposePage":                 "pages",
		"auxComposePageLayout":           "pageLayouts",
		"auxComposeChart":                "charts",
		"auxConfiguredConnection":        "connections",
		"auxAutomationWorkflow":          "workflows",
		"auxAutomationTrigger":           "triggers",
		"auxAutomationNgAutomation":      "automations",
		"auxKnowledgeBase":               "knowledgeBases",
		"auxKnowledgeSource":             "knowledgeSources",
		"auxAttachment":                  "files",
		"auxAgent":                       "agents",
		"auxChatbot":                     "chatbots",
		"auxProjectRiskFramework":        "riskFrameworks",
		"auxProjectAiSystem":             "aiSystems",
		"auxProjectFriaScenario":         "riskScenarios",
		"auxProjectRuntimeEnforcement":   "runtimeEnforcements",
		"auxProjectMonitoringRule":       "monitoringRules",
		"auxProjectPolicy":               "policies",
		"auxProjectSensitiveData":        "sensitiveData",
		"auxProjectDpia":                 "dpias",
		"auxProjectExternalForm":         "externalForms",
		"auxProjectPwa":                  "pwas",
		"auxProjectCdn":                  "cdns",
		"auxProjectKnowledgeRegister":    "knowledgeRegister",
		"auxApplication":                 "applications",
		"auxRole":                        "roles",
		"auxUserGroup":                   "userGroups",
		"auxLabelDefinition":             "labels",
		"auxProjectPrivacyNoticeVersion": "privacyNotice",
		"auxResourceTranslation":         "translations",
	}

	// packageLeavesBehind says why a kind never travels
	packageLeavesBehind = map[string]string{
		"auxUser":                    "people",
		"auxProjectMember":           "people",
		"auxProjectEndUser":          "people",
		"auxTenantMembership":        "people",
		"auxProjectPrivacyNotice":    "a person's acceptance of the notice",
		"auxProjectRequest":          "work done in the project",
		"auxProjectRequestMessage":   "work done in the project",
		"auxProjectRequestPerson":    "work done in the project",
		"auxProjectSubmission":       "work done in the project",
		"auxReminder":                "a person's reminder",
		"auxNotification":            "history",
		"auxActionlog":               "history",
		"auxAiConversation":          "history",
		"auxChatbotSession":          "history",
		"auxLlmUsage":                "history",
		"auxMcpToolCall":             "history",
		"auxAutomationNgExecution":   "a run",
		"auxAutomationScriptRun":     "a run",
		"auxAutomationSession":       "a run",
		"auxAuthClient":              "holds a secret; the package says one is needed",
		"auxLlmProvider":             "holds a credential; the package names it and the instance supplies it",
		"auxFederationExposedModule": "a pairing between two instances",
		"auxFederationModuleMapping": "a pairing between two instances",
		"auxFederationSharedModule":  "a pairing between two instances",
	}

	// packageUndecided are kinds a project can own that no package carries
	// and nobody has ruled on
	packageUndecided = map[string]bool{
		"auxComposeAttachment": true,
		"auxReport":            true,
		"auxTemplate":          true,
		"auxApigwRoute":        true,
		"auxApigwFilter":       true,
		"auxQueue":             true,
	}
)

// projectScopedRows lists the store's row types that carry a project ID
func projectScopedRows(t *testing.T) (out []string) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../../store/adapters/rdbms/aux_types.gen.go", nil, 0)
	require.NoError(t, err)

	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok {
			return true
		}
		st, ok := spec.Type.(*ast.StructType)
		if !ok {
			return true
		}
		for _, field := range st.Fields.List {
			for _, name := range field.Names {
				if name.Name == "ProjectID" {
					out = append(out, spec.Name.Name)
				}
			}
		}
		return true
	})
	sort.Strings(out)
	require.Greater(t, len(out), 40, "the store's row types were not read")
	return
}

func TestProjectPackage_EveryProjectKindIsAccountedFor(t *testing.T) {
	keys := map[string]bool{"project": true, "namespace": true, "files": true, "privacyNotice": true}
	for _, k := range packageKinds {
		keys[k.key] = true
	}

	rows := map[string]bool{}
	for _, row := range projectScopedRows(t) {
		rows[row] = true
		key, carried := packageCarries[row]
		_, behind := packageLeavesBehind[row]
		places := 0
		for _, in := range []bool{carried, behind, packageUndecided[row]} {
			if in {
				places++
			}
		}
		require.Equalf(t, 1, places, "%s belongs to a project: a package either carries it, leaves it behind for a stated reason, or it is listed as undecided", row)
		if carried {
			require.Truef(t, keys[key], "%s is said to travel as %q, which no package holds", row, key)
		}
	}

	for _, list := range []map[string]bool{keysOf(packageCarries), keysOf(packageLeavesBehind), packageUndecided} {
		for row := range list {
			require.Truef(t, rows[row], "%s is listed but is no project-scoped row of the store", row)
		}
	}
}

func keysOf(m map[string]string) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}
