package types

import (
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/expr"
)

type (
	ParamSet []*Param
	Param    struct {
		ArgumentName string     `json:"argumentName,omitempty"`
		Name         string     `json:"name,omitempty"`
		Types        []string   `json:"types,omitempty"`
		Required     bool       `json:"required,omitempty"`
		IsArray      bool       `json:"isArray,omitempty"`
		Aggregate    bool       `json:"aggregate,omitempty"`
		Meta         *ParamMeta `json:"meta,omitempty"`
	}

	ParamMeta struct {
		Label       string                 `json:"label,omitempty"`
		Description string                 `json:"description,omitempty"`
		Visual      map[string]interface{} `json:"visual,omitempty"`
	}

	paramOpt func(p *Param)
)

func NewParam(name string, opts ...paramOpt) *Param {
	p := &Param{Name: name}
	for _, opt := range opts {
		opt(p)
	}

	return p
}

func Required(p *Param) { p.Required = !p.Required }
func IsArray(p *Param)  { p.IsArray = !p.IsArray }

func Types(tt ...expr.Type) paramOpt {
	return func(p *Param) {
		for _, t := range tt {
			p.Types = append(p.Types, t.Type())
		}
	}
}

func (p Param) HasType(t string) bool {
	for i := range p.Types {
		if p.Types[i] == t {
			return true
		}
	}
	return false
}

func (set ParamSet) GetByName(name string) *Param {
	for _, p := range set {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func (set ParamSet) GetByArgumentName(name string) *Param {
	for _, p := range set {
		if p.ArgumentName == name {
			return p
		}
	}
	return nil
}

// paramArgKey resolves the identifier used to pair a parameter with an argument
// expression. NG automation keys params by ArgumentName; legacy functions only
// set Name. Fall back to Name so both stay matchable.
func paramArgKey(p *Param) string {
	if p.ArgumentName != "" {
		return p.ArgumentName
	}
	return p.Name
}

func (set ParamSet) getByArgKey(key string) *Param {
	for _, p := range set {
		if paramArgKey(p) == key {
			return p
		}
	}
	return nil
}

// VerifyArguments validates (at compile-time) input data (arguments): every
// argument names a parameter, has a type it takes, and no required parameter
// is left out
func (set ParamSet) VerifyArguments(ee ExprSet) error {
	if err := set.VerifyArgumentTypes(ee); err != nil {
		return err
	}

	for _, p := range set {
		if p.Required && ee.getByArgKey(paramArgKey(p)) == nil {
			return fmt.Errorf("parameter %s is required", paramArgKey(p))
		}
	}

	return nil
}

// PresentArguments drops the arguments read from an absent scope — a nil entry
// in scope, a trigger that did not start the run — so an optional parameter is
// left out, and refuses when that leaves a required parameter without a value
func (set ParamSet) PresentArguments(ee ExprSet, scope map[string]*expr.Vars) (ExprSet, error) {
	absent := func(e *Expr) bool {
		vv, has := scope[e.Scope]
		return has && vv == nil
	}

	out := make(ExprSet, 0, len(ee))
	dropped := make(map[string]string)
	for _, e := range ee {
		if absent(e) {
			dropped[exprArgKey(e)] = e.Scope
			continue
		}
		out = append(out, e)
	}

	if len(dropped) == 0 {
		return ee, nil
	}

	for _, p := range set {
		key := paramArgKey(p)
		if from, was := dropped[key]; was && p.Required && out.getByArgKey(key) == nil {
			return nil, fmt.Errorf("parameter %s is required, but %s did not start this run", key, from)
		}
	}

	return out, nil
}

// MissingRequired lists the required parameters no argument gives a value:
// left out, or given only an empty value, expression and source
func (set ParamSet) MissingRequired(ee ExprSet) (out []string) {
	for _, p := range set {
		if !p.Required {
			continue
		}

		given := false
		for _, e := range ee {
			if exprArgKey(e) == paramArgKey(p) && !e.IsBlank() {
				given = true
				break
			}
		}

		if !given {
			out = append(out, paramArgKey(p))
		}
	}

	return out
}

// VerifyArgumentTypes checks that every argument names a parameter and has a
// type it takes; it does not check that required parameters are given
func (set ParamSet) VerifyArgumentTypes(ee ExprSet) error {
	for _, e := range ee {
		if set.getByArgKey(exprArgKey(e)) == nil {
			return fmt.Errorf("unknown parameter %s is used", exprArgKey(e))

		}
	}

	for _, p := range set {
		e := ee.getByArgKey(paramArgKey(p))

		if e == nil {
			continue
		}

		// Aggregate params collect multiple scalar expressions into an Array server-side;
		// skip the type check for their individual elements.
		if p.Aggregate {
			continue
		}

		if !p.HasType(e.Type) && !p.HasType(expr.Any{}.Type()) {
			msg := "incompatible argument type '%s' for parameter '%s', expecting %s"
			if len(p.Types) > 1 {
				msg = "incompatible argument type '%s' for parameter '%s', expecting one of %s"
			}

			return fmt.Errorf(
				msg,
				e.Type, paramArgKey(p),
				strings.Join(p.Types, ", "),
			)
		}

		// @todo check if target holds set-of values (array of values)
		//       this could be implemented by generic wrapping type that would
		//       enable
	}

	return nil
}

// CheckArguments validates (at compile-time) input data (arguments)
func (set ParamSet) VerifyResults(ee ExprSet) error {
	for _, e := range ee {
		if len(e.Source) > 0 && set.GetByName(e.Source) == nil {
			return fmt.Errorf("unknown result %s is used", e.Source)
		}
	}

	for _, p := range set {
		e := ee.getByArgKey(paramArgKey(p))
		if e == nil {
			continue
		}

		if e.Type != "" && !p.HasType(e.Type) {
			return fmt.Errorf("incompatible type %s for result %s, expecting %s",
				e.Type, paramArgKey(p),
				strings.Join(p.Types, ", "),
			)
		}
	}

	return nil
}
