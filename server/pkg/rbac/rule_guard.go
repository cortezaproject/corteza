package rbac

import (
	"context"
)

// RuleGuard refuses a rule write on grounds the rules themselves cannot show,
// such as the state of the project a role belongs to. It sees every rule of
// one write before any is stored.
type RuleGuard func(ctx context.Context, rules ...*Rule) error

var ruleGuard RuleGuard

// SetRuleGuard installs the guard every component's Grant consults; nil
// removes it.
func SetRuleGuard(g RuleGuard) {
	ruleGuard = g
}

// EnforceRuleGuard runs the installed guard; with none installed every write
// passes.
func EnforceRuleGuard(ctx context.Context, rules ...*Rule) error {
	if ruleGuard == nil {
		return nil
	}

	return ruleGuard(ctx, rules...)
}
