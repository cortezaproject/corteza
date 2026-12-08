package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"database/sql/driver"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/sql"
	"reflect"
	"time"
)

type (
	Attachment struct {
		ID         uint64         `json:"attachmentID,string"`
		TenantID   uint64         `json:"tenantID,string,omitempty"`
		ProjectID  uint64         `json:"projectID,string,omitempty"`
		OwnerID    uint64         `json:"ownerID,string"`
		Kind       string         `json:"-"`
		Url        string         `json:"url,omitempty"`
		PreviewUrl string         `json:"previewUrl,omitempty"`
		Name       string         `json:"name,omitempty"`
		Meta       AttachmentMeta `json:"meta"`
		CreatedAt  time.Time      `json:"createdAt,omitempty"`
		UpdatedAt  *time.Time     `json:"updatedAt,omitempty"`
		DeletedAt  *time.Time     `json:"deletedAt,omitempty"`
	}

	AttachmentMeta struct {
		Original   AttachmentFileMeta    `json:"original"`
		Preview    *AttachmentFileMeta   `json:"preview,omitempty"`
		Labels     map[string]string     `json:"labels,omitempty"`
		Transcript *AttachmentTranscript `json:"-"`
	}

	AttachmentTranscript struct {
		Text      string `json:"text"`
		PagesRead int    `json:"pagesRead"`
		Pages     int    `json:"pages"`
	}

	AttachmentFileMeta struct {
		Size      int64                `json:"size"`
		Extension string               `json:"ext"`
		Mimetype  string               `json:"mimetype"`
		Image     *AttachmentImageMeta `json:"image,omitempty"`
	}

	AttachmentImageMeta struct {
		Width           int    `json:"width,omitempty"`
		Height          int    `json:"height,omitempty"`
		Animated        bool   `json:"animated"`
		Initial         string `json:"initial,omitempty"`
		InitialColor    string `json:"initial-color,omitempty"`
		BackgroundColor string `json:"background-color,omitempty"`
	}
)

func (r Attachment) Clone() *Attachment {
	dup := r
	dup.Meta = *r.Meta.Clone()

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.DeletedAt != nil {
		v := *r.DeletedAt
		dup.DeletedAt = &v
	}

	return &dup
}

func (r Attachment) Diff(cmp *Attachment) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &Attachment{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "attachmentID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.OwnerID != cmp.OwnerID {
		out = append(out, &revisions.Change{Key: "ownerID", Old: []any{cmp.OwnerID}, New: []any{r.OwnerID}})
	}

	if r.Url != cmp.Url {
		out = append(out, &revisions.Change{Key: "url", Old: []any{cmp.Url}, New: []any{r.Url}})
	}

	if r.PreviewUrl != cmp.PreviewUrl {
		out = append(out, &revisions.Change{Key: "previewUrl", Old: []any{cmp.PreviewUrl}, New: []any{r.PreviewUrl}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	if !reflect.DeepEqual(r.DeletedAt, cmp.DeletedAt) {
		out = append(out, &revisions.Change{Key: "deletedAt", Old: []any{cmp.DeletedAt}, New: []any{r.DeletedAt}})
	}

	return out
}

func (r AttachmentMeta) Clone() *AttachmentMeta {
	dup := r
	dup.Original = *r.Original.Clone()

	if r.Preview != nil {
		dup.Preview = r.Preview.Clone()
	}

	if r.Labels != nil {
		dup.Labels = make(map[string]string, len(r.Labels))
		for k, v := range r.Labels {
			dup.Labels[k] = v
		}
	}

	if r.Transcript != nil {
		dup.Transcript = r.Transcript.Clone()
	}

	return &dup
}

func (r AttachmentMeta) Diff(cmp *AttachmentMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AttachmentMeta{}
	}
	for _, c := range r.Original.Diff(&cmp.Original) {
		c.Key = "original." + c.Key
		out = append(out, c)
	}

	if (r.Preview == nil) != (cmp.Preview == nil) {
		out = append(out, &revisions.Change{Key: "preview", Old: []any{cmp.Preview}, New: []any{r.Preview}})
	} else if r.Preview != nil {
		for _, c := range r.Preview.Diff(cmp.Preview) {
			c.Key = "preview." + c.Key
			out = append(out, c)
		}
	}

	if !reflect.DeepEqual(r.Labels, cmp.Labels) {
		out = append(out, &revisions.Change{Key: "labels", Old: []any{cmp.Labels}, New: []any{r.Labels}})
	}

	return out
}

func (r AttachmentTranscript) Clone() *AttachmentTranscript {
	dup := r
	return &dup
}

func (r AttachmentTranscript) Diff(cmp *AttachmentTranscript) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AttachmentTranscript{}
	}
	if r.Text != cmp.Text {
		out = append(out, &revisions.Change{Key: "text", Old: []any{cmp.Text}, New: []any{r.Text}})
	}

	if r.PagesRead != cmp.PagesRead {
		out = append(out, &revisions.Change{Key: "pagesRead", Old: []any{cmp.PagesRead}, New: []any{r.PagesRead}})
	}

	if r.Pages != cmp.Pages {
		out = append(out, &revisions.Change{Key: "pages", Old: []any{cmp.Pages}, New: []any{r.Pages}})
	}

	return out
}

func (r *AttachmentTranscript) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AttachmentTranscript) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AttachmentFileMeta) Clone() *AttachmentFileMeta {
	dup := r
	if r.Image != nil {
		dup.Image = r.Image.Clone()
	}

	return &dup
}

func (r AttachmentFileMeta) Diff(cmp *AttachmentFileMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AttachmentFileMeta{}
	}
	if r.Size != cmp.Size {
		out = append(out, &revisions.Change{Key: "size", Old: []any{cmp.Size}, New: []any{r.Size}})
	}

	if r.Extension != cmp.Extension {
		out = append(out, &revisions.Change{Key: "ext", Old: []any{cmp.Extension}, New: []any{r.Extension}})
	}

	if r.Mimetype != cmp.Mimetype {
		out = append(out, &revisions.Change{Key: "mimetype", Old: []any{cmp.Mimetype}, New: []any{r.Mimetype}})
	}

	if (r.Image == nil) != (cmp.Image == nil) {
		out = append(out, &revisions.Change{Key: "image", Old: []any{cmp.Image}, New: []any{r.Image}})
	} else if r.Image != nil {
		for _, c := range r.Image.Diff(cmp.Image) {
			c.Key = "image." + c.Key
			out = append(out, c)
		}
	}

	return out
}

func (r *AttachmentFileMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AttachmentFileMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AttachmentImageMeta) Clone() *AttachmentImageMeta {
	dup := r
	return &dup
}

func (r AttachmentImageMeta) Diff(cmp *AttachmentImageMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AttachmentImageMeta{}
	}
	if r.Width != cmp.Width {
		out = append(out, &revisions.Change{Key: "width", Old: []any{cmp.Width}, New: []any{r.Width}})
	}

	if r.Height != cmp.Height {
		out = append(out, &revisions.Change{Key: "height", Old: []any{cmp.Height}, New: []any{r.Height}})
	}

	if r.Animated != cmp.Animated {
		out = append(out, &revisions.Change{Key: "animated", Old: []any{cmp.Animated}, New: []any{r.Animated}})
	}

	if r.Initial != cmp.Initial {
		out = append(out, &revisions.Change{Key: "initial", Old: []any{cmp.Initial}, New: []any{r.Initial}})
	}

	if r.InitialColor != cmp.InitialColor {
		out = append(out, &revisions.Change{Key: "initial-color", Old: []any{cmp.InitialColor}, New: []any{r.InitialColor}})
	}

	if r.BackgroundColor != cmp.BackgroundColor {
		out = append(out, &revisions.Change{Key: "background-color", Old: []any{cmp.BackgroundColor}, New: []any{r.BackgroundColor}})
	}

	return out
}

func (r *AttachmentImageMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AttachmentImageMeta) Value() (driver.Value, error) { return json.Marshal(r) }
