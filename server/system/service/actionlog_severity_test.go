package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/system/types"
)

// A failed action is logged at the severity its error declares, and an error
// from elsewhere at the service's default error severity. Its description is
// the error's own log message, or says the action failed.
func TestRecordAction_Failure(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want actionlog.Severity
		desc string
	}{
		"declared on the error":  {RoleErrNotFound(), actionlog.Warning, "failed: looked-up for a readers"},
		"service error default":  {RoleErrNotAllowedToRead(), actionlog.Warning, "failed to read readers; insufficient permissions"},
		"generic error":          {RoleErrGeneric(), actionlog.Error, "failed to complete request due to internal error"},
		"error from another pkg": {fmt.Errorf("boom"), actionlog.Warning, "failed: looked-up for a readers"},
	} {
		log := &recordingActionlog{}
		svc := role{actionlog: log}

		props := &roleActionProps{role: &types.Role{ID: 7, Handle: "readers"}}
		require.Error(t, svc.recordAction(context.Background(), props, RoleActionLookup, tc.err), name)
		require.Len(t, log.recorded, 1, name)
		require.Equal(t, tc.want, log.recorded[0].Severity, name)
		require.Equal(t, tc.desc, log.recorded[0].Description, name)
	}
}

// A failed action names what it could not reach by the type and ID it was
// asked for, or by its type alone, never by a placeholder or a struct.
func TestRecordAction_FailureSubject(t *testing.T) {
	for name, tc := range map[string]struct {
		props *roleActionProps
		desc  string
	}{
		"only the ID known": {&roleActionProps{role: &types.Role{ID: 7}}, "failed: looked-up for a role 7"},
		"nothing known":     {&roleActionProps{}, "failed: looked-up for a role"},
	} {
		log := &recordingActionlog{}
		svc := role{actionlog: log}

		require.Error(t, svc.recordAction(context.Background(), tc.props, RoleActionLookup, RoleErrNotFound()), name)
		require.Len(t, log.recorded, 1, name)
		require.Equal(t, tc.desc, log.recorded[0].Description, name)
	}

	att := attachmentActionProps{attachment: &types.Attachment{ID: 5}}
	require.Equal(t, "deleted attachment 5", att.Format("deleted {{attachment}}", nil))
}

// A message that names a field of a subject nobody set reads as the subject's
// noun, never as the placeholder; a set subject still gives the field.
func TestActionProps_FieldOfAMissingSubject(t *testing.T) {
	msg := "credentials {{credentials.kind}} linked to {{user.handle}} in {{role.name}}"

	require.Equal(t, "credentials credentials linked to user in role", authActionProps{}.Format(msg, nil))

	set := authActionProps{
		credentials: &types.Credential{Kind: "password"},
		user:        &types.User{Handle: "wren"},
		role:        &types.Role{Name: "Keepers"},
	}
	require.Equal(t, "credentials password linked to wren in Keepers", set.Format(msg, nil))
	require.NotContains(t, authActionProps{user: &types.User{Handle: "wren"}}.Format(msg, nil), "{{")
}
