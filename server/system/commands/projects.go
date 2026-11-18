package commands

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/cobra"
)

func Projects(ctx context.Context, app serviceInitializer) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "projects",
		Aliases: []string{"project"},
		Short:   "Project packages",
	}

	cmd.AddCommand(projectsExport(ctx, app))
	cmd.AddCommand(projectsInstall(ctx, app))

	return cmd
}

// findProject finds a project by ID, or the live version of one by handle.
func findProject(ctx context.Context, ident string) (*types.Project, error) {
	if id, err := strconv.ParseUint(ident, 10, 64); err == nil {
		return store.LookupProjectByID(ctx, service.DefaultStore, id)
	}
	return store.LookupProjectByHandle(ctx, service.DefaultStore, ident)
}

func projectsExport(ctx context.Context, app serviceInitializer) *cobra.Command {
	var out string

	cmd := &cobra.Command{
		Use:     "export [project-ID-or-handle]",
		Short:   "Export a version of a project as a package",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitService(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			p, err := findProject(ctx, args[0])
			cli.HandleError(err)

			pkg, err := service.DefaultProject.ExportPackage(ctx, p.ID)
			cli.HandleError(err)

			doc, err := json.MarshalIndent(pkg, "", "  ")
			cli.HandleError(err)

			if out == "" {
				cmd.Println(string(doc))
				return
			}
			cli.HandleError(os.WriteFile(out, doc, 0o644))
			cmd.PrintErrf("Exported %q to %s\n", pkg.Name, out)
		},
	}

	cmd.Flags().StringVarP(&out, "output", "o", "", "File to write the package to; standard output when not given")
	return cmd
}

func projectsInstall(ctx context.Context, app serviceInitializer) *cobra.Command {
	var (
		into, name, owner string
		providers         []string
		check             bool
	)

	cmd := &cobra.Command{
		Use:   "install [package-file]",
		Short: "Install a project package as a draft",
		Long: "Installs a project package as a draft project, or with --into as a draft\n" +
			"version of an existing project. Nothing is installed when the package needs\n" +
			"an LLM provider or a connector this instance does not have.",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitActivate(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			doc, err := os.ReadFile(args[0])
			cli.HandleError(err)

			in := service.ProjectPackageInstall{
				Package:      &service.ProjectPackage{},
				Name:         name,
				LLMProviders: map[uint64]uint64{},
			}
			cli.HandleError(json.Unmarshal(doc, in.Package))

			for _, pair := range providers {
				ref, id, _ := strings.Cut(pair, "=")
				r, _ := strconv.ParseUint(ref, 10, 64)
				var lp *types.LlmProvider
				if n, e := strconv.ParseUint(id, 10, 64); e == nil {
					lp, err = store.LookupLlmProviderByID(ctx, service.DefaultStore, n)
				} else {
					lp, err = store.LookupLlmProviderByHandle(ctx, service.DefaultStore, id)
				}
				cli.HandleError(err)
				in.LLMProviders[r] = lp.ID
			}

			if into != "" {
				p, err := findProject(ctx, into)
				cli.HandleError(err)
				in.ProjectID = p.ID
			}

			if owner != "" {
				u, err := service.DefaultUser.FindByAny(ctx, owner)
				cli.HandleError(err)
				in.Owner = u.ID
			}

			if check {
				res, err := service.DefaultProject.CheckPackage(ctx, in)
				cli.HandleError(err)
				out, _ := json.MarshalIndent(res, "", "  ")
				cmd.Println(string(out))
				return
			}

			res, err := service.DefaultProject.InstallPackage(ctx, in)
			cli.HandleError(err)

			cmd.Printf("Installed %q as draft [%d] %q\n", in.Package.Name, res.Project.ID, res.Project.Handle)
			for _, c := range res.Needs.Connections {
				cmd.Printf("  connection %q needs its credentials: %s\n", c.Name, strings.Join(c.Credentials, ", "))
			}
			for _, u := range res.Needs.Users {
				cmd.Printf("  no user %q here; the owner stands in\n", u.Email)
			}
			for _, note := range res.Needs.AuthClients {
				cmd.Printf("  %s\n", note)
			}
		},
	}

	cmd.Flags().StringVar(&into, "into", "", "Project (ID or handle) the package becomes the next draft version of")
	cmd.Flags().StringVar(&name, "name", "", "Name of the installed project; the package's when not given")
	cmd.Flags().StringVar(&owner, "owner", "", "User (ID, email or handle) who owns the installed project")
	cmd.Flags().StringArrayVar(&providers, "llm-provider", nil, "LLM provider for one the package names, as ref=ID-or-handle; repeat as needed")
	cmd.Flags().BoolVar(&check, "check", false, "Report what the install needs and install nothing")
	return cmd
}
