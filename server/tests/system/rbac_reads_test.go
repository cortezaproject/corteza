package system

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

func (h helper) repoMakeKnowledgeBase() *types.KnowledgeBase {
	kb := &types.KnowledgeBase{ID: id.Next(), Handle: "kb_" + rs(), Title: "Reads", CreatedAt: time.Now()}
	h.noError(store.CreateKnowledgeBase(context.Background(), service.DefaultStore, kb))
	return kb
}

func (h helper) repoMakeOwnedAttachment(kind string, ownerID uint64, labels map[string]string) *types.Attachment {
	att := &types.Attachment{ID: id.Next(), OwnerID: ownerID, Kind: kind, Name: "f.txt", CreatedAt: time.Now()}
	att.Meta.Labels = labels
	h.noError(store.CreateAttachment(context.Background(), service.DefaultStore, att))
	return att
}

func (h helper) readAttachment(t *testing.T, att *types.Attachment) *apitest.Response {
	return h.apiInit().
		Get(fmt.Sprintf("/attachment/%s/%d", att.Kind, att.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK)
}

// A knowledge file, and its signed URL, go only to whoever reads its
// knowledge base
func TestAttachmentRead_knowledgeNeedsTheKnowledgeBase(t *testing.T) {
	h := newHelper(t)
	other := h.createUserWithEmail(h.randEmail())
	kb := h.repoMakeKnowledgeBase()
	att := h.repoMakeOwnedAttachment(types.AttachmentKindKnowledge, other.ID, map[string]string{"knowledgeBaseID": fmt.Sprint(kb.ID)})

	helpers.DenyMe(h, kb.RbacResource(), "read")
	h.readAttachment(t, att).Assert(helpers.AssertError("attachment.errors.notFound")).End()

	helpers.AllowMe(h, kb.RbacResource(), "read")
	h.readAttachment(t, att).Assert(helpers.AssertNoErrors).End()
}

// A file a workflow made belongs to the user it was made as
func TestAttachmentRead_automationFileIsItsOwners(t *testing.T) {
	h := newHelper(t)
	other := h.createUserWithEmail(h.randEmail())

	theirs := h.repoMakeOwnedAttachment(types.AttachmentKindAutomation, other.ID, nil)
	h.readAttachment(t, theirs).Assert(helpers.AssertError("attachment.errors.notFound")).End()

	mine := h.repoMakeOwnedAttachment(types.AttachmentKindAutomation, h.cUser.ID, nil)
	h.readAttachment(t, mine).Assert(helpers.AssertNoErrors).End()
}

// A secret setting reads back as a placeholder, and writing the placeholder
// back leaves the secret as it was
func TestSettings_secretsAreMasked(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "settings.read", "settings.manage")

	name := "auth.external.providers.t" + rs() + ".secret"
	h.noError(service.DefaultSettings.Set(h.secCtx(), &types.SettingValue{Name: name, Value: []byte(`"s3cret"`)}))

	placeholder, _ := json.Marshal(service.SecretSettingPlaceholder)
	h.apiInit().
		Get("/settings/").
		Query("prefix", name).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response[0].name`, name)).
		Assert(jsonpath.Equal(`$.response[0].value`, service.SecretSettingPlaceholder)).
		End()

	h.apiInit().
		Patch("/settings/").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"values":[{"name":"%s","value":%s}]}`, name, placeholder)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	v, err := store.LookupSettingValueByNameOwnedBy(context.Background(), service.DefaultStore, name, 0)
	h.noError(err)
	h.a.JSONEq(`"s3cret"`, string(v.Value))
}

// An agent answers from the knowledge bases it names, so naming one takes
// read on it
func TestAgent_knowledgeBaseNeedsRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "agent.create")
	kb := h.repoMakeKnowledgeBase()

	create := func() error {
		ag := &types.Agent{Handle: "kbread_" + rs(), Meta: types.AgentMeta{Short: "Reads"}}
		ag.Behavior.KnowledgeBases = types.KnowledgeBaseIDList{kb.ID}
		_, err := service.DefaultAgent.Create(h.secCtx(), ag)
		return err
	}

	helpers.DenyMe(h, kb.RbacResource(), "read")
	h.a.ErrorContains(create(), "you cannot read knowledge base")

	helpers.AllowMe(h, kb.RbacResource(), "read")
	h.noError(create())
}

// Searching AI conversations lists only those the caller may read
func TestAiConversationSearch_perRowRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "ai-conversations.search")
	other := h.createUserWithEmail(h.randEmail())

	mk := func() *types.AiConversation {
		c := &types.AiConversation{ID: id.Next(), CreatedBy: other.ID, CreatedAt: time.Now(), Title: "c"}
		h.noError(store.CreateAiConversation(context.Background(), service.DefaultStore, c))
		return c
	}
	open, closed := mk(), mk()
	helpers.AllowMe(h, open.RbacResource(), "read")
	helpers.DenyMe(h, closed.RbacResource(), "read")

	h.apiInit().
		Get("/ai-conversations/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(fmt.Sprintf(`$.response.set[? @.aiConversationID=="%d"]`, open.ID))).
		Assert(jsonpath.NotPresent(fmt.Sprintf(`$.response.set[? @.aiConversationID=="%d"]`, closed.ID))).
		End()
}

// Listing LLM providers leaves out one denied to the caller
func TestLlmProviderSearch_perRowRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "llm-providers.search")

	mk := func() *types.LlmProvider {
		p := &types.LlmProvider{ID: id.Next(), Handle: "llm_" + rs(), Status: "active", Provider: "openai", CreatedAt: time.Now()}
		h.noError(store.CreateLlmProvider(context.Background(), service.DefaultStore, p))
		return p
	}
	open, closed := mk(), mk()
	helpers.AllowMe(h, open.RbacResource(), "read")
	helpers.DenyMe(h, closed.RbacResource(), "read")

	h.apiInit().
		Get("/llm-providers/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(fmt.Sprintf(`$.response.set[? @.llmProviderID=="%d"]`, open.ID))).
		Assert(jsonpath.NotPresent(fmt.Sprintf(`$.response.set[? @.llmProviderID=="%d"]`, closed.ID))).
		End()
}

// Finding a role by its handle or name takes read on it, as finding it by ID
// does
func TestRoleFindByHandle_needsRead(t *testing.T) {
	h := newHelper(t)
	r := h.repoMakeRole(h.randEmail())

	helpers.DenyMe(h, r.RbacResource(), "read")
	_, err := service.DefaultRole.FindByHandle(h.secCtx(), r.Handle)
	h.a.Error(err)
	_, err = service.DefaultRole.FindByName(h.secCtx(), r.Name)
	h.a.Error(err)

	helpers.AllowMe(h, r.RbacResource(), "read")
	got, err := service.DefaultRole.FindByHandle(h.secCtx(), r.Handle)
	h.noError(err)
	h.a.Equal(r.ID, got.ID)
	got, err = service.DefaultRole.FindByName(h.secCtx(), r.Name)
	h.noError(err)
	h.a.NotNil(got, "a role found by name is returned")
}
