package automation

import (
	"context"
	"io"
	"strings"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type fakeTemplateService struct {
	renderedID   uint64
	renderedType string
	renderedVars map[string]interface{}
	out          string
}

func (f *fakeTemplateService) Render(_ context.Context, id uint64, dstType string, vars map[string]interface{}, _ map[string]string, _ types.TemplateRenderAux) (io.ReadSeeker, error) {
	f.renderedID = id
	f.renderedType = dstType
	f.renderedVars = vars
	return strings.NewReader(f.out), nil
}

func (f *fakeTemplateService) FindByID(context.Context, uint64) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) FindByHandle(context.Context, string) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) FindByAny(context.Context, interface{}) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) Search(context.Context, types.TemplateFilter) (types.TemplateSet, types.TemplateFilter, error) {
	return nil, types.TemplateFilter{}, nil
}
func (f *fakeTemplateService) Create(context.Context, *types.Template) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) Update(context.Context, *types.Template) (*types.Template, error) {
	return nil, nil
}
func (f *fakeTemplateService) DeleteByID(context.Context, uint64) error   { return nil }
func (f *fakeTemplateService) UndeleteByID(context.Context, uint64) error { return nil }

// renderTemplateEmail must render the named template as HTML with the given
// variables and carry the headers onto the message.
func TestNgTemplatesHandler_RenderTemplateEmail(t *testing.T) {
	req := require.New(t)

	fake := &fakeTemplateService{out: "<p>Hello Ada</p>"}
	h := ngTemplatesHandler{h: &templatesHandler{tSvc: fake}}

	msg, err := h.renderTemplateEmail(
		context.Background(),
		42,
		map[string]interface{}{"name": "Ada"},
		map[string]string{"To": "a@b.co", "Subject": "Hi"},
		"", nil,
	)
	req.NoError(err)
	req.NotNil(msg)

	req.Equal(uint64(42), fake.renderedID)
	req.Equal("text/html", fake.renderedType)
	req.Equal("Ada", fake.renderedVars["name"])

	req.Equal([]string{"a@b.co"}, msg.GetHeader("To"))
	req.Equal([]string{"Hi"}, msg.GetHeader("Subject"))
}

// The variables field saves one Expr per row (targeted), so the merger must fold
// those rows back into a single nested Vars the handler reads as *expr.Vars.
// Without the fold the rows are dropped and the field reads back empty.
func TestNgTemplatesHandler_SendFromTemplateMergesVariables(t *testing.T) {
	req := require.New(t)

	merger := ngTemplatesHandler{}.SendFromTemplate().ArgsMerger
	req.NotNil(merger, "SendFromTemplate must fold variable rows")

	args := atypes.ExprSet{
		{ArgumentName: "subject", Value: "Hi"},
		{ArgumentName: "variables", Target: "name"},
		{ArgumentName: "variables", Target: "order.total"},
	}
	raw := []expr.TypedValue{
		expr.Must(expr.NewString("Hi")),
		expr.Must(expr.NewString("Ada")),
		expr.Must(expr.NewString("42")),
	}

	merged, err := merger(context.Background(), args, raw)
	req.NoError(err)

	// subject passes through untouched
	s, err := expr.CastToString(expr.Must(expr.Select(merged, "subject")).Get())
	req.NoError(err)
	req.Equal("Hi", s)

	// variables round-trips as the nested Vars the handler reads via Dict()
	vv, ok := expr.Must(expr.Select(merged, "variables")).(*expr.Vars)
	req.True(ok, "variables must fold into a *expr.Vars")
	dict := vv.Dict()

	name, err := expr.CastToString(dict["name"])
	req.NoError(err)
	req.Equal("Ada", name)

	order, ok := dict["order"].(map[string]interface{})
	req.True(ok, "dotted targets must nest")
	total, err := expr.CastToString(order["total"])
	req.NoError(err)
	req.Equal("42", total)
}

// The send-from-template function must register under the Email group so it sits
// in the same folder as Send Email.
func TestNgTemplatesHandler_SendFromTemplateInEmailGroup(t *testing.T) {
	req := require.New(t)

	reg := &fakeTemplatesConstructReg{}
	NgTemplatesHandler(reg, nil, nil, nil)

	var found bool
	for _, f := range reg.funcs {
		if f.Ref == "ngEmailSendFromTemplate" {
			found = true
			req.Contains(f.Groups, "Email")
		}
	}
	req.True(found, "ngEmailSendFromTemplate must be registered")
}
