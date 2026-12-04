package mcp_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// notItems are the summary types a lookup returns that stand for no
// access-controlled resource, so carry no "can"; the reason says why.
var notItems = map[string]string{
	"taqStepItem":           "a step of a TAQ, not a resource",
	"taqTriggerItem":        "a TAQ's trigger, not a resource",
	"triggerItem":           "triggers have no permissions of their own",
	"workflowExecutionItem": "an execution of a workflow, not a resource",
	"fieldEntry":            "a field of a module, part of the module",
	"chatMessageItem":       "messaging permissions are the component's, not per message",
	"chatRoomItem":          "messaging permissions are the component's, not per room",
	"discoveryItem":         "a search hit, read by the search tool",
	"fedExposedItem":        "a federation exposure, not a resource",
	"fedSharedItem":         "a federation share, not a resource",
	"linkView":              "a resolved link, not a resource",
	"projectStatusView":     "the view data of a status result, not a resource",
	"runView":               "the view data of a run trace, not a resource",
	"chartView":             "the view data of a looked-up chart, not a resource",
	"permissionRuleItem":    "a permission rule, not a resource",
	"permissionTypeItem":    "a permission schema entry, not a resource",
	"approvalItem":          "a gate approval, not a resource",
	"endUserItem":           "a person's place in a project, changed through the project's members",
	"projectMemberItem":     "a person's place in a project, changed through the project's members",
	"projectRoleItem":       "a project role and who holds it, changed through the project's members",
	"roleMemberItem":        "a role's member, changed through the role",
	"noticeVersionItem":     "a published version of a notice, not a resource",
	"eventItem":             "a project event, not a resource",
	"kbModuleItem":          "a module a knowledge base reads, part of the knowledge base",
	"ksItem":                "a knowledge source, part of its knowledge base",
	"permRow":               "a permission matrix row, not a resource",
	"permRowItem":           "a permission matrix cell, not a resource",
	"monitoringFiringItem":  "a firing of a monitoring rule, not a resource",
	"reminderItem":          "reminders are their assignee's, not access-controlled",
	"scriptItem":            "a server script, not a resource",
	"scriptRunItem":         "a script run, not a resource",
	"signupView":            "sign-up settings, not a resource",
	"referenceItem":         "a skill reference, not a resource",
	"skillItem":             "a skill, not a resource",
	"recordChangeView":      "a preview of a record update, carried in _meta",
	"recordFormView":        "a UI view of a record, carried in _meta",
	"recordView":            "a UI view of records, carried in _meta",
	"reportView":            "a UI view of a report, carried in _meta",
	"refView":               "where a referenced record or person opens, part of a record view's _meta",
}

var itemSuffixes = []string{"Item", "Detail", "Summary", "Brief", "View"}

// Every summary type a lookup returns either names the resource it was made
// from — a src set where it is built, and ItemSource returning it — or embeds
// a type that does, or is listed in notItems. A new summary type without a
// decision fails here, rather than shipping a lookup whose items carry no
// "can".
func TestLookupSummaryTypesNameTheirResource(t *testing.T) {
	type info struct {
		file     string
		hasSrc   bool
		embeds   []string
		method   bool
		srcSetAt int
	}
	types := map[string]*info{}

	fset := token.NewFileSet()
	for _, dir := range []string{"../../system/agentic", "../../compose/agentic", "../../automation/agentic"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range files {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			get := func(name string) *info {
				if types[name] == nil {
					types[name] = &info{}
				}
				return types[name]
			}
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.TypeSpec:
					st, ok := n.Type.(*ast.StructType)
					if !ok || !hasItemSuffix(n.Name.Name) {
						return true
					}
					in := get(n.Name.Name)
					in.file = filepath.Base(path)
					for _, fld := range st.Fields.List {
						if len(fld.Names) == 1 && fld.Names[0].Name == "src" {
							in.hasSrc = exprString(fld.Type) == "toolkit.Resource"
						}
						if len(fld.Names) == 0 {
							in.embeds = append(in.embeds, strings.TrimPrefix(exprString(fld.Type), "*"))
						}
					}
				case *ast.FuncDecl:
					if n.Recv != nil && n.Name.Name == "ItemSource" && len(n.Recv.List) == 1 {
						get(strings.TrimPrefix(exprString(n.Recv.List[0].Type), "*")).method = true
					}
				case *ast.CompositeLit:
					id, ok := n.Type.(*ast.Ident)
					if !ok || !hasItemSuffix(id.Name) {
						return true
					}
					for _, el := range n.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok && exprString(kv.Key) == "src" {
							get(id.Name).srcSetAt++
						}
					}
				}
				return true
			})
		}
	}

	// resources are the domain types that name an access-controlled resource.
	resources := map[string]bool{}
	for _, gen := range []string{"system", "compose", "automation", "federation"} {
		f, err := parser.ParseFile(fset, "../../"+gen+"/types/rbac.gen.go", nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.Name == "RbacResource" {
				resources[strings.TrimPrefix(exprString(fn.Recv.List[0].Type), "*")] = true
			}
		}
	}

	var named func(string) bool
	named = func(name string) bool {
		in := types[name]
		if in == nil || in.file == "" {
			return false
		}
		if in.hasSrc && in.method {
			return true
		}
		for _, e := range in.embeds {
			if pkg, typ, ok := strings.Cut(e, "."); ok && strings.HasSuffix(strings.ToLower(pkg), "types") && resources[typ] || named(e) {
				return true
			}
		}
		return false
	}

	var bad []string
	for name, in := range types {
		if in.file == "" {
			continue
		}
		if _, ok := notItems[name]; ok {
			if named(name) {
				bad = append(bad, name+" ("+in.file+"): listed in notItems but names a resource")
			}
			continue
		}
		switch {
		case in.hasSrc && !in.method:
			bad = append(bad, name+" ("+in.file+"): has src but no ItemSource method")
		case in.hasSrc && in.srcSetAt == 0:
			bad = append(bad, name+" ("+in.file+"): has src but no literal sets it")
		case !named(name):
			bad = append(bad, name+" ("+in.file+"): give it src toolkit.Resource and ItemSource, or list it in notItems with the reason")
		}
	}
	sort.Strings(bad)
	for _, b := range bad {
		t.Error(b)
	}
}

func hasItemSuffix(name string) bool {
	for _, s := range itemSuffixes {
		if strings.HasSuffix(name, s) {
			return true
		}
	}
	return false
}

func exprString(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprString(e.X) + "." + e.Sel.Name
	case *ast.StarExpr:
		return "*" + exprString(e.X)
	}
	return ""
}
