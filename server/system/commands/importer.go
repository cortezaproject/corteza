package commands

import (
	"context"
	"errors"
	"os"

	"github.com/spf13/cobra"

	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/envoyx"
)

func Import(ctx context.Context, storeInit storeInitFnc, dalInit dalInitFnc, envoyInit envoyInitFnc) *cobra.Command {
	var (
		replaceOnConflict bool
		skipOnConflict    bool
		panicOnConflict   bool
		allowUnresolved   bool
	)

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import data from yaml sources.",
		Long: "Import data from yaml sources in one transaction. Resources the import\n" +
			"holds are matched to this instance's by handle or ID; references to\n" +
			"resources neither the import nor this instance holds refuse the import.",

		Run: func(cmd *cobra.Command, args []string) {
			// Init all of the sub services
			s, err := storeInit(ctx)
			cli.HandleError(err)

			dalSvc, err := dalInit(ctx)
			cli.HandleError(err)

			envoySvc, err := envoyInit(ctx)
			cli.HandleError(err)

			var (
				nodes     envoyx.NodeSet
				providers []envoyx.Provider

				auxNodes     envoyx.NodeSet
				auxProviders []envoyx.Provider
			)

			if len(args) > 0 {
				for _, a := range args {
					auxNodes, auxProviders, err = envoySvc.Decode(ctx, envoyx.DecodeParams{
						Type: envoyx.DecodeTypeURI,
						Params: map[string]any{
							"uri": "file://" + a,
						},
					})
					cli.HandleError(err)

					nodes = append(nodes, auxNodes...)
					providers = append(providers, auxProviders...)
				}
			} else {
				auxNodes, auxProviders, err = envoySvc.Decode(ctx, envoyx.DecodeParams{
					Type: envoyx.DecodeTypeIO,
					Params: map[string]any{
						"reader": os.Stdin,
						"mime":   "text/yaml",
					},
				})
				cli.HandleError(err)

				// @todo consider changing this up
				if len(auxProviders) > 0 {
					cli.HandleError(errors.New("cannot define providers when importing from stdin"))
				}

				nodes = append(nodes, auxNodes...)
				// providers = append(providers, auxProviders...)
			}

			opt := ImportOptions{AllowUnresolved: allowUnresolved}
			if replaceOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictReplace
			}
			if skipOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictSkip
			}
			if panicOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictPanic
			}

			err = ImportNodes(ctx, s, dalSvc, envoySvc, providers, nodes, opt)
			cli.HandleError(err)
		},
	}

	cmd.Flags().BoolVar(
		&replaceOnConflict,
		"replace-existing",
		false,
		"replace existing resources with the imported ones (the default)",
	)

	cmd.Flags().BoolVar(
		&skipOnConflict,
		"skip-existing",
		false,
		"keep existing resources as they are",
	)

	cmd.Flags().BoolVar(
		&panicOnConflict,
		"panic-existing",
		false,
		"fail on an existing resource",
	)

	cmd.Flags().BoolVar(
		&allowUnresolved,
		"allow-unresolved",
		false,
		"import references to resources this instance does not hold as they are",
	)

	return cmd
}
