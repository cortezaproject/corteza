package llm

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a prompt URL is stored as the base the adapters append to — no
// trailing slash, and no "/v1" on Anthropic, which the adapter adds itself.
// Example: "https://api.openai.com/v1/" checked "/v1//models", and an Anthropic
// URL ending "/v1" called "/v1/v1/messages".
func TestCreate_NormalisesPromptURL(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	svc := &Service{store: memStore(t), ac: allowAll{}}
	base := closedURL(t)

	for _, tc := range []struct{ kind, in, want string }{
		{"other", base + "/v1/", base + "/v1"},
		{"openai", " " + base + "/v1 ", base + "/v1"},
		{"anthropic", base + "/v1", base},
		{"anthropic", base + "/v1/", base},
		{"anthropic", base + "/", base},
	} {
		p, _, err := svc.Create(ctx, &sysTypes.LlmProvider{Provider: tc.kind, Config: sysTypes.LLMProviderConfig{PromptURL: tc.in}}, "k")
		require.NoError(t, err)
		require.Equal(t, tc.want, p.Config.PromptURL, "%s %q", tc.kind, tc.in)
	}
}

// TL;DR: a kind no adapter speaks is refused, on create and on update.
// Example: "bogus" and "" were stored and silently spoke the OpenAI API.
func TestCreate_RefusesUnknownKind(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s := memStore(t)
	svc := &Service{store: s, ac: allowAll{}}

	for _, kind := range []string{"bogus", ""} {
		_, _, err := svc.Create(ctx, &sysTypes.LlmProvider{Provider: kind}, "")
		require.True(t, errors.IsInvalidData(err), "kind %q: %v", kind, err)
	}

	p, _, err := svc.Create(ctx, &sysTypes.LlmProvider{Provider: "azure", Config: sysTypes.LLMProviderConfig{PromptURL: closedURL(t)}}, "k")
	require.NoError(t, err)

	p.Provider = "bogus"
	_, _, err = svc.Update(ctx, p, "")
	require.True(t, errors.IsInvalidData(err))
}

// TL;DR: a provider that cannot be stored leaves no credential behind.
// Example: a duplicate handle failed the create after its API key had been
// stored, leaving the key in a credential nothing used.
func TestCreate_DuplicateHandleLeavesNoKey(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s := memStore(t)
	svc := &Service{store: s, ac: allowAll{}}

	mk := func() error {
		_, _, err := svc.Create(ctx, &sysTypes.LlmProvider{Handle: "dup", Provider: "other", Config: sysTypes.LLMProviderConfig{PromptURL: closedURL(t)}}, "sk-dup")
		return err
	}
	require.NoError(t, mk())
	require.Error(t, mk())

	set, _, err := store.SearchCredentials(ctx, s, sysTypes.CredentialFilter{Kind: "api-key"})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, "dup API Key", set[0].Label)
}

// TL;DR: a check that leaves a provider inactive says why.
func TestCreate_ReturnsStatusReason(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	svc := &Service{store: memStore(t), ac: allowAll{}}

	p, reason, err := svc.Create(ctx, &sysTypes.LlmProvider{Provider: "other", Config: sysTypes.LLMProviderConfig{PromptURL: closedURL(t)}}, "")
	require.NoError(t, err)
	require.Equal(t, StatusUnreachable, p.Status)
	require.Contains(t, reason, "models request failed")

	p, reason, err = svc.Validate(ctx, p.ID)
	require.NoError(t, err, "a failed check is a status, not an error")
	require.Equal(t, StatusUnreachable, p.Status)
	require.NotEmpty(t, reason)
}

type readOnly struct {
	allowAll
	read, build bool
}

func (a readOnly) CanReadLlmProvider(context.Context, *sysTypes.LlmProvider) bool { return a.read }
func (a readOnly) CanBuildInSomeProject(context.Context) bool                     { return a.build }
func (readOnly) CanUpdateLlmProvider(context.Context, *sysTypes.LlmProvider) bool { return false }

// TL;DR: re-checking a provider needs its update permission, and listing its
// models (a call out with its stored key) needs read or building in a project.
// Example: any signed-in user could re-check every provider and have it call
// its vendor with the stored key.
func TestValidateAndModels_AreAccessChecked(t *testing.T) {
	ctx := context.Background()
	s := memStore(t)
	svc := &Service{store: s}
	p := seedProvider(t, s, 31, StatusActive)
	p.Config.PromptURL = closedURL(t)
	require.NoError(t, store.UpdateLlmProvider(ctx, s, p))

	svc.ac = readOnly{read: true, build: true}
	_, _, err := svc.Validate(ctx, p.ID)
	require.True(t, errors.IsUnauthorized(err), "validate without update")

	svc.ac = readOnly{}
	_, err = svc.ListModels(ctx, p.ID)
	require.True(t, errors.IsUnauthorized(err), "models with neither read nor build")

	for _, ac := range []readOnly{{read: true}, {build: true}} {
		svc.ac = ac
		_, err = svc.ListModels(ctx, p.ID)
		require.False(t, errors.IsUnauthorized(err), "%+v reaches the provider", ac)
	}
}
