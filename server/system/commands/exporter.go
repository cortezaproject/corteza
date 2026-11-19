package commands

import (
	"context"

	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/rbac"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cobra"

	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/store"
)

type (
	storeInitFnc func(ctx context.Context) (store.Storer, error)
	dalInitFnc   func(ctx context.Context) (dal.FullService, error)
	envoyInitFnc func(ctx context.Context) (*envoyx.Service, error)
)

var (
	omitModules bool
	omitPages   bool
	omitCharts  bool

	inclLocale bool
	inclRbac   bool
)

func Export(ctx context.Context, app serviceInitializer, storeInit storeInitFnc, dalInit dalInitFnc, envoyInit envoyInitFnc) *cobra.Command {

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export",
		Long:  `Export data`,
	}

	exportNsCommand := &cobra.Command{
		Use:   "compose-namespace",
		Short: "Export compose namespace",
		Args:  cobra.MinimumNArgs(1),

		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			// Init all of the sub services
			s, err := storeInit(ctx)
			cli.HandleError(err)

			dalSvc, err := dalInit(ctx)
			cli.HandleError(err)

			envoySvc, err := envoyInit(ctx)
			cli.HandleError(err)

			f := NamespaceExportFilter(args[0], omitModules, omitPages, omitCharts)

			nodes, _, err := envoySvc.Decode(ctx, envoyx.DecodeParams{
				Type: envoyx.DecodeTypeStore,
				Params: map[string]any{
					"storer": s,
					"dal":    dalSvc,
				},
				Filter: f,
			})
			cli.HandleError(err)
			cli.HandleError(composeEnvoy.PortablePageBlockRefs(ctx, s, nodes))

			if inclRbac {
				var aux envoyx.NodeSet
				aux, err = encodeRbacRules(ctx, s, nodes)
				cli.HandleError(err)

				nodes = append(nodes, aux...)
			}

			if inclLocale {
				var aux envoyx.NodeSet
				aux, err = encodeLocale(ctx, s, nodes)
				cli.HandleError(err)
				nodes = append(nodes, aux...)
			}

			rf := map[string]envoyx.ResourceFilter{
				systemTypes.RoleResourceType: {},
			}
			refNodes, _, err := envoySvc.Decode(ctx, envoyx.DecodeParams{
				Type: envoyx.DecodeTypeStore,
				Params: map[string]any{
					"storer": s,
					"dal":    dalSvc,
				},
				Filter: rf,
			})
			cli.HandleError(err)
			for _, n := range refNodes {
				n.Placeholder = true
			}

			nodes = append(nodes, refNodes...)

			gg, err := envoySvc.Bake(ctx, envoyx.EncodeParams{
				Type: envoyx.EncodeTypeStore,
				Params: map[string]any{
					"storer": s,
					"dal":    dalSvc,
				},
			}, nil, nodes...)
			cli.HandleError(err)

			err = envoySvc.Encode(ctx, envoyx.EncodeParams{
				Type: envoyx.EncodeTypeIo,
				Params: map[string]any{
					"writer": cmd.OutOrStdout(),
				},
			}, gg)
			cli.HandleError(err)
		},
	}

	exportNsCommand.Flags().BoolVar(
		&omitModules,
		"omit-modules",
		false,
		"Omit modules from output",
	)
	exportNsCommand.Flags().BoolVar(
		&omitPages,
		"omit-pages",
		false,
		"Omit pages from output",
	)
	exportNsCommand.Flags().BoolVar(
		&omitCharts,
		"omit-charts",
		false,
		"Omit charts from output",
	)

	exportNsCommand.Flags().BoolVar(
		&inclLocale,
		"include-locale",
		false,
		"Include resource translations",
	)
	exportNsCommand.Flags().BoolVar(
		&inclRbac,
		"include-rbac",
		false,
		"Include RBAC rules",
	)

	var instanceOut string
	exportInstanceCommand := &cobra.Command{
		Use:     "instance",
		Short:   "Export everything a promotion to another instance carries",
		Long:    "Writes a bundle, a folder or with a .zip name one zip file: resources/instance.yaml with every namespace, workflow and travelling setting outside a project, one package per project (its live version) under projects/ with the files it reads under files/, and manifest.json listing them.",
		Args:    cobra.NoArgs,
		PreRunE: commandPreRunInitService(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			s, err := storeInit(ctx)
			cli.HandleError(err)

			dalSvc, err := dalInit(ctx)
			cli.HandleError(err)

			envoySvc, err := envoyInit(ctx)
			cli.HandleError(err)

			file, resources, err := instanceFile(ctx, s, dalSvc, envoySvc)
			cli.HandleError(err)

			pkgs, skipped, err := systemService.DefaultProject.ExportLivePackages(ctx)
			cli.HandleError(err)

			m, err := WriteInstanceExport(ctx, instanceOut, file, resources, systemService.DefaultProject, pkgs, skipped)
			cli.HandleError(err)

			namespaces, workflows, settings := resourceTotals(m)
			cmd.PrintErrf("Exported to %s: %d namespace(s), %d workflow(s), %d setting(s), %d project(s), %d file(s)\n",
				instanceOut, namespaces, workflows, settings, len(m.PartsOf(bundle.PartProject)), len(m.Files))
			for _, sk := range m.Skipped {
				cmd.PrintErrf("  project %q (%s) not exported: %s\n", sk.Handle, sk.Status, sk.Reason)
			}
		},
	}
	exportInstanceCommand.Flags().StringVarP(&instanceOut, "output", "o", "", "Folder, or .zip file, to write the export to")
	_ = exportInstanceCommand.MarkFlagRequired("output")

	cmd.AddCommand(
		exportNsCommand,
		exportInstanceCommand,
	)

	return cmd
}

// NamespaceExportFilter selects a namespace, named by slug or ID, with its
// modules, its pages and their layouts, and its charts
func NamespaceExportFilter(namespace string, omitModules, omitPages, omitCharts bool) map[string]envoyx.ResourceFilter {
	var (
		ident = envoyx.MakeIdentifiers(namespace)
		scp   = envoyx.Scope{ResourceType: types.NamespaceResourceType, Identifiers: ident}
		child = envoyx.ResourceFilter{
			Scope: scp,
			Refs: map[string]envoyx.Ref{
				"NamespaceID": {ResourceType: types.NamespaceResourceType, Identifiers: ident, Scope: scp},
			},
		}
		f = map[string]envoyx.ResourceFilter{
			types.NamespaceResourceType: {Identifiers: ident, Scope: scp},
		}
	)

	if !omitModules {
		f[types.ModuleResourceType] = child
	}
	if !omitPages {
		f[types.PageResourceType] = child
		f[types.PageLayoutResourceType] = child
	}
	if !omitCharts {
		f[types.ChartResourceType] = child
	}
	return f
}

func encodeRbacRules(ctx context.Context, s store.Storer, nn envoyx.NodeSet) (rules envoyx.NodeSet, err error) {
	rr, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	if err != nil {
		return
	}

	rules, err = envoyx.RBACRulesForNodes(rr, nn...)
	if err != nil {
		return
	}

	return
}

func encodeLocale(ctx context.Context, s store.Storer, nn envoyx.NodeSet) (translations envoyx.NodeSet, err error) {
	tt, _, err := store.SearchResourceTranslations(ctx, s, systemTypes.ResourceTranslationFilter{})
	if err != nil {
		return
	}

	translations, err = envoyx.ResourceTranslationsForNodes(tt, nn...)
	if err != nil {
		return
	}

	return
}
