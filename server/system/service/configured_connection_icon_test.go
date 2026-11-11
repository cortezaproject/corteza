package service

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
)

func TestConnectorStepsCarryAGroupIcon(t *testing.T) {
	op := types.ConnectionOperation{Handle: "send"}

	withLogo := operationToFunction(types.Connection{ID: 1, Meta: types.ConnectionMeta{Short: "Gmail", Icon: "gmail"}}, nil, op)
	if g := withLogo.GroupIcon; g == nil || g.Type != "brand" || g.Value != "gmail" {
		t.Fatalf("connector with a logo: group icon %+v, want brand gmail", g)
	}

	noLogo := operationToFunction(types.Connection{ID: 2, Meta: types.ConnectionMeta{Short: "Acme CRM"}}, nil, op)
	if g := noLogo.GroupIcon; g == nil || g.Type != "name" || g.Value != "link" {
		t.Fatalf("connector without a logo: group icon %+v, want name link", g)
	}
}
