package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
)

// A Record field's target is a module ID, of a module that exists, in the same
// project or a global one.
func TestCheckRecordFieldTargets(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	const projectA, projectB = 4001, 4002
	targetA := &types.Module{ID: 4101, NamespaceID: 4201, ProjectID: projectA, Handle: "room"}
	targetGlobal := &types.Module{ID: 4102, NamespaceID: 4202, Handle: "country"}
	require.NoError(t, store.CreateComposeModule(ctx, s, targetA))
	require.NoError(t, store.CreateComposeModule(ctx, s, targetGlobal))

	link := func(target any) *types.Module {
		return &types.Module{ID: 4103, Fields: types.ModuleFieldSet{
			{Name: "title", Kind: "String"},
			{Name: "room", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": target}},
		}}
	}
	id := func(m *types.Module) string { return strconv.FormatUint(m.ID, 10) }

	require.NoError(t, checkRecordFieldTargets(ctx, s, link(id(targetA)), projectA))
	require.NoError(t, checkRecordFieldTargets(ctx, s, link(id(targetGlobal)), projectB), "a global module is shared")
	require.NoError(t, checkRecordFieldTargets(ctx, s, link(""), projectA), "a field not yet pointed anywhere")
	require.NoError(t, checkRecordFieldTargets(ctx, s, link("4103"), projectA), "the module itself")

	require.ErrorContains(t, checkRecordFieldTargets(ctx, s, link("room"), projectA),
		`field "room" (Record): options.moduleID "room" is not a module ID`)
	require.ErrorContains(t, checkRecordFieldTargets(ctx, s, link("4999"), projectA), "names no module")
	require.ErrorContains(t, checkRecordFieldTargets(ctx, s, link(id(targetA)), projectB),
		"module 4101 belongs to project 4001, not to this module's project 4002")
}
