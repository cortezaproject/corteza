package envoy

import (
	"context"
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func (d StoreDecoder) extendDecoder(ctx context.Context, s store.Storer, dl dal.FullService, _ envoyx.DecodeParams, rt string, nodes map[string]*envoyx.Node, f envoyx.ResourceFilter) (out envoyx.NodeSet, err error) {
	switch rt {
	case types.SettingValueResourceType:
		return d.decodeSettingValue(ctx, s, dl, types.SettingsFilter{})
	}
	return
}

// extendedDalConnectionDecoder masks the credentials of every data source
// decoded: they stay on this instance
func (d StoreDecoder) extendedDalConnectionDecoder(ctx context.Context, s store.Storer, dl dal.FullService, f types.DalConnectionFilter, base envoyx.NodeSet) (out envoyx.NodeSet, err error) {
	for _, b := range base {
		b.Resource.(*types.DalConnection).WithoutSecrets()
	}
	return
}

func (d StoreDecoder) decodeSettingValue(ctx context.Context, s store.Storer, dl dal.FullService, f types.SettingsFilter) (out envoyx.NodeSet, err error) {
	// @todo this might need to be improved.
	//       Currently, no resource is vast enough to pose a problem.
	rr, _, err := store.SearchSettingValues(ctx, s, f)
	if err != nil {
		return
	}

	for _, r := range rr {
		if !ExportableSetting(r) {
			continue
		}

		var n *envoyx.Node
		n, err = SettingValueToEnvoyNode(r)
		if err != nil {
			return
		}
		out = append(out, n)
	}

	return
}

var (
	// exportableSettingPrefixes name the settings that configure what an
	// instance shows and does, as opposed to how it connects, signs in and
	// keeps secrets, which stay with the instance
	exportableSettingPrefixes = []string{"ui.", "compose.", "privacy.mask."}

	secretSettingParts = []string{"secret", "password", "token", "key", "credential"}
)

// ExportableSetting tells whether a setting leaves the instance on export: an
// instance-wide setting of an allowed group whose name does not hold a secret
func ExportableSetting(r *types.SettingValue) bool {
	if r.OwnedBy > 0 {
		return false
	}
	name := strings.ToLower(r.Name)
	for _, part := range secretSettingParts {
		if strings.Contains(name, part) {
			return false
		}
	}
	for _, prefix := range exportableSettingPrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func SettingValueToEnvoyNode(r *types.SettingValue) (node *envoyx.Node, err error) {
	// SettingValues don't have references so it can be omitted

	node = &envoyx.Node{
		Resource:     r,
		ResourceType: types.SettingValueResourceType,
		Identifiers: envoyx.MakeIdentifiers(
			r.Name,
		),
	}
	return
}

func (d StoreDecoder) extendedApigwRouteDecoder(ctx context.Context, s store.Storer, dl dal.FullService, f types.ApigwRouteFilter, base envoyx.NodeSet) (out envoyx.NodeSet, err error) {
	for _, b := range base {
		route := b.Resource.(*types.ApigwRoute)

		filters, err := d.decodeApigwFilter(ctx, s, dl, types.ApigwFilterFilter{
			RouteID: route.ID,
		})
		if err != nil {
			return nil, err
		}

		out = append(out, filters...)
	}

	return
}

func decodeAuthClientRefs(c *types.AuthClient) (refs map[string]envoyx.Ref) {
	refs = make(map[string]envoyx.Ref, 4)

	if c.Security.ImpersonateUser > 0 {
		refs["Security.ImpersonateUser"] = envoyx.Ref{
			ResourceType: types.UserResourceType,
			Identifiers:  envoyx.MakeIdentifiers(c.Security.ImpersonateUser),
		}
	}

	roleSliceToRefs(refs, "Security.PermittedRoles", c.Security.PermittedRoles)
	roleSliceToRefs(refs, "Security.ProhibitedRoles", c.Security.ProhibitedRoles)
	roleSliceToRefs(refs, "Security.ForcedRoles", c.Security.ForcedRoles)

	return
}

func roleSliceToRefs(refs map[string]envoyx.Ref, k string, rr []string) {
	for i, r := range rr {
		refs[fmt.Sprintf("%s.%d.RoleID", k, i)] = envoyx.Ref{
			ResourceType: types.RoleResourceType,
			Identifiers:  envoyx.MakeIdentifiers(r),
		}
	}
}
