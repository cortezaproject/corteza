package commands

import (
	"context"
	"errors"
	"fmt"
	"io"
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
		prune             bool
		copyWorkflows     bool
	)

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import data from yaml sources.",
		Long: "Import data from yaml sources in one transaction. Resources the import\n" +
			"holds are matched to this instance's by handle or ID; references to\n" +
			"resources neither the import nor this instance holds refuse the import.\n" +
			"What a namespace the import updates holds beyond it is listed and kept;\n" +
			"--prune removes it. Workflows are matched among the workflows of no\n" +
			"project; an updated workflow keeps only the triggers the import carries\n" +
			"for it, and keeps its own when the import carries none.\n" +
			"--copy-existing-workflows imports a workflow this instance holds as a\n" +
			"copy next to it, under a free handle.",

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

			opt := ImportOptions{AllowUnresolved: allowUnresolved, Prune: prune, CopyExistingWorkflows: copyWorkflows}
			if replaceOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictReplace
			}
			if skipOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictSkip
			}
			if panicOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictPanic
			}

			report, err := ImportNodesReport(ctx, s, dalSvc, envoySvc, providers, nodes, opt)
			cli.HandleError(err)
			printLeftovers(cmd.OutOrStdout(), report)
			printWorkflowCopies(cmd.OutOrStdout(), report)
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

	cmd.Flags().BoolVar(
		&prune,
		"prune",
		false,
		"remove what the updated namespaces hold that the import does not carry",
	)

	cmd.Flags().BoolVar(
		&copyWorkflows,
		"copy-existing-workflows",
		false,
		"import a workflow this instance holds as a copy next to it (<handle>_copy) instead of replacing it",
	)

	return cmd
}

// printWorkflowCopies lists the workflows imported as copies
func printWorkflowCopies(w io.Writer, report ImportReport) {
	if len(report.Workflows.Copied) == 0 {
		return
	}

	fmt.Fprintln(w, "workflows imported as copies:")
	for _, c := range report.Workflows.Copied {
		fmt.Fprintf(w, "  %s -> %s\n", c.CopyOf, c.Handle)
	}
}

// printLeftovers lists what the import left in, or removed from, the
// namespaces it updated
func printLeftovers(w io.Writer, report ImportReport) {
	if len(report.Leftovers) == 0 {
		return
	}

	if report.Pruned {
		fmt.Fprintln(w, "not in the import (removed):")
	} else {
		fmt.Fprintln(w, "not in the import (kept):")
	}
	for _, l := range report.Leftovers {
		fmt.Fprintf(w, "  %s\n", l.Label())
	}
	if !report.Pruned {
		fmt.Fprintln(w, "import again with --prune to remove them")
	}
}
