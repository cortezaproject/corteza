package agentic

import (
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a person's roles are listed once each, with how they hold them:
// directly, through their user group, or both.
// Example: Finance held directly and Ops through the group read as
// Finance "direct", Ops "group"; a role held both ways reads "direct and group".
func TestUserRoles(t *testing.T) {
	finance := &sysTypes.Role{ID: 1, Name: "Finance", Handle: "finance"}
	ops := &sysTypes.Role{ID: 2, Name: "Ops", Handle: "ops"}
	staff := &sysTypes.Role{ID: 3, Name: "Staff", Handle: "staff"}

	require.Equal(t, []userRole{
		{RoleID: "1", Name: "Finance", Handle: "finance", Via: "direct"},
		{RoleID: "3", Name: "Staff", Handle: "staff", Via: "direct and group"},
		{RoleID: "2", Name: "Ops", Handle: "ops", Via: "group"},
	}, userRoles(sysTypes.RoleSet{finance, staff}, sysTypes.RoleSet{ops, staff}))

	require.Equal(t, []userRole{}, userRoles(nil, nil))
}

// TL;DR: a search text that is a user ID and nothing else reads as that ID.
// Example: "523397456327868417" is user 523397456327868417; "Ana 12" is text.
func TestQueryUserID(t *testing.T) {
	id, ok := queryUserID(" 523397456327868417 ")
	require.True(t, ok)
	require.Equal(t, uint64(523397456327868417), id)

	for _, q := range []string{"", "0", "Ana", "Ana 12", "12a", "-12", "99999999999999999999999"} {
		_, ok := queryUserID(q)
		require.False(t, ok, q)
	}
}
