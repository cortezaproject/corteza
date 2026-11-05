package types

import (
	"context"
	"fmt"

	nx "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
)

type (
	// terminationStep ends a branch. Its arguments are what the run returns
	// when it ends there: one value per argument, named by its target.
	terminationStep struct {
		returns ExprSet
	}
)

// TerminationStep is an End step returning the given values; none returns
// nothing.
func TerminationStep(returns ...*Expr) (*terminationStep, error) {
	seen := make(map[string]bool, len(returns))
	for _, r := range returns {
		name := ReturnName(r)
		if name == "" {
			return nil, fmt.Errorf("a returned value has no name")
		}
		if seen[name] {
			return nil, fmt.Errorf("the End step returns %q twice", name)
		}
		seen[name] = true
	}

	return &terminationStep{returns: returns}, nil
}

// ReturnName is the name an End step's argument returns its value under.
func ReturnName(e *Expr) string {
	if e.Target != "" {
		return e.Target
	}
	return e.ArgumentName
}

// ExecN evaluates the returned values; ending the branch is the scheduler's
// and the runtime's.
func (t *terminationStep) ExecN(ctx context.Context, r *nx.ExecRequest) (nx.ExecResponse, error) {
	if len(t.returns) == 0 {
		return nil, nil
	}

	evaled, err := t.returns.EvalN(ctx, r.Scope)
	if err != nil {
		return nil, fmt.Errorf("returned values: %w", err)
	}

	out := make(map[string]expr.TypedValue, len(evaled))
	for i, e := range t.returns {
		out[ReturnName(e)] = evaled[i]
	}

	if r.Arguments == nil {
		r.Arguments = make(map[string]expr.TypedValue, len(out))
	}
	for k, v := range out {
		r.Arguments[k] = v
	}

	return expr.NewVars(out)
}
