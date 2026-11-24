// Package bundle is the container exports are written to and imports read
// from: a folder, or the same folder as one zip file, holding a manifest, the
// exported resources as text parts and every binary as a file named by the
// hash of its content.
package bundle

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"time"
)

const (
	Format  = "human-bundle"
	Version = 1

	// ManifestName is the one file every bundle has
	ManifestName = "manifest.json"

	// FilesDir holds the binaries, each named by its hash
	FilesDir = "files"

	PartResources = "resources"
	PartProject   = "project"

	// The most a manifest and a text part may hold
	maxManifestSize = 16 << 20
	maxPartSize     = 512 << 20
)

type (
	// Manifest says what a bundle holds; an import reads it before anything else
	Manifest struct {
		Format     string    `json:"format"`
		Version    int       `json:"version"`
		ExportedAt time.Time `json:"exportedAt"`

		// Parts are the text files: resources as envoy YAML, a project as its package
		Parts []Part `json:"parts"`

		// Files are the binaries under files/
		Files []File `json:"files"`

		// Skipped names what the export left out, and why
		Skipped []Skipped `json:"skipped,omitempty"`
	}

	Part struct {
		// Path inside the bundle, slash-separated
		Path string `json:"path"`
		Kind string `json:"kind"`

		// What a project part carries
		Handle   string `json:"handle,omitempty"`
		Name     string `json:"name,omitempty"`
		Revision int    `json:"revision,omitempty"`

		// Holds lists what the part carries, for a person to read
		Holds []Item `json:"holds,omitempty"`

		// Partial marks a part holding chosen resources, not everything
		// their namespaces hold
		Partial bool `json:"partial,omitempty"`

		// Chosen lists what a partial part was asked for; the rest of what
		// it holds came along with these
		Chosen []Item `json:"chosen,omitempty"`

		// Whole names, by slug, the namespaces a partial part carries with
		// everything in them; an import compares these, and only these, for
		// what the target holds beyond them
		Whole []string `json:"whole,omitempty"`

		// Requires lists what the part refers to and does not carry: the
		// target has to hold it already
		Requires []Item `json:"requires,omitempty"`

		// UsedBy lists what on the source uses the part's resources and was
		// left out, for a person to add
		UsedBy []Item `json:"usedBy,omitempty"`

		// Unportable lists the IDs the part's resources hold that could not
		// be written as handles: Kind is what the ID names, Handle the ID
		// and Name where it sits. They travel as they are, and an import
		// that does not find them refuses
		Unportable []Item `json:"unportable,omitempty"`

		// Counts of what it carries by kind, where a list would be too long
		Counts map[string]int `json:"counts,omitempty"`
	}

	Item struct {
		Kind   string `json:"kind"`
		Handle string `json:"handle,omitempty"`
		Name   string `json:"name,omitempty"`
	}

	File struct {
		// Hash is the lowercase hex SHA-256 of the content, and the file's name
		Hash      string `json:"hash"`
		Size      int64  `json:"size"`
		Name      string `json:"name,omitempty"`
		MediaType string `json:"mediaType,omitempty"`
	}

	Skipped struct {
		Kind   string `json:"kind"`
		Handle string `json:"handle,omitempty"`
		Status string `json:"status,omitempty"`
		Reason string `json:"reason"`
	}
)

var (
	ErrNotABundle = errors.New("not a bundle")

	hashShape = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// FilePath is where the file of that hash sits inside a bundle
func FilePath(hash string) (string, error) {
	if !hashShape.MatchString(hash) {
		return "", fmt.Errorf("%q is not a file hash", hash)
	}
	return FilesDir + "/" + hash, nil
}

// partPath refuses a part name that leaves the bundle or takes a reserved place
func partPath(name string) error {
	switch {
	case !fs.ValidPath(name) || name == ".":
		return fmt.Errorf("%q is not a path inside the bundle", name)
	case name == ManifestName:
		return fmt.Errorf("%q is the manifest's name", name)
	case name == FilesDir || strings.HasPrefix(name, FilesDir+"/"):
		return fmt.Errorf("%q is where files are kept", name)
	}
	return nil
}

// Part finds the part at that path
func (m Manifest) Part(path string) (Part, bool) {
	for _, p := range m.Parts {
		if p.Path == path {
			return p, true
		}
	}
	return Part{}, false
}

// PartsOf lists the parts of one kind, in the manifest's order
func (m Manifest) PartsOf(kind string) (out []Part) {
	for _, p := range m.Parts {
		if p.Kind == kind {
			out = append(out, p)
		}
	}
	return
}

// File finds the file of that hash
func (m Manifest) File(hash string) (File, bool) {
	for _, f := range m.Files {
		if f.Hash == hash {
			return f, true
		}
	}
	return File{}, false
}
