package compose

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// requiredLinkFixture is a live version whose modules link to each other
// through required Record fields: customer.referrer to its own module,
// customer.lastOrder and order.customer across, order.watchers multi-value.
type requiredLinkFixture struct {
	live     *sysTypes.Project
	ns       *types.Namespace
	customer *types.Module
	order    *types.Module
}

func (h helper) requiredLinkFixture(handle string) requiredLinkFixture {
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "record.create", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read", "update")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	live := &sysTypes.Project{ID: id.Next(), Handle: handle + "_" + rs(), Status: sysTypes.ProjectStatusActive}
	ns := &types.Namespace{ID: id.Next(), Name: "Publish links", Slug: live.Handle, Enabled: true, ProjectID: live.ID, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	live.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, live))

	customerID, orderID := id.Next(), id.Next()
	link := func(name string, to uint64, multi bool) *types.ModuleField {
		return &types.ModuleField{
			Kind:     "Record",
			Name:     name,
			Required: true,
			Multi:    multi,
			Options:  types.ModuleFieldOptions{"moduleID": strconv.FormatUint(to, 10)},
		}
	}

	customer := h.createModule(ns, &types.Module{
		ID:          customerID,
		Name:        "Customer",
		Handle:      "customer",
		NamespaceID: ns.ID,
		ProjectID:   live.ID,
		Fields: types.ModuleFieldSet{
			{Kind: "String", Name: "name"},
			link("referrer", customerID, false),
			link("lastOrder", orderID, false),
		},
	})
	order := h.createModule(ns, &types.Module{
		ID:          orderID,
		Name:        "Order",
		Handle:      "order",
		NamespaceID: ns.ID,
		ProjectID:   live.ID,
		Fields: types.ModuleFieldSet{
			{Kind: "String", Name: "title"},
			link("customer", customerID, false),
			link("watchers", customerID, true),
		},
	})

	return requiredLinkFixture{live: live, ns: ns, customer: customer, order: order}
}

// linkTo is a Record value pointing at rec.
func linkTo(name string, place uint, rec uint64) *types.RecordValue {
	return &types.RecordValue{Name: name, Value: strconv.FormatUint(rec, 10), Ref: rec, Place: place}
}

// linksByName reads every record of the module the draft's namespace holds
// under handle, as name -> field[place] -> the name the linked record carries.
func (h helper) linksByName(nsID uint64, handle string) map[string]map[string]string {
	mm, _, err := store.SearchComposeModules(context.Background(), service.DefaultStore, types.ModuleFilter{NamespaceID: nsID})
	h.noError(err)

	mods := map[string]*types.Module{}
	for _, m := range mm {
		mods[m.Handle] = h.lookupModuleByID(m.ID)
	}

	// every record of the namespace, by id, with its name
	names := map[string]string{}
	records := map[string]*types.Record{}
	for hdl, m := range mods {
		rr, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, m, types.RecordFilter{ModuleID: m.ID, NamespaceID: nsID})
		h.noError(err)
		for _, r := range rr {
			id := strconv.FormatUint(r.ID, 10)
			for _, v := range r.Values {
				if v.Name == "name" || v.Name == "title" {
					names[id] = v.Value
				}
			}
			if hdl == handle {
				records[id] = r
			}
		}
	}

	out := map[string]map[string]string{}
	for id, r := range records {
		links := map[string]string{}
		for _, v := range r.Values {
			if v.Name == "name" || v.Name == "title" {
				continue
			}
			to, ok := names[v.Value]
			if !ok {
				to = "unknown record " + v.Value
			}
			links[fmt.Sprintf("%s[%d]", v.Name, v.Place)] = to
		}
		out[names[id]] = links
	}
	return out
}

// namespaceRecordCount counts the records of every module of the namespace.
func (h helper) namespaceRecordCount(nsID uint64) int {
	mm, _, err := store.SearchComposeModules(context.Background(), service.DefaultStore, types.ModuleFilter{NamespaceID: nsID})
	h.noError(err)
	n := 0
	for _, m := range mm {
		mod := h.lookupModuleByID(m.ID)
		rr, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, mod, types.RecordFilter{ModuleID: mod.ID, NamespaceID: nsID})
		h.noError(err)
		n += len(rr)
	}
	return n
}

// branch creates a draft off a live version with no gates to sign.
func (h helper) branch(from uint64) *sysTypes.Project {
	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	draft, err := sysService.DefaultProject.CreateRevision(ctx, from)
	h.noError(err)
	draft.Config.Gates = &sysTypes.ProjectGates{}
	h.noError(store.UpdateProject(ctx, service.DefaultStore, draft))
	return draft
}

func (h helper) publishDraft(draft *sysTypes.Project) error {
	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	_, err := sysService.DefaultProject.Publish(ctx, draft.ID, sysTypes.PublishRequest{Confirm: true})
	return err
}

// A project whose modules link through required Record fields publishes: every
// record is copied and its links, single and multi-value, to its own module
// and to a module copied before or after it, point at the new version's
// records, on a second publish too.
func TestPublishCopiesRequiredRecordLinks(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()
	f := h.requiredLinkFixture("reqlinks")

	c1, c2, o1 := id.Next(), id.Next(), id.Next()
	h.makeRecordWithID(f.customer, c1,
		&types.RecordValue{Name: "name", Value: "Ada"}, linkTo("referrer", 0, c2), linkTo("lastOrder", 0, o1))
	h.makeRecordWithID(f.customer, c2,
		&types.RecordValue{Name: "name", Value: "Bea"}, linkTo("referrer", 0, c1), linkTo("lastOrder", 0, o1))
	h.makeRecordWithID(f.order, o1,
		&types.RecordValue{Name: "title", Value: "First order"}, linkTo("customer", 0, c1),
		linkTo("watchers", 0, c1), linkTo("watchers", 1, c2))

	want := map[string]map[string]map[string]string{
		"customer": {
			"Ada": {"referrer[0]": "Bea", "lastOrder[0]": "First order"},
			"Bea": {"referrer[0]": "Ada", "lastOrder[0]": "First order"},
		},
		"order": {
			"First order": {"customer[0]": "Ada", "watchers[0]": "Ada", "watchers[1]": "Bea"},
		},
	}
	check := func(nsID uint64) {
		for _, handle := range []string{"customer", "order"} {
			h.a.Equal(want[handle], h.linksByName(nsID, handle), "links of %s", handle)
		}
	}
	check(f.ns.ID)

	second := h.branch(f.live.ID)
	h.noError(h.publishDraft(second))
	second = h.lookupProject(second.ID)
	h.a.Equal(sysTypes.ProjectStatusActive, second.Status)

	t.Run("the new version holds every record with its links remapped", func(t *testing.T) {
		check(second.Config.NamespaceID)
	})

	t.Run("a second publish copies them again", func(t *testing.T) {
		third := h.branch(second.ID)
		h.noError(h.publishDraft(third))
		check(h.lookupProject(third.ID).Config.NamespaceID)
	})
}

// A record whose required link is empty in the source is still refused, and a
// link the second pass cannot resolve still stops the publish: the draft stays
// a draft holding no copied record, and the live version keeps its own.
func TestPublishRefusesEmptyRequiredLink(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	refused := func(t *testing.T, f requiredLinkFixture, wantErr string) {
		draft := h.branch(f.live.ID)
		before := h.namespaceRecordCount(draft.Config.NamespaceID)

		err := h.publishDraft(draft)
		h.a.Error(err)
		h.a.Contains(err.Error(), wantErr)
		h.a.Contains(err.Error(), "nothing was published")

		h.a.Equal(sysTypes.ProjectStatusDraft, h.lookupProject(draft.ID).Status)
		h.a.Equal(sysTypes.ProjectStatusActive, h.lookupProject(f.live.ID).Status)
		h.a.Equal(before, h.namespaceRecordCount(draft.Config.NamespaceID), "the draft holds no copied record")
		h.a.Equal(3, h.namespaceRecordCount(f.ns.ID), "the live version keeps its records")
	}

	t.Run("an empty required link", func(t *testing.T) {
		f := h.requiredLinkFixture("emptylink")
		c1, o1 := id.Next(), id.Next()
		h.makeRecordWithID(f.customer, c1,
			&types.RecordValue{Name: "name", Value: "Ada"}, linkTo("referrer", 0, c1), linkTo("lastOrder", 0, o1))
		h.makeRecordWithID(f.order, o1,
			&types.RecordValue{Name: "title", Value: "First order"}, linkTo("customer", 0, c1), linkTo("watchers", 0, c1))
		// no lastOrder: refused as on any create
		h.makeRecordWithID(f.customer, id.Next(),
			&types.RecordValue{Name: "name", Value: "Cy"}, linkTo("referrer", 0, c1))

		refused(t, f, `field "lastOrder": record-field.errors.empty`)
	})

	t.Run("a required link the second pass cannot resolve", func(t *testing.T) {
		f := h.requiredLinkFixture("lostlink")
		c1, o1 := id.Next(), id.Next()
		h.makeRecordWithID(f.customer, c1,
			&types.RecordValue{Name: "name", Value: "Ada"}, linkTo("referrer", 0, c1), linkTo("lastOrder", 0, o1))
		h.makeRecordWithID(f.order, o1,
			&types.RecordValue{Name: "title", Value: "First order"}, linkTo("customer", 0, c1), linkTo("watchers", 0, c1))
		// a link to a record that is not there
		h.makeRecordWithID(f.order, id.Next(),
			&types.RecordValue{Name: "title", Value: "Lost order"}, linkTo("customer", 0, id.Next()), linkTo("watchers", 0, c1))

		refused(t, f, "could not be remapped")
	})
}

func (h helper) lookupProject(projectID uint64) *sysTypes.Project {
	p, err := store.LookupProjectByID(context.Background(), service.DefaultStore, projectID)
	h.noError(err)
	return p
}

// makeRecordWithID stores a record with the given id straight through the
// DAL, without the record service's checks.
func (h helper) makeRecordWithID(module *types.Module, recID uint64, rvs ...*types.RecordValue) {
	for _, rv := range rvs {
		rv.RecordID = recID
	}
	rec := &types.Record{
		ID:          recID,
		CreatedAt:   time.Now(),
		ModuleID:    module.ID,
		NamespaceID: module.NamespaceID,
		OwnedBy:     h.cUser.ID,
		Values:      rvs,
	}
	rec.SetModule(module)
	_, err := dalutils.ComposeRecordCreate(context.Background(), defDal, module, rec)
	h.noError(err)
}
