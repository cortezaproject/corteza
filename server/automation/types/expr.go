package types

import (
	"context"
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/wfexec"
)

type (
	// Used for expression steps, arguments/results mapping and for input validation
	Expr struct {
		ArgumentName string `json:"argumentName"`

		// Scope defines where evaluation context of this expression
		//
		// Leave empty for global context
		Scope string `json:"scope,omitempty"`

		// Variable name to set results of the expression to
		Target string `json:"target"`

		// Source of the value / name of the variable from scope; if set value is copied target
		//
		// Takes precedence to value
		//
		Source string `json:"source,omitempty"`

		// Expression to evaluate over the input variables; results will be set to target
		//
		Expr string `json:"expr,omitempty"`

		// Raw value to be set to target
		//
		// If expression is set and fails, evaluation defaults to value and suppresses the error
		Value interface{} `json:"value,omitempty"`

		eval expr.Evaluable

		// Expected type of the input value
		Type string `json:"type,omitempty"`

		typ expr.Type

		// Set of tests that can be run before input is evaluated and result copied to scope
		Tests TestSet `json:"tests,omitempty"`
	}

	ExprSet []*Expr

	// WorkflowStepExpression is created from WorkflowStep with kind=expressions
	expressionsStep struct {
		wfexec.StepIdentifier
		Set ExprSet
	}
)

func NewExpr(target, typ, expr string) (e *Expr, err error) {
	return &Expr{Expr: expr, Target: target, Type: typ}, nil
}

func NewTypedExpr(target string, expr string, typ expr.Type) *Expr {
	return &Expr{Expr: expr, Target: target, typ: typ}
}

func (e *Expr) SetType(fn func(string) (expr.Type, error)) error {
	if typ, err := fn(e.Type); err != nil {
		return err
	} else {
		e.typ = typ
		return nil
	}
}

func (e Expr) GetExpr() string              { return e.Expr }
func (e *Expr) SetEval(eval expr.Evaluable) { e.eval = eval }
func (e Expr) Eval(ctx context.Context, scope *expr.Vars) (interface{}, error) {
	return e.eval.Eval(ctx, scope)
}
func (e Expr) Test(ctx context.Context, scope *expr.Vars) (bool, error) {
	return e.eval.Test(ctx, scope)
}

func (set ExprSet) GetByTarget(t string) *Expr {
	for _, e := range set {
		if e.Target == t {
			return e
		}
	}
	return nil
}

func (set ExprSet) GetByArgumentName(arg string) *Expr {
	for _, e := range set {
		if e.ArgumentName == arg {
			return e
		}
	}
	return nil
}

// exprArgKey mirrors paramArgKey: NG automation keys arguments by ArgumentName,
// legacy editor payloads only set Target. Fall back to Target so both match.
// ArgKey is the name an expression binds to as a step argument.
//
// ArgumentName is the real field; Target is accepted as a fallback because
// workflow expressions have always used it. Validation has honoured the
// fallback for as long as it has existed, so anything that consumes arguments
// must honour it too — the TAQ converter did not, which meant a target-only
// argument validated clean and then silently bound to nothing at run time.
func (e *Expr) ArgKey() string {
	if e.ArgumentName != "" {
		return e.ArgumentName
	}
	return e.Target
}

func exprArgKey(e *Expr) string { return e.ArgKey() }

// IsBlank reports an argument that gives nothing: no expression, no source and
// an empty value
func (e *Expr) IsBlank() bool {
	if strings.TrimSpace(e.Expr) != "" || strings.TrimSpace(e.Source) != "" {
		return false
	}

	switch v := e.Value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(v) == ""
	case []interface{}:
		return len(v) == 0
	}

	return false
}

func (set ExprSet) getByArgKey(key string) *Expr {
	for _, e := range set {
		if exprArgKey(e) == key {
			return e
		}
	}
	return nil
}

func (set ExprSet) Validate(ctx context.Context, in *expr.Vars) (TestSet, error) {
	var (
		out TestSet
		vv  TestSet
		err error

		// Copy/create scope
		scope = (&expr.Vars{}).MustMerge(in)
	)

	for _, e := range set {
		vv, err = e.Tests.Validate(ctx, scope)
		if err != nil {
			return nil, err
		}

		out = append(out, vv...)
	}

	return out, nil
}

// Eval on expression set (ExprSet) evaluates all expressions in the set and returns new scope with all set targets
func (set ExprSet) Eval(ctx context.Context, in *expr.Vars) (*expr.Vars, error) {
	var (
		err error

		// Copy input to scope
		scope = (&expr.Vars{}).MustMerge(in)

		// Prepare output scope
		out, _ = expr.NewVars(nil)

		knownType = func(p expr.Type) bool {
			return p != nil && p.Type() != expr.Any{}.Type() && p.Type() != expr.Unresolved{}.Type()
		}
	)

	for _, e := range set {
		if err = set.evalOne(ctx, scope, out, e, knownType); err != nil {
			// name the target so a failing argument or result can be found
			// among the step's parameters
			return nil, errors.Internal("could not evaluate %q: %s", e.Target, err.Error()).Wrap(err)
		}
	}

	return out, nil
}

// evalOne evaluates a single expression and assigns its result to the scope
// and the output; shared by all expressions of the set
func (set ExprSet) evalOne(ctx context.Context, scope, out *expr.Vars, e *Expr, knownType func(expr.Type) bool) (err error) {
	// Untyped evaluation result
	var value interface{} = e.Value

	if e.typ == nil {
		return errors.Internal("type for target %q not initialized", e.Target)
	}

	err = func() (err error) {
		if len(e.Source) > 0 {
			// Missing variable in scope is treated as an absent optional
			// input — leave value nil and let downstream casting produce
			// the zero typed value.
			if !scope.Has(e.Source) {
				return
			}

			value, err = expr.Select(scope, e.Source)
			return
		}

		if len(e.Expr) > 0 {
			if e.eval == nil {
				// no expression set, fallback to default value
				return errors.Internal("expression language for target %q not initialized", e.Target)
			} else if value, err = e.eval.Eval(ctx, scope); err != nil {
				return errors.Internal("expression %q failed: %s", e.Expr, err.Error()).Wrap(err)
			}
		}

		return
	}()

	if err != nil && e.Value == nil {
		return err
	}

	typedValue, is := value.(expr.TypedValue)
	if !is {
		// value to be assigned (evaled, copied..) is not typed!
		// try to figure out what we can do
		if !knownType(e.typ) {
			// Expression does not have type set
			if out.Has(e.Target) {
				t, _ := out.Select(e.Target)
				typedValue, err = t.Cast(value)
				if err != nil {
					return fmt.Errorf("cannot cast value %T to %s: %w", value, e.typ.Type(), err)
				}
			} else {
				typedValue, err = expr.Typify(value)
				if err != nil {
					return fmt.Errorf("cannot cast value %T to %s: %w", value, e.typ.Type(), err)
				}
			}
		} else if typedValue, err = e.typ.Cast(value); err != nil {
			return fmt.Errorf("cannot cast value %T to %s (target %s): %w", value, e.typ.Type(), e.Target, err)
		}
	}

	if !knownType(e.typ) && !knownType(typedValue) && typedValue.Type() != e.typ.Type() {
		// Both, expression & value have type set;
		// check if it's the same type or return an error
		return fmt.Errorf("cannot set to %q (type %s) value of type %s", e.Target, e.typ.Type(), typedValue.Type())
	}

	if e.typ != nil {

		// @note handling special case for when we're dealing with arrays but in reality
		//       we're expecting specific types (function results).
		//       If we're dealing with an array but the expression doesn't want an array,
		//       make it want an array.
		typ := e.typ
		array := &expr.Array{}
		if typedValue.Type() == array.Type() && typ.Type() != array.Type() {
			typ = array
		}

		if !knownType(typedValue) {
			// Expression has fixed type but value does not
			// cast the value of evaluation to type of the expressicason
			if typedValue, err = typ.Cast(value); err != nil {
				return err
			}
		} else if typ.Type() != typedValue.Type() && typ.Type() != (expr.Any{}).Type() {
			//
			if typedValue, err = typ.Cast(value); err != nil {
				return err
			}
		}
	}

	// Set result of the expression to scope
	//
	// Set() fn handles multi-level path (eg "base.level1.level2")
	// that can set result of the expression deep into scope's value
	if err = expr.Assign(scope, e.Target, typedValue); err != nil {
		return err
	}

	// Take base of the path (1st part) and
	// copy value of it to output scope
	//
	// This ensures us that the entire variable
	// from the original scope will be present in the output
	scope.Copy(out, expr.PathBase(e.Target))

	return nil
}

func (set ExprSet) EvalN(ctx context.Context, contexts map[string]*expr.Vars) ([]expr.TypedValue, error) {
	var (
		err error

		out = make([]expr.TypedValue, len(set))

		knownType = func(p expr.Type) bool {
			return p != nil && p.Type() != expr.Any{}.Type() && p.Type() != expr.Unresolved{}.Type()
		}
	)

	for i, e := range set {
		if out[i], err = set.evalNOne(ctx, contexts, e, knownType); err != nil {
			// name the target so a failing argument can be found among the
			// step's parameters
			return nil, errors.Internal("could not evaluate %q: %s", e.Target, err.Error()).Wrap(err)
		}
	}

	return out, nil
}

// evalNOne evaluates a single expression against the named contexts
func (set ExprSet) evalNOne(ctx context.Context, contexts map[string]*expr.Vars, e *Expr, knownType func(expr.Type) bool) (typedValue expr.TypedValue, err error) {
	// Untyped evaluation result
	var value interface{} = e.Value

	if e.typ == nil {
		return nil, errors.Internal("type for target %q not initialized", e.Target)
	}

	err = func() (err error) {
		evalScope, exists := contexts[e.Scope]
		if !exists {
			return errors.NotFound("scope %q does not exist", e.Scope)
		}

		// an absent scope (a trigger that did not start the run) gives no value
		if evalScope == nil {
			return
		}

		if len(e.Source) > 0 {
			// Missing variable in scope is treated as an absent optional
			// input — leave value nil and let downstream casting produce
			// the zero typed value.
			if !evalScope.Has(e.Source) {
				return
			}

			value, err = expr.Select(evalScope, e.Source)
			return
		}

		if len(e.Expr) > 0 {
			if e.eval == nil {
				// no expression set, fallback to default value
				return errors.Internal("expression language for target %q not initialized", e.Target)
			} else if value, err = e.eval.Eval(ctx, evalScope); err != nil {
				return errors.Internal("expression %q failed: %s", e.Expr, err.Error()).Wrap(err)
			}
		}

		return
	}()

	if err != nil && e.Value == nil {
		return nil, err
	}

	typedValue, is := value.(expr.TypedValue)
	if !is {
		// value to be assigned (evaled, copied..) is not typed!
		// try to figure out what we can do
		if !knownType(e.typ) {
			// Expression does not have type set
			typedValue, err = expr.Typify(value)
			if err != nil {
				return nil, fmt.Errorf("cannot cast value %T to %s: %w", value, e.typ.Type(), err)
			}
		} else if typedValue, err = e.typ.Cast(value); err != nil {
			return nil, fmt.Errorf("cannot cast value %T to %s (target %s): %w", value, e.typ.Type(), e.Target, err)
		}
	}

	if !knownType(e.typ) && !knownType(typedValue) && typedValue.Type() != e.typ.Type() {
		// Both, expression & value have type set;
		// check if it's the same type or return an error
		return nil, fmt.Errorf("cannot set to %q (type %s) value of type %s", e.Target, e.typ.Type(), typedValue.Type())
	}

	if e.typ != nil {

		// @note handling special case for when we're dealing with arrays but in reality
		//       we're expecting specific types (function results).
		//       If we're dealing with an array but the expression doesn't want an array,
		//       make it want an array.
		typ := e.typ
		array := &expr.Array{}
		if typedValue.Type() == array.Type() && typ.Type() != array.Type() {
			typ = array
		}

		if !knownType(typedValue) {
			// Expression has fixed type but value does not
			// cast the value of evaluation to type of the expression
			if typedValue, err = typ.Cast(value); err != nil {
				return nil, err
			}
		} else if typ.Type() != typedValue.Type() && typ.Type() != (expr.Any{}).Type() {
			//
			if typedValue, err = typ.Cast(value); err != nil {
				return nil, err
			}
		}
	}

	return typedValue, nil
}

func ExpressionsStep(ee ...*Expr) *expressionsStep {
	return &expressionsStep{Set: ee}
}

func (s expressionsStep) Exec(ctx context.Context, r *wfexec.ExecRequest) (wfexec.ExecResponse, error) {
	result, err := s.Set.Eval(ctx, r.Scope.MustMerge(r.Input))
	if err != nil {
		return nil, err
	}

	return result, nil
}
