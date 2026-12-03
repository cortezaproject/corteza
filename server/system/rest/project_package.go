package rest

import (
	"context"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
)

// projectBundleDir is the folder of a bundle that holds its project packages
const projectBundleDir = "projects"

// ExportPackageBundle serves the version as a .zip bundle: the package and
// the files it reads
func (ctrl *Project) ExportPackageBundle(ctx context.Context, r *request.ProjectExportPackageBundle) (interface{}, error) {
	pkg, err := ctrl.svc.ExportPackage(ctx, r.ProjectID)
	if err != nil {
		return nil, err
	}

	tmp, err := os.MkdirTemp("", "human-project-bundle-")
	if err != nil {
		return nil, err
	}
	discard := func() { _ = os.RemoveAll(tmp) }

	handle := pkg.Source.Handle
	if handle == "" {
		handle = strconv.FormatUint(r.ProjectID, 10)
	}
	path := filepath.Join(tmp, handle+".zip")

	w, err := bundle.Create(path)
	if err != nil {
		discard()
		return nil, err
	}
	part, err := ctrl.svc.WritePackage(ctx, w, projectBundleDir+"/"+handle, pkg)
	if err != nil {
		w.Abort()
		discard()
		return nil, err
	}
	if err = w.Close(bundle.Manifest{Parts: []bundle.Part{part}}); err != nil {
		discard()
		return nil, err
	}

	return func(w http.ResponseWriter, req *http.Request) {
		defer discard()

		f, err := os.Open(path)
		if err != nil {
			errors.ServeHTTP(w, req, err, false)
			return
		}
		defer f.Close()

		name := url.PathEscape(handle + "-v" + strconv.Itoa(part.Revision+1) + ".zip")
		w.Header().Add("Content-Disposition", "attachment; filename="+name)
		w.Header().Add("Content-Type", "application/zip")
		http.ServeContent(w, req, name, time.Now(), f)
	}, nil
}

func (ctrl *Project) CheckPackageBundle(ctx context.Context, r *request.ProjectCheckPackageBundle) (interface{}, error) {
	if !ctrl.ac.CanImportProjects(ctx) {
		return nil, service.ProjectErrNotAllowedToImport()
	}
	in, done, err := projectBundleInstall(r.Upload, 0, "", r.LlmProviders)
	if err != nil {
		return nil, err
	}
	defer done()
	return ctrl.svc.CheckPackage(ctx, in)
}

func (ctrl *Project) InstallPackageBundle(ctx context.Context, r *request.ProjectInstallPackageBundle) (interface{}, error) {
	if !ctrl.ac.CanImportProjects(ctx) {
		return nil, service.ProjectErrNotAllowedToImport()
	}
	in, done, err := projectBundleInstall(r.Upload, r.ProjectID, r.Name, r.LlmProviders)
	if err != nil {
		return nil, err
	}
	defer done()
	return ctrl.svc.InstallPackage(ctx, in)
}

// projectBundleInstall reads the one project package of an uploaded bundle,
// checked against its manifest, with the choices made for it; done closes
// the upload
func projectBundleInstall(upload *multipart.FileHeader, projectID uint64, name string, llmProviders map[string]string) (in service.ProjectPackageInstall, done func(), err error) {
	done = func() {}
	if upload == nil {
		return in, done, errors.InvalidData("no project bundle given")
	}

	fh, err := upload.Open()
	if err != nil {
		return in, done, err
	}
	closeAll := func() { _ = fh.Close() }

	rd, err := bundle.OpenZip(fh, upload.Size)
	if err != nil {
		closeAll()
		return in, done, errors.InvalidData("not a project bundle: %v", err)
	}
	closeAll = func() { _ = rd.Close(); _ = fh.Close() }

	if err = rd.Verify(); err != nil {
		closeAll()
		return in, done, errors.InvalidData("the bundle does not match its manifest: %v", err)
	}

	parts := rd.Manifest().PartsOf(bundle.PartProject)
	if len(parts) != 1 {
		handles := make([]string, len(parts))
		for i, p := range parts {
			handles[i] = p.Handle
		}
		closeAll()
		if len(parts) == 0 {
			return in, done, errors.InvalidData("the bundle holds no project package")
		}
		return in, done, errors.InvalidData("the bundle holds %d projects (%s); a whole instance is imported with human import instance", len(parts), strings.Join(handles, ", "))
	}

	pkg, files, err := service.ReadPackage(rd, parts[0])
	if err != nil {
		closeAll()
		return in, done, errors.InvalidData("not a project bundle: %v", err)
	}

	if in, err = projectPackageChoices(pkg, projectID, name, llmProviders); err != nil {
		closeAll()
		return in, done, err
	}
	in.Files = files
	return in, closeAll, nil
}
