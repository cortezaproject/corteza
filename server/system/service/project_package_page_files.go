package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// packageFileOfPage marks a package file as one a page's file block shows
const packageFileOfPage = "page"

type packagePageAttachments interface {
	OpenOriginal(att *composeTypes.Attachment) (io.ReadSeekCloser, error)
	CreatePageAttachment(ctx context.Context, namespaceID uint64, name string, size int64, fh io.ReadSeeker, pageID uint64) (*composeTypes.Attachment, error)
}

// projectPackagePageAttachments is where the files of a package's pages are
// read and stored
var projectPackagePageAttachments packagePageAttachments

// SetProjectPackagePageAttachments wires the compose attachments a package's
// pages read. Called from app/boot_levels.go after compose services are
// initialised.
func SetProjectPackagePageAttachments(a packagePageAttachments) {
	projectPackagePageAttachments = a
}

// pageBlockFiles reads the attachments a file block shows, and sets them
// when given a list
func pageBlockFiles(b *composeTypes.PageBlock, set ...[]uint64) (ids []uint64) {
	if b.Kind != "File" || b.Options == nil {
		return nil
	}
	if len(set) > 0 {
		out := make([]any, len(set[0]))
		for i, id := range set[0] {
			out[i] = strconv.FormatUint(id, 10)
		}
		b.Options["attachments"] = out
		return set[0]
	}

	list, _ := b.Options["attachments"].([]any)
	for _, v := range list {
		var id uint64
		switch v := v.(type) {
		case string:
			id, _ = strconv.ParseUint(v, 10, 64)
		case float64:
			id = uint64(v)
		}
		if id != 0 {
			ids = append(ids, id)
		}
	}
	return
}

// packagePageFiles lists the files the pages' file blocks show
func packagePageFiles(ctx context.Context, s store.Storer, pages []*composeTypes.Page) (out []ProjectPackageFile, err error) {
	seen := map[uint64]bool{}
	for _, p := range pages {
		for i := range p.Blocks {
			for _, id := range pageBlockFiles(&p.Blocks[i]) {
				if seen[id] {
					continue
				}
				seen[id] = true

				att, err := store.LookupComposeAttachmentByID(ctx, s, id)
				if errors.IsNotFound(err) {
					continue
				} else if err != nil {
					return nil, err
				}
				out = append(out, ProjectPackageFile{
					Ref:       att.ID,
					Of:        packageFileOfPage,
					Name:      att.Name,
					Size:      att.Meta.Original.Size,
					MediaType: att.Meta.Original.Mimetype,
				})
			}
		}
	}
	return
}

// attachPackagePageFiles gives the installed draft's pages their own copy of
// every file their file blocks show. A file that did not travel is taken off
// its block and reported with the page.
func (svc *project) attachPackagePageFiles(ctx context.Context, in ProjectPackageInstall, rev *types.Project) (notCarried []string, err error) {
	pages, _, err := store.SearchComposePages(ctx, svc.store, composeTypes.PageFilter{NamespaceID: rev.Config.NamespaceID})
	if err != nil {
		return nil, err
	}

	byRef := make(map[uint64]ProjectPackageFile, len(in.Package.Files))
	for _, f := range in.Package.Files {
		byRef[f.Ref] = f
	}

	atts := projectPackagePageAttachments
	for _, p := range pages {
		changed := false
		for i := range p.Blocks {
			b := &p.Blocks[i]
			ids := pageBlockFiles(b)
			if len(ids) == 0 {
				continue
			}

			kept := make([]uint64, 0, len(ids))
			for _, id := range ids {
				f, listed := byRef[id]
				if !listed || f.Hash == "" || in.Files == nil || atts == nil {
					name := f.Name
					if name == "" {
						name = strconv.FormatUint(id, 10)
					}
					notCarried = append(notCarried, fmt.Sprintf("page %q, file %q", p.Title, name))
					continue
				}

				rc, err := in.Files(f.Hash)
				if err != nil {
					return nil, fmt.Errorf("file %q: %w", f.Name, err)
				}
				data, err := io.ReadAll(rc)
				rc.Close()
				if err != nil {
					return nil, fmt.Errorf("file %q: %w", f.Name, err)
				}
				att, err := atts.CreatePageAttachment(ctx, p.NamespaceID, f.Name, int64(len(data)), bytes.NewReader(data), p.ID)
				if err != nil {
					return nil, fmt.Errorf("file %q of page %q: %w", f.Name, p.Title, err)
				}
				kept = append(kept, att.ID)
			}
			pageBlockFiles(b, kept)
			changed = true
		}

		if changed {
			if err = store.UpdateComposePage(ctx, svc.store, p); err != nil {
				return nil, err
			}
		}
	}
	return notCarried, nil
}
