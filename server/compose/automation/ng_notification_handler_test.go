package automation

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
)

func TestRecordArgAsID(t *testing.T) {
	req := require.New(t)

	rec, err := NewComposeRecord(&types.Record{ID: 42})
	req.NoError(err)
	in, err := expr.NewVars(map[string]expr.TypedValue{"record": rec})
	req.NoError(err)

	req.NoError(recordArgAsID(in))
	args := &notificationSendRecordArgs{}
	req.NoError(in.Decode(args), "a whole record decodes as its ID")
	req.Equal(uint64(42), args.Record)

	id, err := expr.NewID(uint64(7))
	req.NoError(err)
	in, err = expr.NewVars(map[string]expr.TypedValue{"record": id})
	req.NoError(err)
	req.NoError(recordArgAsID(in))
	req.NoError(in.Decode(args))
	req.Equal(uint64(7), args.Record, "an ID is kept")

	in, err = expr.NewVars(map[string]expr.TypedValue{})
	req.NoError(err)
	req.NoError(recordArgAsID(in), "no record is fine")
}
