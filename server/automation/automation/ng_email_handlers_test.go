package automation

import (
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

type fakeEmailConstructReg struct {
	funcs []atypes.ConstructFunction
}

func (r *fakeEmailConstructReg) AddFunctions(ff ...atypes.ConstructFunction) {
	r.funcs = append(r.funcs, ff...)
}

func (r *fakeEmailConstructReg) AddTriggers(tt ...atypes.ConstructTrigger) {}

func constructRefs(ff []atypes.ConstructFunction) []string {
	out := make([]string, len(ff))
	for i := range ff {
		out[i] = ff[i].Ref
	}
	return out
}

// Constructing the handler must register the email construct function so it
// reaches the TAQ catalogue; an empty register() leaves it invisible.
func TestNgEmailHandler_RegistersSendEmail(t *testing.T) {
	req := require.New(t)

	reg := &fakeEmailConstructReg{}
	NgEmailHandler(reg)

	req.Contains(constructRefs(reg.funcs), "ngEmailSend")
}
