package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStepSecrets(t *testing.T) {
	req := require.New(t)
	args := func() []*Expr {
		return []*Expr{
			{Target: "headerAuthBearer", Value: "bearer"},
			{ArgumentName: "headerAuthPassword", Expr: `"password"`},
			{Target: "headers", Value: map[string]any{"X-Api-Key": "k", "Accept": "json"}},
			{Target: "url", Value: "https://example.com"},
		}
	}

	t.Run("an export leaves out what is written out, keeps what is read from elsewhere", func(t *testing.T) {
		a := args()
		WithoutStepSecrets("httpRequestSend", a)
		req.Nil(a[0].Value)
		req.Empty(a[1].Expr)
		req.Equal(map[string]any{"Accept": "json"}, a[2].Value)
		req.Equal("https://example.com", a[3].Value)

		jwt := []*Expr{{Target: "secret", Value: "s"}, {Target: "payload", Value: "p"}}
		WithoutStepSecrets("jwtGenerate", jwt)
		req.Nil(jwt[0].Value)
		req.Equal("p", jwt[1].Value)

		oauth := []*Expr{{Target: "secret", Expr: "vars.clientSecret"}, {Target: "client", Value: "c"}}
		WithoutStepSecrets("oauth2Authenticate", oauth)
		req.Equal("vars.clientSecret", oauth[0].Expr)
		req.Equal("c", oauth[1].Value)

		other := []*Expr{{Target: "secret", Value: "s"}}
		WithoutStepSecrets("composeRecordsSearch", other)
		req.Equal("s", other[0].Value, "only the functions known to hold a credential")
	})

	t.Run("an update gets back what it left out, and keeps what it carries", func(t *testing.T) {
		a := args()
		WithoutStepSecrets("httpRequestSend", a)
		a[1].Expr = `"from the file"`
		KeepStepSecrets("httpRequestSend", a, args())
		req.Equal("bearer", a[0].Value)
		req.Equal(`"from the file"`, a[1].Expr)
		req.Equal(map[string]any{"Accept": "json", "X-Api-Key": "k"}, a[2].Value)
	})

	t.Run("a step is matched by ID and function", func(t *testing.T) {
		stored := &Workflow{Steps: WorkflowStepSet{{ID: 1, Ref: "jwtGenerate", Arguments: []*Expr{{Target: "secret", Value: "s"}}}}}
		same := &Workflow{Steps: WorkflowStepSet{{ID: 1, Ref: "jwtGenerate", Arguments: []*Expr{{Target: "secret"}}}}}
		same.KeepSecrets(stored)
		req.Equal("s", same.Steps[0].Arguments[0].Value)

		moved := &Workflow{Steps: WorkflowStepSet{{ID: 2, Ref: "jwtGenerate", Arguments: []*Expr{{Target: "secret"}}}}}
		moved.KeepSecrets(stored)
		req.Nil(moved.Steps[0].Arguments[0].Value)
	})
}
