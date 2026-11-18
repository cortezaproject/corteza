package envoy

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/require"
)

const promoAgentPages = `
namespace:
  crm:
    name: CRM
    enabled: true
    pages:
      desk:
        title: Desk
        blocks:
          - title: Ask
            kind: AgentChat
            options:
              defaultAgentID: "%[1]s"
              allowedAgentIDs: ["%[1]s", "%[2]s"]
          - title: Inbox
            kind: ChatbotInbox
            options:
              chatbotIDs: ["%[3]s"]
`

func promoAgent(ctx context.Context, t *testing.T, handle string, projectID uint64) *systemTypes.Agent {
	a := &systemTypes.Agent{ID: id.Next(), Handle: handle, ProjectID: projectID}
	require.NoError(t, store.CreateAgent(ctx, defaultStore, a))
	t.Cleanup(func() { _ = store.DeleteAgentByID(ctx, defaultStore, a.ID) })
	return a
}

func promoChatbot(ctx context.Context, t *testing.T, handle string, projectID uint64) *systemTypes.Chatbot {
	c := &systemTypes.Chatbot{ID: id.Next(), Handle: handle, ProjectID: projectID, WidgetKey: "wk-" + strconv.FormatUint(id.Next(), 10)}
	require.NoError(t, store.CreateChatbot(ctx, defaultStore, c))
	t.Cleanup(func() { _ = store.DeleteChatbotByID(ctx, defaultStore, c.ID) })
	return c
}

func promoDeskBlocks(ctx context.Context, t *testing.T) types.PageBlocks {
	pg, err := store.LookupComposePageByNamespaceIDHandle(ctx, defaultStore, promoNamespace(ctx, t, "crm").ID, "desk")
	require.NoError(t, err)
	return pg.Blocks
}

func promoIDs(ii ...uint64) (out []string) {
	for _, i := range ii {
		out = append(out, strconv.FormatUint(i, 10))
	}
	return
}

// promoPortableExport exports the way the export command does
func promoPortableExport(ctx context.Context, t *testing.T) string {
	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeStore, Params: map[string]any{"storer": defaultStore, "dal": defaultDal}, Filter: promoComposeFilter})
	require.NoError(t, err)
	require.NoError(t, envoy.PortablePageBlockRefs(ctx, defaultStore, nodes))
	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeIo, Params: map[string]any{}}
	gg, err := defaultEnvoy.Bake(ctx, p, nil, nodes...)
	require.NoError(t, err)
	var sb strings.Builder
	p.Params["writer"] = &sb
	require.NoError(t, defaultEnvoy.Encode(ctx, p, gg))
	return sb.String()
}

func TestPromotionCarriesAgentAndChatbotBlocksByHandle(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	// Staging: two agents and a chatbot, the second agent without a handle
	cleanup(t)
	helper := promoAgent(ctx, t, "helper", 0)
	nameless := promoAgent(ctx, t, "", 0)
	front := promoChatbot(ctx, t, "front_desk", 0)
	req.NoError(promoImport(ctx, t, fmt.Sprintf(promoAgentPages, promoIDs(helper.ID)[0], promoIDs(nameless.ID)[0], promoIDs(front.ID)[0])))

	bundle := promoPortableExport(ctx, t)
	req.Contains(bundle, "defaultAgentID: helper")
	req.Contains(bundle, "front_desk")
	req.NotContains(bundle, strconv.FormatUint(helper.ID, 10))
	req.NotContains(bundle, strconv.FormatUint(front.ID, 10))
	// One without a handle keeps its ID
	req.Contains(bundle, strconv.FormatUint(nameless.ID, 10))

	// The export left what is stored as it was
	blocks := promoDeskBlocks(ctx, t)
	req.Equal(strconv.FormatUint(helper.ID, 10), cast.ToString(blocks[0].Options["defaultAgentID"]))

	// Production: its own helper and front desk, under other IDs, and a
	// same-handled agent in a project that must not be picked
	cleanup(t)
	req.NoError(store.DeleteAgentByID(ctx, defaultStore, helper.ID))
	req.NoError(store.DeleteChatbotByID(ctx, defaultStore, front.ID))
	promoAgent(ctx, t, "helper", 77)
	prodHelper := promoAgent(ctx, t, "Helper", 0)
	prodFront := promoChatbot(ctx, t, "front_desk", 0)

	_, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{})
	req.NoError(err)

	blocks = promoDeskBlocks(ctx, t)
	req.Equal(strconv.FormatUint(prodHelper.ID, 10), cast.ToString(blocks[0].Options["defaultAgentID"]))
	req.Equal(promoIDs(prodHelper.ID, nameless.ID), cast.ToStringSlice(blocks[0].Options["allowedAgentIDs"]))
	req.Equal(promoIDs(prodFront.ID), cast.ToStringSlice(blocks[1].Options["chatbotIDs"]))
	cleanup(t)
}

func TestPromotionRefusesAgentAndChatbotBlocksMissingHere(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	bundle := fmt.Sprintf(promoAgentPages, "helper", "424242424242424242", "front_desk")

	_, err := promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{})
	req.Error(err)
	req.Contains(err.Error(), `Blocks.0.Options.defaultAgentID: agent "helper"`)
	req.Contains(err.Error(), `Blocks.0.Options.allowedAgentIDs: agent "424242424242424242"`)
	req.Contains(err.Error(), `Blocks.1.Options.chatbotIDs: chatbot "front_desk"`)
	_, err = store.LookupComposeNamespaceBySlug(ctx, defaultStore, "crm")
	req.ErrorIs(err, store.ErrNotFound)

	// Allowed, they are kept as they are
	_, err = promoCLIImportReport(ctx, t, bundle, commands.ImportOptions{AllowUnresolved: true})
	req.NoError(err)
	blocks := promoDeskBlocks(ctx, t)
	req.Equal("helper", cast.ToString(blocks[0].Options["defaultAgentID"]))
	req.Equal([]string{"front_desk"}, cast.ToStringSlice(blocks[1].Options["chatbotIDs"]))
	cleanup(t)
}

func TestPromotionLooksAgentsUpInTheNamespacesProject(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, "namespace:\n  crm: { name: CRM, enabled: true }\n"))
	ns := promoNamespace(ctx, t, "crm")
	ns.ProjectID = 77
	req.NoError(store.UpdateComposeNamespace(ctx, defaultStore, ns))

	promoAgent(ctx, t, "helper", 0)
	inProject := promoAgent(ctx, t, "helper", 77)
	promoChatbot(ctx, t, "front_desk", 0)
	botInProject := promoChatbot(ctx, t, "front_desk", 77)

	bundle := fmt.Sprintf(promoAgentPages, "helper", "helper", "front_desk")
	path := filepath.Join(t.TempDir(), "bundle.yaml")
	req.NoError(os.WriteFile(path, []byte(bundle), 0o600))
	nodes, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{Type: envoyx.DecodeTypeURI, Params: map[string]any{"uri": "file://" + path}})
	req.NoError(err)

	missing, err := envoy.ResolvePageBlockRefs(ctx, defaultStore, nodes)
	req.NoError(err)
	req.Empty(missing)

	var blocks types.PageBlocks
	for _, n := range nodes {
		if pg, ok := n.Resource.(*types.Page); ok && pg.Handle == "desk" {
			blocks = pg.Blocks
		}
	}
	req.Len(blocks, 2)
	req.Equal(promoIDs(inProject.ID)[0], cast.ToString(blocks[0].Options["defaultAgentID"]))
	req.Equal(promoIDs(botInProject.ID), cast.ToStringSlice(blocks[1].Options["chatbotIDs"]))
	cleanup(t)
}
