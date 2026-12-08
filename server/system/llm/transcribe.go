package llm

import (
	"context"
	"errors"
	"strings"

	rt "github.com/crusttech/human/server/system/agentic/runtime"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// ErrNotTranscribed is a transcription the model declined or returned empty.
var ErrNotTranscribed = errors.New("llm: the model did not transcribe the images")

// Transcribe shows the model images with an instruction and returns what it
// wrote. It is one plain call: no tools, no history, no prompt caching, and
// the least reasoning the model allows.
func (svc *Service) Transcribe(ctx context.Context, config rt.LLMConfig, system, instruction string, images []Image) (*rt.LLMResponse, error) {
	config.Effort = "quick"
	config.CacheKey = ""
	c, err := svc.prepare(ctx, config)
	if err != nil {
		return nil, err
	}
	c.profile.Caching = ""
	c.profile.NativeCompaction = false
	c.system = system
	c.history = []sysTypes.AiConversationMessage{{Role: roleUser, Content: instruction}}
	c.images = images

	stream, err := adapterFor(c.profile.API)
	if err != nil {
		return nil, err
	}
	t, err := stream(ctx, c)
	if err != nil {
		return nil, err
	}
	if t.stop == "refusal" || strings.TrimSpace(t.text) == "" {
		return nil, ErrNotTranscribed
	}

	model := t.model
	if model == "" {
		model = c.model
	}
	return &rt.LLMResponse{
		Text:       t.text,
		Usage:      t.usage,
		ProviderID: c.providerID,
		Model:      model,
	}, nil
}
