package commands

import (
	"bytes"
	"context"
	"fmt"
	"io"

	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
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
		Long:    "Writes a bundle, a folder or with a .zip name one zip file: resources/instance.yaml with every namespace, workflow, TAQ (disabled ones too), role (the built-in ones aside), application, template and travelling setting outside a project, one package per project (its live version) under projects/ with the files it reads under files/, and manifest.json listing them.",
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

			totals := describeTotals(resourceTotals(m))
			if totals == "" {
				totals = "nothing outside projects"
			}
			cmd.PrintErrf("Exported to %s: %s, %d project(s), %d file(s)\n",
				instanceOut, totals, len(m.PartsOf(bundle.PartProject)), len(m.Files))
			for _, sk := range m.Skipped {
				cmd.PrintErrf("  project %q (%s) not exported: %s\n", sk.Handle, sk.Status, sk.Reason)
			}
			printUnportable(cmd.ErrOrStderr(), resources.Unportable)
		},
	}
	exportInstanceCommand.Flags().StringVarP(&instanceOut, "output", "o", "", "Folder, or .zip file, to write the export to")
	_ = exportInstanceCommand.MarkFlagRequired("output")

	cmd.AddCommand(
		exportNsCommand,
		exportInstanceCommand,
	)
	for _, kind := range SelectionKinds {
		cmd.AddCommand(exportSelection(ctx, app, storeInit, dalInit, envoyInit, kind))
	}
	cmd.AddCommand(exportProject(ctx, app))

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

	// A project role's rules travel in its project's package, where the role
	// is made again for the project it lands in; a role nothing names is not
	// exported, and nor are its rules
	roles, _, err := store.SearchRoles(ctx, s, systemTypes.RoleFilter{Deleted: filter.StateInclusive, Archived: filter.StateInclusive})
	if err != nil {
		return
	}
	leftOut := make(map[uint64]bool)
	for _, r := range roles {
		if r.ProjectID != 0 || unnamedRole(r) {
			leftOut[r.ID] = true
		}
	}
	kept := rr[:0]
	for _, r := range rr {
		if !leftOut[r.RoleID] {
			kept = append(kept, r)
		}
	}
	rr = kept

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

// exportSelection is the command exporting one resource of a kind
func exportSelection(ctx context.Context, app serviceInitializer, storeInit storeInitFnc, dalInit dalInitFnc, envoyInit envoyInitFnc, kind string) *cobra.Command {
	var (
		out               string
		alone, everything bool
		without           []string

		use   = kind + " [handle]"
		named = "its handle"
		label = kind
	)
	if kind == selectionTAQ {
		label = "TAQ"
	}
	switch {
	case kind == selectionApplication:
		use = kind + " [name]"
		named = "its name"
	case !unscopedKind(kind):
		use = kind + " [namespace/handle]"
		named = "its namespace's handle, a slash and its own handle or ID"
	}

	cmd := &cobra.Command{
		Use:   use,
		Short: "Export one " + label + " outside a project, with what it refers to",
		Long: "Writes a bundle, a folder or with a .zip name one zip file, holding the " + label + " named by " + named + ".\n" +
			"How much comes along is the same for every kind:\n" +
			"  (default)     the resource, the parts that cannot exist without it, and\n" +
			"                everything it refers to, followed until nothing new is found\n" +
			"  --alone       the resource and the parts that cannot exist without it,\n" +
			"                nothing else; for a namespace, just the namespace\n" +
			"  --everything  the whole namespace it is in and what that is connected to;\n" +
			"                for a namespace, or a kind that is in none, the default\n" +
			"What stays behind has to be on the target. --without leaves out one more\n" +
			"thing, such as a namespace's modules one by one. manifest.json lists what the\n" +
			"bundle holds, what the target has to hold, and what here uses these\n" +
			"resources and was left out.\n" +
			"human import loads it.",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitService(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			s, err := storeInit(ctx)
			cli.HandleError(err)

			dalSvc, err := dalInit(ctx)
			cli.HandleError(err)

			envoySvc, err := envoyInit(ctx)
			cli.HandleError(err)

			req := ExportRequest{Select: []ExportSelection{ParseExportSelection(kind, args[0])}}
			req.Depth, err = ExportFlagDepth(alone, everything)
			cli.HandleError(err)
			req.Without, err = ParseExportSelections(without)
			cli.HandleError(err)

			var file bytes.Buffer
			part, err := ExportSelectionFile(ctx, s, dalSvc, envoySvc, req, ExportAccess{}, &file)
			cli.HandleError(err)

			_, err = WriteSelectionExport(out, file.Bytes(), part)
			cli.HandleError(err)

			cmd.PrintErrf("Exported to %s\n", out)
			printSelection(cmd.ErrOrStderr(), part)
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "Folder, or .zip file, to write the export to")
	cmd.Flags().BoolVar(&alone, "alone", false, "Only the resource and the parts that cannot exist without it; for a namespace, just the namespace")
	cmd.Flags().BoolVar(&everything, "everything", false, "The whole namespace it is in and what that is connected to")
	cmd.Flags().StringSliceVar(&without, "without", nil, "Leave this out even when referred to, as kind:handle or kind:namespace/handle; repeatable")
	_ = cmd.MarkFlagRequired("output")
	return cmd
}

// ExportFlagDepth is the depth the export command's flags ask for. --alone is the
// resource itself for every kind, which for a namespace is the namespace
// without what it holds; nothing asks for the default, which follows what it
// refers to; --everything takes its whole namespace.
func ExportFlagDepth(alone, everything bool) (string, error) {
	switch {
	case alone && everything:
		return "", fmt.Errorf("--alone and --everything do not go together")
	case alone:
		return DepthBare, nil
	case everything:
		return DepthEverything, nil
	}
	return DepthRelated, nil
}

// exportProject writes the live version of one project as a bundle
func exportProject(ctx context.Context, app serviceInitializer) *cobra.Command {
	var out string

	cmd := &cobra.Command{
		Use:   SelectionProject + " [handle]",
		Short: "Export the live version of one project",
		Long: "Writes a bundle, a folder or with a .zip name one zip file, holding the live\n" +
			"version of the project named by its handle as its package, as an instance\n" +
			"export carries it. human import installs it as a draft.",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitService(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			p, err := systemService.DefaultProject.ExportLivePackage(ctx, args[0])
			cli.HandleError(err)

			m, err := WriteReleaseExport(ctx, out, nil, nil, systemService.DefaultProject, []systemService.LiveProjectPackage{p})
			cli.HandleError(err)

			cmd.PrintErrf("Exported project %s, revision %d, to %s with %d file(s)\n", p.Handle, p.Revision, out, len(m.Files))
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "Folder, or .zip file, to write the export to")
	_ = cmd.MarkFlagRequired("output")
	return cmd
}

// printSelection lists what an export of chosen resources holds and needs
func printSelection(w io.Writer, part bundle.Part) {
	list := func(title string, items []bundle.Item) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintln(w, title)
		for _, it := range items {
			fmt.Fprintf(w, "  %s %s\n", it.Kind, it.Handle)
		}
	}
	list("holds:", part.Holds)
	if len(part.Whole) > 0 {
		fmt.Fprintln(w, "whole, so an import compares what the target holds beyond them:")
		for _, ns := range part.Whole {
			fmt.Fprintf(w, "  namespace %s\n", ns)
		}
	}
	list("the target has to hold:", part.Requires)
	list("also uses these, not exported:", part.UsedBy)
	printUnportable(w, part.Unportable)
}

// printUnportable lists the IDs an export could not write as handles
func printUnportable(w io.Writer, items []bundle.Item) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintln(w, "named by an ID another instance does not share, kept as it is:")
	for _, it := range items {
		fmt.Fprintf(w, "  %s %s (%s)\n", it.Kind, it.Handle, it.Name)
	}
}
