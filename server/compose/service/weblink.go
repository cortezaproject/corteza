package service

import (
	"context"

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
		ns, err := DefaultNamespace.FindByHandle(ctx, ref.Slug)
		if err != nil {
			return "", "", err
		}
		return ns.Name, "", nil
	})

	weblink.Register("compose:page", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		ns, err := DefaultNamespace.FindByHandle(ctx, ref.Slug)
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
		ns, err := DefaultNamespace.FindByHandle(ctx, ref.Slug)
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
		ns, err := DefaultNamespace.FindByHandle(ctx, ref.Slug)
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
}

// weblinkRecord names a record by its first field, in the module's order,
// holding a short value the asker may read, and gives its module as where it
// lives. Reading the record is the one check: the namespace and page only
// locate it.
func weblinkRecord(ctx context.Context, ref weburl.Ref) (string, string, error) {
	ns, err := store.LookupComposeNamespaceBySlug(ctx, DefaultStore, ref.Slug)
	if err != nil {
		return "", "", err
	}
	moduleID := ref.ModuleID
	if ref.PageID > 0 {
		p, err := store.LookupComposePageByID(ctx, DefaultStore, ref.PageID)
		if err != nil {
			return "", "", err
		}
		if p.NamespaceID != ns.ID || p.ModuleID == 0 {
			return "", "", RecordErrNotFound()
		}
		moduleID = p.ModuleID
	}

	r, _, err := DefaultRecord.FindByID(ctx, ns.ID, moduleID, ref.ID)
	if err != nil {
		return "", "", err
	}
	m := r.GetModule()
	if m == nil {
		return "", "", RecordErrNotFound()
	}
	return recordLabel(m, r), m.Name, nil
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
