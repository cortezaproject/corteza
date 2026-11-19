package bundle

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// Reader reads a bundle from a folder or a zip file
type Reader struct {
	fsys     fs.FS
	closer   io.Closer
	manifest Manifest
}

// Open reads the manifest of the bundle at path and nothing else
func Open(path string) (*Reader, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	r := &Reader{}
	if st.IsDir() {
		r.fsys = os.DirFS(path)
	} else {
		zr, err := zip.OpenReader(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w: neither a folder nor a zip file", path, ErrNotABundle)
		}
		r.fsys, r.closer = zr, zr
	}

	if err = r.readManifest(); err != nil {
		r.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// OpenZip reads a bundle held as a zip in memory or in an upload
func OpenZip(ra io.ReaderAt, size int64) (*Reader, error) {
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return nil, fmt.Errorf("%w: not a zip file", ErrNotABundle)
	}
	r := &Reader{fsys: zr}
	if err = r.readManifest(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Reader) readManifest() error {
	doc, err := r.read(ManifestName, maxManifestSize)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: it has no %s", ErrNotABundle, ManifestName)
	} else if err != nil {
		return err
	}

	m := Manifest{}
	if err = json.Unmarshal(doc, &m); err != nil {
		return fmt.Errorf("%s: %w", ManifestName, err)
	}
	switch {
	case m.Format != Format:
		return fmt.Errorf("%w: %s names the format %q", ErrNotABundle, ManifestName, m.Format)
	case m.Version < 1 || m.Version > Version:
		return fmt.Errorf("the bundle is of version %d, this instance reads up to version %d", m.Version, Version)
	}

	seen := map[string]bool{}
	for _, p := range m.Parts {
		if err = partPath(p.Path); err != nil {
			return fmt.Errorf("%s: %w", ManifestName, err)
		}
		if seen[p.Path] {
			return fmt.Errorf("%s lists %q twice", ManifestName, p.Path)
		}
		seen[p.Path] = true
	}
	for _, f := range m.Files {
		if _, err = FilePath(f.Hash); err != nil {
			return fmt.Errorf("%s: %w", ManifestName, err)
		}
		if seen[f.Hash] {
			return fmt.Errorf("%s lists the file %s twice", ManifestName, f.Hash)
		}
		seen[f.Hash] = true
	}

	r.manifest = m
	return nil
}

func (r *Reader) read(name string, limit int64) ([]byte, error) {
	f, err := r.fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is larger than %d bytes", name, limit)
	}
	return data, nil
}

// Manifest is what the bundle says it holds
func (r *Reader) Manifest() Manifest {
	return r.manifest
}

// Read returns a part the manifest lists
func (r *Reader) Read(name string) ([]byte, error) {
	if _, ok := r.manifest.Part(name); !ok {
		return nil, fmt.Errorf("%q is not a part of the bundle", name)
	}
	data, err := r.read(name, maxPartSize)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("the bundle lists %q but does not hold it", name)
	}
	return data, err
}

// File opens a file the manifest lists; reading it to the end checks the
// content against its hash and size, and a mismatch is the read's error
func (r *Reader) File(hash string) (io.ReadCloser, File, error) {
	f, ok := r.manifest.File(hash)
	if !ok {
		return nil, File{}, fmt.Errorf("the bundle has no file %s", hash)
	}
	name, _ := FilePath(hash)
	src, err := r.fsys.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, File{}, fmt.Errorf("the bundle lists the file %s (%s) but does not hold it", hash, f.Name)
	} else if err != nil {
		return nil, File{}, err
	}
	return &checkedFile{src: src, file: f, hash: sha256.New()}, f, nil
}

// Verify reads every part and every file the manifest lists and checks each
// file against its hash and size, and refuses a file nothing lists
func (r *Reader) Verify() error {
	for _, p := range r.manifest.Parts {
		f, err := r.fsys.Open(p.Path)
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("the bundle lists %q but does not hold it", p.Path)
		} else if err != nil {
			return err
		}
		f.Close()
	}

	for _, f := range r.manifest.Files {
		src, _, err := r.File(f.Hash)
		if err != nil {
			return err
		}
		_, err = io.Copy(io.Discard, src)
		src.Close()
		if err != nil {
			return err
		}
	}

	ee, err := fs.ReadDir(r.fsys, FilesDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, e := range ee {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if _, ok := r.manifest.File(e.Name()); !ok {
			return fmt.Errorf("the bundle holds the file %s, which its manifest does not list", e.Name())
		}
	}
	return nil
}

// Close lets go of the bundle
func (r *Reader) Close() error {
	if r.closer != nil {
		return r.closer.Close()
	}
	return nil
}

// checkedFile hashes what is read from it and fails the read that would end a
// content its manifest entry does not describe
type checkedFile struct {
	src  io.ReadCloser
	file File
	hash interface {
		io.Writer
		Sum([]byte) []byte
	}
	read int64
	done bool
}

func (c *checkedFile) Read(p []byte) (int, error) {
	n, err := c.src.Read(p)
	c.read += int64(n)
	c.hash.Write(p[:n])

	if c.read > c.file.Size {
		return n, fmt.Errorf("the file %s is larger than the %d bytes its manifest entry gives", c.file.Hash, c.file.Size)
	}
	if err == io.EOF && !c.done {
		c.done = true
		if c.read != c.file.Size {
			return n, fmt.Errorf("the file %s holds %d bytes, its manifest entry gives %d", c.file.Hash, c.read, c.file.Size)
		}
		if got := hex.EncodeToString(c.hash.Sum(nil)); got != c.file.Hash {
			return n, fmt.Errorf("the file %s does not match its hash: its content hashes to %s", c.file.Hash, got)
		}
	}
	return n, err
}

func (c *checkedFile) Close() error {
	return c.src.Close()
}
