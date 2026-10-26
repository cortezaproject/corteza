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

// Only Find Attachment and Create Attachment are exposed in the TAQ picker; the
// delete and open/preview functions stay defined but out of the catalogue.
func TestNgAttachmentHandler_RegistersFunctions(t *testing.T) {
	req := require.New(t)

	reg := &fakeAttachmentConstructReg{}
	NgAttachmentHandler(reg, nil, nil, nil, nil)

	refs := attachmentConstructRefs(reg.funcs)
	req.ElementsMatch([]string{"attachmentLookup", "attachmentCreate", "attachmentCreateFromStep"}, refs)
	req.NotContains(refs, "attachmentDelete")
	req.NotContains(refs, "attachmentOpenOriginal")
	req.NotContains(refs, "attachmentOpenPreview")
}
