package rbac

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnforceRuleGuard_BypassRole(t *testing.T) {
	const (
		bypassID = 910001
		plainID  = 910002
		res      = "corteza::system:role/*"
	)

	prev := isBypassRole
	isBypassRole = func(roleID uint64) bool { return roleID == bypassID }
	t.Cleanup(func() { isBypassRole = prev })

	ctx := context.Background()

	t.Run("refuses an allow on a bypass role", func(t *testing.T) {
		require.Error(t, EnforceRuleGuard(ctx, AllowRule(bypassID, res, "read")))
	})

	t.Run("refuses a deny on a bypass role", func(t *testing.T) {
		require.Error(t, EnforceRuleGuard(ctx, DenyRule(bypassID, res, "read")))
	})

	t.Run("refuses the whole write when one rule is on a bypass role", func(t *testing.T) {
		require.Error(t, EnforceRuleGuard(ctx, AllowRule(plainID, res, "read"), AllowRule(bypassID, res, "read")))
	})

	t.Run("lets an inherit clear a rule on a bypass role", func(t *testing.T) {
		require.NoError(t, EnforceRuleGuard(ctx, InheritRule(bypassID, res, "read")))
	})

	t.Run("passes rules on any other role", func(t *testing.T) {
		require.NoError(t, EnforceRuleGuard(ctx, AllowRule(plainID, res, "read"), DenyRule(plainID, res, "update")))
	})
}
