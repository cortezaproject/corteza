package rbac

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/auth"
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

// EnforceRuleGuard refuses rules on a bypass role, then runs the installed
// guard; with none installed every other write passes.
func EnforceRuleGuard(ctx context.Context, rules ...*Rule) error {
	if err := refuseBypassRules(rules...); err != nil {
		return err
	}

	if ruleGuard == nil {
		return nil
	}

	return ruleGuard(ctx, rules...)
}

var isBypassRole = func(roleID uint64) bool {
	return auth.BypassRoles().FindByID(roleID) != nil
}

// refuseBypassRules refuses an allow or deny on a bypass role: its members are
// allowed every operation before any rule is read, so a rule there is never
// checked. An inherit removes a rule and passes.
func refuseBypassRules(rules ...*Rule) error {
	for _, r := range rules {
		if r == nil || r.Access == Inherit {
			continue
		}

		if isBypassRole(r.RoleID) {
			return fmt.Errorf(
				"refused: role %d bypasses permission checks and is allowed every operation, so it takes no rules. Nothing was changed",
				r.RoleID,
			)
		}
	}

	return nil
}
