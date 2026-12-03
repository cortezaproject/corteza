package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/crusttech/human/server/compose/types"
	mentiontext "github.com/crusttech/human/server/pkg/mention"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
)

// weblinkLabelKinds are the field kinds whose value can name a record.
var weblinkLabelKinds = map[string]bool{"String": true, "Email": true, "Url": true, "Select": true, "Number": true}

// registerWeblinks teaches weblink to name links to namespaces, pages,
// modules, charts and records, each through its service and so under the
// asker's access.
func registerWeblinks() {
	weblink.Register("compose:namespace", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		ns, err := weblinkNamespace(ctx, ref.Slug)
		if err != nil {
			return "", "", err
		}
		return ns.Name, "", nil
	})

	weblink.Register("compose:page", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		ns, err := weblinkNamespace(ctx, ref.Slug)
		if err != nil {
			return "", "", err
		}
		p, err := DefaultPage.FindByID(ctx, ns.ID, ref.ID)
		if err != nil {
			return "", "", err
		}
		return p.Title, ns.Name, nil
	})

	weblink.Register("compose:module", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		ns, err := weblinkNamespace(ctx, ref.Slug)
		if err != nil {
			return "", "", err
		}
		m, err := DefaultModule.FindByID(ctx, ns.ID, ref.ID)
		if err != nil {
			return "", "", err
		}
		return m.Name, ns.Name, nil
	})

	weblink.Register("compose:chart", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		ns, err := weblinkNamespace(ctx, ref.Slug)
		if err != nil {
			return "", "", err
		}
		c, err := DefaultChart.FindByID(ctx, ns.ID, ref.ID)
		if err != nil {
			return "", "", err
		}
		return c.Name, ns.Name, nil
	})

	weblink.Register("compose:record", weblinkRecord)
	weblink.RegisterStatus("compose:record", weblinkRecordStatus)
}

// namespaceIDPart reads the namespace part of a link as an ID, which is how a
// namespace without a slug is linked. Only a number as long as an ID counts.
func namespaceIDPart(part string) (uint64, bool) {
	if len(part) < 10 {
		return 0, false
	}
	id, err := strconv.ParseUint(part, 10, 64)
	return id, err == nil && id > 0
}

// weblinkNamespace is the namespace a link names, by slug or, for one
// without a slug, by ID.
func weblinkNamespace(ctx context.Context, part string) (*types.Namespace, error) {
	if id, ok := namespaceIDPart(part); ok {
		return DefaultNamespace.FindByID(ctx, id)
	}
	return DefaultNamespace.FindByHandle(ctx, part)
}

// weblinkRecord names a record by its first field, in the module's order,
// holding a short value the asker may read, and gives its module as where it
// lives. Reading the record is the one check: the namespace and page only
// locate it.
func weblinkRecord(ctx context.Context, ref weburl.Ref) (string, string, error) {
	r, m, err := weblinkFindRecord(ctx, ref)
	if err != nil {
		return "", "", err
	}
	return recordLabel(m, r), m.Name, nil
}

// weblinkRecordStatus is the record's status, as its option's text, and the
// colours that option sets.
func weblinkRecordStatus(ctx context.Context, ref weburl.Ref) (string, *weblink.Style) {
	r, m, err := weblinkFindRecord(ctx, ref)
	if err != nil {
		return "", nil
	}
	return recordStatus(m, r)
}

// weblinkFindRecord is the record a link names, and its module.
func weblinkFindRecord(ctx context.Context, ref weburl.Ref) (*types.Record, *types.Module, error) {
	var (
		ns  *types.Namespace
		err error
	)
	if id, ok := namespaceIDPart(ref.Slug); ok {
		ns, err = store.LookupComposeNamespaceByID(ctx, DefaultStore, id)
	} else {
		ns, err = store.LookupComposeNamespaceBySlug(ctx, DefaultStore, ref.Slug)
	}
	if err != nil {
		return nil, nil, err
	}
	moduleID := ref.ModuleID
	if ref.PageID > 0 {
		p, err := store.LookupComposePageByID(ctx, DefaultStore, ref.PageID)
		if err != nil {
			return nil, nil, err
		}
		if p.NamespaceID != ns.ID || p.ModuleID == 0 {
			return nil, nil, RecordErrNotFound()
		}
		moduleID = p.ModuleID
	}

	r, _, err := DefaultRecord.FindByID(ctx, ns.ID, moduleID, ref.ID)
	if err != nil {
		return nil, nil, err
	}
	m := r.GetModule()
	if m == nil {
		return nil, nil, RecordErrNotFound()
	}
	return r, m, nil
}

// statusName is how a field holding a record's status is named or labelled.
var statusName = regexp.MustCompile(`(?i)(^|[^a-z])(status|state|stage)([^a-z]|$)`)

// recordStatus is the value of the module's first single Select field named
// or labelled as a status, state or stage that the record has one for, as its
// option's text, with the colours the option sets. A record without one has
// no status.
func recordStatus(m *types.Module, r *types.Record) (string, *weblink.Style) {
	for _, f := range m.Fields {
		if f.Kind != "Select" || f.Multi || !(statusName.MatchString(f.Name) || statusName.MatchString(f.Label)) {
			continue
		}
		v := r.Values.Get(f.Name, 0)
		if v == nil || v.Value == "" {
			continue
		}
		return selectOptionText(f, v.Value), selectOptionStyle(f, v.Value)
	}
	return "", nil
}

// selectOptionStyle is the colours a Select field's option for value sets,
// or nil when it sets none.
func selectOptionStyle(f *types.ModuleField, value string) *weblink.Style {
	opts, _ := f.Options["options"].([]any)
	for _, o := range opts {
		opt, ok := o.(map[string]any)
		if !ok || fmt.Sprint(opt["value"]) != value {
			continue
		}
		style, _ := opt["style"].(map[string]any)
		bg, _ := style["backgroundColor"].(string)
		fg, _ := style["textColor"].(string)
		if bg == "" && fg == "" {
			return nil
		}
		return &weblink.Style{BackgroundColor: bg, TextColor: fg}
	}
	return nil
}

// selectOptionText is the text a Select field shows for value: its option's
// text, or the value when the option has none.
func selectOptionText(f *types.ModuleField, value string) string {
	opts, _ := f.Options["options"].([]any)
	for _, o := range opts {
		switch opt := o.(type) {
		case map[string]any:
			if fmt.Sprint(opt["value"]) == value {
				if text, _ := opt["text"].(string); text != "" {
					return text
				}
				return value
			}
		}
	}
	return value
}

// recordLabel is the first label-kind field value the record holds, as plain
// text; rich text and multi-line text are passed over.
func recordLabel(m *types.Module, r *types.Record) string {
	for _, f := range m.Fields {
		if !weblinkLabelKinds[f.Kind] || f.Options.Bool("useRichTextEditor") || f.Options.Bool("multiLine") {
			continue
		}
		if v := r.Values.Get(f.Name, 0); v != nil {
			if text := mentiontext.PlainText(v.Value); text != "" {
				return text
			}
		}
	}
	return ""
}
