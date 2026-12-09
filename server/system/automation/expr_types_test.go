package automation

import (
	"context"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestUser(t *testing.T) {
	var (
		req    = require.New(t)
		u, err = NewUser(&types.User{Handle: "handle"})
	)

	req.NoError(err)
	req.Equal("handle", u.value.Handle)
	req.Error(u.AssignFieldValue("some-unexisting-field", nil))
	req.NoError(u.AssignFieldValue("email", expr.Must(expr.NewString("dummy@domain.tpl"))))
	req.Equal("dummy@domain.tpl", u.value.Email)
}

func TestUser_Expr(t *testing.T) {
	var (
		req   = require.New(t)
		u, _  = NewUser(&types.User{Handle: "hendl"})
		scope = &expr.Vars{}
	)

	req.NoError(scope.Set("user", u))

	eval, err := expr.NewParser().Parse("user.handle")
	req.NoError(err)

	res, err := eval.Eval(context.Background(), scope)
	req.NoError(err)

	req.Equal("hendl", res.(string))
}

func TestTemplate_metaAssign(t *testing.T) {
	var (
		req     = require.New(t)
		t1, err = NewTemplate(&types.Template{
			Handle: "invoice",
			Meta:   types.TemplateMeta{Short: "before"},
		})
	)

	req.NoError(err)

	// fields of the meta struct
	req.NoError(expr.Assign(t1, "meta.short", expr.Must(expr.NewString("after"))))
	req.Equal("after", t1.value.Meta.Short)

	req.NoError(expr.Assign(t1, "meta.headerTemplateID", expr.Must(expr.NewID(42))))
	req.Equal(uint64(42), t1.value.Meta.HeaderTemplateID)

	req.NoError(expr.Assign(t1, "meta.footerTemplateID", expr.Must(expr.NewID(43))))
	req.Equal(uint64(43), t1.value.Meta.FooterTemplateID)

	req.Error(expr.Assign(t1, "meta.unknown-field", expr.Must(expr.NewString("nope"))))

	// whole meta struct
	meta, err := NewTemplateMeta(types.TemplateMeta{Short: "whole", HeaderTemplateID: 99})
	req.NoError(err)
	req.NoError(expr.Assign(t1, "meta", meta))
	req.Equal("whole", t1.value.Meta.Short)
	req.Equal(uint64(99), t1.value.Meta.HeaderTemplateID)

	// meta from a map, the way it comes in from a workflow
	fromMap, err := NewTemplateMeta(map[string]interface{}{"short": "mapped", "footerTemplateID": "13"})
	req.NoError(err)
	req.NoError(expr.Assign(t1, "meta", fromMap))
	req.Equal("mapped", t1.value.Meta.Short)
	req.Equal(uint64(13), t1.value.Meta.FooterTemplateID)

	// other fields still assign
	req.NoError(expr.Assign(t1, "handle", expr.Must(expr.NewString("receipt"))))
	req.Equal("receipt", t1.value.Handle)
	req.Error(expr.Assign(t1, "some-unexisting-field", expr.Must(expr.NewString("nope"))))
}

// Assigning through a scope, the way workflow expression steps do it
func TestTemplate_metaAssignInScope(t *testing.T) {
	var (
		req     = require.New(t)
		t1, err = NewTemplate(&types.Template{Handle: "invoice"})
		scope   = &expr.Vars{}
	)

	req.NoError(err)
	req.NoError(scope.Set("template", t1))

	req.NoError(expr.Assign(scope, "template.meta.headerTemplateID", expr.Must(expr.NewID(42))))
	req.NoError(expr.Assign(scope, "template.meta.short", expr.Must(expr.NewString("scoped"))))

	selected, err := scope.Select("template")
	req.NoError(err)

	tpl, err := CastToTemplate(selected)
	req.NoError(err)
	req.Equal(uint64(42), tpl.Meta.HeaderTemplateID)
	req.Equal("scoped", tpl.Meta.Short)
}

func TestCastToRbacResource(t *testing.T) {
	var (
		req = require.New(t)
	)

	t.Run("string to RbacResource", func(t *testing.T) {
		resourceString := "corteza::system:user/461133310995726337"
		resource, err := CastToRbacResource(resourceString)

		req.NoError(err)
		req.NotNil(resource)
		req.Equal(resourceString, resource.RbacResource())
	})

	t.Run("existing RbacResource", func(t *testing.T) {
		originalResource := rbac.NewResource("corteza::system:role/123")
		resource, err := CastToRbacResource(originalResource)

		req.NoError(err)
		req.Equal(originalResource, resource)
	})

	t.Run("RbacResource expression type", func(t *testing.T) {
		originalResource := rbac.NewResource("corteza::system:role/123")
		rbacRes, err := NewRbacResource(originalResource)
		req.NoError(err)

		resource, err := CastToRbacResource(rbacRes)
		req.NoError(err)
		req.Equal(originalResource, resource)
	})

	t.Run("invalid type", func(t *testing.T) {
		resource, err := CastToRbacResource(123)
		req.Error(err)
		req.Nil(resource)
		req.Contains(err.Error(), "unable to cast type int to")
	})
}

func TestAgent_Expr(t *testing.T) {
	var (
		req   = require.New(t)
		a, _  = NewAgent(&types.Agent{Handle: "guide", Meta: types.AgentMeta{Short: "Catalogue Guide"}})
		scope = &expr.Vars{}
	)

	req.NoError(scope.Set("agent", a))

	for path, want := range map[string]string{
		"agent.handle":     "guide",
		"agent.meta.short": "Catalogue Guide",
	} {
		eval, err := expr.NewParser().Parse(path)
		req.NoError(err)

		res, err := eval.Eval(context.Background(), scope)
		req.NoError(err, path)
		req.Equal(want, res, path)
	}
}

func TestTemplate_Expr(t *testing.T) {
	var (
		req    = require.New(t)
		tpl, _ = NewTemplate(&types.Template{Handle: "invoice", Meta: types.TemplateMeta{Short: "Invoice"}})
		scope  = &expr.Vars{}
	)

	req.NoError(scope.Set("template", tpl))

	for path, want := range map[string]string{
		"template.handle":     "invoice",
		"template.meta.short": "Invoice",
	} {
		eval, err := expr.NewParser().Parse(path)
		req.NoError(err)

		res, err := eval.Eval(context.Background(), scope)
		req.NoError(err, path)
		req.Equal(want, res, path)
	}
}

func TestAgent_metaAssign(t *testing.T) {
	var (
		req  = require.New(t)
		a, _ = NewAgent(&types.Agent{})
	)

	req.NoError(expr.Assign(a, "meta.short", expr.Must(expr.NewString("renamed"))))
	req.Equal("renamed", a.value.Meta.Short)
}

// An event with no old resource, such as "role created", hands the wrapper a
// typed nil; copying it must not dereference it.
func TestWrappersTakeATypedNil(t *testing.T) {
	r, err := NewRole((*types.Role)(nil))
	require.NoError(t, err)
	require.NotPanics(t, func() { _, _ = r.Clone() })

	u, err := NewUser((*types.User)(nil))
	require.NoError(t, err)
	require.NotPanics(t, func() { _, _ = u.Clone() })

	tpl, err := NewTemplate((*types.Template)(nil))
	require.NoError(t, err)
	require.NotPanics(t, func() { _, _ = tpl.Clone() })

	a, err := NewAgent((*types.Agent)(nil))
	require.NoError(t, err)
	require.NotPanics(t, func() { _, _ = a.Clone() })
}

func TestUserLabelsInWorkflowExpressions(t *testing.T) {
	var (
		req    = require.New(t)
		ctx    = context.Background()
		parser = expr.NewGvalParser()
		types_ = map[string]expr.Type{"Any": &expr.Any{}, "String": &expr.String{}, "Array": &expr.Array{}}
	)

	run := func(target, typ, ex string) *expr.Vars {
		user := &types.User{Labels: map[string]labelTypes.LabelValue{
			"keep":  {Val: "k"},
			"multi": {Values: []string{"x", "y"}},
		}}
		scope, err := expr.NewVars(map[string]expr.TypedValue{"user": expr.Must(NewUser(user))})
		req.NoError(err)

		e := &atypes.Expr{Target: target, Type: typ, Expr: ex}
		req.NoError(e.SetType(func(n string) (expr.Type, error) { return types_[n], nil }))
		req.NoError(parser.ParseEvaluators(e))

		out, err := atypes.ExprSet{e}.Eval(ctx, scope)
		req.NoError(err)
		return out
	}

	labels := func(out *expr.Vars) map[string]labelTypes.LabelValue {
		u, err := out.Select("user")
		req.NoError(err)
		return u.Get().(*types.User).Labels
	}

	res, err := run("result", "String", `user.labels["keep"].Val + user.labels.multi.Values[1]`).Select("result")
	req.NoError(err)
	req.Equal("ky", res.Get())

	u := labels(run("user.labels.dept", "String", `"sales"`))
	req.Equal(labelTypes.LabelValue{Val: "sales"}, u["dept"])
	req.Equal(labelTypes.LabelValue{Val: "k"}, u["keep"])

	u = labels(run("user.labels.tags", "Array", `["a", "b"]`))
	req.Equal(labelTypes.LabelValue{Values: []string{"a", "b"}}, u["tags"])
	req.Len(u, 3)

	u = labels(run("user.labels", "Any", `{"dept": "sales", "tags": ["a", "b"]}`))
	req.Equal(map[string]labelTypes.LabelValue{
		"dept": {Val: "sales"},
		"tags": {Values: []string{"a", "b"}},
	}, u)
}
