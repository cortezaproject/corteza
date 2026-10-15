package automation

import (
	"context"
	"io"
	"strings"
	"testing"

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
