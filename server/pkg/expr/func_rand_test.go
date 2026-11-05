package expr

import (
	"context"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

var urlSafe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// A token is URL-safe, as long as its bytes say, and never the same twice.
func TestRandomToken(t *testing.T) {
	tok, err := RandomToken()
	require.NoError(t, err)
	require.Len(t, tok, 43, "32 bytes are 43 characters of unpadded base64")
	require.Regexp(t, urlSafe, tok)

	short, err := RandomToken(16)
	require.NoError(t, err)
	require.Len(t, short, 22)

	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		tok, err := RandomToken()
		require.NoError(t, err)
		require.False(t, seen[tok], "a token came out twice")
		seen[tok] = true
	}
}

// Too few bytes to be a secret, or more than any link needs, is refused.
func TestRandomToken_Bounds(t *testing.T) {
	for _, n := range []int{0, 8, 15, 65, 100} {
		_, err := RandomToken(n)
		require.Error(t, err, "%d bytes", n)
	}
	_, err := RandomToken(16, 32)
	require.Error(t, err)
}

// randomToken() in an expression gives the same kind of token.
func TestRandomToken_InExpressions(t *testing.T) {
	eval, err := NewParser().Parse(`randomToken()`)
	require.NoError(t, err)
	out, err := eval.Eval(context.Background(), EmptyVars())
	require.NoError(t, err)
	require.Len(t, out.(string), 43)
	require.Regexp(t, urlSafe, out.(string))

	eval, err = NewParser().Parse(`randomToken(8)`)
	require.NoError(t, err)
	_, err = eval.Eval(context.Background(), EmptyVars())
	require.Error(t, err)
}
