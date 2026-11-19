package rest

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/system/service"
)

// packageBundle writes a bundle of the named projects, each reading one file
func packageBundle(t *testing.T, handles ...string) []byte {
	t.Helper()

	path := filepath.Join(t.TempDir(), "b.zip")
	w, err := bundle.Create(path)
	require.NoError(t, err)

	file, err := w.AddFile(strings.NewReader("refund within 30 days"), "refunds.md", "text/markdown")
	require.NoError(t, err)

	var parts []bundle.Part
	for _, h := range handles {
		pkg := &service.ProjectPackage{Name: "Project " + h}
		pkg.Source.Handle = h
		pkg.Files = []service.ProjectPackageFile{{Ref: 7, Hash: file.Hash, Name: file.Name, Size: file.Size}}
		doc, err := json.Marshal(pkg)
		require.NoError(t, err)

		part := bundle.Part{Path: projectBundleDir + "/" + h + "/" + service.ProjectPackageFileName, Kind: bundle.PartProject, Handle: h}
		require.NoError(t, w.Put(part.Path, doc))
		parts = append(parts, part)
	}
	require.NoError(t, w.Close(bundle.Manifest{Parts: parts}))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

// uploaded is data as the file of a multipart request
func uploaded(t *testing.T, data []byte) *multipart.FileHeader {
	t.Helper()

	body := &bytes.Buffer{}
	mw := multipart.NewWriter(body)
	fw, err := mw.CreateFormFile("upload", "bundle.zip")
	require.NoError(t, err)
	_, err = fw.Write(data)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req := httptest.NewRequest("POST", "/", body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	require.NoError(t, req.ParseMultipartForm(1<<20))
	return req.MultipartForm.File["upload"][0]
}

func TestProjectBundleInstall_ReadsThePackageAndItsFiles(t *testing.T) {
	in, done, err := projectBundleInstall(uploaded(t, packageBundle(t, "helpdesk")), 42, "Helpdesk two", map[string]string{"5": "9"})
	require.NoError(t, err)
	defer done()

	require.Equal(t, "Project helpdesk", in.Package.Name)
	require.Equal(t, uint64(42), in.ProjectID)
	require.Equal(t, "Helpdesk two", in.Name)
	require.Equal(t, map[uint64]uint64{5: 9}, in.LLMProviders)

	rc, err := in.Files(in.Package.Files[0].Hash)
	require.NoError(t, err)
	text, err := io.ReadAll(rc)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
	require.Equal(t, "refund within 30 days", string(text))
}

func TestProjectBundleInstall_RefusesWhatIsNotOneProject(t *testing.T) {
	refused := func(data []byte, says string) {
		t.Helper()
		_, _, err := projectBundleInstall(uploaded(t, data), 0, "", nil)
		require.ErrorContains(t, err, says)
	}

	refused([]byte("not a zip at all"), "not a project bundle")
	refused(packageBundle(t), "holds no project package")
	refused(packageBundle(t, "one", "two"), "holds 2 projects (one, two)")

	// A file that is not what the manifest says it is
	good := packageBundle(t, "helpdesk")
	zr, err := zip.NewReader(bytes.NewReader(good), int64(len(good)))
	require.NoError(t, err)
	out := &bytes.Buffer{}
	zw := zip.NewWriter(out)
	for _, f := range zr.File {
		rc, err := f.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(rc)
		require.NoError(t, err)
		rc.Close()
		if strings.HasPrefix(f.Name, bundle.FilesDir+"/") {
			data = []byte("refund within 90 days")
		}
		fw, err := zw.Create(f.Name)
		require.NoError(t, err)
		_, err = fw.Write(data)
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	refused(out.Bytes(), "does not match its manifest")

	_, _, err = projectBundleInstall(nil, 0, "", nil)
	require.ErrorContains(t, err, "no project bundle given")
}
