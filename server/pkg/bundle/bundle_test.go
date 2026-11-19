package bundle

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// write makes a bundle with two parts and two distinct files, one added twice
func write(t *testing.T, path string) Manifest {
	t.Helper()
	w, err := Create(path)
	require.NoError(t, err)

	require.NoError(t, w.Put("resources/namespaces.yaml", []byte("namespace: {}\n")))
	require.NoError(t, w.Put("projects/crm/package.json", []byte(`{"format":"x"}`)))

	a, err := w.AddFile(strings.NewReader("first file"), "faq.md", "text/markdown")
	require.NoError(t, err)
	again, err := w.AddFile(strings.NewReader("first file"), "copy.md", "text/markdown")
	require.NoError(t, err)
	require.Equal(t, a, again, "the same content is one file")
	b, err := w.AddFile(bytes.NewReader([]byte{0, 1, 2, 3}), "icon.png", "image/png")
	require.NoError(t, err)
	require.NotEqual(t, a.Hash, b.Hash)

	m := Manifest{
		Parts: []Part{
			{Path: "resources/namespaces.yaml", Kind: PartResources, Holds: []Item{{Kind: "namespace", Handle: "crm"}}},
			{Path: "projects/crm/package.json", Kind: PartProject, Handle: "crm", Name: "CRM", Revision: 2},
		},
		Skipped: []Skipped{{Kind: PartProject, Handle: "old", Reason: "no live version"}},
	}
	require.NoError(t, w.Close(m))
	return m
}

func eachShape(t *testing.T, fn func(t *testing.T, path string)) {
	t.Run("folder", func(t *testing.T) { fn(t, filepath.Join(t.TempDir(), "out")) })
	t.Run("zip", func(t *testing.T) { fn(t, filepath.Join(t.TempDir(), "out.zip")) })
}

func TestBundle_RoundTrip(t *testing.T) {
	eachShape(t, func(t *testing.T, path string) {
		write(t, path)

		r, err := Open(path)
		require.NoError(t, err)
		defer r.Close()

		m := r.Manifest()
		require.Equal(t, Format, m.Format)
		require.Equal(t, Version, m.Version)
		require.False(t, m.ExportedAt.IsZero())
		require.Len(t, m.Parts, 2)
		require.Len(t, m.Files, 2)
		require.Len(t, m.PartsOf(PartProject), 1)
		require.Equal(t, "old", m.Skipped[0].Handle)
		require.NoError(t, r.Verify())

		doc, err := r.Read("resources/namespaces.yaml")
		require.NoError(t, err)
		require.Equal(t, "namespace: {}\n", string(doc))

		_, err = r.Read("manifest.json")
		require.Error(t, err, "only parts are read as parts")

		for _, f := range m.Files {
			src, got, err := r.File(f.Hash)
			require.NoError(t, err)
			data, err := io.ReadAll(src)
			require.NoError(t, err)
			require.NoError(t, src.Close())
			require.Equal(t, f, got)
			require.EqualValues(t, f.Size, len(data))
		}
		faq := m.Files[0]
		if faq.Name != "faq.md" {
			faq = m.Files[1]
		}
		require.Equal(t, "text/markdown", faq.MediaType)
	})
}

func TestBundle_ZipLeavesNothingBehind(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "out.zip"))
	ee, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, ee, 1)
}

func TestBundle_WriterRefuses(t *testing.T) {
	eachShape(t, func(t *testing.T, path string) {
		w, err := Create(path)
		require.NoError(t, err)
		defer w.Abort()

		for _, name := range []string{"../out.yaml", "/abs.yaml", "manifest.json", "files/abc", "files", "", "."} {
			require.Error(t, w.Put(name, nil), name)
		}
		require.NoError(t, w.Put("a.yaml", nil))
		require.Error(t, w.Put("a.yaml", nil), "a part is written once")

		require.ErrorContains(t, w.Close(Manifest{Parts: []Part{{Path: "b.yaml"}}}), `"b.yaml", which was not written`)
		_, err = os.Stat(path)
		require.True(t, os.IsNotExist(err), "a bundle that failed to close is gone")
	})
}

func TestBundle_CloseListsEveryPartWritten(t *testing.T) {
	w, err := Create(filepath.Join(t.TempDir(), "out"))
	require.NoError(t, err)
	require.NoError(t, w.Put("a.yaml", nil))
	require.ErrorContains(t, w.Close(Manifest{}), "0 part(s), 1 were written")
}

func TestBundle_FolderMustBeEmpty(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("x"), 0o644))
	_, err := Create(dir)
	require.ErrorContains(t, err, "is not empty")
	_, err = os.Stat(filepath.Join(dir, "keep.txt"))
	require.NoError(t, err)
}

func TestBundle_VerifyCatches(t *testing.T) {
	open := func(t *testing.T, change func(dir string, m Manifest)) error {
		dir := filepath.Join(t.TempDir(), "out")
		m := write(t, dir)
		r, err := Open(dir)
		require.NoError(t, err)
		m = r.Manifest()
		r.Close()

		change(dir, m)
		r, err = Open(dir)
		if err != nil {
			return err
		}
		defer r.Close()
		return r.Verify()
	}

	t.Run("a file whose content changed", func(t *testing.T) {
		err := open(t, func(dir string, m Manifest) {
			f := m.Files[0]
			same := bytes.Repeat([]byte("x"), int(f.Size))
			require.NoError(t, os.WriteFile(filepath.Join(dir, FilesDir, f.Hash), same, 0o644))
		})
		require.ErrorContains(t, err, "does not match its hash")
	})
	t.Run("a file that grew", func(t *testing.T) {
		err := open(t, func(dir string, m Manifest) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, FilesDir, m.Files[0].Hash), bytes.Repeat([]byte("x"), 4096), 0o644))
		})
		require.ErrorContains(t, err, "is larger than")
	})
	t.Run("a file that shrank", func(t *testing.T) {
		err := open(t, func(dir string, m Manifest) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, FilesDir, m.Files[0].Hash), nil, 0o644))
		})
		require.ErrorContains(t, err, "holds 0 bytes")
	})
	t.Run("a file that is gone", func(t *testing.T) {
		err := open(t, func(dir string, m Manifest) {
			require.NoError(t, os.Remove(filepath.Join(dir, FilesDir, m.Files[0].Hash)))
		})
		require.ErrorContains(t, err, "does not hold it")
	})
	t.Run("a file nothing lists", func(t *testing.T) {
		err := open(t, func(dir string, m Manifest) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, FilesDir, strings.Repeat("a", 64)), []byte("x"), 0o644))
		})
		require.ErrorContains(t, err, "which its manifest does not list")
	})
	t.Run("a part that is gone", func(t *testing.T) {
		err := open(t, func(dir string, m Manifest) {
			require.NoError(t, os.Remove(filepath.Join(dir, "resources", "namespaces.yaml")))
		})
		require.ErrorContains(t, err, `lists "resources/namespaces.yaml" but does not hold it`)
	})
}

func TestBundle_OpenRefuses(t *testing.T) {
	manifest := func(t *testing.T, doc string) error {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, ManifestName), []byte(doc), 0o644))
		_, err := Open(dir)
		return err
	}

	t.Run("a folder with no manifest", func(t *testing.T) {
		_, err := Open(t.TempDir())
		require.ErrorIs(t, err, ErrNotABundle)
	})
	t.Run("a file that is not a zip", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "package.json")
		require.NoError(t, os.WriteFile(p, []byte("{}"), 0o644))
		_, err := Open(p)
		require.ErrorIs(t, err, ErrNotABundle)
	})
	t.Run("another format", func(t *testing.T) {
		require.ErrorIs(t, manifest(t, `{"format":"other","version":1}`), ErrNotABundle)
	})
	t.Run("a later version", func(t *testing.T) {
		require.ErrorContains(t, manifest(t, `{"format":"human-bundle","version":2}`), "reads up to version 1")
	})
	t.Run("a part outside the bundle", func(t *testing.T) {
		require.ErrorContains(t, manifest(t, `{"format":"human-bundle","version":1,"parts":[{"path":"../../etc/passwd"}]}`), "not a path inside the bundle")
	})
	t.Run("a file that is not a hash", func(t *testing.T) {
		require.ErrorContains(t, manifest(t, `{"format":"human-bundle","version":1,"files":[{"hash":"../manifest.json"}]}`), "is not a file hash")
	})
	t.Run("a part listed twice", func(t *testing.T) {
		require.ErrorContains(t, manifest(t, `{"format":"human-bundle","version":1,"parts":[{"path":"a.yaml"},{"path":"a.yaml"}]}`), "twice")
	})
}

func TestBundle_OpenZipFromMemory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.zip")
	write(t, path)
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	r, err := OpenZip(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	require.NoError(t, r.Verify())

	// a zip that is not a bundle
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	f, _ := zw.Create("namespace.yaml")
	f.Write([]byte("x"))
	require.NoError(t, zw.Close())
	_, err = OpenZip(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.ErrorIs(t, err, ErrNotABundle)
}
