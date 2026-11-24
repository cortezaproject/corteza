package envoy

import (
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
)

func TestModuleFieldsKeepTheOrderOfTheDocument(t *testing.T) {
	names := []string{"name", "email", "company", "status"}
	nn := envoyx.NodeSet{{ResourceType: types.ModuleResourceType, Resource: &types.Module{}}}
	for _, name := range names {
		nn = append(nn, &envoyx.Node{
			ResourceType: types.ModuleFieldResourceType,
			Resource:     &types.ModuleField{Name: name},
		})
	}

	out, err := (&auxYamlDoc{}).postProcessNestedModuleNodes(nn)
	if err != nil {
		t.Fatal(err)
	}

	for i, n := range out[1:] {
		f := n.Resource.(*types.ModuleField)
		if f.Name != names[i] || f.Place != i {
			t.Errorf("field %d: got %s at place %d, want %s at place %d", i, f.Name, f.Place, names[i], i)
		}
	}
}
