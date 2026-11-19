package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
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
		Use:   "export [project-ID-or-handle]",
		Short: "Export a version of a project as a package",
		Long: "Writes the package as one document to standard output or to a .json file,\n" +
			"or as a bundle, a folder or with a .zip name one zip file, that carries the\n" +
			"files the package reads as well.",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitService(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			p, err := findProject(ctx, args[0])
			cli.HandleError(err)

			pkg, err := service.DefaultProject.ExportPackage(ctx, p.ID)
			cli.HandleError(err)

			if out == "" || strings.EqualFold(filepath.Ext(out), ".json") {
				doc, err := json.MarshalIndent(pkg, "", "  ")
				cli.HandleError(err)

				if out == "" {
					cmd.Println(string(doc))
				} else {
					cli.HandleError(os.WriteFile(out, doc, 0o644))
					cmd.PrintErrf("Exported %q to %s\n", pkg.Name, out)
				}
				if n := len(pkg.Files); n > 0 {
					cmd.PrintErrf("  %d file(s) are not carried in a single document; a .zip or folder output carries them\n", n)
				}
				return
			}

			dir := pkg.Source.Handle
			if dir == "" {
				dir = strconv.FormatUint(p.ID, 10)
			}

			w, err := bundle.Create(out)
			cli.HandleError(err)
			part, err := service.DefaultProject.WritePackage(ctx, w, bundleProjectsDir+"/"+dir, pkg)
			if err != nil {
				w.Abort()
				cli.HandleError(err)
			}
			cli.HandleError(w.Close(bundle.Manifest{Parts: []bundle.Part{part}}))

			files := map[string]bool{}
			for _, f := range pkg.Files {
				if f.Hash != "" {
					files[f.Hash] = true
				}
			}
			cmd.PrintErrf("Exported %q to %s, with %d file(s)\n", pkg.Name, out, len(files))
		},
	}

	cmd.Flags().StringVarP(&out, "output", "o", "", "File to write the package to: a .json document, or a bundle as a folder or a .zip file; standard output when not given")
	return cmd
}

// readPackageSource reads the package to install from a .json document or
// from a bundle, a folder or .zip file; a bundle has to hold one project, or
// project picks one by handle
func readPackageSource(path, project string) (pkg *service.ProjectPackage, files service.PackageFileOpener, closer func(), err error) {
	closer = func() {}

	st, err := os.Stat(path)
	if err != nil {
		return
	}

	if !st.IsDir() && !bundle.IsZip(path) {
		if project != "" {
			return nil, nil, closer, fmt.Errorf("--project picks a project of a bundle; %s is a package document", path)
		}
		doc, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, closer, err
		}
		pkg = &service.ProjectPackage{}
		if err = json.Unmarshal(doc, pkg); err != nil {
			return nil, nil, closer, fmt.Errorf("%s: %w", path, err)
		}
		return pkg, nil, closer, nil
	}

	r, err := openBundle(path)
	if err != nil {
		return
	}

	var (
		parts   = r.Manifest().PartsOf(bundle.PartProject)
		handles = make([]string, len(parts))
		picked  []bundle.Part
	)
	for i, p := range parts {
		handles[i] = p.Handle
		if handles[i] == "" {
			handles[i] = p.Path
		}
		if project == "" || p.Handle == project {
			picked = append(picked, p)
		}
	}

	switch {
	case len(parts) == 0:
		err = fmt.Errorf("%s holds no project package", path)
	case project != "" && len(picked) == 0:
		err = fmt.Errorf("%s holds no project %q; it holds %s", path, project, strings.Join(handles, ", "))
	case len(picked) > 1:
		err = fmt.Errorf("%s holds %d projects (%s); pick one with --project", path, len(picked), strings.Join(handles, ", "))
	}
	if err != nil {
		r.Close()
		return
	}

	if pkg, files, err = service.ReadPackage(r, picked[0]); err != nil {
		r.Close()
		return
	}
	return pkg, files, func() { r.Close() }, nil
}

func projectsInstall(ctx context.Context, app serviceInitializer) *cobra.Command {
	var (
		into, name, owner, project string
		providers                  []string
		check                      bool
	)

	cmd := &cobra.Command{
		Use:   "install [package]",
		Short: "Install a project package as a draft",
		Long: "Installs a project package as a draft project, or with --into as a draft\n" +
			"version of an existing project. The package is a .json document, or a bundle\n" +
			"(a folder or .zip file) that holds it with its files. Nothing is installed\n" +
			"when the package needs an LLM provider or a connector this instance does not\n" +
			"have.",
		Args:    cobra.ExactArgs(1),
		PreRunE: commandPreRunInitActivate(app),
		Run: func(cmd *cobra.Command, args []string) {
			ctx = auth.SetIdentityToContext(ctx, auth.ServiceUser())

			pkg, files, closeSource, err := readPackageSource(args[0], project)
			cli.HandleError(err)
			defer closeSource()

			in := service.ProjectPackageInstall{
				Package:      pkg,
				Name:         name,
				LLMProviders: map[uint64]uint64{},
				Files:        files,
			}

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
			printFilesNotCarried(cmd.OutOrStdout(), res)
		},
	}

	cmd.Flags().StringVar(&into, "into", "", "Project (ID or handle) the package becomes the next draft version of")
	cmd.Flags().StringVar(&name, "name", "", "Name of the installed project; the package's when not given")
	cmd.Flags().StringVar(&owner, "owner", "", "User (ID, email or handle) who owns the installed project")
	cmd.Flags().StringArrayVar(&providers, "llm-provider", nil, "LLM provider for one the package names, as ref=ID-or-handle; repeat as needed")
	cmd.Flags().StringVar(&project, "project", "", "Handle of the project to install from a bundle that holds more than one")
	cmd.Flags().BoolVar(&check, "check", false, "Report what the install needs and install nothing")
	return cmd
}
