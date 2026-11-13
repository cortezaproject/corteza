package documents

import (
	"testing"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
)

// TL;DR: a search hit links to the webapp's own compose routes — a record on
// its module's page, a page, or a namespace's home — so opening it lands on
// that screen, not on Home.
func TestComposeSearchHitURLs(t *testing.T) {
	d := composeResources{opt: options.DiscoveryOpt{HumanDomain: "https://human.test"}}

	prev := modulePages
	modulePages = map[uint64]pageDetail{7: {namespaceSlug: "crm", pageID: 21}}
	t.Cleanup(func() { modulePages = prev })

	require.Equal(t, "https://human.test/compose/namespace/crm/pages/21/records/99",
		d.getUrlToResource(pageDetail{moduleID: 7, recordID: 99}))
	require.Equal(t, "https://human.test/compose/namespace/crm/pages/21",
		d.getUrlToResource(pageDetail{namespaceSlug: "crm", pageID: 21}))
	require.Equal(t, "https://human.test/compose/namespace/crm",
		d.getUrlToResource(pageDetail{namespaceSlug: "crm"}))
}
