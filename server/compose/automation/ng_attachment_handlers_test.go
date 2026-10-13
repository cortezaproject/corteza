package automation

import (
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

type fakeAttachmentConstructReg struct {
	funcs []atypes.ConstructFunction
}

func (r *fakeAttachmentConstructReg) AddFunctions(ff ...atypes.ConstructFunction) {
	r.funcs = append(r.funcs, ff...)
}

func (r *fakeAttachmentConstructReg) AddTriggers(tt ...atypes.ConstructTrigger) {}

func attachmentConstructRefs(ff []atypes.ConstructFunction) []string {
	out := make([]string, len(ff))
	for i := range ff {
		out[i] = ff[i].Ref
	}
	return out
}

// Constructing the handler must register every attachment construct function so
// they reach the TAQ catalogue; an empty register() leaves them invisible.
func TestNgAttachmentHandler_RegistersFunctions(t *testing.T) {
	req := require.New(t)

	reg := &fakeAttachmentConstructReg{}
	NgAttachmentHandler(reg, nil, nil)

	refs := attachmentConstructRefs(reg.funcs)
	req.Subset(refs, []string{
		"attachmentLookup",
		"attachmentCreate",
		"attachmentDelete",
		"attachmentOpenOriginal",
		"attachmentOpenPreview",
	})
}
