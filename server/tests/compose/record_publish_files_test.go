package compose

import (
	"context"
	"fmt"
	"net/http"
	"sort"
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
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// Every file of a record copied by a publish opens in the new live version
// with the bytes it had, after a second publish too, and the version a publish
// replaced keeps serving its own.
func TestPublishCarriesRecordFiles(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "record.create", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read", "update")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	live := &sysTypes.Project{ID: id.Next(), Handle: "files_" + rs(), Status: sysTypes.ProjectStatusActive}
	ns := &types.Namespace{ID: id.Next(), Name: "Publish files", Slug: live.Handle, Enabled: true, ProjectID: live.ID, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	live.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, live))

	m := h.createModule(ns, &types.Module{
		Name:        "Document",
		Handle:      "document",
		NamespaceID: ns.ID,
		ProjectID:   live.ID,
		Fields: types.ModuleFieldSet{
			{Kind: "String", Name: "title"},
			{Kind: "File", Name: "one"},
			{Kind: "File", Name: "many", Multi: true},
		},
	})

	upload := func(field, name, body string) string {
		var out struct {
			Response struct {
				ID uint64 `json:"attachmentID,string"`
			} `json:"response"`
		}
		helpers.InitFileUpload(t, h.apiInit(),
			fmt.Sprintf("/namespace/%d/module/%d/record/attachment", ns.ID, m.ID),
			map[string]string{"fieldName": field},
			[]byte(body), name, "text/plain",
		).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&out)
		return fmt.Sprint(out.Response.ID)
	}

	// field[place] -> file name and bytes
	want := map[string][2]string{
		"one[0]":  {"one.txt", "the only file"},
		"many[0]": {"first.txt", "the first of many"},
		"many[1]": {"second.txt", "the second of many"},
	}
	ids := map[string]string{}
	for _, k := range []string{"one[0]", "many[0]", "many[1]"} {
		field := k[:len(k)-3]
		ids[k] = upload(field, want[k][0], want[k][1])
	}

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d/record/", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"values": [
			{"name": "title", "value": "with files"},
			{"name": "one", "value": %q},
			{"name": "many", "value": %q},
			{"name": "many", "value": %q}
		]}`, ids["one[0]"], ids["many[0]"], ids["many[1]"])).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	// files reads the file values of the one record of a module, by field[place].
	files := func(mod *types.Module) map[string]string {
		rr, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, mod, types.RecordFilter{})
		h.noError(err)
		h.a.Len(rr, 1)
		out := map[string]string{}
		for _, v := range rr[0].Values {
			if v.Name == "one" || v.Name == "many" {
				out[fmt.Sprintf("%s[%d]", v.Name, v.Place)] = v.Value
			}
		}
		return out
	}

	// served checks every file opens under the namespace with its name and bytes.
	served := func(t *testing.T, nsID uint64, got map[string]string) {
		keys := make([]string, 0, len(want))
		for k := range want {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		h.a.Len(got, len(want), "every file value is kept: %v", got)

		for _, k := range keys {
			attID := got[k]
			h.apiInit().
				Get(fmt.Sprintf("/namespace/%d/attachment/record/%s", nsID, attID)).
				Header("Accept", "application/json").
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertNoErrors).
				Assert(jsonpath.Equal(`$.response.name`, want[k][0])).
				End()

			var aID uint64
			_, _ = fmt.Sscan(attID, &aID)
			h.apiInit().
				Get(fmt.Sprintf("/namespace/%d/attachment/record/%s/original/%s", nsID, attID, want[k][0])).
				Query("sign", auth.DefaultSigner.Sign(h.cUser.ID, nsID, aID)).
				Query("userID", fmt.Sprintf("%d", h.cUser.ID)).
				Expect(t).
				Status(http.StatusOK).
				Body(want[k][1]).
				End()
		}
	}

	// publish branches a draft off a live version and publishes it.
	publish := func(from uint64) (*sysTypes.Project, *types.Module) {
		draft, err := sysService.DefaultProject.CreateRevision(ctx, from)
		h.noError(err)
		mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: draft.Config.NamespaceID})
		h.noError(err)
		h.a.Len(mm, 1)

		// No gates to sign: the publish below is the point, not its approval.
		draft.Config.Gates = &sysTypes.ProjectGates{}
		h.noError(store.UpdateProject(ctx, s, draft))

		_, err = sysService.DefaultProject.Publish(ctx, draft.ID, sysTypes.PublishRequest{Confirm: true})
		h.noError(err)
		return draft, h.lookupModuleByID(mm[0].ID)
	}

	served(t, ns.ID, files(m))

	second, secondModule := publish(live.ID)
	secondFiles := files(secondModule)

	t.Run("the new live version serves the files", func(t *testing.T) {
		served(t, second.Config.NamespaceID, secondFiles)
	})

	t.Run("the replaced version keeps its own files", func(t *testing.T) {
		h.a.Equal(ids, files(m))
		served(t, ns.ID, files(m))
	})

	t.Run("a second publish carries them again", func(t *testing.T) {
		third, thirdModule := publish(second.ID)
		served(t, third.Config.NamespaceID, files(thirdModule))
		served(t, second.Config.NamespaceID, files(secondModule))
	})
}
