package commands

import (
	"context"
	"errors"
	"fmt"
	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	"github.com/crusttech/human/server/pkg/bundle"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/envoyx"
	systemService "github.com/crusttech/human/server/system/service"
)

func Import(ctx context.Context, app serviceInitializer, storeInit storeInitFnc, dalInit dalInitFnc, envoyInit envoyInitFnc) *cobra.Command {
	var (
		replaceOnConflict bool
		skipOnConflict    bool
		panicOnConflict   bool
		allowUnresolved   bool
		prune             bool
		copyWorkflows     bool
		check             bool
		owner, onExisting string
		nameMatches       string
	)

	cmd := &cobra.Command{
		Use:   "import [bundle | package.json | namespace.zip | yaml...]",
		Short: "Import a bundle, a project package, a namespace export or YAML files",
		Long: "Imports what any export wrote: a bundle (a folder or .zip with a\n" +
			"manifest.json), a project package document, a namespace export (.zip of\n" +
			"YAML), or YAML files and folders; without a file, YAML from the standard\n" +
			"input. --check prints the plan and writes nothing: for each namespace,\n" +
			"module, page, chart, workflow, TAQ, role, application, template and\n" +
			"project whether it is created, updated, skipped, copied or refused, and\n" +
			"why. An import checks everything first and writes nothing when anything\n" +
			"refuses. Then the resources are written in one transaction and each\n" +
			"project package installed as a draft, in its own.\n" +
			"\n" +
			"Resources the import\n" +
			"holds are matched to this instance's by handle or ID; references to\n" +
			"resources neither the import nor this instance holds refuse the import.\n" +
			"What a namespace the import updates holds beyond it is listed and kept;\n" +
			"--prune removes it. Workflows are matched among the workflows of no\n" +
			"project; an updated workflow keeps only the triggers the import carries\n" +
			"for it, and keeps its own when the import carries none. TAQs are\n" +
			"matched among the TAQs of no project and arrive with the triggers they\n" +
			"carry. Roles, applications (by name) and templates are matched among\n" +
			"those of no project, and updated; a built-in role is skipped, as this\n" +
			"instance keeps its own, and a role arrives without members.\n" +
			"--copy-existing-workflows imports a workflow or TAQ this instance holds\n" +
			"as a copy next to it, under a free handle.\n" +
			"\n" +
			"A namespace without a slug, a role without a handle and a module, chart\n" +
			"or page without one are found by their name when nothing else finds\n" +
			"them. Nothing tells such a match is the same resource, so an import\n" +
			"that finds one is refused until --name-matches says what happens to\n" +
			"every one: update or skip.",

		PreRunE: commandPreRunInitActivate(app),
		Run: func(cmd *cobra.Command, args []string) {
			// Init all of the sub services
			s, err := storeInit(ctx)
			cli.HandleError(err)

			dalSvc, err := dalInit(ctx)
			cli.HandleError(err)

			envoySvc, err := envoyInit(ctx)
			cli.HandleError(err)

			w := cmd.OutOrStdout()

			if len(args) > 0 {
				ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

				opt := InstanceImportOptions{AllowUnresolved: allowUnresolved, Prune: prune, OnExisting: onExisting, NameMatchesAll: nameMatches}
				switch {
				case copyWorkflows:
					opt.OnExisting = OnExistingCopy
				case skipOnConflict:
					opt.OnExisting = OnExistingSkip
				case replaceOnConflict:
					opt.Envoy.MergeAlg = envoyx.OnConflictReplace
				case panicOnConflict:
					opt.Envoy.MergeAlg = envoyx.OnConflictPanic
				}
				if owner != "" {
					u, err := systemService.DefaultUser.FindByAny(ctx, owner)
					cli.HandleError(err)
					opt.Owner = u.ID
				}

				ex, err := OpenImport(args...)
				cli.HandleError(err)
				defer ex.Close()

				if check {
					plan, err := ex.Plan(ctx, s, dalSvc, envoySvc, systemService.DefaultProject, opt)
					cli.HandleError(err)
					printInstancePlan(w, plan)
					if rr := plan.Refusals(); len(rr) > 0 {
						cli.HandleError(fmt.Errorf("%d refusal(s); nothing would be imported", len(rr)))
					}
					return
				}

				res, err := ex.Run(ctx, s, dalSvc, envoySvc, systemService.DefaultProject, opt)
				printInstanceResult(w, res)
				cli.HandleError(err)
				return
			}

			if check {
				cli.HandleError(errors.New("--check reads a file, not the standard input"))
			}

			nodes, providers, err := envoySvc.Decode(ctx, envoyx.DecodeParams{
				Type: envoyx.DecodeTypeIO,
				Params: map[string]any{
					"reader": os.Stdin,
					"mime":   "text/yaml",
				},
			})
			cli.HandleError(err)
			if len(providers) > 0 {
				cli.HandleError(errors.New("cannot define providers when importing from stdin"))
			}

			opt := ImportOptions{AllowUnresolved: allowUnresolved, Prune: prune, CopyExistingWorkflows: copyWorkflows, NameMatchesAll: nameMatches}
			if replaceOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictReplace
			}
			if skipOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictSkip
			}
			if panicOnConflict {
				opt.Envoy.MergeAlg = envoyx.OnConflictPanic
			}

			report, err := ImportNodesReport(ctx, s, dalSvc, envoySvc, nil, nodes, opt)
			cli.HandleError(err)
			printLeftovers(w, report)
			printWorkflowCopies(w, report)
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
		"import a workflow or TAQ this instance holds as a copy next to it (<handle>_copy) instead of replacing it",
	)

	cmd.Flags().BoolVar(&check, "check", false, "Report what the import would do and write nothing")
	cmd.Flags().StringVar(&nameMatches, "name-matches", "", "What happens to what this instance holds and the import found by its name alone: update or skip")
	cmd.Flags().StringVar(&onExisting, "on-existing", "", "What happens to what this instance already holds: update (the default), skip, or copy for a workflow or TAQ")
	cmd.Flags().StringVar(&owner, "owner", "", "User (ID, email or handle) who owns the projects that are new here")

	cmd.AddCommand(importInstance(ctx, app, storeInit, dalInit, envoyInit))

	return cmd
}

func importInstance(ctx context.Context, app serviceInitializer, storeInit storeInitFnc, dalInit dalInitFnc, envoyInit envoyInitFnc) *cobra.Command {
	var (
		check, prune, allowUnresolved bool
		owner                         string
	)

	cmd := &cobra.Command{
		Use:   "instance [bundle]",
		Short: "Load what human export instance wrote",
		Long: "Loads the bundle, a folder or .zip file, human export instance wrote.\n" +
			"Everything is checked first, and nothing is written when anything refuses:\n" +
			"every file against its hash, the resources' references, what each project\n" +
			"package needs, and whether its project can take a new draft. Then\n" +
			"resources/instance.yaml is imported in one transaction and each package\n" +
			"installed as a draft, in its own: a project under the handle it was exported\n" +
			"from, or the next draft version of the project that has that handle here.",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitActivate(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			s, err := storeInit(ctx)
			cli.HandleError(err)

			dalSvc, err := dalInit(ctx)
			cli.HandleError(err)

			envoySvc, err := envoyInit(ctx)
			cli.HandleError(err)

			opt := InstanceImportOptions{AllowUnresolved: allowUnresolved, Prune: prune}
			if owner != "" {
				u, err := systemService.DefaultUser.FindByAny(ctx, owner)
				cli.HandleError(err)
				opt.Owner = u.ID
			}

			w := cmd.OutOrStdout()
			if check {
				plan, err := PlanInstanceImport(ctx, s, dalSvc, envoySvc, systemService.DefaultProject, args[0], opt)
				cli.HandleError(err)
				printInstancePlan(w, plan)
				if rr := plan.Refusals(); len(rr) > 0 {
					cli.HandleError(fmt.Errorf("%d refusal(s); nothing would be imported", len(rr)))
				}
				return
			}

			res, err := RunInstanceImport(ctx, s, dalSvc, envoySvc, systemService.DefaultProject, args[0], opt)
			printInstanceResult(w, res)
			cli.HandleError(err)
		},
	}

	cmd.Flags().BoolVar(&check, "check", false, "Report what the import would do and write nothing")
	cmd.Flags().BoolVar(&prune, "prune", false, "Remove what the namespaces the file updates hold beyond it")
	cmd.Flags().BoolVar(&allowUnresolved, "allow-unresolved", false, "Import references neither the file nor this instance holds as they are")
	cmd.Flags().StringVar(&owner, "owner", "", "User (ID, email or handle) who owns the projects that are new here")
	return cmd
}

// printInstancePlan lists what an import would do
func printInstancePlan(w io.Writer, plan InstanceImportPlan) {
	m := plan.Manifest
	switch {
	case plan.Label == "":
	case plan.FileRefusal != "":
		fmt.Fprintf(w, "%s: REFUSED: %s\n", plan.Label, plan.FileRefusal)
	default:
		if totals := describeTotals(resourceTotals(m)); totals != "" {
			fmt.Fprintf(w, "%s: %s\n", plan.Label, totals)
		} else {
			fmt.Fprintf(w, "%s\n", plan.Label)
		}
		// the plan below names what the parts hold
		for _, p := range m.PartsOf(bundle.PartResources) {
			if p.Partial {
				p.Holds = nil
				printSelection(w, p)
			}
		}
	}

	for _, it := range plan.Items() {
		line := fmt.Sprintf("  %-6s %s %s", it.Action, it.Kind, it.Handle)
		if it.Action == ImportActionRefuse {
			line = fmt.Sprintf("  REFUSED %s %s", it.Kind, it.Handle)
		}
		if it.Reason != "" {
			line += ": " + it.Reason
		}
		if it.MatchedByName && it.Choice == "" {
			line += " (found by its name alone: answer with --name-matches)"
		}
		fmt.Fprintln(w, line)
	}
	if plan.FileRefusal == "" {
		printLeftovers(w, plan.File)
	}

	for _, sk := range m.Skipped {
		if sk.Kind == instanceItemProject {
			fmt.Fprintf(w, "project %q: not in the export (%s)\n", sk.Handle, sk.Reason)
		}
	}
}

// printInstanceResult lists what an instance import wrote
func printInstanceResult(w io.Writer, res InstanceImportResult) {
	if res.FileImported {
		fmt.Fprintf(w, "imported %s\n", res.Label)
		printChosen(w, res.Manifest)
		printLeftovers(w, res.File)
		printWorkflowCopies(w, res.File)
	}
	for _, r := range res.Installed {
		fmt.Fprintf(w, "installed draft [%d] %q\n", r.Project.ID, r.Project.Handle)
		for _, c := range r.Needs.Connections {
			fmt.Fprintf(w, "  connection %q needs its credentials: %s\n", c.Name, strings.Join(c.Credentials, ", "))
		}
		for _, u := range r.Needs.Users {
			fmt.Fprintf(w, "  no user %q here; the owner stands in\n", u.Email)
		}
		printFilesNotCarried(w, r)
	}
}

// printFilesNotCarried lists what arrived without its file
func printFilesNotCarried(w io.Writer, r *systemService.ProjectPackageResult) {
	for _, title := range r.FilesNotCarried {
		fmt.Fprintf(w, "  knowledge source %q arrived without its file\n", title)
	}
	for _, what := range r.PageFilesNotCarried {
		fmt.Fprintf(w, "  %s did not arrive\n", what)
	}
}

// printWorkflowCopies lists the workflows and TAQs imported as copies
func printWorkflowCopies(w io.Writer, report ImportReport) {
	if len(report.Workflows.Copied) > 0 {
		fmt.Fprintln(w, "workflows imported as copies:")
		for _, c := range report.Workflows.Copied {
			fmt.Fprintf(w, "  %s -> %s\n", c.CopyOf, c.Handle)
		}
	}

	var copies []automationEnvoy.TAQImportItem
	for _, a := range report.TAQs {
		if a.CopyOf != "" {
			copies = append(copies, a)
		}
	}
	if len(copies) > 0 {
		fmt.Fprintln(w, "TAQs imported as copies:")
		for _, c := range copies {
			fmt.Fprintf(w, "  %s -> %s\n", c.CopyOf, c.Handle)
		}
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

// printChosen lists what the parts holding chosen resources carry
func printChosen(w io.Writer, m bundle.Manifest) {
	for _, p := range m.PartsOf(bundle.PartResources) {
		if p.Partial {
			printSelection(w, p)
		}
	}
}
