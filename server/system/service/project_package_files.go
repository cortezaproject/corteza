package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// ProjectPackageFileName is the package's name inside its folder of a bundle
const ProjectPackageFileName = "package.json"

type (
	// ProjectPackageFile is a file one of the package's resources reads. Ref
	// is the attachment as the resources name it, Of what reads it when that
	// is not a knowledge source; Hash is the file in the bundle, and is empty
	// when the package travels without its files.
	ProjectPackageFile struct {
		Ref       uint64 `json:"ref,string"`
		Of        string `json:"of,omitempty"`
		Hash      string `json:"hash,omitempty"`
		Name      string `json:"name"`
		Size      int64  `json:"size"`
		MediaType string `json:"mediaType,omitempty"`
	}

	// PackageFileOpener opens a file of the bundle the package came in
	PackageFileOpener func(hash string) (io.ReadCloser, error)

	packageAttachments interface {
		OpenOriginal(att *types.Attachment) (io.ReadSeekCloser, error)
		CreateKnowledgeAttachment(ctx context.Context, knowledgeBaseID uint64, name string, size int64, fh io.ReadSeeker) (*types.Attachment, error)
	}
)

// projectPackageAttachments is where a package's files are read and stored
var projectPackageAttachments = func() packageAttachments {
	if DefaultAttachment == nil {
		return nil
	}
	return DefaultAttachment
}

// packageFiles lists the attachments the package's resources read
func packageFiles(ctx context.Context, s store.Storer, attachmentIDs []uint64) (out []ProjectPackageFile, err error) {
	seen := map[uint64]bool{}
	for _, id := range attachmentIDs {
		if seen[id] {
			continue
		}
		seen[id] = true

		att, err := store.LookupAttachmentByID(ctx, s, id)
		if errors.IsNotFound(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		out = append(out, ProjectPackageFile{
			Ref:       att.ID,
			Name:      att.Name,
			Size:      att.Meta.Original.Size,
			MediaType: att.Meta.Original.Mimetype,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Ref < out[j].Ref })
	return
}

// WritePackage writes the package into its own folder of a bundle: its files
// first, each under its hash, then the document that names them
func (svc *project) WritePackage(ctx context.Context, w *bundle.Writer, dir string, pkg *ProjectPackage) (part bundle.Part, err error) {
	for i := range pkg.Files {
		f := &pkg.Files[i]
		f.Hash = ""

		rc, err := svc.openPackageFile(ctx, *f)
		if err != nil {
			return part, fmt.Errorf("file %q: %w", f.Name, err)
		}
		if rc == nil {
			continue
		}
		stored, err := w.AddFile(rc, f.Name, f.MediaType)
		rc.Close()
		if err != nil {
			return part, fmt.Errorf("file %q: %w", f.Name, err)
		}
		f.Hash, f.Size = stored.Hash, stored.Size
	}

	doc, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return part, err
	}

	part = bundle.Part{
		Path:   path.Join(dir, ProjectPackageFileName),
		Kind:   bundle.PartProject,
		Handle: pkg.Source.Handle,
		Name:   pkg.Name,
		Counts: map[string]int{},
	}
	if pkg.Project != nil {
		part.Revision = pkg.Project.Revision
	}
	for key, raw := range pkg.Resources {
		var set []json.RawMessage
		if json.Unmarshal(raw, &set) == nil && len(set) > 0 {
			part.Counts[key] = len(set)
		}
	}
	return part, w.Put(part.Path, doc)
}

// openPackageFile opens a file of the package on this instance, or nothing
// when it is not here to be read
func (svc *project) openPackageFile(ctx context.Context, f ProjectPackageFile) (io.ReadCloser, error) {
	if f.Of == packageFileOfPage {
		if projectPackagePageAttachments == nil {
			return nil, nil
		}
		att, err := store.LookupComposeAttachmentByID(ctx, svc.store, f.Ref)
		if errors.IsNotFound(err) {
			return nil, nil
		} else if err != nil {
			return nil, err
		}
		return nilIfNoFile(projectPackagePageAttachments.OpenOriginal(att))
	}

	atts := projectPackageAttachments()
	if atts == nil {
		return nil, nil
	}
	att, err := store.LookupAttachmentByID(ctx, svc.store, f.Ref)
	if errors.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return nilIfNoFile(atts.OpenOriginal(att))
}

// nilIfNoFile is the opened file as a plain nil when there is none
func nilIfNoFile(rc io.ReadSeekCloser, err error) (io.ReadCloser, error) {
	if err != nil || rc == nil {
		return nil, err
	}
	return rc, nil
}

// ReadPackage reads a project part of a bundle, and how its files are opened
func ReadPackage(r *bundle.Reader, part bundle.Part) (*ProjectPackage, PackageFileOpener, error) {
	doc, err := r.Read(part.Path)
	if err != nil {
		return nil, nil, err
	}
	pkg := &ProjectPackage{}
	if err = json.Unmarshal(doc, pkg); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", part.Path, err)
	}
	return pkg, func(hash string) (io.ReadCloser, error) {
		rc, _, err := r.File(hash)
		return rc, err
	}, nil
}

// attachPackageFiles gives the installed draft its own copy of every file
// its knowledge sources read. A source whose file did not travel keeps its
// indexed text and reads no file.
func (svc *project) attachPackageFiles(ctx context.Context, in ProjectPackageInstall, rev *types.Project) (notCarried []string, err error) {
	kbs, _, err := store.SearchKnowledgeBases(ctx, svc.store, types.KnowledgeBaseFilter{ProjectID: rev.ID, Deleted: filter.StateExcluded})
	if err != nil || len(kbs) == 0 {
		return nil, err
	}
	ids := make([]uint64, len(kbs))
	for i, kb := range kbs {
		ids[i] = kb.ID
	}
	sources, _, err := store.SearchKnowledgeSources(ctx, svc.store, types.KnowledgeSourceFilter{KnowledgeBaseID: ids})
	if err != nil {
		return nil, err
	}

	byRef := make(map[uint64]ProjectPackageFile, len(in.Package.Files))
	for _, f := range in.Package.Files {
		byRef[f.Ref] = f
	}

	var (
		atts   = projectPackageAttachments()
		stored = map[uint64]uint64{}
	)
	for _, src := range sources {
		if src.AttachmentID == 0 {
			continue
		}

		f, listed := byRef[src.AttachmentID]
		if id, ok := stored[src.AttachmentID]; ok {
			src.AttachmentID = id
		} else if !listed || f.Hash == "" || in.Files == nil || atts == nil {
			notCarried = append(notCarried, src.Title)
			src.AttachmentID = 0
		} else {
			rc, err := in.Files(f.Hash)
			if err != nil {
				return nil, fmt.Errorf("file %q: %w", f.Name, err)
			}
			data, err := io.ReadAll(io.LimitReader(rc, KnowledgeFileMaxBytes+1))
			rc.Close()
			if err != nil {
				return nil, fmt.Errorf("file %q: %w", f.Name, err)
			}
			if len(data) > KnowledgeFileMaxBytes {
				return nil, fmt.Errorf("file %q: %w", f.Name, KnowledgeBaseErrFileTooLarge())
			}

			att, err := atts.CreateKnowledgeAttachment(ctx, src.KnowledgeBaseID, f.Name, int64(len(data)), bytes.NewReader(data))
			if err != nil {
				return nil, fmt.Errorf("file %q: %w", f.Name, err)
			}
			stored[src.AttachmentID] = att.ID
			src.AttachmentID = att.ID
		}

		if err = store.UpdateKnowledgeSource(ctx, svc.store, src); err != nil {
			return nil, err
		}
	}
	return notCarried, nil
}
