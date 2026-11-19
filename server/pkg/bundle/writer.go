package bundle

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Writer builds a bundle: parts and files first, the manifest on Close
type Writer struct {
	path string
	dir  string

	// set when the bundle is one zip file
	zipTmp *os.File
	zip    *zip.Writer

	// where a file waits until its hash is known
	spool string

	parts  map[string]bool
	files  map[string]File
	closed bool
}

// IsZip tells whether a bundle at that path is one zip file
func IsZip(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".zip")
}

// Create starts a bundle at path: one zip file when the name ends in .zip, a
// folder otherwise. The folder has to be empty or not there yet.
func Create(path string) (*Writer, error) {
	w := &Writer{path: path, parts: map[string]bool{}, files: map[string]File{}}

	if IsZip(path) {
		tmp, err := os.CreateTemp(filepath.Dir(path), ".bundle-*.zip")
		if err != nil {
			return nil, err
		}
		w.zipTmp, w.zip = tmp, zip.NewWriter(tmp)
		if w.spool, err = os.MkdirTemp("", "bundle-files-*"); err != nil {
			w.abort()
			return nil, err
		}
		return w, nil
	}

	if ee, err := os.ReadDir(path); err == nil && len(ee) > 0 {
		return nil, fmt.Errorf("%s is not empty", path)
	} else if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(path, FilesDir), 0o755); err != nil {
		return nil, err
	}
	w.dir, w.spool = path, filepath.Join(path, FilesDir)
	return w, nil
}

// Put writes a text part
func (w *Writer) Put(name string, data []byte) error {
	if err := partPath(name); err != nil {
		return err
	}
	if w.parts[name] {
		return fmt.Errorf("%q is already in the bundle", name)
	}
	w.parts[name] = true

	if w.zip != nil {
		f, err := w.zip.Create(name)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		return err
	}

	full := filepath.Join(w.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, data, 0o644)
}

// AddFile stores a binary under its hash and says what was stored; content
// the bundle already has is stored once
func (w *Writer) AddFile(r io.Reader, name, mediaType string) (File, error) {
	tmp, err := os.CreateTemp(w.spool, ".incoming-*")
	if err != nil {
		return File{}, err
	}
	defer os.Remove(tmp.Name())

	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, h), r)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return File{}, err
	}

	f := File{Hash: hex.EncodeToString(h.Sum(nil)), Size: size, Name: name, MediaType: mediaType}
	if have, ok := w.files[f.Hash]; ok {
		return have, nil
	}

	if w.zip != nil {
		dst, err := w.zip.Create(FilesDir + "/" + f.Hash)
		if err != nil {
			return File{}, err
		}
		src, err := os.Open(tmp.Name())
		if err != nil {
			return File{}, err
		}
		_, err = io.Copy(dst, src)
		src.Close()
		if err != nil {
			return File{}, err
		}
	} else if err = os.Rename(tmp.Name(), filepath.Join(w.dir, FilesDir, f.Hash)); err != nil {
		return File{}, err
	}

	w.files[f.Hash] = f
	return f, nil
}

// Close writes the manifest, with the files the bundle holds, and finishes
// the bundle; a manifest part the bundle does not hold is refused
func (w *Writer) Close(m Manifest) (err error) {
	if w.closed {
		return nil
	}
	defer func() {
		if err != nil {
			w.abort()
		}
	}()

	for _, p := range m.Parts {
		if !w.parts[p.Path] {
			return fmt.Errorf("the manifest lists %q, which was not written", p.Path)
		}
	}
	if len(m.Parts) != len(w.parts) {
		return fmt.Errorf("the manifest lists %d part(s), %d were written", len(m.Parts), len(w.parts))
	}

	m.Format, m.Version = Format, Version
	if m.ExportedAt.IsZero() {
		m.ExportedAt = time.Now().UTC()
	}
	if m.Parts == nil {
		m.Parts = []Part{}
	}
	m.Files = make([]File, 0, len(w.files))
	for _, f := range w.files {
		m.Files = append(m.Files, f)
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Hash < m.Files[j].Hash })

	doc, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	doc = append(doc, '\n')

	if w.zip == nil {
		w.closed = true
		return os.WriteFile(filepath.Join(w.dir, ManifestName), doc, 0o644)
	}

	f, err := w.zip.Create(ManifestName)
	if err != nil {
		return err
	}
	if _, err = f.Write(doc); err != nil {
		return err
	}
	if err = w.zip.Close(); err != nil {
		return err
	}
	if err = w.zipTmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(w.zipTmp.Name(), 0o644); err != nil {
		return err
	}
	if err = os.Rename(w.zipTmp.Name(), w.path); err != nil {
		return err
	}
	w.closed = true
	return os.RemoveAll(w.spool)
}

// Abort drops a bundle that is not finished; a finished one is left alone
func (w *Writer) Abort() {
	if !w.closed {
		w.abort()
	}
}

func (w *Writer) abort() {
	w.closed = true
	if w.zipTmp != nil {
		w.zipTmp.Close()
		os.Remove(w.zipTmp.Name())
		os.RemoveAll(w.spool)
		return
	}
	if w.dir != "" {
		os.RemoveAll(w.dir)
	}
}
