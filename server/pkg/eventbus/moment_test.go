package eventbus

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMoment(t *testing.T) {
	require.Equal(t, " before a record was created", Moment("beforeCreate", "compose:record"))
	require.Equal(t, " after a user was updated", Moment("afterUpdate", "system:user"))
	require.Equal(t, " before an attachment was deleted", Moment("beforeDelete", "compose:attachment"))
	require.Equal(t, "", Moment("onManual", "compose:record"))
	require.Equal(t, "", Moment("beforeSend", "system:mail"))
}
